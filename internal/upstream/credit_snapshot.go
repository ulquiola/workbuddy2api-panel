// credit_snapshot.go 积分快照的唯一聚合入口。
//
// 面板有两个消费面：账号池的「到期提醒」（按自然日聚合的 batches）与「积分构成」
// （逐包明细）。两者此前各走一条解析/聚合路径——global 的到期批次按 PackageCode
// 归并后套 summary 的 code 总额，把同一 code 下多个独立日包（ResourceId 不同、
// 到期日不同）合并成「最早一天到期全部余额」，30 个 30 分包被显示成 1 个 900 包。
//
// 现在 CN 与 global 都先解析成同一套 creditGrant，再由 buildCreditSnapshot 一次
// 产出 totals / buckets / packages。包的身份是 ResourceId（缺失时回退
// PackageCode+到期时刻+发放时刻），同一个资源的多个计量周期只取最早未来那条；
// 不同 ResourceId 的包即使 PackageCode 相同也分别计入。
package upstream

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
	"github.com/misakano7545/workbuddy2api-panel/internal/logfmt"
)

// CreditSnapshot 一次额度查询的完整快照。
//
// Buckets 与 Packages 来自同一批 creditGrant，面板「到期提醒」与「积分构成」因此
// 永远同口径；Remain/Total 对 global 取 summary 的权威值，对 CN 取逐包求和。
type CreditSnapshot struct {
	Remain            int64
	Total             int64
	Expiring          int64
	EarliestAt        time.Time
	EarliestRemaining int64
	Buckets           []ExpiryBucket
	Packages          []CreditPackage
	// packagesErr 明细拉取失败：只影响「积分构成」，不影响余额/批次。
	packagesErr error
}

// creditGrant 单个积分包的规范化形态（CN/global 共用）。
type creditGrant struct {
	ResourceID     string
	PackageCode    string
	Name           string
	SubProductCode string
	SubProductName string
	End            time.Time
	HasEnd         bool
	CreatedAt      time.Time
	Remain         int64
	Used           int64
	Size           int64
	Cycle          bool
	// Estimated 到期日只能按计量周期（CycleEndTime）推算，不是上游真实扣费截止。
	Estimated bool
}

// creditAccountRow 是 CN get-user-resource 与 global paid/free 明细的共同字段形态。
// 两端返回的 Accounts[] 同构（global 多 ResourceId/CreateTime/PackageCode 等字段）。
type creditAccountRow struct {
	PackageName         string `json:"PackageName"`
	PackageCode         string `json:"PackageCode"`
	SubProductCode      string `json:"SubProductCode"`
	SubProductName      string `json:"SubProductName"`
	DeductionEndTime    int64  `json:"DeductionEndTime"`
	ExpiredTime         string `json:"ExpiredTime"`
	CycleEndTime        string `json:"CycleEndTime"`
	CreateTime          int64  `json:"CreateTime"`
	CapacityRemain      int64  `json:"CapacityRemain"`
	CapacityUsed        int64  `json:"CapacityUsed"`
	CapacitySize        int64  `json:"CapacitySize"`
	CycleCapacityRemain int64  `json:"CycleCapacityRemain"`
	CycleCapacityUsed   int64  `json:"CycleCapacityUsed"`
	CycleCapacitySize   int64  `json:"CycleCapacitySize"`
	CapacityUnit        string `json:"CapacityUnit"`
	ResourceID          string `json:"ResourceId"`
}

// CreditSnapshot 查询一次账号额度，返回余额、快到期、按日批次与逐包构成。
// global 的 summary 失败时回落到 CN 分页路径（老路径兼容尝试）。
func (c *Client) CreditSnapshot(a *auth.Auth, soon time.Duration) (CreditSnapshot, error) {
	return c.creditSnapshot(a, soon, true)
}

// creditSnapshot 是 CreditSnapshot 的内部实现。notify=false 供「积分构成」这类
// 只读页面使用：它同样需要逐包数据，但不该把一次页面访问写进积分流水观察。
func (c *Client) creditSnapshot(a *auth.Auth, soon time.Duration, notify bool) (CreditSnapshot, error) {
	var (
		snap CreditSnapshot
		err  error
	)
	switch {
	case a.UsesEnterpriseBilling():
		snap, err = c.enterpriseCreditSnapshot(a, soon)
	case a.IsGlobal():
		snap, err = c.globalCreditSnapshot(a, soon)
		if err != nil {
			log.Printf("WARN: billing %s: global summary 失败，回落个人资源包路径: %v",
				logfmt.Label(a.UID, a.Nickname), err)
			snap, err = c.cnCreditSnapshot(a, soon)
		}
	default:
		snap, err = c.cnCreditSnapshot(a, soon)
	}
	if notify {
		// 余额观察者只在成功时留痕；失败不是观测值（与 notifyCredits 的既有语义一致）。
		c.notifyCredits(a, snap.Remain, err)
	}
	return snap, err
}

