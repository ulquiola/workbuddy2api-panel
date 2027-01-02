<p align="center">
  <img src="https://raw.githubusercontent.com/DGZSbot/ai-icon/refs/heads/main/WorkBuddy.png" alt="WorkBuddy2API" width="120">
</p>

<h1 align="center">WorkBuddy2API Panel</h1>

<p align="center">
  <b>把腾讯 CodeBuddy 账号变成 OpenAI 兼容 API 的多账号网关 · 附 Web 控制台</b><br>
  Web 面板 · OAuth 浏览器登录 · 账号池轮转 · 熔断与冷却 · 会话粘性 · **联网检索** · 定时签到 / 活跃 / 旅行 / 保活 · <b>成长任务一键完成（17/18）</b> · 流式 / 非流式
</p>

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.26.10-00ADD8?logo=go&logoColor=white&style=flat-square">
  <img alt="API" src="https://img.shields.io/badge/API-OpenAI%20%7C%20Anthropic-412991?style=flat-square">
  <img alt="Deploy" src="https://img.shields.io/badge/Deploy-Single_Binary%20%7C%20Docker-2496ED?style=flat-square">
  <img alt="License" src="https://img.shields.io/badge/License-MIT-green?style=flat-square">
</p>

---

> **本项目源自 [Sliverkiss/workbuddy2api](https://github.com/Sliverkiss/workbuddy2api)，当前以 [misakano7545/workbuddy2api-panel](https://github.com/misakano7545/workbuddy2api-panel) 为基线**（fork）。
> 旧分支 [linguo2625469/workbuddy2api-panel](https://github.com/linguo2625469/workbuddy2api-panel) 已于 2026-10-21 停止维护，其历史保存在本仓 `archive/local-fork` 分支；当前开发主线为 `dev`。
> 差异概览见 [与上游的差异](#-与上游的差异)；上游设计的精巧之处（账号池调度、错误分类、提示词体系）原样保留，详见下文与上游 README。
>
> 感谢 [linguo2625469/workbuddy2api-panel](https://github.com/linguo2625469/workbuddy2api-panel/)、[misakano7545/workbuddy2api-panel](https://github.com/misakano7545/workbuddy2api-panel)，以及原仓库删库后的延续 [HanawaBanana/workbuddy2api](https://github.com/HanawaBanana/workbuddy2api)。

> [!IMPORTANT]
> **本仓的源头 [Sliverkiss/workbuddy2api](https://github.com/Sliverkiss/workbuddy2api) 早已删库停更**：原仓库连同代码、issue 与提交历史整体消失，不再可访问。本仓链路为 `Sliverkiss/workbuddy2api` → `linguo2625469/workbuddy2api-panel` → `misakano7545/workbuddy2api-panel` → 本仓，**中间每一环都没有官方支持与后续保障**。
>
> **旧分支 [linguo2625469/workbuddy2api-panel](https://github.com/linguo2625469/workbuddy2api-panel) 已于 2026-10-21 宣布停止维护**：不再更新代码、不跟进上游变化、不再处理新的 issue / PR。本仓已切换到 [misakano7545/workbuddy2api-panel](https://github.com/misakano7545/workbuddy2api-panel) 的新基线上继续演进（旧历史保留在 `archive/local-fork`）。
>
> **更新与发布**：版本号采用上海时间标签（`YYYY.M.D.HHMM`）；更新检查与 Release 均以**本仓库**（`ulquiola/workbuddy2api-panel`）为准，不再跟随上游。容器部署请更新镜像。
>
> 本仓是自用增强分支，**仍在按自己的节奏维护**——已合入的修复不回退，问题与 PR 在本仓处理。
>
> **AutoBot CI（开发中）**：本仓正在开发 `.github/workflows/autobot.yml` + 根目录 `AutoBot.yml`——每天定时 clone 一批同类实现（含本仓上游与其他参考仓库），由 agent 读代码写差异报告，再按报告写 Go 实现并开 PR。**该流水线目前处于开发阶段**：分片策略、报告质量与自动 PR 的筛选规则都还在调整，可能误报、漏报、开出需要人工打回的 PR，请勿把它的产出当作既成能力依赖；稳定性与信任度以后续说明为准。
>
> 风险自评：**上游随时可能彻底收紧导致通道不可用**；因使用非官方客户端导致的账号风控 / 封禁，由使用者自行承担。

> [!WARNING]
> 请勿将本项目用于对外中转、批量小号、售卖额度等滥用场景；由此产生的账号风控与封禁由使用者自行承担。

## 项目简介

WorkBuddy2API 是一个自托管的 **OpenAI 兼容反向代理网关**，将腾讯 CodeBuddy（`copilot.tencent.com`）账号包装为统一服务。入站支持 `chat_completions`（`POST /v1/chat/completions`）、`codex_responses`（`POST /v1/responses`）与 `anthropic_messages`（`POST /v1/messages`，同样接受 `POST /messages`）。

- 官方不提供 OpenAI 形态的开放 API，本项目通过 **OAuth 设备授权**（面板「添加账号」或 `login.sh`）获取账号凭证，在网关侧做 token 自动刷新、账号池调度与流量治理；
- 面向 **个人多账号** 场景：多账号共享、单号故障自动换号、冷却 / 熔断防止雪崩、会话粘性保证多轮上下文不跳号；
- 对客户端暴露 `chat_completions`、`codex_responses` 与 `anthropic_messages`。模型名原样交给上游，不把 `claude-*` 改写成别的模型。

> ⚠️ 合规须知：本项目是**非官方**网关，使用 CodeBuddy 账号作为上游，**仅限本人授权账号、本机 / 私有环境测试**。详细边界见[安全与合规](#安全与合规)。

## 核心能力

| 能力 | 说明 |
|---|---|
| 🔑 **OAuth 一键登录** | `login.sh` / 面板设备授权流程，三站点可选（CN / 官方国际站 / 旧桌面端），自动落盘凭证并加载新账号 |
| 🔄 **多账号池** | 快过期积分优先（硬优先）+ 成本分层 + **可选选号策略**（加权随机 / 轮询 / 顺序耗尽，`pool.selection_strategy`，热生效）+ Top-5 候选 + 防惊群 |
| 🛡️ **熔断与冷却** | 429 软冷却 600s 起指数退避（封顶 `soft_rate_max`）、404 固定 60s 短冷却、402 硬冷却至次日 04:00、连续失败熔断、在途租约限流 |
| 🧲 **会话粘性** | 同一会话（`conversation_id`）尽量绑定同一账号，TTL 滚动续期，失败自动解绑，可镜像 Redis 防重启丢失；支持**按模型缓存时间统计自动设定 TTL**（默认开启，可手动按模型覆盖，见下） |
| ⏰ **定时任务** | 签到（09/21 点，末尾自动跑**连登管家**：兑换已解锁档位 + 抽完抽奖次数）+ 活跃上报（10 点，点亮连登 / 解锁领养 + streak 自检；国际号另跑**网页会话腿**，见下）+ 猫猫旅行（09/21 点，独立排程）+ token 保活（22 点）+ **成长任务队列**（11 点，自动跑一遍任务中心待办），各类独立开关 |
| ⚡ **流式 + 非流式** | 出站强制 `stream:true`；SSE 帧按规范白名单重建；非流式由本地聚合为单响应 |
| 🧠 **推理模型兼容** | DeepSeek 思维链注入（`thinking.type=enabled` + 默认档）、`reasoning_content` 多轮回填、effort 档位自动对齐到模型支持的**最近档**（同距优先模型默认档，行里显示生效档位）；网关侧 `thinking.*` 档位策略（客户端优先 / 网关优先 + 作用域「只档位 / 档位与开关」，含按模型覆盖、`off` 尊重与保存后热生效） |
| 💬 **系统提示词体系** | 网关自有提示词替换客户端 system（默认 `custom`），从源头消灭 system 来源的内容误报；`passthrough` 遇拦截自动降级重试 |
| 🗑️ **指纹脱敏** | 出站请求体黑名单指纹字段清洗（可关闭），与提示词体系两层叠加 |
| 📊 **可观测** | 每请求一行表格日志（TTFB / token 速率 / uid）；**运行日志按天落盘**（重启回填、按今日/3 天/7 天导出 ZIP）；**上游劣化滑窗告警**（5 分钟窗内 TTFB≥8s 占比≥30% 或 5xx≥10% 时打一条聚合 WARN——「全 200 但每个请求 20 秒」这种无告警停摆从此可见）；`/healthz` 带 `service` 身份标识可接负载均衡 / 宿主探活 |
| 💾 **状态持久化** | 池状态本地原子落盘 + Upstash Redis 异步镜像（可选），重启择新恢复 |
| 🎬 **媒体生成 + MCP** | 生图 / 改图 / 出视频（异步任务，可阻塞等结果）与 `POST /mcp`（MCP 工具：生成图片、改图、生成视频、查任务、列媒体模型）；记账、换号、错误策略与对话走同一条路径。另有**可选**的「裁掉右下角水印」后处理（默认关闭）。3D 生成（`/v1/3d/*` + `generate_3d` / `get_3d_task`）代码已就绪但**默认关闭**，打开后临时云凭证由网关用已登录账号自动签发（默认，无须手工收集；也可手工覆盖，见下） |
| 🖥️ **Web 管理面板** | 内嵌单页面板（明暗主题），账号运维 / 模型档位查询 / 在线改配置（热生效）/ 运行日志 / 积分任务，见 [Web 管理面板](#-web-管理面板) |
| 🧩 **工具调用合并** | 出站 payload 把背靠背的 `assistant.tool_calls` 合并为一条（部分 agent 客户端回放并行调用的报文形态），修复上游 deepseek 系 `11148` |
| 🏷️ **本地备注名** | 账号池点击昵称就地编辑；备注存 `state.json`（`remark`），与上游昵称独立、昵称同步不覆盖；账号池 / 用量 / 到期提醒 / 任务中心 / 套餐统一显示 |
| 🔄 **版本与更新** | 版本号用上海时间标签；更新检查以本仓库 Release 为准；仓库暂无 Release 时显示提示而不是「更新失败」；容器部署更新镜像 |

### 模型名与域前缀

请求里的 `model` 可带 `cn:` / `global:` 前缀（`cn:deepseek-v4.1-flash` / `global:deepseek-v4.1-flash`），它是**网关侧的选号协议**，出站前剥掉、上游只认裸名。**不带前缀默认固定走 cn 域**，不是两域负载均衡：`/v1/models` 的条目全部带 `cn:` / `global:` 前缀，没有裸名条目（issue #320）。

两个域是不同站点——模型目录、免费窗口、积分各自独立，同名模型的价格常不一样（例：`cn:deepseek-v4.1-flash` 倍率 `x0.11`，`global:` 同名限时 `x0.00`），所以跨域要**点名**。

客户端只肯发裸名、又想让它走别的域，两条路：

**A. 裸名域偏好**（`models.bare_realm`，面板「设置 → 裸名域偏好」，保存即热生效）：

| 档位 | 行为 |
|---|---|
| 留空 / `cn` | 固定走 cn（默认，现状零变化） |
| `global` | global 有健康号**且**该域目录里确有这个模型才走 global，否则回 cn |
| `auto` | 两域目录都已知时按「可接号数」取多，平手回 cn |

目录未知的域不参与选择（宁可回 cn 也不把裸名打到没有该模型的域上——上游回请求级 4xx 不换号）；显式 `cn:` / `global:` 前缀与模型映射目标永远不被改写；只对对话主路径（`/v1/chat/completions`、`/v1/messages`、`/v1/responses`）生效。代价：目录冷缓存时首个裸名请求会多一次上游目录探测（CN 10 分钟 / global 1 小时各一次）；上游刚上架的新模型在目录刷新前裸名打不到，用 `cn:新模型` 显式点名。

**B. 模型映射**（`models.aliases`，面板「模型映射」是同一份配置，键不带前缀＝两域都生效）：

```
deepseek-v4.1-flash=global:deepseek-v4.1-flash
```

改道后这个裸名只走国际站号，国际站满了回 `429 pool_busy` 而不会回落 cn（别名是单目标，没有兜底链）；要保留 cn 兜底就用上面的 `bare_realm: global`，或让客户端直接发 `global:` 前缀。

### 模型缓存时间统计（智能设定会话粘性）

会话粘性的 TTL 不再只有一个全局值：网关从**实时请求事件**（与请求日志同源）推断每个模型的前缀缓存存活时间，并可按模型自动设定 TTL，辅助设置会话粘性参数。

**记录方式**（`internal/cachestat`）：

- 按 `realm:model` 分模型统计；同模型、同账号、同会话的相邻两次成功请求为一组样本。
- `gap = 本次请求开始时间 − 上一次请求写入缓存时刻`（写入时刻 ≈ 上一次请求开始 + TTFB）。
- 本次缓存命中（`hit/(hit+miss) ≥ 50%`）→ **有效样本**：缓存至少活了 `gap`（下界）；本次整段未命中（`hit=0` 且 `miss>0`）→ **失效样本**：缓存在此之前已失效（上界）。
- 仅接受续轮（本次 prompt token 不少于上一次）且 `gap ∈ (0, 7d]` 的样本（多日缓存也能观测到）。**只有间隔 ≥5 分钟、prompt（hit+miss）≥10000 token 的空闲样本参与建议值**：连续任务内间隔 <5 分钟的命中只计入 `active_valid` 展示计数；<10K token 的短 prompt 上游基本不缓存（命中恒为 0），会把失效样本污染成分钟级。
- 样本按 `(模型, 会话)` 记忆上一轮，不按账号：会话换号后那个号的前缀已经落后，必然 miss。**失效样本要求本次账号 == 上一轮账号**；命中样本不论账号都算数（命中就是缓存确实活着）。
- 每模型保留最近 512 个空闲有效样本、256 个空闲失效样本（按时间淘汰），默认只用最近 72h 内的样本。

**建议值计算**：

- `L = max(空闲有效样本)`（观测到的最长空闲命中，已知至少能活这么久），`建议值 = ceil5m(L × 1.2)`（加 20% 余量，向上取整到 5 分钟）。不用分位数：观测到的间隔分布被用户行为截断（大多数人几分钟就回来），P90 反映的是「用户多久回来一次」而不是缓存寿命——实测 deepseek 的 P90 只有 18 分钟，但同一账号 23.8 小时后仍然命中。
- 只有 `gap > L` 的失效样本才算上界证据（`gap ≤ L` 的失效与已观测到的命中直接矛盾：账号切换、前缀变化、上游偶发未命中）；这类样本 ≥ 5 个时取 `U = P25(它们)`，`建议值 = min(建议值, floor5m(U × 0.9))`。
- 没有上界时只有下界证据：若建议值低于当前生效 TTL，视为证据不足不调整（只上调、不下调），避免仅凭「还没观察到更长的命中」就把 TTL 调小、反而丢掉仍有效的缓存。
- 建议值限制在 5 分钟 ~ 7 天（上游上下文缓存官方口径是「数小时到数天」）；空闲有效样本不足 `min_samples`（默认 20）时不产出建议，沿用全局 `session_sticky.ttl`（默认 30 分钟）。

**自动应用**（`session_sticky.smart_ttl`，默认 **开启**）：

- 后台按 `eval_interval`（默认 5 分钟）刷新统计并落盘；这**不是**改参频率——同一模型两次调整至少间隔 `auto_apply_interval`（默认 6h）。
- 建议值相对当前生效值变化不足 `max(5 分钟, 当前值 × change_threshold_percent%)`（默认 20%）时不改，避免频繁改动。
- 手动 `model_ttl` 覆盖该模型时跳过自动调整。
- 关闭后停止自动更新，TTL 按「手动按模型 TTL > 上一次生效值 > 全局 TTL」解析。

**配置**（`config.json` 的 `session_sticky` 节，全部热生效，无需重启）：

| 键 | 默认 | 说明 |
|---|---|---|
| `smart_ttl` | `true` | 智能设定会话粘性：自动应用建议值；关闭后冻结上一次生效值 |
| `model_ttl` | `{}` | 手动按模型 TTL：`{"deepseek-v4.1-flash":"15m","global:glm-5.3":"1h"}`，裸名同时作用于 cn/global |
| `auto_apply_interval` | `"6h"` | 同一模型两次自动调整的最小间隔 |
| `eval_interval` | `"5m"` | 后台刷新统计/落盘的节拍（只影响统计刷新，不影响改参频率） |
| `sample_window` | `"72h"` | 统计样本窗口 |
| `min_samples` | `20` | 建议值生效所需的最少空闲有效样本数（间隔 ≥5 分钟、prompt ≥10K token） |
| `change_threshold_percent` | `20` | 建议值相对当前生效值的变化阈值（%，合法 0~90） |
| `ttl` | `"30m"` | 全局兜底 TTL（数据不足/无模型值时使用） |

统计状态持久化在状态文件同目录的 `cache-stats.json`。开关与参数在面板 **配置 → 模型缓存时间统计（会话粘性）** 区块查看和切换；同一区块展示每个模型的有效/失效样本数、最近有效/失效时间、有效最大 / 失效 P25、建议 TTL、当前生效 TTL 与来源（手动 / 自动 / 上一次生效 / 全局），数据来自 `GET /panel/api/cache_stats`。

## 🎬 媒体生成：生图 / 改图 / 出视频 / MCP

网关除了对话，还把 WorkBuddy 的**媒体模型**包成 OpenAI 形态的 HTTP 接口，并额外给出一个 **MCP（Model Context Protocol）** 端点——Claude Code / Codex / Cursor / DeepSeekRuntime（DSH）这类 agent 配一行就能拿到「出图 / 出视频」工具，不必自己实现一遍鉴权、轮询和记账。

### 接口一览

| 方法 | 路径 | 用途 |
|---|---|---|
| POST | `/v1/images/generations` | 文生图 |
| POST | `/v1/images/edits` | 改图 / 图生图；`image` 可传公网 URL、`data:` URL 或 multipart 文件 |
| POST | `/v1/videos` | 提交视频任务（OpenAI Videos 资源的路径，等价于下一行）。缺省秒回 `task_id`（异步，客户端自己轮询）；`wait=true` 才阻塞到出片后回 200 |
| POST | `/v1/videos/generations` | 同上 |
| GET | `/v1/videos/{task_id}` | 查任务（`queued` / `in_progress` / `completed` / `failed`） |
| GET | `/v1/videos/{task_id}/content` | 取成品字节（流式转发签名直链，不落盘；任务没出片回 409） |
| POST | `/v1/videos/tasks` | 查任务，body `{"task_id":"..."}`（给不方便用路径参数的客户端） |
| POST | `/v1/3d/generations` | 文生 / 图生 3D；默认异步返回 `job_id`（需 `features.three_d_enabled`） |
| POST | `/v1/3d/tasks` | 查 3D 任务，body `{"job_id":"..."}` |
| GET | `/v1/3d/{job_id}` | 查 3D 任务 |
| POST | `/v1/images/strip-watermark` | 裁掉底部纯白留白（顺带去水印），默认关闭；见「去水印」 |
| POST | `/mcp` | MCP（JSON-RPC 2.0，Streamable HTTP 形态），见下 |

视频回执按 OpenAI Videos 的 Video 资源出（`object:"video"`、`status` 四态、`seconds` 是字符串、`progress` 只有 0/100、`error` 是 `{code,message}` 对象），另带 `data[].url` / `videos[].url` / `usage.credit` 这几个自解释字段。OpenAI 的 Videos API 本身已于 2026-09-24 关停，这里对齐的是它还留在各家 SDK 里的形状。图片侧 `response_format:"b64_json"` 由网关取直链后转 base64（上游无视该参数）；`n>1` 直接回 400 —— 上游一次只出一张，宁可拒绝也不静默少给。

模型名照旧带域前缀：`cn:hunyuan-image-alpha`、`cn:hunyuan-image-alpha-edit`、`cn:minimax-video-h3`、`cn:kling-video-v3`。`/v1/models` 会把媒体模型单列并带 `image_generation` / `video_generation` 标记（`modalities.output` 分别是 `["image"]` / `["video"]`）；没配 `model` 时生图用 `cn:hunyuan-image-alpha`、生视频用 `cn:minimax-video-h3`。

### 生图 / 改图

```bash
curl -s http://127.0.0.1:7863/v1/images/generations \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"prompt":"一只戴礼帽的柴犬，像素风","size":"1024x1024"}'

# 改图：image 支持公网 URL / data: URL / multipart 文件
curl -s http://127.0.0.1:7863/v1/images/edits \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"model":"cn:hunyuan-image-alpha-edit","prompt":"把背景换成星空","image":"https://…/in.png"}'
```

回执**原样透传**上游（`{created, data:[{url}], usage:{credit, …}}`），网关不转存字节——图是签名直链，约 24h 有效，要长期保存请自行落盘。实测 5.71 积分/张（`cn:hunyuan-image-alpha`）。

> 改图的输入图必须是上游**取得到**的地址。拿「刚生成的那张图的签名直链」直接回投给改图接口，实测上游会回 `invoke model error`（它取不到/不认那个 URL）；用 `data:` URL 或自己可控的公网地址最稳。

### 出视频（异步任务）

```bash
# 提交（缺省就是异步：秒回 task_id，不占连接等出片）
curl -s http://127.0.0.1:7863/v1/videos/generations \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"prompt":"一杯热咖啡，热气缓缓上升","seconds":4}'
# → {"id":"1312831544-WandVideo-…","object":"video","task_id":"…","status":"queued", …}

# 查（GET 不阻塞：立刻回当前状态；status=completed 时 data[].url 就是成品）
curl -s http://127.0.0.1:7863/v1/videos/1312831544-WandVideo-… \
  -H "Authorization: Bearer $WB2API_KEY"

# 非要同步也行（自己的请求预算够长再这么用：minimax 约 124s、kling 约 473s）
curl -s http://127.0.0.1:7863/v1/videos/generations \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"prompt":"一杯热咖啡，热气缓缓上升","seconds":4,"wait":true,"timeout_seconds":900}'
```

请求参数：`prompt`（必填）、`model`、`seconds`（实测 4-15）、`resolution`、`aspect_ratio`（`16:9` / `9:16` / `1:1`）、`negative_prompt`、`enable_audio`（默认 `true`）、`watermark`（默认 `true`）、`image`（图生视频，公网/签名 URL）、`last_image`（尾帧）、`reference_images` / `reference_videos` / `reference_audios`（参考素材，`["url", …]` 或上游原形 `[{"image_url": …}]` 都收，网关补成上游的对象数组）、`wait`（缺省 `false`，异步秒回 `task_id`；`true` 才同步等到出片）、`timeout_seconds`（同步等待上限，配合 `wait:true` 生效：缺省 900，封顶 1800）。除 `wait` / `timeout_seconds` 与三个 `reference_*` 的形状转换外，都原样交给上游。

回执（出片后）：

```json
{"id":"…","object":"video","task_id":"…","status":"completed","model":"cn:minimax-video-h3",
 "created_at":1793801279,"completed_at":1793801403,"size":"768P","seconds":4,
 "data":[{"url":"https://aigc-output-video-….cos.ap-guangzhou.myqcloud.com/….mp4?q-signature=…"}],
 "videos":[{"url":"…"}],
 "usage":{"credit":57.14,"output_video_tokens":200000,"output_video_duration":4,"output_video_coefficient":1},
 "hint":"视频地址是签名直链（约 12 小时有效）；需要长期保存请自行落盘。"}
```

实测口径（2026-11-04，CN 池）：

| 模型 | 请求 | 实际扣费 | 出片耗时 | 回执 size |
|---|---|---|---|---|
| `cn:minimax-video-h3` | 4s / 16:9 / 有声 | 57.14 | ≈124s | `768P` |
| `cn:minimax-video-h3` | 4s 图生视频 | 57.14 | ≈124s | `768P` |
| `cn:kling-video-v3` | 4s（实际出 5s） | 102.86 | ≈473s | 不回该字段 |

几个必须知道的坑：

- **上游不校验 `aspect_ratio` / `resolution`**：`4:3`、`999x999` 都能提交成功并正常出片。网关同样不假装校验（只把合法值写进文档），免得把上游未来支持的比例挡在外面。
- **上游 `usage` 只回一次**：第一次查到 `completed` 时回，之后重复查询没有 `usage`（kling 连 `size` 都不回）。网关在任务台账里缓存这次用量，重复查询照样能拿到 `credit` / `size` / `seconds`。
- **计费只记一次**：提交不扣钱，出片完成那一刻按 `usage.credit` 记一次（任务台账里的「已记账」标记 + 同步/异步两条路径共用同一把锁），重复查询、并发查询都不会重复记账。
- **任务是账号级可见**：上游任务只对提交它的账号可见，账号结构里没有数字租户 id 可以反推，所以网关自己维护「task → 账号」台账；**台账在进程内存里**，重启后查询会退化成逐个账号试、命中即收养（此时若上游不再回 `usage`，这次查询就不带积分明细，但也不会重复扣费）。
- **kling 慢一个量级**：minimax 一出片约 124s、kling 约 473s，所以 `POST /v1/videos/generations` **缺省异步**——秒回 `task_id`，出片后自己 `GET /v1/videos/{id}` 取。以前缺省是同步等到出片，但任何客户端的单次请求预算都远小于出片时长（实测 DSH 插件 dsh-imagegen 的提交预算是 120s），提交必然在 120s 被客户端掐断：上游任务已建好、积分照扣，客户端只看到断连（面板日志里就是 `video | 499 | total=120.0s | out=interrupted`）。要同步必须显式 `wait=true`，那等于自己认下这段等待预算。
- **MCP 侧仍默认阻塞**：`generate_video` 的工具描述承诺「默认阻塞等到出片」，所以 MCP 入口在调用方没写 `wait` 时自己补一次 `wait:true`；显式 `wait:false` 照旧秒回 `task_id`，再用 `get_video_task` 收片。

### 生 3D（异步任务，默认关闭）

> **状态说明（请先读）**：这条链路要的是官方签发的 `ck_t_` 形式**临时云凭证**，不是账号的 OAuth
> access token。签发协议已从官方桌面客户端（5.9.3）静态提取并于 **2026-11-14 真机验证通过**：
> 网关默认用已登录账号自己的 access token 调官方 `/v2/api-keys` 自动签发（与官方客户端
> `connect_cloud_service` 同款行为），提交 → 轮询 → 终态 → 计费 → 产物下载全链路实测可用，
> 约 30 积分/次（3.1 文生 + PBR），产物为 COS 签名直链。

开启（`config.json`）——默认零配置，打开开关即可：

```json
{
  "features": {
    "three_d_enabled": true
  }
}
```

凭证怎么来（`features.three_d_auto_token`，默认 true）：

- **自动签发**：网关拿提交账号的 access token 调 `POST /v2/api-keys`
  （body `{name:"workbuddy-connect-cloud-service", expire_in_seconds:900, temporary:true}`）换
  `ck_t_`，按账号缓存到过期前，上游 401/403 拒绝时自动重签；并发同账号只签一次。请求的 900s
  TTL 上游并不严格执行（实测签发 27 分钟后仍有效）。静态 API Key 账号（`ck_`/`pt_` 前缀）没有
  OAuth 身份，签不出来，该账号的 3D 请求回 503。
- **手工覆盖**：`three_d_temp_tokens` 仍然可用，键是账号 UID、`"*"` 兜底；填了的账号直接用手工
  凭证、不再签发。显式 `"three_d_auto_token": false` 可整体退回「只用手工凭证表」。
- 凭证只进内存，不写日志、不回显到面板、不进错误信息。

`three_d_temp_tokens` 的键是账号 UID，特殊键 `"*"` 作为兜底（不区分账号的凭证）。凭证只进内存，
不写日志、不回显到面板、不进错误信息；官方 TTL 未证实，过期后上游会拒绝，换一份即可。

```bash
curl -s http://127.0.0.1:7863/v1/3d/generations \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"prompt":"Q版古代灯笼，PBR材质","model":"3.1","enable_pbr":true}'
# → {"job_id":"…","status":"SUBMITTED"}

curl -s http://127.0.0.1:7863/v1/3d/tasks \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"job_id":"…"}'
```

MCP 对应 `generate_3d` / `get_3d_task`（开关关闭时这两个工具不出现在 `tools/list` 里）。文本、`image_url`、`image_base64` 或 `multi_view_images` 至少给一种；支持 `model=3.0|3.1`、`enable_pbr`、`face_count`（10000～1500000）、`generate_type`、`polygon_type`、`result_format`。`LowPoly` 需要 3.0；`Sketch` 需要 prompt 加图片，不支持 3.1；`polygon_type` 仅用于 LowPoly。多视角需同时给单图 `image_url`/`image_base64`，不能与 prompt 同时提供；视角枚举为 `back`、`left`、`right`、`top`、`bottom`、`left_front`、`right_front`。默认 `wait=false`；`wait=true` 时每个进程最长等待 600 秒，`timeout_seconds` 只能把这段时间**缩短**、不能延长。

几个边界要清楚：

- **凭证缺失 / 开关关闭**：分别是 `503 three_d_credential_missing` 与 `403 three_d_disabled`，都不打上游。
- **上游鉴权**：TC3-HMAC-SHA256，`Credential=hy-3d.<临时凭证>`，service `ai3d`、version `2025-05-13`、region `ap-guangzhou`；签名算法与凭证签发均已真机验证。
- **查询回到提交账号**：任务台账在进程内存；**重启后**查询退化为有界探测（与视频同一套：负缓存 / 每分钟额度 / 换号），命中即收养。探测撞限流只暂停探测，不罚账号。
- **记账**：查到终态且有 `ResultCreditConsumed` 时按积分记一次，重复查询、并发查询都只记一次；用量快照存在台账里，后续查询仍能看到 `usage.credit`。
- **重启收养终态任务不补记账**：避免给重启前可能已经记过的任务重复计费；若从未观察过终态，重启后才查到 DONE 的任务可能漏记。
- **单租户前提**：网关只有一个共享 API key，台账只记「提交账号」不记「调用方」——持有 key 即可查任意 `job_id`。这与视频功能是同一信任模型，多租户场景请勿直接暴露。

### MCP 端点（`POST /mcp`）

MCP 端点走 **Streamable HTTP** 的纯 POST 形态（不提供 SSE 流、不维护 session）：客户端发一条 JSON-RPC 就回一条 JSON-RPC。鉴权与 REST 相同（`Authorization: Bearer <api_key>`）；`GET /mcp` 回 405 + `Allow: POST`（客户端据此退回纯 POST）。

```bash
curl -s http://127.0.0.1:7863/mcp \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"c","version":"0"}}}'
```

工具（7 个；`generate_3d` / `get_3d_task` 仅在 `features.three_d_enabled` 打开时出现，`strip_watermark` 仅在 `features.watermark_strip_enabled` 打开时出现）：

| 工具 | 说明 |
|---|---|
| `list_generation_models` | 列可用的生图 / 出视频模型（读目录旁路缓存，不打上游），带计费与直链时效说明 |
| `generate_image` | 文生图，参数 `prompt`（必填）、`model`、`size`、`quality`、`n`；同步回 URL |
| `edit_image` | 改图，参数 `prompt`（必填）、`image`（URL 或 `data:` URL，必填）、`model` |
| `generate_video` | 出视频，参数 `prompt`（必填）、`model`、`seconds`、`resolution`、`aspect_ratio`、`negative_prompt`、`enable_audio`、`image`、`last_image`、`wait`（缺省 `true`） |
| `get_video_task` | 查任务 / 收片，参数 `task_id` |
| `generate_3d` | 文生 / 图生 3D，默认返回 `job_id`；支持模型版本、PBR、面数和多视角输入 |
| `get_3d_task` | 查 3D 任务，参数 `job_id`；返回 GLB/OBJ 产物与实际积分用量 |

客户端配置（Claude Code / DSH / 任何支持 HTTP MCP 的宿主）：

```json
{"mcpServers":{"wb2api":{"type":"http","url":"http://127.0.0.1:7863/mcp",
  "headers":{"Authorization":"Bearer <api_key>"}}}}
```

约定：**工具执行失败**（上游 4xx/5xx、任务 failed）回 `result.isError=true` + 上游原话进 `content[0].text`，让模型自己读到「时长只支持 4-15 秒」这类可行动信息；**参数不合法**（缺 `prompt` / 缺 `task_id` / 未知工具）才走 JSON-RPC `-32602`。工具调用内部直接复用网关自己的 HTTP handler（`httptest` 形态），所以换号、错误策略、记账、请求日志与 REST 完全同一条路径——不会出现「REST 记了账、MCP 漏了账」这种分叉。

### 去水印（可选，默认关闭）

成品右下角有「AI生成 / WORKBUDD>.」水印。它是**白色半透明**、锚在右下角（距右边 / 下边各约 10px）：1024 / 1536 边长档量出来固定 **111×51px**，1344×1792 档约 126×80px，**不随画布缩放**。

两条路，按需选：

1. **白底上它本来就不显眼**——纯白区像素均值 255.0 / 标准差 0.1，成品最终排在白底上时肉眼看不出来，可以不处理。
2. **要彻底去干净就裁**：让画面底部真有一条纯白留白，再把这条留白整条裁掉，水印必然一起消失（水印最高约 80px，留白 ≥ 90px 才安全）。

模型不总肯留白（实测：杯子 38.5%、猫 31.2%、深色木桌那张只有 1.0%），所以稳的打法是两步：

```bash
# 1) 生成时直接要留白（不给白边就补一刀）
curl -s http://127.0.0.1:7863/v1/images/generations   -H "Authorization: Bearer $KEY" -H "Content-Type: application/json"   -d '{"model":"cn:hunyuan-image-alpha","size":"1024x1536",
       "prompt":"……；画面最下方三分之一是完全纯白留白，不要有任何物体、阴影、反光、文字"}'

# 留白不够？用改图补一条白边（约 5.71 credit）
curl -s http://127.0.0.1:7863/v1/images/edits   -H "Authorization: Bearer $KEY"   -F image=@photo.png   -F 'prompt=把图片最下方约三分之一区域涂成纯白色（#FFFFFF）空白留白，不要改变上方画面'

# 2) 裁掉留白（本地解码裁剪，不扣积分）
curl -s http://127.0.0.1:7863/v1/images/strip-watermark   -H "Authorization: Bearer $KEY" -H "Content-Type: application/json"   -d '{"image":"https://….myqcloud.com/….png","min_blank_px":90}'
```

回执（`data_url` 是裁好的图，`return:"meta"` 时只回数字不返回图）：

```json
{
  "object": "image.strip",
  "width": 1024, "height": 1536, "out_width": 1024, "out_height": 944,
  "boundary": 944, "blank_px": 592, "blank_ratio": 0.385, "blank_lum": 254.4,
  "min_blank": 90, "white_lum": 248, "safe": true, "format": "png",
  "data_url": "data:image/png;base64,…",
  "usage": {"credit": 0, "hint": "本地后处理，不消耗上游积分"}
}
```

参数：`image`（必填：上游产物域 URL / `data:` URL / 裸 base64）、`min_blank_px`（默认 90）、`keep_blank`（裁完在内容下方留几像素白边，默认 0）、`format`（`png` / `jpeg`，省略跟随输入）、`quality`（JPEG 默认 92）、`return`（`data_url` 默认；`meta` 只回数字，适合先校验留白够不够）。

留白不够时回 **422 `no_blank_strip`**，`gateway_hint` 里带实测数字和下一步（先 `edit_image` 涂白）。MCP 侧同名工具 `strip_watermark`，回 MCP `image` content（base64）+ 文本元数据。

开关 `features.watermark_strip_enabled`（默认 `false`，面板保存后热生效）：关着时端点回 **403 `watermark_strip_disabled`**，MCP 的 `strip_watermark` 也不出现在 `tools/list` 里，其它生成接口完全不受影响。默认关是因为它要把成品图回读、解码、再 base64 回传（1024×1536 PNG 约 2.5MB → base64 3.4MB），只在真要彻底去水印时划算。

边界：只裁「整条纯白留白」，不做 inpainting；`min_blank_px` 调小会切到画面内容；裁切会改画幅，介意就 `keep_blank` 少裁一点。图片地址只允许上游产物域（`.myqcloud.com`），防止被当成 SSRF 跳板。

## 代理池与账号绑定

面板「代理池」支持一行一个批量添加，接受 `http`、`https`、`socks5`、`socks5h` URL，包括用户名密码。空行忽略，重复项跳过，无效行单独报告，其他有效行仍保存。例如：

```text
http://user:password@127.0.0.1:8080
https://127.0.0.1:8443
socks5://user:password@127.0.0.1:1080
socks5h://127.0.0.1:1081
```

账号池每行的代理菜单保存后立即生效：

| 模式 | 出站行为 |
|---|---|
| 默认随机 | 每个 HTTP 请求独立从可用节点中随机选择；该请求的重定向和响应流保持同一节点 |
| 直连 | 使用原有直连传输 |
| 固定代理 | 只用绑定节点；节点故障时保留绑定并返回代理错误 |
| 固定地区（绑定请求） | 请求体 `{"mode":"region","region":"CN|广东"}`：按出口画像的地区分组，在同地区启用且未判不健康、未达绑号上限的节点里选绑号最少的一条，落盘为 `region` 绑定（`region` + 当前 `proxy_id` + `auto:true`）；之后当前节点故障只在本地区内换节点 |

分区默认出口（面板「代理池 → 分区默认出口」）按 realm 指定：`cn` 与 `global` 各一条，账号行没单独指定代理时取它。查表顺序是**账号绑定 > realm 默认 > 随机池 > 直连**——账号行里点过「直连」的号不会被 realm 默认覆盖。

**地区自动分组与分配**：代理出口画像里的国家、省级地区和城市（`ip-api.com` 的 `country` / `regionName` / `city`）会在面板「代理池」里按 `region_key`（国家码 + 省级地区，如 `CN|广东`）自动分组、显示分组统计并可按地区筛选；香港、澳门、台湾、新加坡按地区级（`HK`/`MO`/`TW`/`SG`）分组，避免 ip-api 的区/县/英文名把同一地区拆碎，台湾显示名统一为「台湾」。没有画像的节点归「未知地区」，不参与按地区自动分配。账号行的代理下拉和「添加账号」的出口下拉都按地区分组，并提供「固定地区」。`proxy-pool.json` 的 `settings.max_bindings_per_proxy`（默认 `0` = 不限）限制按地区分配时每个代理最多绑几个号；达到上限或同地区没有可用节点时分配报错，不会超绑。**固定地区绑定**（`mode:region`）在节点被判不健康（连续失败达到 `failure_threshold`）后立即在本地区内换到绑号最少、未到上限的可用节点；同地区没有可用节点就保持原绑定，绝不跨地区，手工指定/直连绑定不动。旧式 `fixed + auto` 绑定仍按 `settings.rebind_minutes`（默认 `0` = 关闭）的连续不可用分钟数改绑；该设置不影响 `region` 绑定。改绑在代理测活结果更新时检查，`downSince` 仅保存在内存（重启后重新计时）。

池为空时默认随机使用直连。池中已有节点但没有可用节点时返回错误。代理故障不处罚账号，不触发额外换号重试。聊天、图片、搜索、嵌入、token 刷新、余额和账号后台任务使用同一账号路由入口。加号（OAuth 登录）另有一条专用规则，见下；更新下载沿用原出站行为。

**加号出口（`features.login_bind_proxy`，缺省 `true`，热生效）**：登录那一刻账号还不存在，上面那张查表三级在它身上全部落空，旧行为必然是直连机房 IP。打开这个开关后，`POST /panel/api/login/start` 先从号池里随机挑一条**启用**节点（优先「启用且健康」），`auth/state`、`auth/token`、`login/account` 三个端点全部经这条出口发出；账号落盘后立刻写成该号的**固定绑定**，随后的注册激活、签到、余额刷新与所有任务/聊天都走同一条出口——「哪条 IP 注册的号就一直用哪条」。一条启用节点都没有（或开关关掉）时回落直连并在日志里留一行，不让没配代理的部署因此加不了号；有启用节点但一条都不健康时**仍从启用节点里挑**，宁可让这次登录报代理错误、用户重试，也不静默换成机房 IP。登录响应的 `proxy` 字段回显本次出口（`直连` 或 `代理 <节点名>`），完成时的 `login/poll` 也会回显绑定结果。面板「添加账号」弹窗的「出口」下拉可手动选择：`auto`（缺省，随机可用代理）、`direct`（直连，落盘后写 `direct` 绑定）、`region:<地区键>`（固定地区，同地区绑号最少且未到上限的可用节点）或具体节点 ID（落盘后写该节点的固定绑定）；对应请求体 `{"site":"cn","proxy":"auto|direct|region:<key>|<node id>"}`。`region:<key>` 落盘为 `region` 绑定，节点故障只在本地区内切换；`auto` 落盘为 `fixed + auto`，开启 `rebind_minutes` 后可被自动改绑；手动指定节点不带 `auto`。手动选择优先于 `login_bind_proxy` 开关。

HTTP/HTTPS 使用标准代理传输；`socks5` 在本机解析目标域名，`socks5h` 由代理解析。各节点复用独立连接池，沿用现有 DNS、TLS、响应头超时和流式空闲控制。禁用或删除只关闭空闲连接，在途请求继续完成。

**WARP 节点（`warp://`）**：面板「代理池 → 添加 WARP」调 Cloudflare 匿名注册（`POST https://api.cloudflareclient.com/v0a4005/reg`，流程同 3x-ui）生成 X25519 密钥，并加一条 `warp://<分配的 IPv4>:<私钥 hex>@<endpoint IP>:2408` 节点。隧道在进程内用 `golang.zx2c4.com/wireguard` + netstack 实现，不起 mihomo/Xray 子进程、不需要 tun 权限，出站只走 IPv4，域名由隧道内 1.1.1.1 解析。私钥只存在 `proxy-pool.json` 的节点 URL 的 password 位，面板与接口显示为 `password_set`。测活、地区分组、绑定、改绑与普通节点完全一致。限制：部署机必须能出 UDP 2408；同一私钥只能建一个会话（一节点一份设备，随节点删除/重置关闭）；换出口 = 删除节点后重新添加；`warp://` 只由这个按钮生成，批量导入/订阅解析仍只认 `http`/`https`/`socks5`。代价是引入 wireguard-go 依赖（二进制约 +4MB）。

自动测活默认每 60 秒运行，单次超时 10 秒，最多 8 个节点并发。默认检测 `https://www.workbuddy.cn/`，最终响应为 2xx/3xx 即成功。新增节点与重启后的节点先检测，首次成功后进入候选；连续失败 3 次自动禁用，之后连续成功 2 次恢复。面板可修改 URL、间隔、超时与阈值，也可单独或全部检测。手动禁用优先，检测成功仍保持禁用。业务限流、余额不足等响应不影响测活状态。

`features.proxy_exit_lookup`（缺省 `true`，热生效）打开后，代理健康探测成功时**经该代理**向 `ip-api.com` 查一次出口画像（出口 IP、国家、省级地区、城市、住宅或机房、ISP、ASN），每个节点 6 小时内不重查，面板代理行显示出口信息，出口 IP 变化时打一行日志；账号代理下拉与「添加账号」出口下拉的选项也带上出口 IP 便于按出口选择。出口画像同时用于面板的地区自动分组和按地区自动分配；查不到就空着，归「未知地区」。用途包括排查「同一机房的多个出口一起被降权」和把不同账号分散到不同地区出口。不想让节点访问第三方时显式写 `false`；免费档只有明文 HTTP，代理运营方能看到这次请求。

节点、手动启停、账号绑定与测活设置原子保存到 `state_file` 同目录的 `proxy-pool.json`，健康状态仅保存在内存。代理列表、接口响应和错误日志不返回密码；编辑时密码留空保持原值，从 URL 删除用户名可移除认证。被账号或 realm 默认引用的节点禁止删除（HTTP 409），需先解除引用；从面板删除账号时同步清理绑定。

管理接口沿用面板鉴权：

| 方法 | 路径 | 用途 |
|---|---|---|
| GET / POST | `/panel/api/proxies` | 列表与批量添加（`{"lines":"..."}`） |
| POST | `/panel/api/proxies/warp` | 注册一个 Cloudflare WARP 匿名设备并加为节点（返回 `id`） |
| PATCH / DELETE | `/panel/api/proxies/{id}` | 编辑（`name`、`url`、`password`、`enabled`）与删除 |
| POST | `/panel/api/proxies/{id}/check` | 排队检测单个节点 |
| POST | `/panel/api/proxies/check` | 排队检测所有节点 |
| PUT | `/panel/api/proxies/health` | 保存 `url`、`interval_seconds`、`timeout_seconds`、`failure_threshold`、`success_threshold`、`max_bindings_per_proxy`、`rebind_minutes` |
| PUT | `/panel/api/accounts/{uid}/proxy` | 保存 `{"mode":"random"}`、`{"mode":"direct"}`、`{"mode":"fixed","proxy_id":"..."}` 或 `{"mode":"region","region":"CN|广东"}`（固定地区，响应带当前 `proxy_id`；节点故障只在本地区内切换） |
| PUT | `/panel/api/proxies/realm/{realm}` | 保存 `cn` / `global` 的分区默认出口（`random` / `direct` / `fixed`，不支持 `region`） |

### 订阅内容直接导入

除了逐行 URL，同一个输入框也接受**订阅正文**，自动识别三种形态：

- 明文 URI 列表（一行一个，`#` 开头为注释）；
- 整段 base64 订阅（机场/V2Ray 常见形态）；
- Clash / mihomo 的 YAML 配置全文（只取 `proxies:` 段，`proxy-groups:` 等一概不看）。

`ss` / `vmess` / `vless` / `trojan` / `hysteria2` / `tuic` 等协议**不由本网关解析**——传输层只支持 `http`/`https`/`socks5`。这些节点不会被静默丢弃：导入结果里单列「不支持 N 个」并逐条给出协议名，可操作的做法是在本机另起一个 mihomo 导出 socks5 端口，再把那个 `socks5h://` 地址导入（本机 Clash 的 mixed 端口优先用 `socks5h`，让 Clash 侧解析目标域名；用 `socks5` 时本机会先解析再发 IP，部分节点可能因此探测失败）。

网关**不抓取订阅 URL**：面板进程去 GET 任意外部地址是 SSRF 面（内网探测、云元数据端点），需要有独立的域名白名单与出站审计才安全。把订阅内容（或订阅返回的正文）粘进输入框即可。

## 额度窗口探针

上游的免费额度窗口按**首次请求**起算。某条「账号 × 模型」的配额打满后，上游 429 会给一个「将在 … 重置」的绝对时刻；到点之后如果没有任何请求进来，新一轮窗口就不会开始，额度一直空转——等下一条真实请求进来，起点才被动落到那一刻，中间那段白扔。

网关原来的处理到「解除冷却」为止（允许请求进来），是**被动**的。`schedule.window_probe_enabled`（默认 `true`）打开后，429 带重置时刻时会登记一条窗口（落 `state.json` 的 `model_windows`，跨重启存活），到点由排程主动发一个最小请求（`max_tokens=16`、单条 user 消息）把新一轮窗口的计时起点钉住。

四种结果的处置：

| 探针结果 | 动作 |
|---|---|
| 2xx | 清掉该 (账号, 模型) 的 6004 冷却，删窗口记录 |
| 429 + 更晚的重置时刻 | 换成上游新给的墙钟，计数归零（确实进入了新一轮等待） |
| 429 + 同样/更早的时刻 | 上游还没放开：计数 +1，15 秒后重试 |
| 其它错误 | 同样重试；连续 20 次（约 5 分钟）放弃，下一次真实 429 会重新登记 |

刻意**不**做主动扫描「还没被限流的配额线」（那是另一种功能：请求量随账号 × 模型数增长，与「已知满了、只等起窗」不是一件事）。账号被停用时探针不发请求，只把记录往后推。

## 🎯 成长任务一键完成（17/18）

官方「成长计划」的 18 个成长任务中，**17 个可在面板上一键纯 API 完成**——无需安装官方客户端、无需人工交互，点一下「一键完成」即自动推进进度、等待异步计分落定并**自动领奖**。剩余任务展示操作指引。

### 任务覆盖与奖励

| 任务 | 奖励 | 一键完成方式 |
|---|---|---|
| `first_buddy` | +300c +8e | 解锁上报 → 同意协议 → 领养第一只 Buddy |
| `create_canvas` | +300c +5e | 设计画布创建事件组（Ardot 遥测） |
| `chat_5` | +100c | 对话活跃上报 ×5（自动补足差额） |
| `Model_chat_GLM5.2` | +100c +5e | glm-5.2 真实对话一次（发一条短消息） |
| `RichMeow_Chat` | +100c +5e +UR Buddy | 桌面端对话事件链（6 事件，含成功回执） |
| `Buddy_App` | +100c +5e | Buddy 应用「发现→进入→授权」事件链 |
| `Buddy_App_QQ` | +50c +5e | 企鹅教师助手进入事件链（与上一条共用） |
| `automation_1` | +100c +5e | 定时任务创建成功事件 |
| `Library_read` | +100c +5e | 资料库阅读点击（web 域上报） |
| `template_5` | +100c +5e | 模板使用事件组 ×5 |
| `playbook_prompt` | +100c +5e | 灵感案例「做同款」发送事件 |
| `expert_5` | +100c +5e | 真实专家召唤+使用链 ×5（专家市场拉真实专家 → 真实对话 → 使用事件） |
| `Expert_team_use_3` | +100c +5e | 专家团召唤+使用链 ×3 |
| `Hp_Appearance` | +100c +5e | 主题设置 + 皮肤生效事件 |
| `Expert_lighthouse` | +100c +5e | 轻量云专家召唤+使用链（真实对话 requestId，**可免费领一个月轻量服务器**） |
| `skill_1` | +100c +5e | 真实对话 + 技能加载事件（skill_info） |

**全新账号一键全做完 ≈ +1950 credits +78 能量**，其中仅数个任务涉及真实对话（`Model_chat_GLM5.2` 一条、`expert_5`/`Expert_team_use_3`/`skill_1` 各数条 fast-model 短对话），其余全部为行为事件上报，零对话消耗。

### 不可自动的 1 个

| 任务 | 原因 |
|---|---|
| `Expert_Philanthropy` | 需真实捐款（服务端领奖时校验捐赠回执，已实测无法绕过） |

### 实现原理（简述）

任务计分走 `/v2/report` 行为上报，但**不同任务认不同客户端指纹**：CLI 指纹（`www.codebuddy.cn`）、桌面指纹（`copilot.tencent.com` + `desktopUAFor` 给出的桌面 UA + `workbuddy-desktop` 事件族）、web 指纹（`www.workbuddy.cn` + Node/axios 形态的 `/v2/report`）。网关为每类任务构造对应指纹的判据事件链（`internal/upstream/desktop.go`）；专家类任务额外要求真实专家 id 与真实对话回执（`internal/upstream/streak.go` 之外的 expert 序列）。上报 200 ≠ 计分——面板在执行后轮询任务进度，达标即自动调用 Web 域领奖接口。

> 两个曾经写错、已按真机抓包纠正的点：桌面 UA 不是硬编码版本号，而是与业务链路同源的 `desktopUAFor`（版本由配置驱动，CN 5.11.3 / GL 5.9.4）；**`/v2/report` 路径**不带 `x-client-platform`、`Origin`、`Referer` 或任何 `sec-ch-*`——官方 report 是纯 Node 形态的 11 个头，往这里补 Client Hints 反而是破功。别把两处混为一谈：`/console/account`（`profile.go`）与任务领奖端点（`tasks.go`）**确实**带 `x-client-platform: web`，那是另一条链，删了必坏。

> ⚠️ 行为事件按天幂等：重复点「一键完成」不会重复扣资源，已达标的任务自动跳过。
> 补充（issue #174）：**白名单外**的任务只要进度已达标也会入队，以「只领奖」形态执行（不跑任何动作、不消耗对话配额）——避免任务达标但没人 claim、积分卡在 2000/2100/2300 上不去。

### 🧭 任务中心（面板新视图）

「任务中心」视图把散落的任务能力收拢成一处：

- **全账号任务扫描**：一键拉取每个账号未完成且可自动化的成长任务（含小程序口径），列表一目了然
- **执行队列**：把待办按账号排队执行——账号内串行（与单任务/一键完成共用互斥锁），账号间可选并发（1-3）；执行进度实时更新到每个条目。**同一队列也可按排程每日自动跑**（`schedule.growth_hours`，默认 11 点；排程轮次账号间固定串行）
- **实时任务卡**（`GET /panel/api/tasks/live`）：进入页面即拉，按所选间隔（关 / 1 / 2 / 5 分钟，默认 2 分钟，选择记在浏览器本地）自动刷新，不需要先点扫描；只有还有待办 / 可领 / 查询失败的账号才列任务，全部领完的只计入汇总。一轮对每个启用账号发一次任务表 GET（国内版小程序口径、国际版默认口径，失败不重试），后端缓存 60 秒（多标签页共用，`fresh=1` 在 15 秒内仍回缓存），同一时刻只跑一轮且在后台进行——请求最多等 25 秒，之后带着上一份快照返回（`refreshing: true`）。页面不在前台（切走视图 / 标签页在后台）不轮询，账号任务弹窗的 30 秒静默刷新同样遵守
- **日志分频道**：运行日志按「任务 / 对话 / 系统」三个频道筛选——对话流量再大，任务结果也不会被冲掉；日志条目带频道徽标与时间
- **错误汇总（按时间窗口）**：运行日志的「错误汇总」页签按 1 小时 / 6 小时 / 24 小时（默认）/ 7 天窗口聚合 WARN/ERR——优先读按天落盘的日志（重启后仍在），落盘未启用时退回内存环并提示覆盖范围。主表按「类型」汇总（次数、较上一窗口、涉及账号/模型数、首次/最近、活跃/已停止、24 桶分布条），点击展开到「账号 × 模型」明细；每条错误带问题域（账号/模型/请求/上游/任务/网关）与级别，`info` 类（客户端中断、续写救援等）折叠在下方独立区块。行内「确认」存服务端 `panel-error-acks.json`（与 state 同目录，跨浏览器一致）：确认后行仍显示（灰显），该错误再次发生自动回到未确认；页签徽标 = 未确认的严重+警告行数。

任务中心扫描会合并小程序口径待办（`Sequential_Tasks_*`，默认列表不可见）。accept 带登记回读：上游有过 200 但没落账的情况，未生效会再试一次。

### 🧱 模型规则（面板新视图）

贵模型（`deepseek-v4-pro`、`kimi-k3.1-pro` 这类）只给少数账号用，其余账号只跑便宜常用模型——否则一个号把自己的额度打穿，整个池子连便宜模型都跟着不可用。逐条点 `model_toggle` 太慢，所以做成「规则」：一条规则是一批模型 + 黑/白模式，挂到账号上即刻生效，改规则内容时所有挂了它的账号一起变。

- **黑名单（deny）**：规则里的模型对该账号不可用；**白名单（allow）**：只有规则里的模型可用。多条 deny 取并集、多条 allow 取并集，**deny 优先**
- 模型名可带 `cn:` / `global:` 前缀区分域；不带前缀＝两个域都命中。一条 allow 规则若在该账号所属域**一个模型都没命中**（典型的跨域误挂），视作没挂，不会把这个号静默封死（规则卡上标 `仅 cn 域` 提示）
- 与 `model_toggle` 手动单点开关叠加（任一为禁即禁），但**都优先于**自动冷却；规则不会自愈，重启后从 `state.json` 的 `model_rules` 恢复
- 规则卡片上的「应用」可一次给一批账号挂/摘同一条规则
- **积分线（`min_credits`，只对黑名单）**：填 N 后这条黑名单只在账号积分**低于** N 时生效——高积分的号照旧能用这些模型。用来治「同一批号有的还剩几千分、有的只剩几百」：把贵模型圈进一条带积分线的黑名单，低分的号自动不跑，余额涨回来自动恢复，不用改规则（issue #309）。余额未知（新号还没跑过余额刷新）按 0 算，也就是照拦。白名单配积分线会被拒绝：那会变成「低分号只能用这几个」，语义不同，请用黑名单圈出贵模型
- **按「N 日内到期」挂/摘规则（issue #409）**：账号表多一列「N 日到期」——列头 `−`/`+` 调 0~365 天（存本机偏好，按东八区自然日，含今天与第 N 天），单元格是这些天内到期批次的 `Σ remain`，悬停看逐日明细（`estimated` 标「推算」）。头部「执行」一键双向同步：N 日内有到期积分的号清空规则去烧快到期积分，没有的号挂满全部规则（已是目标态跳过）。头部「自动」三档：关 / 仅挂载（只给无到期号挂满，绝不去勾）/ 执行（双向）。自动档只在模型规则页每轮 overview 刷新渲染完后跑（切档本身不立即执行），串行请求、失败号 30s 冷却、与手动互斥、运行中切档即时生效（已发出的请求撤不回，运行中切「关」停发后续）。只看 overview 本地快照（零额外上游请求），期限数字随余额刷新漂移；面板关着不自动跑；禁用号也照列（快照冻结）

**错误码**：本域所有可选账号都被规则挡住某个模型时，`/v1/chat/completions` 回 **400 `model_not_allowed`**（不是 503 `no_healthy_account`——规则不会自愈，503 会被客户端当成上游抖动反复重试），`error.gateway_hint` 带 `model_rules: N/M account(s) blocked by model rules`。换模型才有用。

### 连登兑换与抽奖（自动）

成长中心连登档位（连续登录 7/14/28 天）兑换后发放积分 / 能量 / 补签卡 / **抽奖次数**，抽奖次数只能从兑换获得。网关把它挂在每日签到排程末尾自动跑闭环（见[定时任务](#定时任务)）：档位解锁当天自动兑换、有抽奖次数自动抽完，全程无需人工盯。

## 🪟 Windows 桌面使用（托盘 + 静默启动）

发布包用 `-H=windowsgui` 构建，双击 `wb2api.exe` 不再弹出 cmd 窗口；启动后自动用默认浏览器打开控制台，系统托盘右键菜单顶部显示「积分剩余/总额」与「今日消耗积分」（与控制台顶部卡片、用量页「今天」同源），并可「打开控制台」或「退出」（退出走完整优雅停机，池状态先落盘）。桌面日志按天写到 `%APPDATA%\workbuddy2api\wb2api-YYYY-MM-DD.log`（保留最近 7 天），窗口隐藏后仍可排障。

- 账号凭证默认平铺在 `%APPDATA%\workbuddy2api\workbuddy-<uid>.json`；旧 `./auths`、`%APPDATA%\auths` 和 `%APPDATA%\workbuddy2api\auths` 里的账号文件会尝试复制过去（同名文件不覆盖）。**任一旧账号复制失败或目标目录不可写时会保持原 `auth_dir`**，不会把号池切空；确认新目录加载正常后旧副本可自行删除。
- 面板 / 请求 / 任务日志仍与 `state_file` 同目录（默认 `./data/`），不随账号目录搬迁；旧日志文件不会自动迁移。
- 不需要自动打开控制台时设环境变量 `WB2A_NO_BROWSER=1`。
- 需要临时看控制台输出时设 `WB2A_CONSOLE=1`（自行用 `go build` 编译的 exe 才会生效；发布包本身是 GUI 子系统，没有控制台）。
- 自行编译隐藏 cmd：`go build -ldflags="-H=windowsgui" -o wb2api.exe ./cmd/server`。

### 非桌面 / 容器部署影响

- Linux / macOS 无系统托盘，**默认不自动打开浏览器**；需要时显式设 `WB2A_OPEN_BROWSER=1`，无头环境保持默认即可，不会每次启动去执行 `xdg-open`。
- 服务器 / 容器部署**不搬凭证目录**：`auth_dir` 默认仍是程序目录 `./auths`（`%APPDATA%` 那套只在 Windows 生效），`auths/` + `data/` 的挂载与备份习惯不变，升级不需要改路径。
- `login.sh` 默认仍写程序目录 `./auths`，与容器挂载流程一致；若服务端显式设置了 `auth_dir`（包括 Windows 桌面默认目录），给 `login.sh` 设同一个 `WB2A_AUTH_DIR` 指向**容器内实际路径**，不要直接写宿主 `$APPDATA` / `$XDG_CONFIG_HOME` 路径。备份 / 迁移也按实际 `auth_dir` 与 `state_file` 目录进行。
- **默认配置里的 `api_key` 是公开占位符（`test_key`），不是密码**：镜像内 `/app/config.json` 拷自 `config.example.json`，而 `docker-compose.yml` 默认对外监听（`WB2A_LISTEN=0.0.0.0:7863` + 端口映射）。程序现在**拒绝**在非回环监听下用空 `api_key` 或 `test_key` 启动（面板保存配置时同样拦），compose 部署请在 `.env` 里设 `WB2A_API_KEY=<随机串>`（`openssl rand -hex 24`）或改挂载的 `config.json`。曾经用 `test_key` 对外跑过的实例，换 key 之后还要轮换账号凭证（`accounts/export` 导出的 access/refresh token 都在公开 key 后面）。

## 🔄 版本与更新

- 版本号使用**上海时间标签**（`YYYY.M.D.HHMM`），构建时通过 `-X main.appVersion=...` 注入；更新器只比较这种格式的 Release。
- 更新检查以**本仓库**的 GitHub Release 为准（`ulquiola/workbuddy2api-panel`），不再跟随上游。
- 仓库暂无时间标签 Release 时，面板显示「仓库暂无 Release；发布后会自动检查」，不会误报上游版本或「更新失败」。
- 容器部署请拉取新镜像；原生 Linux / Windows 二进制的「一键安装」由 Release 资产提供。

## 🪟 Windows 常驻运行（开机自启 + 崩溃重启）

二进制**不自带守护**：进程退出后不会自己回来，也没有内置服务（SCM）模式。把面板当本地网关用时（上游客户端写死 `127.0.0.1:<端口>`），进程不在等于该 provider 整体不可用——客户端立刻拿到 `connection refused`，不会重试。所以「开机自启 + 退出即重启」得由系统侧提供，下面两种任选一种。

先确认三件事：`wb2api.exe` 的绝对路径（工作目录就是放 `config.json` 的地方）；配置里 `listen` 默认只绑 `127.0.0.1`，不用额外放通防火墙；手动跑一次能起（首次会自动生成含随机 `api_key` 的 `config.json`），再交给常驻项。

### 方案 A：NSSM（推荐，真正的服务）

NSSM 按「进程退出」拉起，不看退出码——面板无论因何退出都会回来，日志也一起接管：

```powershell
nssm install wb2api-panel 'C:\wb2api\wb2api.exe'
nssm set wb2api-panel AppDirectory 'C:\wb2api'
nssm set wb2api-panel Start SERVICE_AUTO_START
nssm set wb2api-panel AppExit Default Restart
nssm set wb2api-panel AppStdout 'C:\wb2api\service.log'
nssm set wb2api-panel AppStderr 'C:\wb2api\service.log'
nssm start wb2api-panel
```

WinSW 同理（`<startmode>Automatic</startmode>` + `<onfailure action="restart"/>`），不另举例。

### 方案 B：任务计划程序（系统自带，不需要装东西）

管理员 PowerShell 执行，把路径换掉：

```powershell
$exe = 'C:\wb2api\wb2api.exe'
$act = New-ScheduledTaskAction -Execute $exe -WorkingDirectory (Split-Path $exe)
$trg = New-ScheduledTaskTrigger -AtStartup
$set = New-ScheduledTaskSettingsSet -RestartCount 999 -RestartInterval (New-TimeSpan -Minutes 1) `
       -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit ([TimeSpan]::Zero)
Register-ScheduledTask -TaskName 'wb2api-panel' -Action $act -Trigger $trg -Settings $set -RunLevel Highest
Start-ScheduledTask -TaskName 'wb2api-panel'
```

两个坑：
- `-ExecutionTimeLimit 0`：默认任务跑满 3 天会被结束掉，常驻进程必须关掉这个限制；
- 这里的「失败后重启」**只对非零退出码生效**——进程自己正常退出（码 0）或被人 `taskkill` 掉，任务不会重来。所以要做到「任何原因退出都拉起」，用方案 A。

### 更新时的注意事项

「一键更新」的设计是**先停旧进程 → 换二进制 → 起新进程**，中间有几秒端口空窗，这期间的请求会失败一次（客户端一般不重试）。两件事别忘：

1. 常驻项若在旧进程退出后立刻拉起，可能抢在 updater 起新进程之前占住端口——更新完确认只有一个进程在跑：`Get-Process wb2api` 与 `netstat -ano | findstr :7863` 的 PID 要对得上；
2. 更新前后各打一次 `curl http://127.0.0.1:7863/healthz`，确认新进程确实起来了（面板右下角也会显示版本号）。

> 内置服务模式（`wb2api.exe install-service` 走 SCM）没有做：更新重启要连带重写服务控制逻辑，且 CI 只有 Linux 构建机，Windows 服务生命周期没法做回归。用上面两种效果等价。

## 🍎 macOS 菜单栏启动器（第三方，不在本仓库）

macOS 上不用自己拼常驻方案：社区维护了一个菜单栏启动器，常驻图标里能启停 `wb2api`、看账号池健康度、一键更新（下载 → sha256 校验 → 停服 → 原子替换 → 重启，失败回滚），模型清单里能直接复制免费模型的 ID。

- 源码与 Release：[`hardwin2023/workbuddy2api-panel`](https://github.com/hardwin2023/workbuddy2api-panel)（`macapp/` 目录，`swiftc` 直接编译，不需要 Xcode 工程）
- 更新源已指向本仓库的 Release，资产按 `darwin-<arch>.zip` 选取，`checksums` 走 GitHub 每个资产自带的 sha256 `digest`（拿不到就中止，不降级）

**这属于第三方项目，本仓库不构建、不验证它**：我们的 CI 只有 Linux 构建机（`binaries.yml` / `docker-ghcr.yml`），Swift 应用在这里没有回归手段。把它单独放一个仓库 + 这里给个入口，是刻意选择——避免往本仓库塞一份没人能在 CI 上验过的代码。它读的 `/v1/models` 字段（含 `credits` / `promo_*`）由本仓库保证向后兼容：新增字段只增不改，旧客户端读到多少还是多少。

DMG 未公证，首次打开需要右键 →「打开」。

## 🆚 与上游的差异

本分支相对 [当前上游](https://github.com/misakano7545/workbuddy2api-panel) 的增量（已逐项核对；上游已有的能力不再重复列出）：

| 能力 | 说明 |
|---|---|
| **工具调用合并** | `mergeAdjacentToolCalls`：出站把背靠背的 `assistant.tool_calls` 合并为一条，修上游 deepseek 系 `11148`（tool_call_sequence_broken） |
| **备注就地编辑** | 上游的账号备注已存服务端（`state.json` 的 `remark`，弹窗编辑）；本仓库额外支持账号池点击名称就地编辑，写同一个 `/remark` 接口，所有账号视图统一显示 |
| **到期摘要卡 + 浪费预警** | 账号池顶部用「全局最近到期 + 三档账号行（可用 / 已暂停 / 已禁用）」的摘要卡替代上游的折叠表；按近 7 天实测扣分估算窗口内（1~7 天，跟随 `pool.expiring_first_days`）用不掉的部分（FEFO）。已暂停号仍计入合计，已禁用号单列、不计入合计与日均 |
| **更新检查指向本仓库** | `appRepository` 与 updater 兜底仓库改为 `ulquiola/workbuddy2api-panel`；仓库暂无 Release 时按提示展示 |

> 上游已有的 Web 管理面板、请求指标、浏览器 OAuth、在线配置、积分任务、模型繁忙度、联网检索、成长任务队列、余额趋势、补领清扫、保留积分、积分历史、模型能力透出、安全加固、原生工具标记还原、零输出守卫、整体不可用模型提升、嵌入端点、补签卡上限等能力，均直接采用当前上游实现，不在上表重复。
