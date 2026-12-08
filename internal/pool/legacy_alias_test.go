package pool

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
)

// TestLegacyAliasMigratesToRemark 旧 state.json 的 alias 迁到 remark。
//
// 本仓库早期用 alias 存「服务端备注名」，上游后来把同一语义收敛到 remark
// （SetRemark / Status.Remark / 面板 /remark）。迁移只在加载时做一次：remark 为空
// 且 alias 非空才搬，之后落盘不再写 alias，避免两个字段各说各话。
func TestLegacyAliasMigratesToRemark(t *testing.T) {
	fp := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(fp, []byte(`{"accounts":{"u1":{"alias":"主号"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	p := New(fp)
	p.Add(&auth.Auth{UID: "u1", Nickname: "muhe"})

	st, ok := p.Status("u1")
	if !ok || st.Remark != "主号" {
		t.Fatalf("alias 未迁到 remark: remark=%q ok=%v", st.Remark, ok)
	}
	if st.Nickname != "muhe" {
		t.Fatalf("备注不应改写上游昵称: %q", st.Nickname)
	}

	p.Flush()
	raw, err := os.ReadFile(fp)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"remark":"主号"`) && !strings.Contains(string(raw), `"remark": "主号"`) {
		t.Fatalf("state.json 缺少 remark:\n%s", raw)
	}
	if strings.Contains(string(raw), `"alias"`) {
		t.Fatalf("迁移后不应再写 alias:\n%s", raw)
	}

	// 重启往返：remark 从 state.json 恢复。
	p2 := New(fp)
	p2.Add(&auth.Auth{UID: "u1", Nickname: "muhe"})
	if st, _ := p2.Status("u1"); st.Remark != "主号" {
		t.Fatalf("重启后 remark 丢失: %q", st.Remark)
	}
}