// enterpriseCreditSnapshot 企业额度：周期末即作废，只有一条批次。
// 企业额度不在个人资源包体系内，故不产出逐包构成（保持面板既有行为）。
func (c *Client) enterpriseCreditSnapshot(a *auth.Auth, soon time.Duration) (CreditSnapshot, error) {
	remain, total, expiring, earliestAt, earliestRemaining, err := c.enterpriseResource(a, soon)
	if err != nil {
		return CreditSnapshot{}, err
	}
	snap := CreditSnapshot{
		Remain:            remain,
		Total:             total,
		Expiring:          expiring,
		EarliestAt:        earliestAt,
		EarliestRemaining: earliestRemaining,
	}
	if earliestRemaining > 0 && !earliestAt.IsZero() && earliestAt.After(time.Now()) {
		snap.Buckets = []ExpiryBucket{{
			Date:     earliestAt.In(softRateResetLoc).Format("2006-01-02"),
			ExpireAt: earliestAt,
			Remain:   earliestRemaining,
		}}
	}
	return snap, nil
}

// globalCreditSnapshot 国际版：summary 给权威 remain/total，paid/free 明细给逐包批次。
// 明细失败不影响总额：余下照常返回，只是没有批次/逐包构成。
func (c *Client) globalCreditSnapshot(a *auth.Auth, soon time.Duration) (CreditSnapshot, error) {
	raw, err := c.billingJSON(a, "POST", billingSummaryPath, map[string]any{})
	if err != nil {
		return CreditSnapshot{}, err
	}
	var sum summaryReply
	if uerr := json.Unmarshal(raw, &sum); uerr != nil {
		return CreditSnapshot{}, fmt.Errorf("billing summary parse: %w", uerr)
	}
	// 顺手记下这个号是不是付费号：选号对 exclusive 模型（免费号调不通）据此跳过它。
	// 零额外请求——这个字段本来就在 summary 里，此前只解析不用（上游 #203 / 7a48d72）。
	// 上游把该字段改成指针：nil = 报文里没有，是「不知道」而不是「免费」，故只在非
	// nil 时记录，避免把未知号误标成免费号、被 exclusive 模型永久跳过。
	if a != nil && sum.IsPaidUser != nil {
		c.NotePaidUser(a.UID, *sum.IsPaidUser)
	}
	now := time.Now()
	var remain, total int64
	codes := make([]string, 0, len(sum.Packages))
	remainByCode := make(map[string]int64, len(sum.Packages))
	for _, p := range sum.Packages {
		// 资源点包（CapacityUnit=point）与积分是两套余额，混进来会把「点数」当积分。
		if !isCreditUnit(p.CapacityUnit) {
			continue
		}
		r := int64(p.CycleRemainCapacity)
		s := int64(p.CycleTotalCapacity)
		if r < 0 {
			r = 0
		}
		if r > s && s > 0 {
			r = s
		}
		remain += r
		total += s
		if p.PackageCode != "" {
			codes = append(codes, p.PackageCode)
			remainByCode[p.PackageCode] = r
		}
	}

	rows, detailOK := c.globalPackageDetails(a, codes)
	grants := mergeGlobalGrants(rows)
	// 「借用 summary 余额」按**周期**（码 + 到期时刻）算，不按批次：
	//   - 只有一个未来周期时才借，避免把新周期余额摊到所有周期（issue #200）；
	//   - 同周期多批（日签包）只借一次，否则每个 0 剩余批各借一遍、重复计入（#471）；
	//   - 周期数必须按 (码, end) 去重——按批次数算会把单周期多批的兜底误关掉，桶直接变空。
	type cycleKey struct {
		code string
		end  int64
	}
	type cycleInfo struct {
		remain int64
		first  int   // 该周期第一条 grant 的下标（借用时只写它）
		seen   bool
	}
	cycles := make(map[cycleKey]*cycleInfo, len(grants))
	estimated := 0
	for i, g := range grants {
		if !g.HasEnd || !g.End.After(now) {
			continue
		}
		k := cycleKey{g.PackageCode, g.End.Unix()}
		c := cycles[k]
		if c == nil {
			c = &cycleInfo{first: i, seen: true}
			cycles[k] = c
		}
		c.remain += g.Remain
		if g.Estimated {
			estimated++
		}
	}
	cyclesPerCode := make(map[string]int, len(cycles))
	for k := range cycles {
		cyclesPerCode[k.code]++
	}
	for k, c := range cycles {
		if c.remain > 0 || cyclesPerCode[k.code] != 1 {
			continue
		}
		if sr, ok := remainByCode[k.code]; ok && sr > 0 {
			grants[c.first].Remain = sr
		}
	}
	if estimated > 0 && a != nil && estimatedExpiryWarnDue(a.UID, now) {
		// 同一账号按 estimatedExpiryWarnEvery 限频：余额刷新每 5 分钟一轮，而这个状态
		// 由上游数据形态决定、短期内不会变，不限频会每天刷几百行同样日志。
		log.Printf("WARN: [billing] %d 个积分类的到期日只能按计量周期（CycleEndTime）推算（acct=%s）",
			estimated, logfmt.Label(a.UID, a.Nickname))
	}
	snap := buildCreditSnapshot(remain, total, grants, soon, now)
	if detailOK == 0 && len(codes) > 0 {
		snap.packagesErr = fmt.Errorf("套餐明细拉取失败")
	}
	return snap, nil
}

// cnCreditSnapshot 国内版：get-user-resource 一次解析出逐包构成与到期批次。
func (c *Client) cnCreditSnapshot(a *auth.Auth, soon time.Duration) (CreditSnapshot, error) {
	now := time.Now()
	body := map[string]any{
		"PageNumber":               1,
		"PageSize":                 100,
		"ProductCode":              "p_tcaca",
		"Status":                   []int{0, 3},
		"PackageEndTimeRangeBegin": now.Format(packageEndLayout),
		"PackageEndTimeRangeEnd":   now.Add(365 * 101 * 24 * time.Hour).Format(packageEndLayout),
	}
	// 余额查询做瞬时错误有界重试（签到后紧接着的 user-resource 偶发 500 会让
	// 该账号错过本次解冻/到期快照更新，只能等下一个刷新周期）。
	var data json.RawMessage
	err := c.retryBillingTransient(func() error {
		var e error
		data, e = c.billingMeterJSON(a, c.billingMeterPaths(a), http.MethodPost, body)
		return e
	})
	if err != nil {
		return CreditSnapshot{}, err
	}
	// 注意层级：doJSON 已经解过 apiEnvelope 并返回 env.Data，所以这里从
	// Response 开始解析——不能再套一层 Code/Data，否则 Accounts 恒为空。
	var resp struct {
		Response struct {
			Data struct {
				Accounts []creditAccountRow `json:"Accounts"`
			} `json:"Data"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return CreditSnapshot{}, fmt.Errorf("resource parse: %w", err)
	}
	rows := resp.Response.Data.Accounts
	grants := make([]creditGrant, 0, len(rows))
	var remain, total int64
	for _, row := range rows {
		if !isCreditUnit(row.CapacityUnit) {
			continue
		}
		g := creditGrantFromRow(row)
		remain += g.Remain
		total += g.Size
		grants = append(grants, g)
	}
	return buildCreditSnapshot(remain, total, grants, soon, now), nil
}

// creditGrantFromRow 把上游单行规范化成 creditGrant。
//
// remain/used/size 统一走 packageRemainUsed（与 cmd/credit、历史 CreditPackages
// 同一口径）；到期时刻统一走 packageEndAt（DeductionEndTime 优先）。
func creditGrantFromRow(r creditAccountRow) creditGrant {
	remain, used, size := packageRemainUsed(respAccount{
		CapacityRemain:      r.CapacityRemain,
		CapacityUsed:        r.CapacityUsed,
		CapacitySize:        r.CapacitySize,
		CycleCapacityRemain: r.CycleCapacityRemain,
		CycleCapacityUsed:   r.CycleCapacityUsed,
		CycleCapacitySize:   r.CycleCapacitySize,
	})
	if remain < 0 {
		remain = 0
	}
	if used < 0 {
		used = 0
	}
	if size < remain {
		size = remain
	}
	end, estimated, hasEnd := packageEndAtEx(r.DeductionEndTime, r.ExpiredTime, r.CycleEndTime)
	created := time.Time{}
	if r.CreateTime > 0 {
		created = time.UnixMilli(r.CreateTime)
	}
	rid := strings.TrimSpace(r.ResourceID)
	if rid == "" {
		// 上游没给 ResourceId 时用「包码 + 解析后的到期时刻」兜底：日赠包同码不同 end，
		// 只有 end 才能把它们分开；同一批在 paid/free 两条端点重复下发时 end 相同。
		if hasEnd {
			// 键里必须带发放时刻（#471）：签到包每天发一批、同码且 DeductionEndTime
			// 同为当日 23:59:59，只按 (码, end) 会把多批压成一条。
			rid = fmt.Sprintf("%s|%d|%d", r.PackageCode, end.Unix(), r.CreateTime)
		} else {
			rid = fmt.Sprintf("%s|%d", r.PackageCode, r.CreateTime)
		}
	}
	return creditGrant{
		ResourceID:     rid,
		PackageCode:    r.PackageCode,
		Name:           r.PackageName,
		SubProductCode: r.SubProductCode,
		SubProductName: r.SubProductName,
		End:            end,
		HasEnd:         hasEnd,
		CreatedAt:      created,
		Remain:         remain,
		Used:           used,
		Size:           size,
		Cycle:          r.CycleCapacitySize > 0,
		Estimated:      estimated,
	}
}

// mergeGlobalGrants 按 (ResourceId, 到期时刻) 归并 global 明细。
//
// 归并单位是「包的**一个计量周期**」，不是 PackageCode：国际版 Bonus Pack 每天发一个
// 包、所有包共用同一个 PackageCode（issue #200 线上取证：32 行同码、各自 CycleEndTime
// 逐日递推），按码归并会把 30 个日包合成一批。同一 (ResourceId, end) 可能同时出现在
// paid / free 两条端点（重复下发），留剩余更大的那条；同一 ResourceId 的不同 end 是
// 不同周期，各自保留。
func mergeGlobalGrants(rows []creditAccountRow) []creditGrant {
	order := make([]string, 0, len(rows))
	best := make(map[string]creditGrant, len(rows))
	for _, row := range rows {
		if !isCreditUnit(row.CapacityUnit) {
			continue
		}
		g := creditGrantFromRow(row)
		key := g.ResourceID
		if g.HasEnd {
			key += "|" + fmt.Sprintf("%d", g.End.Unix())
		} else {
			key += "|none"
		}
		if cur, seen := best[key]; seen {
			if g.Remain > cur.Remain {
				best[key] = g
			}
			continue
		}
		order = append(order, key)
		best[key] = g
	}
	out := make([]creditGrant, 0, len(order))
	for _, key := range order {
		out = append(out, best[key])
	}
	return out
}

// buildCreditSnapshot 由同一批 grants 产出 totals/buckets/packages。
// grants 里没有有效未来到期时间或余额为 0 的包不进批次；逐包构成仍全部保留。
func buildCreditSnapshot(remain, total int64, grants []creditGrant, soon time.Duration, now time.Time) CreditSnapshot {
	snap := CreditSnapshot{Remain: remain, Total: total}
	byDate := make(map[string]*ExpiryBucket)
	for _, g := range grants {
		if !g.HasEnd || !g.End.After(now) || g.Remain <= 0 {
			continue
		}
		if snap.EarliestAt.IsZero() || g.End.Before(snap.EarliestAt) {
			snap.EarliestAt = g.End
		}
		day := g.End.In(softRateResetLoc).Format("2006-01-02")
		b, seen := byDate[day]
		if !seen {
			b = &ExpiryBucket{Date: day, ExpireAt: g.End}
			byDate[day] = b
		} else if g.End.Before(b.ExpireAt) {
			b.ExpireAt = g.End
		}
		if g.Estimated {
			// 同日多批里只要有一批是推算的，整行就标注——面板一行只展示「该日」，
			// 混了两种口径时保守地显示为推算。
			b.Estimated = true
		}
		b.Remain += g.Remain
		if soon > 0 && !g.End.After(now.Add(soon)) {
			snap.Expiring += g.Remain
		}
	}
	dates := make([]string, 0, len(byDate))
	for d := range byDate {
		dates = append(dates, d)
	}
	sort.Strings(dates)
	if len(dates) > 0 {
		snap.Buckets = make([]ExpiryBucket, 0, len(dates))
		for _, d := range dates {
			snap.Buckets = append(snap.Buckets, *byDate[d])
		}
		// earliestRemaining 是该自然日全部正余额包的合计（不是单个包的剩余量）。
		snap.EarliestRemaining = snap.Buckets[0].Remain
	}

	snap.Packages = make([]CreditPackage, 0, len(grants))
	for _, g := range grants {
		cp := CreditPackage{
			Name:           g.Name,
			Remain:         g.Remain,
			Used:           g.Used,
			Size:           g.Size,
			PackageCode:    g.PackageCode,
			SubProductCode: g.SubProductCode,
			SubProductName: g.SubProductName,
			Cycle:          g.Cycle,
		}
		if g.HasEnd {
			cp.EndTime = g.End.Format(packageEndLayout)
			cp.ExpiresAt = g.End.UnixMilli()
		}
		if !g.CreatedAt.IsZero() {
			cp.CreatedAt = g.CreatedAt.Format(time.RFC3339)
		}
		snap.Packages = append(snap.Packages, cp)
	}
	// 面额降序：大包一眼可见，正是差异最可能出现的地方。
	sort.SliceStable(snap.Packages, func(i, j int) bool {
		return snap.Packages[i].Size > snap.Packages[j].Size
	})
	return snap
}
