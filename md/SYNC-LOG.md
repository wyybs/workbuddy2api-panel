# workbuddy2api-panel 同步日志（append-only，只加不改）

## 已判定不跟（提案前先看这里）

| 上游提交 / 范围 | 内容 | 为什么不跟 |
|---|---|---|
| `96a33f1`（2026-10-30） | 删 4 个「上游已下架」任务 + 整个夜猫子排程：`autoActions` 37→33 条、`scheduler` 任务族 6→5（`blackcat.go` 整个删）、配置三键 `blackcat_hours` / `blackcat_enabled` / `night_account_cap` 消失、`upstream` 删 `InNightWindow`/`BlackcatNeed`/`RunNightChats`/`DesktopDesignCanvasSequence` | ~~不跟~~ → **2026-11-02 改判：已跟入**。原判定依据是我们这台在生产用夜猫子（启动日志「夜猫子已启用：[23] 点」）。2026-11-02 复核实证推翻了这个依据：① `data/task-logs.json` 里 `black_cat` / `Model_chat_GLM5.2` / `Buddy_App_QQ` / `create_canvas` 只在 10-29 出现且**全部 `status=skipped`（该账号没有此任务）**，10-30 之后一次都没有；② 排程 23:00 连续三夜（10-30 / 10-31 / 11-01）**零日志**，说明 `BlackcatNeed` 恒 ≤0，夜猫子每夜只是白打一次上游查询；③ `data/credit-history.json` 里 `black_cat` / `night` / `夜猫子` 出现 **0 次**，从未产过积分。即「已启用」只代表开关开着，实际无任务可做。详见 2026-11-02 条目。 |
| `6724698`（2026-11-03） | `docker-compose.yml` 默认改用 `ghcr.io/misakano7545/workbuddy2api-panel:latest` 预编译镜像，把 `build:` 段整段注释掉，只留「源码构建」注释块 | **不跟**。① 直接在 compose 里**写死上游地址**，命中本仓库的 `HARDCODE_PATTERN=misakano7545` 校验项；② 我们生产是自建镜像 + `docker compose up -d --build`（`APP_VERSION` 由 `.env` 注入），跟了等于把生产切到上游镜像，构建流程与回滚链（`docker tag :pre-<时间>`）同时失效；③ 上游改这条的动机是「自建镜像 appVersion 回落 dev → updater 误报」，该问题我们已用上游 `2bf4587`（`current_known`）解决，不需要换镜像。**若将来想用预编译镜像**：本 fork 自己的 `docker-ghcr.yml` 会发 `ghcr.io/wyybs/workbuddy2api-panel`（`${{ github.repository }}` 自动取 fork 名），应当改指自己的镜像并配 GHCR 认证，而不是指上游。 |
| `fdcbdc7`（2026-11-03） | `Dockerfile` 把 `GOPROXY` 改成 `ARG`，**默认值设为官方源** `https://proxy.golang.org,direct`，并删掉首行 `# syntax=docker/dockerfile:1` | **不跟（已等价实现）**。本地 Dockerfile 早就用 `ARG GOPROXY`，默认值反而是 `https://goproxy.cn,https://mirrors.aliyun.com/goproxy/,direct`（境内构建不卡十几分钟）。上游默认值方向与我们相反，搬过来会拖慢/挂住 22 上的构建。`# syntax` 那行的删除属可选微优化（少一次 frontend 拉取），不影响构建正确性，暂留。 |

## 时间线（新→旧）

### 2026-12-28 11:00 部署到 192.168.2.22（8 条上线，healthy）

- 推送：`origin/local 491d740..baebf49`、`origin/main bcf702a..4ea2c16`（纯 ff；local 首次推 schannel 握手失败，重试一次成功）。
- 22：`491d740 → baebf49`（本次 `git fetch origin` 成功）；配置备份 **`config.json.bak-20261228-1057`**、
  镜像回滚点 **`pre-20261228-1057`**；构建 **1m35s**。
- 验证：容器 `Up (healthy)`；`/healthz`、`/healthz/auth`、`/healthz/proxy`、`/panel/` 全 **200**；
  `/healthz` → `total=8, healthy=2, reauth_required=0, cn:true`（10:50 时 `reauth_required=6`，期间已重登清掉）。
- 新路由带鉴权实测：`GET /panel/api/device_token` **200**、`POST /panel/api/device_token/refresh` **200**。
- 启动 WARN 6 条，均为瞬时：`proxy route: no healthy proxy available (1 not probed yet)`（重建后探测未完成）+
  `updater release check` TLS 握手失败（22 出网抖动）；无 ERROR。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261228-1057 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或 22 上 `git reset --hard 491d740` 后重建。

### 2026-12-28 10:55 巡检并跟入 8 条（基线 95/41 → 101/41，零收窄）

- 巡检前提：§3 第 0 步通过——工作区干净，HEAD `491d740`（12-26 14:06），距今 2 天，无并发会话。
  本机 FlClash 7890 恢复（`proxy=200` 1.0s）；直连仍慢（20s），走代理完成 fetch。
- 上游 `bcf702a → 4ea2c16`（`main` 已被之前巡检 ff；无新 tag）：**8 条**（全部实质、无 merge），
  31 文件 **+2544 / −136**。
- 回滚 tag：**`pre-sync-20261228-105317`**（= `491d740`）。
- 搬入 **8 条 `port:`，零冲突**（保留 `(cherry picked from commit …)` 溯源）：
  - `fb9f38d` 覆盖导入保留本地备注（本地为空才采用备份值，#437）；
  - `a866dbe` 非流式/伪流式聚合认异常 `finish_reason`，不再一律记 success（#432）；
  - `88459be` **同账号并发网关 401 5s 内合并求证、只计一次**（`gateway401.go`，修 #438 第 2 点：并发 401 瞬间打满「连续 3 次」禁用）；
  - `661ee30` 归档记逻辑状态、事件结果按 outcome 判成功；
  - `12f67f2` 设备令牌文件优先且 1 分钟缓存；登录 auth/token 带 `X-Device-Token` 并入盘；
  - `6d8c9f8` 设备令牌上限 1KB→4KB + 仅可见 ASCII 校验；
  - `31291ce` X-Device-Token 社区方案全量（内存推送 API、按号目录、intl 开关、配置热生效、`scripts/device-token/` 供给脚本）；
  - `2d0981d` 内置可选设备令牌供给器（turing-sdk，**默认关**）与 SDK native-only 回落。
- 收窄判定：**零收窄** —— 面板路由 **101**（95 + 6 条设备令牌路由：`GET/PUT/DELETE /panel/api/device_token`、
  `POST .../device_token/refresh`、`PUT/DELETE /panel/api/accounts/{uid}/device_token`）、服务端路由 **41**、
  `NormalizeAllowedModels` 12，差集双向为空；无删除文件、删除行无 `return` 翻转。
  新配置键 `upstream.device_token` / `device_token_file` / `device_token_intl`（默认 false）/ `device_token_sdk_dir` / `device_token_node` 默认全空/关 → 默认零变化；
  新增 `scripts/device-token/`（README + generate.cjs）。
- 校验：`go build ./...` 通过；`go vet`（5 个改动包）通过；`node --check internal/panel/app.js` 通过；
  `go test ./...` **34 包 ok + 2 no test files，0 FAIL**；`main..local` 代码层差异只剩 `bodylimit.go` + 2 个测试（+285 / −3）。
- 22 只读查看：`Up 45 hours (healthy)`，`/healthz` **200**（`healthy=2, reauth_required=6, total=8, cn:true, global:false`）。

### 2026-12-26 14:05 部署到 192.168.2.22（15 条上线；⚠️ 8 个账号待重登，健康检查 503）

- 推送：`origin/local 3127e23..784eccf`、`origin/main 22afd9d..bcf702a`（纯 ff）。
- 22：`3127e23 → 784eccf`；本次 `git fetch origin` 直连成功；配置备份 **`config.json.bak-20261226-1403`**、
  镜像回滚点 **`pre-20261226-1403`**；构建 **1m42s**（wireguard / gvisor / wintun 新依赖随构建拉取成功）。
- 功能验证：`/panel/` **200**、`/healthz/proxy` **200**；新路由带鉴权实测 `GET /panel/api/cache_stats` **200**、
  `POST /panel/api/error_ack` **400**（空 body，路由在）、`POST /panel/api/proxies/warp` **200**；
  前端 `cache_stats` / `error_ack` / `warp` 均已在 `app.js`。
- 🔴 **健康检查 503，根因是账号侧不是代码**：部署前（14:00）容器已是 `Up 3 days (unhealthy)`；
  `/healthz` → `total=8, healthy=0, reauth_required=8, realm_servable {cn:false, global:false}`；
  `data/state.json` 的 mtime 是 **12-25 19:07**，8 个账号全部 `disabled`，reason
  「网关 401 × 3 且 refresh 验证失败（token 已确认失效）」；启动 WARN 唯一一条是
  `auth-audit: 待重登=8`。即 12-25 晚全部登录态失效，与本次同步无关。**不做回滚**（回滚也恢复不了凭证）。
- 回滚（如需）：`docker tag workbuddy2api-panel-wb2api:pre-20261226-1403 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或 22 上 `git reset --hard 3127e23` 后重建。

### 2026-12-26 14:00 巡检并跟入 15 条（上游 19 条含 4 merge；基线 92/41 → 95/41，零收窄）

- 巡检前提：§3 第 0 步通过——工作区干净，HEAD `3127e23`（12-23 13:32），无并发会话。
  本机 FlClash `127.0.0.1:7890` 不通（`proxy=000`），直连 `200` 但 12s；按 §3.1 清两层代理后
  `fetch origin` / 巡检成功。
- 上游 `22afd9d → bcf702a`（巡检时 `main` 自动 ff `11b661c → bcf702a`；上游新 tag `v2026.12.25.2259` 不跟）：
  **19 条**（15 实质 + 4 merge），相对 `22afd9d` 为 102 文件 **+8048 / −772**。
- merge 4 条不单独搬（均单提交 PR）：`0e0d9b1`（#429→`fc4d236`）、`6335ecc`（#431→`b609a4f`）、
  `05a8178`（#428→`17d90ee`）、`2ff3eaa`（#430→`197c88f`）。
- 回滚 tag：**`pre-sync-20261226-135800`**（= `3127e23`）。
- 搬入 **15 条 `port:`，零冲突**（保留 `(cherry picked from commit …)` 溯源）：
  - 指纹跟版必须项：`738274b` CN 5.13.2 / GL 5.13.4 真机头集（8 段 baggage、RPC X-Device-Token、chat UA 统一两段驼峰）、
    `0c8c4f1` 出站 chat body 补 `cache_retention` / `reasoning_summary` / `extra_vars`；
  - 请求/流：`43874c2` 流尾校验 tool_call 参数完整性（半截 JSON 记 interrupted）、
    `81fe36d` `messages[].content` null/缺失/[] 归一空串 + 模型目录探测首号失败顺延、`4da08b3` 缓存重算告警归因 + 错误 body 1KB；
  - 缓存统计：`50ef503` 新包 `internal/cachestat` + `GET /panel/api/cache_stats` + `session_sticky.smart_ttl`（默认 true）；
  - 错误汇总：`8a0d7be` 时间窗口聚合 + 服务端确认 `POST /panel/api/error_ack`（`panel-error-acks.json`）；
  - 代理池：`f1362bd` 出口信息/地区分组/固定地区绑定（`proxy_exit_lookup` 默认改 true）、
    `98752d2` Cloudflare WARP 节点 `warp://` + `POST /panel/api/proxies/warp`（进程内 wireguard-go）；
  - 零碎：`5298498` 顶部积分汇总排除禁用号冻结桶、`912f973` gofmt、`4bcd99c` icon ghost 按钮样式、
    `82b21fc` docs、`b65f429` docs + FUNDING、`d3136a5` autobot 仓库清单。
- 收窄判定：**零收窄** —— 面板路由 **95**（92 + `cache_stats` / `error_ack` / `proxies/warp`）、
  服务端路由 **41**、`NormalizeAllowedModels` 12，路由集合差集双向为空；无删除文件、删除行无 `return` 翻转。
  `go.mod` 新增依赖：`golang.zx2c4.com/wireguard`、`wintun`、`gvisor.dev/gvisor`、`google/btree`、`golang.org/x/time`。
- 校验：`go build ./...` 通过（新依赖自动下载）；`go vet`（6 个改动包）通过；`node --check internal/panel/app.js` 通过；
  `go test ./...` **34 包 ok + 2 no test files，0 FAIL**；`main..local` 代码层差异只剩 `bodylimit.go` + 2 个测试（+285 / −3）。
- 行为变化（部署后须知）：① `features.proxy_exit_lookup` 默认改 **true**（每节点每 6h 经该代理问一次 ip-api，池空无影响）；
  ② `session_sticky.smart_ttl` 默认 **true**（按缓存统计自动调会话粘性 TTL）；③ 指纹换 5.13.2 / 5.13.4 头集。

### 2026-12-23 13:31 部署到 192.168.2.22（49 条上线，健康）

- 推送：`origin/local 63f7169..d382430`（48 条 `port:` + 1 条 `docs(sync):`）、`origin/main 8b4682e..22afd9d`（纯 ff）。
- 22：`63f7169 → d382430`（49 条）。服务器直连 fetch 再次 `GnuTLS recv error (-110)`，按 §3.1 改走 bundle（260K）一次成功；配置备份 **`config.json.bak-20261223-1329`**，镜像回滚点 **`pre-20261223-1329`**（`65dfc6a4a173`）；`docker compose up -d --build` 成功。
- 验证：容器 `Up (healthy)`；`/healthz`、`/healthz/auth`、`/healthz/proxy`、`/panel/` 全 **200**；新路由 `GET /codex/models` 回 **401**（路由在、鉴权生效）；上线后 `WARN|ERROR` **0 条**；正常请求流已恢复（`200 stream`）。
- 前端已上线：`index.html` 命中 `nav-collapse` 22 / `expiring_today_first` 1 / `tts_enabled` 1（侧栏收起、到期清仓、语音开关均已到线上）。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261223-1329 workbuddy2api-panel-wb2api:latest` + `docker compose up -d --force-recreate`；或服务器 `git reset --hard 63f7169` 后重建。

### 2026-12-23 13:22 巡检并跟入 63 条（基线 92/41，零收窄）

- 巡检前提：§3 第 0 步通过——工作区干净，HEAD `63f7169`（12-18 15:24），无并发会话。
- 上游 `8b4682e → 22afd9d`（巡检时 `main` 已 ff，5 天积压 63 条；上游新 tag `v2026.12.19.1002`）：10 条 merge + 53 条实质，其中 3 对同补丁重复副本（patch-id 相同：`50190180≡1bbdeb14`、`5749e677≡f67a1af0`、`6fc4b773≡427afd8e`）只取一条。
- 搬法：实质提交逐条 `cherry-pick`；带手工冲突解的 merge 用 `-m 1` 取合并结果（如 PR #315 的 `1e795f8`、#408/#410/#416/#421/#422/#424/#425），其 side-branch 提交不再单独搬；`84771c5`/`7fe4ea5` 两个空 merge（内容已由重复副本带入）跳过。
- 回滚 tag：**`pre-sync-20261223-131858`**（= `63f7169`）。
- 净搬入 48 条 `port:`，主题：PR #315 toolonly 开关（默认 true）+ SendToUser 豁免；面板观测/体验系列（单位切换、在途上限着色、吐字速率折线、侧栏收起、模型 ID 复制按钮等）；到期清仓硬路由 1~7 日窗口与模型规则页到期联动（默认 false）；服务端 11133/11153/粘性重解析/断流 error 帧/413 统一/首片无 name 工具调用等修复；state 落盘写侧互斥与面板跨站写闸；Responses 兜底与付费变体去重；新增 `GET /codex/models`；`panel.path` 可配置（默认 /panel）。
- 收窄判定：**零收窄** —— 面板路由 92、服务端路由 **41**（新增 `GET /codex/models`），路由集合差集双向为空；`NormalizeAllowedModels` 12；`pick/cooldown/plan` 均在。新增配置键：`features.toolonly_enabled`（默认 true）、`pool.expiring_today_first`（默认 false）/`expiring_first_days`（默认 1）、`panel.path`（默认 /panel）、`server.head_keepalive`、`schedule.task_sweep_enabled/minutes`；根路径 302 被上游当天加又当天移除，净效果为零。
- 校验：`main..local` 树差 = 本地 fork 专有集合（14 文件，与同步前同一集合）；`node --check internal/panel/app.js` 通过；95 个改动 Go 文件 `gofmt -e` 全部解析通过。

### 2026-12-18 14:44 部署到 192.168.2.22（3 条上线，健康）

- 推送：`origin/local bbc1c2b..844accf`（3 port + 1 docs）、`origin/main 6acb9fa..8b4682e`（纯 ff）。
- 22：`bbc1c2b → 844accf`。服务器直连 GitHub fetch 报 `GnuTLS recv error (-110)` 一次（同 §3.1 的时通时断），改走 bundle 兜底：本机 `git bundle create bbc1c2b..local`（15K）→ `scp` → 服务器 `git fetch /tmp/wb2.bundle local && git merge --ff-only FETCH_HEAD`，一次成功；配置备份 **`config.json.bak-20261218-1438`**，镜像回滚点 **`pre-20261218-1438`**（`17cdbf83d3de`）；`docker compose up -d --build` 成功。
- 验证：容器 `Up (healthy)`；`/healthz`、`/healthz/auth`、`/healthz/proxy`、`/panel/` 全 **200**；上线 40 分钟 `WARN|ERROR` **0 条**；正常请求流已恢复（`200 stream`）。
- 前端已上线：`app.js` 命中 `hosted_web_search_enabled` 2 / `update_proxy` 4 / `CLEARABLE_CFG` 3；`index.html` 命中 `hosted_web_search_enabled` 1。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261218-1438 workbuddy2api-panel-wb2api:latest` + `docker compose up -d --force-recreate`；或服务器 `git reset --hard bbc1c2b` 后重建。

### 2026-12-18 14:37 巡检并跟入 3 条（基线 92/40 不变）

- 巡检前提：§3 第 0 步通过——工作区干净，HEAD `bbc1c2b`（12-17 14:53），无并发会话。
- 上游 `6acb9fa → 8b4682e`（巡检时 `main` 已 ff）：3 条（无 merge），相对 `6acb9fa` 为 14 文件 **+359 / −10**。
- 回滚 tag：**`pre-sync-20261218-143605`**（= `bbc1c2b`）。
- 搬入 3 条 `port:`（保留 `(cherry picked from commit …)` 溯源）：
  - `ce61b8f` 托管 web_search 加开关 `features.hosted_web_search_enabled`（缺省 true，热生效；← `13f2f63`）；
  - `c7f399d` 面板清空 `update_proxy` / `update_mirror` 保存即生效（← `f234340`）；
  - `fce8f2d` 额度池使用率告警 `rule=pool_pct_high`（`alerting.pool_pct_threshold` 缺省 0 = 关、`pool_pct_models`；飞书/Lark webhook 转 text；← `8b4682e`）。
- 收窄判定：**零收窄** —— 面板路由 92、服务端路由 40、`NormalizeAllowedModels` 12 与上游一致；新增配置键 `features.hosted_web_search_enabled`（默认 true）、`alerting.pool_pct_threshold`（默认 0）、`alerting.pool_pct_models`（默认空）。
- 校验：`main..local` 树差 = 本地 fork 专有集合（14 文件，与同步前同一集合）；`node --check internal/panel/app.js` 通过，10 个改动 Go 文件 `gofmt -e` 解析通过。

### 2026-12-17 14:52 部署到 192.168.2.22（4 条上线，健康）

- 推送：`origin/local 597b755..53f5f7d`（`597b755` 同步记录 + `53f5f7d` 部署约定/基线校正）；`origin/main` 已到 `6acb9fa`（上一轮推送）。
- 22：`b94e7fc → 53f5f7d`（`git merge --ff-only origin/local`，6 条：4 port + 2 docs）；配置备份 **`config.json.bak-20261217-1450`**，镜像回滚点 **`pre-20261217-1450`**（`7aec4245e2f4`）；`docker compose up -d --build` 成功。
- 验证：容器 `Up (healthy)`；`/healthz`、`/healthz/auth`、`/healthz/proxy`、`/panel/` 全 **200**；重建后 4 分钟 `WARN|ERROR` **0 条**；正常请求流已恢复（`200 stream`）。
- 前端已上线：`app.js` 命中 `eventFilterEffort` 6 / `eventEffortOff` 5 / `关闭思考` 3；`index.html` 命中 `eventFilterEffort` 2。
- SYNC-GUIDE 新增 §3 第 6 步「同步 22（每次跟入后必做）」与 §4 两条校验项；能力基线表与校验项计数从 85 / 36 校正为 92 / 40（补 87/36、92/40 两行变更史）。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261217-1450 workbuddy2api-panel-wb2api:latest` + `docker compose up -d --force-recreate`；或服务器 `git reset --hard b94e7fc` 后重建。

### 2026-12-17 14:44 巡检并跟入 4 条（基线 92/40 不变）

- 巡检前提：§3 第 0 步通过——工作区干净，HEAD `b94e7fc`（12-16 15:31），无并发会话。
- 上游 `f9e1a25 → 6acb9fa`（巡检时 `main` 已 ff）：5 个对象 = 主链 3 条 + PR #361 的源提交 `86a8d5f` 与 merge `6acb9fa`；相对 `f9e1a25` 为 9 文件 **+450 / −10**。
- 回滚 tag：**`pre-sync-20261217-144339`**（= `b94e7fc`）。
- 搬入 4 条 `port:`（保留 `(cherry picked from commit …)` 溯源）：
  - `de0eba7` 出图积分预估上界 6.0 → 7.3（← `a00743c`）；
  - `6b15b9c` 事件页标清客户端显式 off + 推理筛选（← `cc8fb0c`）；
  - `4f3c5d7` autobot 分析先读实测下架清单 + finish 拒收抄回已下架任务码（← `3e19b9d`）；
  - `9aac13e` 积分到期前 3 天主动提醒（← merge `6acb9fa`，取 `-m 1` 合并结果：D-3/D-2/D-1、09:00 后、复用告警 webhook、`credit-reminders.json` 记账重启不重发；源提交 `86a8d5f` 基线 `eb900ff` 早 7 天，不单独搬，merge 已含手工冲突解）。
- 收窄判定：**零收窄** —— 面板路由 92、服务端路由 40、`NormalizeAllowedModels` 12 与上游一致；无新增配置键。
- 校验：`main..local` 树差 = 本地 fork 专有集合（14 文件 +2200/−21，相对同步前只多本日志 21 行）；`node --check internal/panel/app.js` 通过，4 个改动 Go 文件 `gofmt -e` 解析通过。

### 2026-12-16 15:31 部署到 192.168.2.22（16 条上线，健康）

- 推送：`origin/local 157d32d..01802d4`（16 条 `port:` + 2 条 `docs(sync):`）、`origin/main 6cc1616..f9e1a25`（纯 ff）。
- 22：`7a90adb → 01802d4`（`git merge --ff-only origin/local`，18 条）；配置备份 **`config.json.bak-20261216-1527`**，镜像回滚点 **`pre-20261216-1527`**（`f40a463c30b4`）；`docker compose up -d --build` 成功。
- 验证：容器 `Up (healthy)`；`/healthz`、`/healthz/auth`、`/healthz/proxy`、`/panel/` 全 **200**；重建后 4 分钟 `WARN|ERROR` **0 条**；正常请求流已恢复（`200 stream`）。
- 前端已上线：`app.js` 命中 `data-acc-sel` 2 / `syncAccSelBar` 3 / `已暂停选号` 3 / `applyGroupToggle` 6 / `redact_enabled` 2；`index.html` 命中 `accSelBar` / `redact_enabled` / `btnTheme`。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261216-1527 workbuddy2api-panel-wb2api:latest` + `docker compose up -d --force-recreate`；或服务器 `git reset --hard 7a90adb` 后重建。

### 2026-12-16 15:20 巡检并跟入 22 条中的 16 条（基线 92/40 不变）

- 巡检前提：§3 第 0 步通过——工作区干净，HEAD `157d32d`（12-14 14:19），无并发会话。
- 上游 `6cc1616 → f9e1a25`（巡检时 `main` 已 ff）：22 条（16 实质 + 6 merge），相对 `6cc1616` 为 56 文件 **+2904 / −445**。
- merge 6 条不单独搬：`7d14348`（→`04d7ef6`）、`336a9fd`（→`efa0039`）、`edcd430`（→`44f8f3d`）、`807295f`（→`c00df85`）、`faaaecd`（→`4eddf46`）、`6d8f84d`（→`8bc1881`）。
- 回滚 tag：**`pre-sync-20261216-151659`**（= `157d32d`）。
- 搬入 16 条 `port:`（保留 `(cherry picked from commit …)` 溯源）：
  - 面板：多选 + 批量暂停/恢复选号 +「只留已选，其余暂停」（`ce022a0`）、到期提醒三档（`069a86f`）、状态筛选「已暂停选号」（`dffb2ff`）、PR #384 合入口径修正（`0f7e3ff`）、分组筛选空池守卫（`1d5ffd0`）、主题按钮三态（`19444c4`）、状态色条左移（`53abc39`）、启用国际版签到（`b308de5`）；
  - 上游/服务端：CN 指纹 5.13.1（`cd22a6a`）、国际版指纹 5.12.5（`717b93d`）、出站 prompt 双向脱敏（`ff4ed2e`）、余额聚合只统计积分包（`64b6fae`）、国际版明细同样按 CapacityUnit 过滤（`2c6f0c6`）、终态 SSE 中断记流失败（`dfa8a6f`）、吸收 hub 改动（`d682064`）、目录与路由不同步的媒体模型不再露出（`d9c318b`）。
- 冲突 1 处（`c00df85`，3 文件 `internal/panel/{app.js,frontend_test.go,accounts_state_csv_test.go}`）：PR #386 提交基线早于 #384/#385 合入；按「上游 `807295f` 合并后内容回退 `25d2f84`」取并集（#384 + #385 + #386，不含后续 #384 口径修正，修正由 `0f7e3ff` 单独搬入）。
- 收窄判定：**零收窄** —— 面板路由 92、服务端路由 40、`NormalizeAllowedModels` 12 与上游一致；新配置键 `upstream.model_idle_timeout_seconds`、`features.redact_enabled`（默认 false）、`redact_words`、`redact_allow`。
- 校验：`main..local` 树差 = 同步前本地 fork 专有集合（14 文件 +2179/−21，仅 `Dockerfile` / `docker-compose.yml` / `README*` / `internal/server/bodylimit*` / `md/*` / `.fork-sync.*` / `sync-upstream.cmd.disabled`），代码层与上游持平；`node --check internal/panel/app.js` 通过。

### 2026-12-14 14:19 部署到 192.168.2.22（34 条上线，健康）

- 推送：`origin/local d95d36a..7a90adb`、`origin/main eb900ff..6cc1616`（纯 ff）。
- 22：`21b312d → 7a90adb`（bundle 306K）；配置备份 **`config.json.bak-20261214-1417`**，
  镜像回滚点 **`pre-20261214-1417`**；构建 **1m30s**。
- 验证：容器 `Up (healthy)`；`/healthz`、`/healthz/auth`、`/healthz/proxy`、`/panel/` 全 **200**；
  启动日志 **0 条 WARN/ERROR**，且重建后首分钟已有正常请求（`200 stream`、`cache=99%`）。
- 新路由带鉴权实测：`restriction/release` **200**、`agent_config` **200**、`usage/conversations` **200**、
  `accounts/transfer/backups` **200**、`/v1/responses/x` **404**（未知 id，路由在）。
- 前端已上线：`agent_config` 2 处 + 导航「接入」3 处、`exp-frozen` 5 处、`migrateLocalRemarks` 2 处。
- ⚠️ 已知项复现：`补齐新配置项失败 … rename … device or resource busy` **1 条**（单文件 bind mount，
  同 12-09 结论，不影响运行）。
- `data/state.json` 尚无 `remark` 字段——老大还没点面板里的「上传本机旧备注」，数据未迁移，不丢。

### 2026-12-14 14:13 跟入 34 条（5 天积压 64 条，跳过 agents 消融链 8 条），基线 87/36 → 92/40

- 巡检前提：§3 第 0 步通过——工作区干净，HEAD `d95d36a`（12-09 15:03）距今 5 天，无并发会话。
- 上游 `eb900ff → 6cc1616`（巡检自动 ff main），**64 条**（42 实质 + 22 merge），
  113 文件 **+10733 / −2646**。22 条 merge 的第二父链各只有 1 个提交、且都在实质列表里，跳过不丢内容。
- **不跟 8 条**：`fee63d7` `dbc2f1d` `d520bc9` `1ca5808` `704eef0` `43de4de` `c185147` `7ce21b8`
  （agents 文本消融链，末尾 `7ce21b8` 整段 revert；`git diff 442d190 7ce21b8` 为空 = 净效果为零）。
- 回滚 tag：**`pre-sync-20261214-140210`**（= `d95d36a`）。
- 搬入 **34 条 `port:` + 1 条合并修正**：
  - 指纹跟版：`37b0a1c` CN 5.12.3、`0809310` 国际版 5.12.4、`5cb2252` 对拍门禁版本族；
  - 请求路径：`2c2bc05`（含 11-128 同号重发/错误帧换号/静态 Key 导入）、`2270299` 额度窗口 429 只停自家、`ffaf915` renew_dead；
  - 有状态 responses、导入导出 ZIP、客户端接入页、会话成本归集、按模型清冷却、积分预算三件套、
    `models.routes`、伪流式、出站间隔、CORS 收紧、CN 换域默认关——路由新增 9 条（面板 5 / 服务端 4）。
- 🔴 **5 处冲突，全部手工合并**（autobot 提交彼此基线交错导致）：
  1. `handler_test.go`（`9424275`）：HEAD/上游各一段测试，重复的是 `if/t.Errorf` 收尾 → 保留两侧，补 `}` `}`；
  2. `handler.go`（`b69cdab`）：上游把一段「解析失败」**上下文**误塞进冲突 → 删重复 8 行；`err` 改 `aerr`（本侧该函数已改名）；
  3. `import.go`（`47238f2`）：HEAD 是 ZIP 新导出（#362/#373），上游是旧版 remark → 留 HEAD 结构 + 上游 `staticKey` 逻辑；
     结构体两个 `Remark` 字段删一个、`ia :=` 重复声明删一行；
  4/5. `import_preview_test.go` / `frontend_test.go`（`8e2ff9d`）：同一位置插两个测试函数 → 按「head + 公共段 + up + 公共段」重建两函数。
- 🔴 **合并取舍会偏语义，必须用差集复核**：首次合并后 `git diff main..local` 剩 7 个文件，其中 `handler.go`
  的错误帧块被我放到 `if aerr != nil` **外层**——上游是内层，顺序决定「先换号还是先回 502」，属实质偏差。
  处置：`git checkout main -- app.js import.go import_preview_test.go handler.go` 四个文件整体对齐，
  提交 `e149fa2 port: 合并修正…`。**判据固定为：`git diff main..local -- '*.go' '*.js' '*.html'` 收敛到只剩
  `bodylimit.go` + 两个测试**，否则就是合并错了。
- 校验：`go build ./...` / `go vet`（panel+server）通过；`node --check internal/panel/app.js` 通过；
  路由 **92 / 40 / 12**，双向差集（`comm -23` / `comm -13`）均空；`go test ./...` **33 包 ok + 1 no test files，0 FAIL**；
  代码层差异仅 `bodylimit.go`（gzip + 二次封装剥离，+285 / −3），本批未碰。
- 行为变化（部署后须知）：① 面板「测试」改真调一次 Read，会消耗额度；② CORS 的 `null`/`file://`
  仅启用 API Key 时放行（本仓开着 key，不受影响）；③ `budget.daily_credit_limit=0`、
  `reserve_credits_soft=0`、`min_dispatch_jitter` 空 = 三个新开关默认关，行为零变化。

### 2026-12-09 15:02 部署到 192.168.2.22（17 条上线，健康）

- 推送：`origin/local bbafdf9..21b312d`、`origin/main 6716d53..eb900ff`（纯 ff）。
- 22：`698680b → 21b312d`，走 bundle（92K，`/tmp/wb2.bundle`）；直连未测，按 12-08 口径不依赖它。
- 备份：配置 **`config.json.bak-20261209-1459`**；镜像回滚点 **`pre-20261209-1459`**。
- 构建 **1m17s**，容器 `Up (healthy)`。
- 验证：
  - 探针 `/healthz`、`/healthz/auth`、`/healthz/proxy`、`/panel/` 全 **200**；
  - 启动日志 **0 条 WARN / ERROR**；
  - 新路由带鉴权实测：`POST /panel/api/restriction/release` **200**、`POST /panel/api/accounts/{uid}/remark`
    未知 uid **404**（路由已注册，鉴权生效）；
  - 前端已上线：`migrateLocalRemarks`、`function remarkName`、额度扫描控件均在 `/panel/app.js` 与 `/panel/` 里。
- 🔴 **已知项：配置自动补键失败**——`[config] 补齐新配置项失败（不影响运行）：write config: rename
  /app/.config.json.xxx /app/config.json: device or resource busy`。根因是 compose 把 `config.json`
  以**单文件 bind mount** 挂进容器，容器内无法 `rename` 覆盖挂载点（`safefile.WriteKeep` 是
  temp+rename）。影响：新键（如 `models.merge_aliases_in_usage`）不落盘，但代码默认值等价，行为正确；
  每次启动会多一条失败日志。**面板保存配置走同一个 `safefile.WriteKeep`，同样会踩这个坑**——这是
  既有部署形态问题，不是本批引入。根治需把 config.json 改成目录挂载（`./conf:/app/conf` +
  启动参数指向），属部署改造，未做。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261209-1459 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或 22 上 `git reset --hard 698680b` 后重建。

### 2026-12-09 14:58 跟入 17 条（14 实质 + 3 merge），基线 85/36 → 87/36

- 巡检前提：§3 第 0 步并发自检通过——工作区干净，HEAD `bbafdf9`（10:24）距今 4 小时，无并发会话。
- 上次同步点 `6716d53`（12-08），`inspect.sh` 自动 ff `main` → **`eb900ff`**（`399ed3c..eb900ff`，纯 ff）。
  新增 **17 条**（14 实质 + 3 merge），**52 文件 +2490 / −257**。
- 回滚 tag：**`pre-sync-20261209-145453`**（= `bbafdf9`，`git reset --hard pre-sync-20261209-145453` 整段退回）。
- 搬入 **14 条 `port:`，零冲突**（3 条 merge 不单独搬，内容已由子提交带入）：
  - 限流事件三件套：`a5f15b5` 面板记录真实限流事件并区分上游/本地来源（#339）、
    `0057049` 合并重复事件统一落账口径；`handler.go` +87 即为此。
  - 额度扫描控件：`1a796cb` 配置页补齐控件（#343）、`bbcae74` 状态列改读 `last_result`（#342）、
    `df70764` 模型白名单进重启清单。
  - 账号备注改服务端：`5b602c7`（#344，备注存 `state.json`，旧 localStorage 提供一次性上传按钮）、
    `17b5205` 落盘往返用例、`133d565` 渲染桩补 `remarkName`。
  - 严格客户端兼容：`a5947d1` 纯 usage 帧补空 delta choice + `models.merge_aliases_in_usage`
    （**默认 false**）+ 连坐暂停一键解除（新路由 `restriction/release`）。
  - 修复：`059238c` 剪掉丢包裹头的 DSML 闭标签残片（#346）。
  - 配置补键：`5a38057` 启动时按默认值补写缺失键（先写 `config.json.bak`，未缺键时不重写）、
    `7459ff3` 补键日志只列前 8 个。
  - autobot（CI）：`0e9b88b` 每片就地开 PR、`4257839` 补丁先原样打 `--recount` 兜底。
- 收窄判定：**零收窄**。删除行中无 `return false` / 默认值翻转 / 开关改关闭；
  新配置键 `models.merge_aliases_in_usage` 默认 **false**；本地唯一分叉 `bodylimit.go`（gzip +
  二次封装剥离）**未被本批触碰**，`git diff main..local` 仅剩该 3 个文件（+285 / −3）。
- 校验：`go build ./...` / `go vet`（6 个改动包）通过；`node --check internal/panel/app.js` 通过；
  路由 **87 / 36 / 12**，双向差集（`comm -23` / `comm -13`）均为空；
  `go test ./...` **32 包 ok + 1 no test files，0 FAIL**。
- ⚠️ 部署注意：
  1. `config.json` 会被自动补写新键（留 `.bak`）。部署前手动 `cp config.json config.json.bak-<时间>` 多一层保险。
  2. 账号备注从浏览器 localStorage 搬到服务端：升级后需在备注弹窗点一次「把 N 条本机旧备注上传到服务端」，
     前缀撞车或池外账号会跳过；localStorage 不会自动清，数据不丢。

### 2026-12-09 10:24 【本地特有改动 2】剥离 body 里二次封装的 HTTP 请求

- **现象**：客户端报 `400 request body is not valid JSON; it starts with
  "POST http://192.168.2.22:7863/v1/chat/completions"` —— 请求体开头就是**一行 HTTP 请求**。
- **复现与定性**（两种形态必须分清）：
  | 形态 | 实测 | 说明 |
  |---|---|---|
  | body 里包了整个 HTTP 消息（请求行 + 头 + 空行 + JSON） | **400** | 畸形：客户端把请求二次封装了 |
  | 请求行是 absolute-form（`POST http://host/path HTTP/1.1`，body 干净） | **200** | 正常代理格式，Go 的 http.Server 自己能解析 |

  复现命令（body 二次封装）得到的错误文案与老大贴的**逐字一致**，确认根因。
- **根因**：WorkBuddy 5.12.3 在「HTTP 代理」里填了网关地址 `192.168.2.22:7863`，
  于是把整段 HTTP 消息当成 body 发出来（`client_ip=192.168.2.127`，4 条 400 全来自它）。
- **改动**（`internal/server/bodylimit.go`）：
  - `unwrapEmbeddedHTTPRequest`：body 以「HTTP 方法 + 空格 + `http(s)://`」开头时，
    按首个空行（`\r\n\r\n` 或 `\n\n`）剥离外壳，取真实 body；
  - 命中时打 WARN「检测到请求体里封装了整个 HTTP 请求，已剥离外壳（请在客户端清空 HTTP 代理设置）」——
    **根因在客户端，服务端只是兜底**；
  - 正常 JSON、普通文本、数组不会被误剥（单测覆盖），超长方法行不越界。
  - 新增 `internal/server/bodylimit_embedded_test.go`（6 个子用例）。
- **实测**：
  | 场景 | 结果 |
  |---|---|
  | 二次封装请求（复现样板） | **200**（修复前 400），正常返回 `total_tokens=148` |
  | 正常 JSON | 200 |
  | **gzip 回归**（12-07 那处改动） | 200 |
- 校验：`go build` / `go vet` 通过；全量测试 **32 包 `ok` + 1 `no test files`，0 FAIL**。
- 部署：镜像回滚点 **`pre-20261209-1022`**，重建 1m25s，HEAD `698680b`。
- 🔴 **治本仍在客户端**：把 WorkBuddy 的「HTTP 代理」清空（或填真正的代理地址），
  不要再填网关地址。服务端兼容层只为不让业务中断，不要当成长期方案。

### 2026-12-08 13:56 部署到 192.168.2.22（4 条上线；gzip 修复回归通过）

- 服务器 `c99b07e → 343ca8f`。镜像回滚点：**`pre-20261208-1353`**；
  配置备份 `config.json.bak-20261208-1353`（本批无配置变更）。
- 22 直连 GitHub 今日不通（25s 超时），**按新口径直接走 bundle**（19K）一次成功。
- 重建 **1m32s**。
- 验证：
  - 容器 `Up (healthy)`；三个探针 `/healthz`、`/healthz/auth`、`/healthz/proxy` 全 **200**；
  - `/panel/` 200；启动日志 **0 条 WARN**；
  - 🔴 **gzip 修复回归检查**（重点：重新构建会重编 bodylimit.go）：
    gzip 压缩请求 **200**、普通请求 **200** —— 昨天的本地改动仍在生效，没有在重新构建中丢失。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261208-1353 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或 `git reset --hard c99b07e` 后重建。

### 2026-12-08 13:53 跟入 4 条（面板账号筛选/导出、proxypool 时序），基线维持 85 / 36

- 巡检前提：13:43 首次巡检失败——**本机 FlClash 7890 未监听**（进程在、端口没开），
  且 22 直连 GitHub 也超时。老大重开系统代理后 13:47 恢复。
- **同时修正了一个错误结论**：12-07 记的「22 能直连 GitHub」是当天时段状态，
  12-08 实测 25s 超时。`SYNC-GUIDE.md` §3.1 已改为「22 出网只信 bundle，
  直连成功只当意外之喜」，并补了「7890 不监听 = 系统代理没开，不是网络故障」。
- 巡检：上次同步点 `b519ceb`（12-07），`inspect.sh` 自动 ff `main` → **`6716d53`**。
  新增 **4 条**，12 文件 **+420 / −38**，零新增路由、零配置键，
  `handler.go` / `pool.go` / `livecfg.go` 三个核心文件**均未改动**。
- 回滚 tag：**`pre-sync-20261208-135026`**（= `caa2b74`）。搬入 **4 条 `port:`，零冲突**。
- 内容：
  - `70eec8f`（#338）**面板：账号池按鉴权状态筛选 + 「导出状态清单」**（不含 token，可安全外发）；
  - `6716d53`（#340）proxypool：**首轮探测未完成时出站等这一轮再选号**
    （我们的池是空的，`total=0`，实际影响有限，但保持代码一致）；
  - `1b1bcbc` 筛选与 tag 文案的渲染测试；`38ba72a` autobot 分片隔离（CI）。
- 校验：`go build` / `go vet` 通过；路由 **85 / 36 / 12**，差集双向空；
  代码层 `git diff main..local` **仅剩昨天的 gzip 本地改动**
  （`bodylimit.go` + `bodylimit_gzip_test.go`，148 行，属预期的本地分叉）；
  `go test ./...` **全绿 0 FAIL**（32 包 `ok` + 1 个 `no test files`，1m36s）。

### 2026-12-07 16:08 【本地特有改动】支持 gzip 入站请求体（修客户端 5.12.3 的「总是断开」）

- **现象**：老大反馈「连接总是断开」。今日请求 **32 条里 13 条 400**（40%），
  且模式固定为「一条 200 紧跟一条 400」。
- **不是本批代码造成**：`11-30 ~ 12-06` 每天 129~438 条请求、**0 条 400**；
  400 最早出现在 **11:00:04**，而 58 条那批 11:22 才部署完。全部 400 的 UA 都是
  `WorkBuddy/5.12.3 CLI/2.181.0`（历史请求是 5.11.3 / 2.176.0）——**客户端升级引入的**。
- **根因**：客户端对大请求体自动 gzip，网关不看 `Content-Encoding`，
  压缩体被当成「不是合法 JSON」直接 400。实测复现：
  ```
  Content-Encoding: gzip → 400
  "request body is not valid JSON; it starts with \x1f\x8b\b\x00..."   ← gzip 魔数
  ```
  这解释了「短请求正常、长上下文必断」：小 body 不压缩就走 200，长 body 被压缩就 400。
  另有一条 400 耗时 **162 秒**，是压缩的流式请求等超时才失败。
- **改动**（`internal/server/bodylimit.go`，约 60 行含注释）：
  - 新增 `decodeBody`：按 `Content-Encoding` 还原，支持 `gzip` / `x-gzip` / `identity`；
  - 不认识的编码（br/zstd）明确回错并**点名编码**，不再含糊地报「不是 JSON」；
  - 🔴 **解压输出同样受 `max_payload` 约束**——压缩比可达 1000:1，不设限等于拆掉 OOM 护栏；
  - 慢上传 WARN 追加 `Content-Encoding`，下次客户端换算法时一眼可见。
  - 新增 `internal/server/bodylimit_gzip_test.go`（6 个 decodeBody 子用例 + 1 个端到端）。
- **实测验证**（部署后打真实网关）：
  | 场景 | 结果 |
  |---|---|
  | 普通 JSON | 200 |
  | **gzip 压缩** | **200**（修复前 400），正常返回 usage `total_tokens=85` |
  | `Content-Encoding: br` | 400 + `unsupported Content-Encoding "br" (supported: gzip, identity)` |
  | 损坏的 gzip | 400 + `decode gzip: unexpected EOF` |
- 校验：`go build` / `go vet` 通过；全量测试 **32 包 `ok` + 1 个 `no test files`，0 FAIL**。
- 部署：镜像回滚点 **`pre-20261207-1604`**，重建 1m16s，HEAD `c99b07e`。
- 🔴 **这是本地特有改动，上游截至 2026-12-07 仍无 `Content-Encoding` 处理**
  （`git grep Content-Encoding -- internal/server` 为空）。上游将来补上后，cherry-pick
  这两个文件会冲突——**届时取上游版本、删掉本地 `decodeBody`**，以主线实现为准。

### 2026-12-07 11:22 部署到 192.168.2.22（58 条上线；粘性与探针均验证通过）

- 服务器 `c33cc1f → b1ca5ad`。镜像回滚点：**`pre-20261207-1119`**；
  配置备份 `config.json.bak-20261207-1119`（本批 12 个新键全部有默认值，未改配置）。
- 大增量（+10890 行）**直接走 bundle**：276K → `scp` → `fetch + merge --ff-only`，一次成功。
  没有再试 `pull`（按 12-01 记的判据：>2000 行就预先走 bundle）。
- 重建 **1m36s**。
- 验证：
  - 容器 `Up (healthy)`；启动日志 **0 条 WARN**；
  - **三个健康探针全 200**：`/healthz`、`/healthz/auth`、`/healthz/proxy`；
  - `/healthz/auth` → `{"access_expiring_3d":0,"access_expiring_7d":0,"reauth_required":0,
    "renew_dead":0,"restricted":0,"session_dead":0}` —— **4 个账号 token 全部健康**，
    没有 3/7 天内到期的，也没有需要重登的；
  - `/healthz/proxy` → `{"configured":true,"healthy":0,"probed":0,"total":0}` —— 通向代理池已配置但池为空；
  - 新面板路由 `quotascan` / `tasks` / `models/test` 均 **401**（已注册）；
  - **会话粘性验证**：同一 `user` 连发 3 次 → 11:21:24 / 11:21:25 / 11:21:26 全部落
    `199****5721(f88cbc02)`，**MRU 改动未破坏粘性**；随后一条无 `user` 的请求落
    `JUHOON(3597b1a2)`（按权重选，正常）；
  - 长回答 **200 / 2.57s / 179 字 / finish=stop / credit=0.07**。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261207-1119 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或服务器 `git reset --hard c33cc1f` 后重建。
- ⚠️ **新的观察点**：`conn_pool_per_credential` 默认 true，出站连接池按账号凭据隔离。
  表现为上游看到的连接数变多（每账号独立池）。本次 25 条请求无异常，需继续观察是否出现
  上游侧连接类错误。

### 2026-12-07 11:20 跟入 58 条（5 天积压），基线 81/34 → 85/36

- 并发自检（§3 第 0 步）：工作区干净、HEAD 为 12-01 的部署记录、无他会话在动。
- 巡检：上次同步点 `47e040e`（12-01），`inspect.sh` 自动 ff `main` → **`b519ceb`**
  （tag `v2026.12.4.1721` / `v2026.12.6.750` / `v2026.12.6.812`）。上游新增 **58 条实质**（+4 merge），
  143 文件 **+10890 / −3040**。本年度单批最大。
- 收窄判定：**无收窄**。面板路由 **81 → 85**、服务端 **34 → 36**（均纯新增），差集双向为空。
- 回滚 tag：**`pre-sync-20261207-111137`**（= `031b47d`）。共 **59 条提交**（58 port + 1 fixup）。
- **4 处冲突**，全部是「本地已有 taskhist / 上游要加 quotascan」的并集问题：
  1. `62d49e1`（quotascan 主提交）：`main.go` / `scheduler.go` 的 import 与 Config 字段；
  2. `9187821`（quotascan 面板）：`main.go` / `panel.go` 的字段与路由注册；
  3. `465a64c`（autobot 记忆）：`.gitignore` 注释行，保留本地三条白名单。
  解法统一为「两边都保留」，但**手工合并的字段顺序与上游不同**，最后用
  `git checkout main -- main.go panel.go scheduler.go` 取上游版本逐字对齐
  （上游本身已同时含两个功能，不需要自己拼）。
- 新能力：
  - **额度主动扫描**（`62d49e1` + `9187821`）：`GET /panel/api/quotascan`、`POST .../run`，
    `quota_scan_enabled` **默认 false**（每条线要真发一次对话，是计费行为，必须显式 opt-in）；
  - **账号任务历史**（`30bae32`）：`GET /panel/api/tasks`，一行一次真实尝试；
  - **认证债务探针**（`71073db` + `b175e3b`）：`GET /healthz/auth`、`GET /healthz/proxy`，
    5 分钟差分审计、状态变化才推送；
  - **出站连接池按账号凭据隔离**（`7b59e73`，`conn_pool_per_credential` **默认 true**）——
    理由：上游在同一条 TCP/TLS 连接上看到两个 Authorization 就是跨账号关联线索；
  - **会话绑定改 MRU 候选列表**（`5206488`）：降级时保留暖号，不再一刀切解绑；
  - 按模型首字节超时（`eeffd92`）、`models.bare_realm` 三档（默认零变化）、模型单测端点。
- 关键修复：`8249555` **旧目录账号迁移只跑一次，面板删掉的号不再下次启动复活**
  （正对 11-28 删 `892aa042` 那个场景）；`bdfb799` global 档不被 CN 目录未知拦死；
  `d2d131f` 品牌词改写不再篡改用户原文；`b5f33e8` 在途占满回 429 `pool_busy`；
  `87a4c33` refresh token 失效走退避；`e39e9f5` + `a278249` 国际版 5.11.7 对齐。
- 校验：`go build` / `go vet` 通过；路由 **85 / 36 / 12**；差集双向空；
  **代码层 `git diff main..local -- '*.go' '*.js' '*.html'` 为空**；`go test ./...` **全绿 0 FAIL**
  （32 个包 `ok` + 1 个 `no test files`，1m36s）。
- `Dockerfile` / `docker-compose.yml` 未动。

### 2026-12-01 16:30 部署到 192.168.2.22（39 条上线；保活窗口改 720h；发现少了一个号）

- 服务器 `c364b9d → c33cc1f`。镜像回滚点：**`pre-20261201-1624`**；
  配置备份 `config.json.bak-20261201-1624`。
- **配置变更**：`schedule.keepalive_refresh_window` 由 `"168h"` 改为 **`"720h"`**。
  这是上周 `232433d` 的配套动作——上游把默认值改成 720h，但我们**显式写死了 168h**，
  不改的话那条代码对我们等于没生效。改后服务启动正常（`token 保活已启用：[22] 点`）。
- `git pull` 直连**这次失败了**：`GnuTLS recv error (-110)`，卡了 1m32s。原因不是代理，
  是本批增量大（+10130 行 / 113 文件），22 的直连撑不住大包。**改走 bundle（259K）一次成功**。
  —— 结论：小增量直连够用，大增量仍要 bundle。
- 重建 **1m23s**。
- 验证：
  - 容器 `Up (healthy)`；`/panel/` 200；新路由 `/panel/api/model_limits` **401**（已注册）；
  - 短对话 **200 / 1.26s / 限流**；长回答 **200 / 3.36s / 139 字 / finish=stop / credit 0.08**；
  - 启动日志 **0 条 WARN**（模型目录降级 WARN 去重生效）。
- 🔴 **发现账号少了 1 个：`healthz` 从 5/5 变 4/4，`global` 域不可服务**。
  排查结论：**与本次部署无关**。日志证据——
  `2026-11-28T21:03:38 panel: remove uid=892aa042-…（已出池并删除凭证文件）`，
  是 11-28 晚上**面板操作主动删除**国际版号 `892aa042`（连带 `.bak` 一起删，全盘 `find` 无残留）。
  新版本只是如实加载了剩下的 4 个。该号 `credits=784`、从上线起从未承接真实流量
  （客户端只请求 cn 模型），**生产影响为零**。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261201-1624 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；配置回滚是把 `720h` 改回 `168h`。
- ⚠️ **待观察（延迟感知选号）**：本批 `dfef02e` 让 TTFB EWMA 以乘性因子进入权重，
  无开关、无条件生效。需观察 1-2 天，确认 4 个号的流量分配没有明显失衡。

### 2026-12-01 16:25 跟入 39 条（含 11-27 未跟的 15 条），基线 77/34 → 81/34

- 并发自检（§3 第 0 步）：工作区干净、HEAD 为 11-27 的文档提交、无他会话在动。
- 巡检：上次同步点 `f4c6f89`（11-26），`inspect.sh` 自动 ff `main` → **`47e040e`**
  （tag `v2026.11.29.1052`）。上游新增 **24 条**；加上 11-27 评估过但**未搬**的 15 条，
  本批共 **39 条（33 实质 + 6 merge）**，113 文件 **+10130 / −2114**（代码层 internal +8676、cmd +1375）。
- 收窄判定：**无收窄**。面板路由 **77 → 81**（纯新增 4 条），服务端 34 不变，差集双向为空。
- 回滚 tag：**`pre-sync-20261201-161859`**（= `f91c68a`）。
  **搬入 33 条 `port:`，零冲突**（预判 3-5 处，实际全绿）。
- 新增能力：
  - **模型限流映射页 + 请求路径限流**（`1badf02` PR #300）：`GET /panel/api/model_limits`、
    `POST .../export`、`.../policy`、`.../preview`；
  - **延迟感知选号**（`dfef02e` PR #307）：TTFB EWMA 以**乘性**因子进权重
    （注释说明：加性会被余额差淹没）——**无条件生效，本批唯一需观察的行为变化**；
  - 按上游窗口额度百分比提前避让（`96afee8` #305）：`model_quota_skip_percent`，**默认 0 关闭**；
  - 入站 IP 黑名单（`33718a1` #244）：`security.ip_blacklist`，**默认空不启用**，
    `/healthz` 与 `/panel/` 豁免；
  - 面板单列付费变体（`47e040e` #310）、模型规则积分线（`678ae17` #309）；
  - Windows 托盘 + 静默启动 + 统一用户数据目录（`6d83a22` PR #303）：新增 `auth_dir`，
    **`defaultAuthDir()` 只对 Windows 生效，Linux 容器保持 `./auths`，不受影响**。
- 关键修复：`eb036ce` 规则拒绝不再算冷却（#304）；`b8c466d` 记忆表空时不计算 key；
  `c478bc7` 记忆内容抢救不再每轮重复 11-128；`afc6a9c` 视频提交缺省异步；
  `fba9e14` 截断回执按 rune 边界不劈汉字；`26b01b6` 入站非 JSON 自己拒。
- ⚠️ **`features.system_tail` 没落地**：`8c64791` 引入、`8b7921d` 同批 revert（上游自评
  「实测净负——缓存收益不复现、遵从度整段降级」）。两条都 pick 后净效果为零，
  已用 `grep SystemTail` 复核为空。
- 校验：`go build` / `go vet` 通过；路由 **81 / 34 / 12**；差集双向空；
  **代码层 `git diff main..local -- '*.go' '*.js' '*.html'` 为空**；`go test ./...` **全绿 0 FAIL**
  （30 个包 `ok` + 1 个 `no test files`，1m50s）。
- `Dockerfile` / `docker-compose.yml` 本批**一行未动**（仅 `.github/workflows/binaries.yml` +4/−1，发版用）。

### 2026-11-26 10:15 部署到 192.168.2.22（5 条上线；直连 pull 2.5s，bundle 彻底退场）

- 服务器 `a8b6cb9 → c364b9d`。镜像回滚点：**`pre-20261126-1013`**；
  配置备份 `config.json.bak-20261126-1013`（本批无配置变更）。
- **停代理后第一次部署：`git pull` 直连 2.5 秒一次成功**，全程没用 bundle。
- 重建 **1m23s**。
- 验证：
  - 容器 `Up (healthy)`；`/healthz` → `healthy:5 / total:5`；`/panel/` 200；
  - 新路由 `GET /panel/api/accounts/export` **401**（未带鉴权 = 已注册，非 404）；
  - 短对话 **200 / 2.16s / 汇总**；
  - `/v1/embeddings` **403 `embeddings_disabled`** —— 开关本就关着（`features.embeddings_enabled=false`），
    端点按预期回 403 带提示，说明 #290 的改动没破坏关闭态语义；
  - 日志 **1 条 WARN**，且文案升级为
    `global models: enterprise endpoint failed (degraded to v3/config, catalog served normally)`
    —— `392f8ac` 生效：现在会说明「已降级但目录正常服务」，且同种降级只报一次。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261126-1013 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或服务器 `git reset --hard a8b6cb9` 后重建。

### 2026-11-26 10:12 跟入 5 条（面板批量导出 / embeddings 归因 / 降级日志去重），基线 76/34 → 77/34

- 并发自检（§3 第 0 步）：工作区干净、最近提交 42 小时前、无他会话在动。
- 巡检：上次同步点 `bd79d5b`（11-24），`inspect.sh` 自动 ff `main` → **`f4c6f89`**
  （tag `v2026.11.25.2328`），上游新增 **5 条**，17 文件 **+515 / −36**，零删除、无新增配置键。
- 收窄判定：**无收窄**。面板路由 **76 → 77**（纯新增 1 条），服务端 34 不变，差集双向为空。
- 回滚 tag：**`pre-sync-20261126-101044`**（= `a8b6cb9`）。搬入 **5 条 `port:`，零冲突**。
- 内容：
  - `53fbd2e` 面板：错误汇总可标为已读；**账号池可批量导出**（新增 `GET /panel/api/accounts/export`）；
  - `787401d` + `f4c6f89`（#290）embeddings：11353（TEI 413）归请求级、错误码统一成
    `input_too_large`、日志带上游 code；面板改按 `cool_kind` 判熔断；
  - `392f8ac` **模型目录降级 WARN 每种只报一次** —— 直接治我们日志里每天刷的
    `global models: enterprise endpoint failed … status 500`；
  - `b1233f0`「每日变化」柱状图的 `<title>` 挪进柱子自身（悬停提示修复）。
- 校验：`go build` / `go vet` 通过；路由 **77 / 34 / 12**；差集双向空；
  **代码层 `git diff main..local -- '*.go' '*.js' '*.html'` 为空**；`go test ./...` **全绿 0 FAIL**
  （29 个包 `ok` + 1 个 `no test files`，1m15s）。

### 2026-11-24 16:05 停用 22 的出网代理（mihomo），发现「直连一直可用」的真相

- 决策：老大判断「机场订阅过一段时间就过期，不如不用」，停掉 mihomo。**同意**，
  理由是它只服务过 git 拉 GitHub 一件事，三天坏了三次，而 22 是长期无人值守的机器，
  需要人工维护订阅的组件放上去就是负债。
- 前置排查：`docker ps` 全部容器的 `proxy` 环境变量为空（**无业务依赖**）；
  `network_mode: host` 那个是 `frpc`（内网穿透），与代理无关；宿主机只有 `/root/.curlrc` 配了代理。
- 处置（四步，全部可逆）：
  1. `docker-compose.yml` 里给 mihomo 加 `profiles: ["proxy"]`（配置完整保留，默认不启动）；
     备份 `docker-compose.yml.bak-20261124-1602`。
  2. `docker compose stop mihomo && docker compose rm -f mihomo`（容器已不存在，配置目录
     `/data/docker/mihomo` 保留 9.2M）；
  3. `/root/.curlrc` 的 `proxy` 行注释掉（备份 `.curlrc.bak-*`）；
  4. `.gitconfig` 里 7 条 URL 级代理全部 `--unset-all`。
- 🔴 **意外发现，推翻了持续 5 天的错误结论**：清掉代理后 22 **本来就能直连 GitHub**——
  `git ls-remote` **1.16 秒**、`git pull` 一次成功。
  之前所有「拉不到」全是代理在挡路：git 的 URL 级代理指向 7890，mihomo 一挂 git 就挂。
  而以前每次测「直连」都被 `.curlrc` 的 `proxy =` 接管了
  （`--noproxy` 是"跳过代理的主机列表"，**不是**禁用代理；要 `-x ""` 才是真直连），
  测出来的其实是"代理不通"，被误读成"22 没有直连出网"。
- 验证：容器 `Up (healthy)`、`/healthz` 5/5；宿主机 `curl` 境内 0.07～0.13s、
  github 8.0s（慢但通）；`git ls-remote` 1.16s；`git pull` 成功。
- 影响：**同步流程简化**——22 不再需要 bundle 兜底，直接 `git pull`；bundle 保留为提速备选。
  `SYNC-GUIDE.md` §3.1 已改写（含这次误判的复盘），DNS 死锁那节标注为历史参考。
- 恢复（万一要代理）：`cd /data/docker && docker compose --profile proxy up -d mihomo`，
  再把 curlrc 与 git 的代理配置补回（备份文件都在）。

### 2026-11-24 15:57 部署到 192.168.2.22（5 条上线；mihomo 第三次犯 DNS 病）

- 服务器 `d9aa40e → 2ef4449`。镜像回滚点：**`pre-20261124-1554`**；
  配置备份 `config.json.bak-20261124-1554`（本批无配置变更）。
- 🔴 **mihomo 第三次故障，仍是 DNS，但这次配置是对的**：
  `git pull` 三连 `gnutls_handshake`，日志 `dial 飞鸟云 … dns resolve failed: couldn't find ip`。
  而 `respect-rules: false`、`nameserver: [223.5.5.5, 119.29.29.29]` 都还在（昨天改的没丢），
  容器内 `getent hosts github.com` 正常、`nc -uz 223.5.5.5 53` 也通。
  **处置：`docker compose restart mihomo`，20 秒后恢复**（3 次 200 / 2.2–2.4s）。
  结论：这是 mihomo **跑一段时间后 DNS 模块退化**，重启即恢复；不是配置错误。
  三次故障对比：11-19 节点域名失效（换订阅）→ 11-23 配置循环依赖（改 DNS 段）→
  11-24 运行期退化（重启）。
- 重建 **1m21s**。
- 验证：
  - 容器 `Up (healthy)`；`/healthz` → `healthy:5 / total:5`；`/panel/` 200；
  - 短对话 **200 / 1.75s / 续写**；
  - 长回答 **200 / 3.66s / 254 字 / finish=stop**，结尾完整句，**正文不含任何控制标记**
    （`browser-complete` / `::` 均未出现）—— 本批的「控制标记不再当正文透传」验证通过；
  - 日志 **1 条 WARN**（`global models … status 500`，既有）。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261124-1554 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或服务器 `git reset --hard d9aa40e` 后重建。
- ⚠️ **待办**：mihomo 需要定期重启（建议宿主机 cron 每天一次），否则会在某次拉代码时突然失败。

### 2026-11-24 15:52 跟入 5 条（browser-complete 控制标记 / 续写中性化），基线维持 76 / 34

- 并发自检（§3 第 0 步）：工作区干净、最近提交 29 小时前、`local = origin/local`，无他会话在动。
- 巡检：上次同步点 `24e59f8`（11-23），`inspect.sh` 自动 ff `main` → **`bd79d5b`**，
  上游新增 **5 条（4 实质 + 1 merge `bd79d5b`）**，11 文件 **+550 / −23**，新增 3 个文件、零删除。
- 收窄判定：**零收窄**。路由 76 / 34 双向一致、集合差集为空、**无新增配置键**。
- 回滚 tag：**`pre-sync-20261124-155017`**（= `04610cf`）。搬入 **4 条 `port:` 提交，零冲突**
  （merge `bd79d5b` 无额外内容，其作用由 `6dc02b3` 覆盖；代码层与上游零差异可证）。
- 内容：
  - `6dc02b3` 独立的 `::browser-complete` 控制标记不再当正文透传，改发一次续写
    （新增 `internal/server/browser_complete.go` 与其测试）；
  - `2e2358c` 合成的续写不带网关身份标记；`f60c68d` 上游续写提示保持中性措辞
    —— 两条都是「网关自己补的话不留可被上游识别的痕迹」；
  - `d221c72` 同域同名的优惠模型在列表里补上标签。
- 校验：`go build` / `go vet` 通过；路由 **76 / 34 / 12**；差集双向空；
  **代码层 `git diff main..local -- '*.go' '*.js' '*.html'` 为空**；`go test ./...` **全绿 0 FAIL**
  （29 个包 `ok` + 1 个 `no test files`，1m43s）。

### 2026-11-23 10:40 状态复核：无故障；服务器代码前进了两条文档提交

- 复核项与结果：容器 `Up (healthy)`（重启 0 次）、`/healthz` 5/5、5 个账号全 `disabled=false`
  且无冷却、近 3 天告警 11 条（429 ×7 / global models 500 ×3 / slow body ×1，全是老类型）、
  **cache miss 0 条**；磁盘 8%、`data/` 共 7.4M、容器内存 31MiB。
- 一处**记录不一致**（不影响运行）：服务器 `HEAD` 已到 `d9aa40e`，而运行中的镜像是
  `c6fd37c` 时构建的——差异全是 `md/` 文档提交，代码层与 `main` 仍零差异。
  **决定不重建**（省一次 53s 中断），下次同步的 `pull + build` 自然对齐；
  看「服务器跑的是哪版」以**镜像构建时间**为准，不以 `git log -1` 为准。
- 顺手修了契约文档的一个顺序瑕疵：并发自检原在 §3（动作）里，但按 §0 触发会先跑巡检、
  绕过自检。已在 §0 加一句「先做 §3 第 0 步并发自检」。
- 仍关闭的三项（待老大决定，非故障）：`features.three_d_enabled`（凭证链路未验）、
  `features.tts_enabled` / `features.asr_enabled`（无语音需求）。

### 2026-11-23 09:56 部署到 192.168.2.22（27 条上线；修了 mihomo 的 DNS 死锁）

- 服务器 `81b7bdd → c6fd37c`。镜像回滚点：**`pre-20261123-0951`**；
  配置备份 `config.json.bak-20261123-0950`。
- **配置变更**：`features.login_bind_proxy` 显式设为 **false**（上游默认 true）。
  理由：我们没配代理池，绑定出口无收益；加号是关键低频操作，不给它引入新路径。
  实测启动后 `features.login_bind_proxy=false` 生效，对话链路正常。
- 🔴 **mihomo 又挂了一次，这次不是节点问题，是 DNS 死锁**：
  - 现象：`git pull` 三次全 `gnutls_handshake`，mihomo 日志是
    `dial 飞鸟云 … error: dns resolve failed: couldn't find ip`（**不是**上次那种 `context deadline exceeded`）。
  - 排查：容器内 `getent hosts github.com` 正常、`119.29.29.29:53` 可达 —— 容器网络没问题，
    是 mihomo 自己的 DNS 模块解析不出来。
  - 根因：抄自 FlClash 客户端的配置里 `dns.respect-rules: true` + `nameserver` 全是 DoH 域名
    （`https://doh.pub/dns-query`）。DNS 查询要遵循代理规则 → 走 hysteria2 节点 →
    节点域名又要先解析 → 循环依赖。客户端里有系统解析器兜底，容器里没有。
  - 修法：`respect-rules: true → false`，`nameserver` 换成境内 IP（`223.5.5.5` / `119.29.29.29`），
    `fallback` 的 DoH 与 `fallback-filter: geoip CN` 保留（防污染）。
    备份 `config.yaml.bak-20261123-0953-dns2`。
  - 结果：代理连测 **1.6s / 1.3s / 1.1s**，`git ls-remote` **1.27s**，`git pull` 一次成功。
- 重建 **53s**（比前几次快，基础镜像层已缓存）。
- 验证：
  - 容器 `Up (healthy)`；`/healthz` → `healthy:5 / total:5`；`/panel/` 200；
  - 短对话 **200 / 2.01s / 语音**；
  - **`POST /v1/audio/speech` → 403 `tts_disabled`**，带中文提示「请在面板配置里打开
    features.tts_enabled（默认关闭）」—— 开关按预期关着，端点已就位；
  - **`POST /v1/tools/search` → 200**，返回真实搜索结果（`provider=1`、`results[]`、上游 favicon 域名），
    这个新能力**无需开关即可用**；
  - 新端点用 GET 探测时回 **405**（它们是 POST，405 而非 404 = 路由已注册）；
  - 日志 **1 条 WARN**（`global models … status 500`，既有）。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261123-0951 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或服务器 `git reset --hard 81b7bdd` 后重建。

### 2026-11-23 09:48 跟入上游 27 个提交（官方语音端点 / DeepSeek 工具别名 / 登录绑出口），零收窄，基线 76 / 34

- 巡检：上次同步点 `85179d4`（11-19 10:19），本次 `inspect.sh` 自动 ff `main` → **`24e59f8`**
  （新 tag 两个：`v2026.11.20.1558`、`v2026.11.21.939`），`local` @ `d526246`，工作区干净。
  新提交 **27 条**（全部单亲，无真 merge 节点），49 文件 +3700 / −82。
- 收窄判定：**零收窄**。路由集合双向差集为空（本地缺上游 = 0）；面板路由 76 不变、**服务端路由 30 → 34**
  （纯新增 4 条，见下）；无删除文件；无新增写死 `misakano7545` 的地址。
- 回滚 tag：**`pre-sync-20261123-094423`**（= `d526246`，`git reset --hard` 可整段退回）。
- 搬入 **27 条 `port:` 提交，1 处冲突**（`676f9da` 的请求台账白名单与 README 端点表：上游该提交
  基于语音端点提交之前，本地已含 `/v1/audio/speech` 与 `/v1/audio/transcriptions`，取本地版本
  保留语音两条；其余 26 条零冲突。旁证：代码层 `git diff main..local` 为空、README 端点表 4 条齐全）：
  - **官方语音端点（issue #277）12 条**：`923dbec`（`POST /v1/audio/speech`、`POST /v1/audio/transcriptions` 落地）、
    `e1280ca`（ASR multipart 的 Content-Type 被 CommonHeaders 覆盖成 `application/json`）、
    `08cb935`（ASR 3MB 上限在入口挡掉、15053 归请求级、TTS 认 SSE 错误帧）、
    `d5ce7de`（TTS 缺 done 判截断、ASR 认 `response_format`、音频台账带账号）、
    `269b92e`（未配置的音色归请求级，不再轮转全池）、`026f9c0`（ASR 请求体落盘前钳到 3MB+64KiB 并清临时文件）、
    `d582d70` / `b902132`（文档标注已真号跑通）、`c405254` + `b8a704b` + `56c826c`（回归与流式探针）、
    `be99749`（`probe/crossacct`：判定上游前缀缓存按账号隔离）
  - **工具与 schema 3 条**：`676f9da`（PR #279 新增 `POST /v1/tools/search`、`POST /v1/tools/fetch` 两个 DeepSeek 官方形状别名）、
    `abed839`（出站前把工具 schema 里 JS 的 `\u` 转义译成 RE2 的 `\x{...}`，issue #276）、
    `937fef2`（单层转义 surrogate 对照用例）
  - **加号登录绑出口 1 条**：`6ef2450`（PR #278：OAuth 登录本身也走号池出口，落盘后钉成该号固定绑定；
    新增 `features.login_bind_proxy`，默认 **true**——取反字段 `LoginBindOff` 让零值=绑定）
  - **归因纠偏 4 条**：`d629a8c`（11102 模型 id 不存在归请求级，不再换号白打全池）、
    `b35a8d0`（11103 与 fetch 的 15021/15022 归请求级/边缘级）、`d40d4b8`（选不到号时把成因拆解写进 503 与 WARN）、
    `9ad206b`（PR #281：同轮助手文字与工具调用合并回放）
  - **视频与 MCP 4 条**：`c27d731`（参考素材补成上游要的对象数组）、`4221f2b`（提交阶段 4xx 不罚号不换号）、
    `24e59f8`（`generate_video` 暴露三个 `reference_*` 参数）、`e2d0eb6`（参考素材形状与 URL 可达性实测结论）
  - **其余 3 条**：`c84b6f2`（过期时间夹具改成相对当前时间，避免写死时间串今天过期）、
    `0eeeb1e` / `5b40d46`（README）
- 新配置键 **3 个**（`config.example.json` 已同步）：`features.login_bind_proxy`（默认 true）、
  `features.tts_enabled` / `features.asr_enabled`（默认 false，关着回 **403** 不是 404——与 `three_d_enabled` 同惯例）。
- 剥离：**无新增**。`6724698`（compose 默认 GHCR 上游镜像）、`fdcbdc7`（Dockerfile GOPROXY 官方源）继续不跟；
  本批 27 条**未触及** `Dockerfile` / `docker-compose.yml` / `.github`。
- 校验：
  - `go build ./...` / `go vet ./...` 通过。
  - `go test ./...`：**全绿 0 FAIL**（29 个包 `ok` + 1 个 `no test files`，本机 1m07s ——
    本次沙箱**未**拦 fork，11-09 那种 `Access is denied` 未复现）。
  - 代码层 `git diff main..local -- '*.go' '*.js' '*.html' 'go.mod'` **为空**；`git status --porcelain` 空。
  - 路由 76 / 34、`NormalizeAllowedModels` 12；`git grep misakano7545` 仅命中 module 路径与 import。
- 部署：**已于 09:56 上线**（见上一条）。`tts_enabled` / `asr_enabled` 保持默认关闭（端点回 403、不影响现有链路），
  `login_bind_proxy` 显式设为 false（我们没配代理池，绑定出口无收益）。

### 2026-11-19 10:35 修复 22 的出网代理：换成本机 FlClash 的新订阅

- 起因：11-18 起 22 的 mihomo 节点全部超时（日志 `dial 飞鸟云 … context deadline exceeded`），
  `git pull` 连续失败，只能走 bundle 兜底。
- 处置：把本机 FlClash 正在用的配置（**11-19 新订阅，83 个节点**）拷到 22，改 4 处适配容器：
  `allow-lan: false → true`、`external-controller: "" → 0.0.0.0:9090`、
  `secret: "" → wb2api-proxy`、`log-level: error → info`（`mixed-port 7890` 与 `bind-address "*"` 本来就一致）。
- 备份：**`/data/docker/mihomo/config.yaml.bak-20261119-1034`**（旧的 11-02 配置保留）。
- 差异要点：新订阅的节点域名加了前缀（`1sg01.459292.xyz` vs 旧的 `sg01.459292.xyz`），
  机场换过入口，旧配置里那批域名已全部失效——这才是 22 代理挂掉的真正原因，不是本地网络问题。
- 验证：
  - `mihomo` 容器 `Up`，只有个别节点（日本03/日本06）健康检查超时，不影响整体；
  - 代理连测 3 次 **200 / 2.4s、3.1s、4.3s**；
  - 控制器 API 正常（`v1.19.33`，Bearer `wb2api-proxy`）；
  - **`git ls-remote` 1.06 秒，`git pull` 一次成功**（`b1bab81 → 5c21b9b`）。
- 结论：**bundle 兜底不再是常态**，22 已能正常拉 GitHub。若以后又出现 `gnutls_handshake`，
  照 `SYNC-GUIDE.md` §3.1 先查节点再决定是否 bundle。
- 回滚：`cp /data/docker/mihomo/config.yaml.bak-20261119-1034 /data/docker/mihomo/config.yaml
  && cd /data/docker && docker compose restart mihomo`。

### 2026-11-19 10:22 部署到 192.168.2.22（6 条上线，再次走 bundle）

- 服务器 `7f454c1 → b1bab81`。镜像回滚点：**`pre-20261119-1019`**；
  配置备份 `config.json.bak-20261119-1019`（本批无配置变更）。
- 22 的 mihomo 仍是「飞鸟云」超时、且它无直连出网，继续走 **bundle**：
  增量 **34K** → `scp` → `fetch + merge --ff-only`，一次成功。
- 重建 **1m18s**。
- 验证：
  - 容器 `Up (healthy)`；`/healthz` → `healthy:5 / total:5`；`/panel/` 200；
  - 短对话 **200 / 1.63s / 好了**；
  - **工具调用专项**（本批改动了工具 schema 顶层 `$ref` 与关键字类型纠偏）：
    带 `get_weather` 定义请求 → **200 / 1.75s / finish=tool_calls / 1 个调用**，schema 未被打坏；
  - 日志 **1 条 WARN**（`global models … status 500`，既有）。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261119-1019 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或服务器 `git reset --hard 7f454c1` 后重建。

### 2026-11-19 10:20 跟入 6 条修复；记下「两层代理都挂」的直连姿势（基线维持 76 / 30）

- 巡检：上次同步点 `f8d8346`（11-18），`inspect.sh` 自动 ff `main` → **`85179d4`**
  （tag `v2026.11.19.901`），`local` @ `6090f4d`。上游新增 **6 条**，27 文件 **+1014 / −67**。
- 收窄判定：**零收窄**。路由 76 / 30 双向一致、集合差集双向为空、**零删除文件**、无新配置键。
- 回滚 tag：**`pre-sync-20261119-101611`**（= `6090f4d`）。搬入 **6 条 `port:`，零冲突**。
- 内容：`733942a` 登记 11152 + 工具 schema 关键字类型与顶层 `$ref` 出站前纠偏；
  `7565394` 聊天文风不再当预告句救、「已完成」不拼进正文；`85179d4` 救援开关 + 指令自报身份 +
  今日救援计数；`1fafb14` `/v1/search` `/v1/fetch` `/v1/embeddings` 进请求台账；
  `3412082` 救援判据枚举化诊断（**默认关闭**）；`253864d` updater 失败 30 分钟重试、
  下载失败不留 0 字节文件。
- 校验：`go build` / `go vet` 通过；路由 **76 / 30 / 12**；差集双向空；
  **代码层 `git diff main..local` 为空**；**`go test ./...` 29 包全绿、0 FAIL**（1m40s）。
- 🔴 **环境问题（本批开始出现）**：本机 **FlClash 节点失效** + 沙箱注入的 `http_proxy` 也不通，
  巡检首次 `fetch` 直接卡死。诊断链条：`curl -x 7890` 秒拒 → 但 PowerShell 访问 github 200
  （线路没问题）→ `echo $http_proxy` 发现是沙箱代理 → git 的 URL 级代理指向 7890（机场挂了）。
  **修法：清掉两层代理直连**，实测 `ls-remote` 2.3s、`curl github` 8.9s，并不慢。
  已写进 `SYNC-GUIDE.md` §3.1。
- 部署走 **bundle**（22 无直连出网，且它的 mihomo 也仍是「飞鸟云」超时）。

### 2026-11-18 10:10 部署到 192.168.2.22（47 条上线；本次走 git bundle 兜底）

- 服务器 `f025862 → 7f454c1`。镜像回滚点：**`pre-20261118-1003`**；
  配置备份 `config.json.bak-20261118-1003`（本批无配置变更）。
- 🔴 **`git pull` 连续 3 次全失败**，报 `gnutls_handshake() failed`。诊断结论不是偶发抖动：
  `mihomo` 容器 Up 2 weeks、7890/9090 都在监听，但日志里
  `dial 飞鸟云 (match DomainKeyword/github) --> github.com:443 error: context deadline exceeded`
  ——**订阅节点「飞鸟云」已失效**。重启 mihomo 无效（节点本身不通），
  直连 github 也超时（22 无直连出网）。
- 处置：走 **git bundle 兜底**（MEMORY 里记的预案）——
  本地 `git bundle create wb2.bundle f025862..local`（129K 增量）→ `scp` →
  服务器 `git fetch /tmp/wb2.bundle local && git merge --ff-only FETCH_HEAD`。一次成功。
- 重建 **1m24s**，未触发基础镜像源故障（GOPROXY 走境内，不受 github 代理影响）。
- 验证：
  - 容器 `Up (healthy)`；`/healthz` → `healthy:5 / total:5`，cn + global 可服务；`/panel/` 200；
  - 短对话 **200 / 2.02s / 头部**；长回答 **200 / 3.91s / 188 字 / finish=stop / credit 0.08**
    —— 出站头 `X-Client-*` 改动未破坏链路；
  - 日志 **1 条 WARN**（`global models … status 500`，既有）。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261118-1003 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或服务器 `git reset --hard f025862` 后重建。
- ⚠️ **遗留**：22 的出网代理仍不可用（节点「飞鸟云」超时），下次拉代码前要么更新 mihomo 订阅，
  要么直接用 bundle。业务容器不依赖该代理（出站走直连 + `dns_servers`），不受影响。

### 2026-11-18 10:02 跟入 47 条纯修复（零新增路由，基线维持 76 / 30）

- 巡检：上次同步点 `27b7458`（11-17），`inspect.sh` 自动 ff `main` → **`f8d8346`**，
  `local` @ `0c6aa84`。上游新增 **60 条（48 实质 + 12 merge）**，78 文件 **+3883 / −1386**。
- 收窄判定：**零收窄、零新增能力**。路由计数上游 76 / 本地 76、30 / 30 双向一致，
  集合差集双向为空；**无新增配置键**。这批全部打在既有路径上。
- 回滚 tag：**`pre-sync-20261118-095916`**（= `0c6aa84`）。
- 搬入 **47 条 `port:` 提交，零冲突**（`224fc56` 与 `f1394fe` 是同内容重复提交，
  前者应用后后者为 EMPTY）。
- 主题分布：
  - **实时任务卡 12 条**（昨天刚上线的首版补丁）：行渲染不再 `undefined`、每账号每轮只请求一次、
    卡只在进页面时启动不被 5 秒全局轮询触发、国际版不带小程序口径头、默认 2 分钟一轮缓存 1 分钟。
  - **narration / 救援判据 9 条**：等用户拍板的措辞在任何一句都挡救援（修 #209 回归）、
    只有明确对用户说的话按整段算、第一次救援没新正文不发第二次、救援指令补「已完成」出口。
  - **出站头 X-Client-\* 4 条**：`96265d7` 国内版补 `X-Client-Version: 5.11.3` /
    `X-Client-Platform: windows` / `X-Client-Product: WorkBuddy`，国际版不发；
    `77ca3fe` 小程序口径请求撤掉桌面端三头。
  - **tools schema / 11129 5 条**：深度规整 schema 并阻断 11129 误判导致的连败降权；
    规整只碰 schema 不动数据关键字、`null` 取值保留。
  - **/v1/responses 回放 8 条**：入站保真回放思维链（多轮长任务不再丢历史思考）、
    Chat 形状工具结果保留 `tool_call_id`、跳过托管工具回执、compaction 密文不当摘要。
  - 其余：换段 Close 回收、toolonly 末句切分（文件名/版本号半角点不算句末）、早到结果重排配对。
- 校验：`go build ./...` / `go vet ./...` 通过；路由 **76 / 30 / 12**；路由差集双向为空；
  **代码层 `git diff main..local -- '*.go' '*.js' '*.html'` 为空**（与上游逐字对齐）；
  **`go test ./...` 29 包全绿、0 FAIL**（1m26s）。

### 2026-11-17 16:10 部署到 192.168.2.22（18 条上线，含模型规则与 3D 端点）

- 服务器 `7b96ea4 → f025862`。**`git pull` 第 1 次撞 `gnutls_handshake()`，重试即通**
  （22 上这个 TLS 抖动是常态，别当故障）。
- 镜像回滚点：**`pre-20261117-1606`**；配置备份 `config.json.bak-20261117-1606`（本批无配置变更，
  `features.three_d_enabled` 未配置，走代码默认 `false`）。
- 重建 **1m26s**。
- 验证：
  - 容器 `Up (healthy)`；`/healthz` → `healthy:5 / total:5`，cn + global 可服务；
  - `/panel/` **200**；`/panel/api/tasks/live` 与 `/panel/api/model_rules` 均 **401**
    （未带鉴权，401 而非 404 = 路由已注册）；
  - `POST /v1/3d/tasks` 带 key **403 `three_d_disabled`**，且返回 `gateway_hint` 说明开启方式
    —— 3D 路由已就位但按计划保持关闭；
  - 真实对话 **200 / 1.41s / 升级**。
- 日志：启动正常，**1 条 WARN**——`global models: enterprise endpoint failed … status 500`，
  与部署前一致的上游接口间歇问题，非本批引入。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261117-1606 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或服务器 `git reset --hard 7b96ea4` 后重建。

### 2026-11-17 16:05 两段跟入 18 条，补齐 B 批与新功能，基线 70/27 → 76/30

- 巡检：上次同步点 `74456c8`（11-16），`inspect.sh` 自动 ff `main` → **`27b7458`**
  （tag `v2026.11.16.2326`），`local` @ `ca29cd3`。上游新增 **15 条（12 实质 + 3 merge）**，
  42 文件 **+1715 / −204**。
- 收窄判定：**零收窄**。本地独有路由为空；上游缺的 9 条（模型规则 5 + 3D 3 + `tasks/live` 1）
  本批全部补齐，差集双向为空。
- 回滚 tag：**`pre-sync-20261117-155741`**（= `ca29cd3`）。
- **分两段**，每段是一个可独立回退的提交序列：
  - **第一段 10 条**（路由不变，仍 70/27）：`d2708ca` search 占位链接互不相同、`2fa6876` 出站指纹
    版本段跟到 5.11.3、`e069e65` 头部对拍门禁按形态比版本、`452643b` logstore 用例 time bomb、
    `bd59564` + `09189a5` narration 末句判定与标点型悬停、`f5d08c0` 冻结积分进 tooltip、
    `c4b53cd` `/v1/videos` 进请求台账、`06a401e` 换段请求异步 + keepalive（消除「wb 会中断」静默窗口）、
    `27b7458` 修复工具结果早于调用的 11148。
  - **第二段 8 条**（路由 70/27 → **76/30**）：`ff39878` 余额趋势灰线、`fa4d62c` messages 转发
    `output_config.format`、`1ad68a0` 日柱状图共用色板（依赖前两者，排在其后）、
    `557b3d5` 混元 3D（+3 服务端路由）、`8519ea2` + `74456c8` 模型规则（+5 面板路由）、
    `eca5f30` `/status` 积分语义分离、`38dca39` 任务中心实时卡（+1 面板路由）。
- **3 处冲突**，解法都记在对应 `port:` 提交正文里：
  1. `452643b`（`logstore_test.go`）：上游该提交带 `s.Flush()`，但 `Flush` 已被**更晚的**
     `ee74f54`（一行一次 write，去掉 bufio 攒批）删除 → 按 `main` 最终态去掉 `Flush`。
     另有两行说明注释被误判为本地自造而删除，`fixup` 提交补回。
  2. `c4b53cd`（`handler.go` 台账白名单）：上游同时加了 `/v1/3d/*`，当时 3D 未跟 → 只取 `/v1/videos`。
  3. `557b3d5`（同一处）：3D 跟入，取并集——保留 `/v1/videos` 并补上两条 3D 路由。
- 校验：`go build ./...` / `go vet ./...` 通过；路由 **76 / 30 / 12**；路由差集双向为空；
  **`go test ./...` 29 包全绿、0 FAIL**（今日沙箱放行了 node/test.test.exe 的 fork——
  又印证「先复跑再判断」，昨天的 59 条红是环境而非代码）。
  代码层 `git diff main..local -- '*.go' '*.js' '*.html'` **为空**——与上游逐字对齐。
- **基线修正**：11-16 预估跟完是 75 / 30，实际 **76 / 30**，少算的那条是 `38dca39` 的任务中心实时卡。
- ⚠️ `features.three_d_enabled` 保持 `false`（默认值），3D 凭证链路待单独验证。
- 部署见上一条（16:08 重建上线，`/v1/3d/*` 实测回 403 `three_d_disabled`）。

### 2026-11-16 10:25 配置变更：出站 DNS 固定到公共解析器

- 起因：11-15 00:00:48 五个账号的余额查询**同一秒全失败**，错误一致——`lookup www.workbuddy.cn
  on 127.0.0.11:53: server misbehaving`。这是 Docker 内嵌 DNS 抖动，宿主机 resolv.conf 一变就整批解析失败。
- 改动：`config.json` 的 `dns_servers` 由 `[]` 改为 `["223.5.5.5","119.29.29.29"]`；
  备份 `config.json.bak-20261116-1025`。
- 生效范围：`cmd/server/main.go:210` 用 `upstream.NewDNSDialer(cfg.DNSServers)` 注入出站
  HTTP Transport，**只影响业务出站解析**，不改容器 `/etc/resolv.conf`；也可用 `WB2A_DNS` 覆盖。
- 前置验证：22 到两个 DNS 均可达（223.5.5.5 应答 34B / 7ms，119.29.29.29 应答 75B / 13ms）。
- 生效方式：`docker compose restart wb2api`（config.json 是挂载，重启即生效，无需重建）。
- 验证：重启后 `Up (healthy)`、`/healthz` 5/5、`/panel/` 200、真实对话 **200 / 1.97s / 通**。
- 回滚：`cp config.json.bak-20261116-1025 config.json && docker compose restart wb2api`。

### 2026-11-16 10:09 部署到 192.168.2.22（A+C 批 47 条上线）

- 服务器 `a4499f8 → 7b96ea4`（`git pull --ff-only`，一次成功，未撞 TLS 抖动）。
- 镜像回滚点：**`pre-20261116-1003`**；配置备份 `config.json.bak-20261116-1003`（本批无配置变更，
  备份只留档；`features` 里没有 `busy_retry` / `busy_wait_seconds`，走代码缺省 `true` / `60`）。
- `mihomo` 容器 Up 13 days，拉取走代理正常。
- 重建 **1m28s**，未触发基础镜像源故障。
- 验证：
  - 容器 `Up (healthy)`；`/healthz` → `healthy:5 / total:5`，cn + global 均可服务；
  - `/panel/` **200**，响应头带 `X-Robots-Tag: noindex, nofollow`；
  - `/panel/api/campaign` **401**（路由在、鉴权在工作，非 404）；
  - `/v1/models` **200 / 6 个模型**；真实对话 **200 / 1.48s**，返回「收到」，`finish_reason=stop`，
    `usage.credit=0.01`；
  - 长回答专项（本批动了续写闸门与逐段记账）：**200 / 8.64s / 282 字**，结尾是完整句
    「……防止单接口拖垮全局并保障整体可用性。」，`finish_reason=stop`，`credit=0.33`，
    `total_tokens=1383` —— 续写/截断/记账链路均正常。
- 日志：部署至今 **2 条 WARN**，均为历史既有，非本批引入：
  - `global models: enterprise endpoint failed … status 500`（上游接口间歇）；
  - `web activity … 10034 CODEBUDDY_API_KEY is required`——`data/request-logs/requests-2026-11-11.jsonl`
    与 `data/credit-history.json` 里早有同码记录，是国际版账号做 web 活跃上报的固有失败。
  之后无新增，无 ERROR。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261116-1003 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或服务器 `git reset --hard a4499f8` 后重建。

### 2026-11-16 09:58 跟入上游 A+C 批 47 条（稳定性修复为主），基线维持 70 / 27

- 巡检：上次同步点 `7a48d72`（11-13），`inspect.sh` 自动 ff `main` → **`74456c8`**
  （tag `v2026.11.15.2246`），`local` @ `670cf27`。上游新增 **67 条（56 条实质 + 11 个 merge）**，
  145 文件 **+10680 / −1876**，跨 11-14 / 11-15 两个发版。
- **分两批**：本批只搬 A（线上正在踩的坑）+ C（测试与授权链接细节），共 **47 条**；
  B（新功能）留后，见文末「待跟 B 批」。
- 收窄判定：**零收窄**。本地独有路由为空；上游有本地缺的 8 条正好全是 B 类
  （模型规则 5 + 3D 3）。基线维持 **70 / 27 / 12**。
- 回滚 tag：**`pre-sync-20261116-095238`**（= `670cf27`）。
- 搬入 47 条 `port:` 提交，**2 处冲突**：
  - `1ad68a0`（日柱状图/折线共用色板 + 补回 `models.allowed` 断言）**挪到 B 批**——
    它同时依赖被跳过的 `ff39878`（余额趋势灰线，引入 `barColor`）和 `b957e32`
    （`features.busy_retry` / `busy_wait_seconds` 示例断言），单独搬必然冲突。
  - `ab67974`（记账合计按段合并）手工解冲突：该提交在 prv236 分支上写的是
    `settleToolOnly()` 无参版本，本地 `1f67b37` 已改成 `settleToolOnly(sawDone)`。
    解法取并集——保留 `r.flushSegUsage()` 前置调用，签名用本地带参版。
- **清单调整**：`b957e32`（6020/6021 排队先等一轮）原判为「新功能」，实测它引入配置键
  `features.busy_retry` / `busy_wait_seconds`，且与 `629390d`（排队不提前写注释帧）同族，
  改判 A 类跟入。跟入后这两键缺省 `true` / `60`，老 `config.json` 不写也能跑。
- 主要修复面：会话粘性键掺 `user_id`（Closes #234，多下游用户不再撞号）、连坐暂停阈值按池规模
  缩放 + 指数退避 + `streak` 清零、首帧心跳后置到上游 200 之后、截断终态不再补在
  error/`[DONE]` 之后、粘帧 error 触发首帧否决、续写与救援逐段记账、`/v1/search`
  `total_results` 只扣丢弃数、热重载不清空整池、导入覆盖前求证改有界并发、
  加密 auth 回写仍保密、签到 `code=0` 不再误判成功、选号不再把池置脏。
- 校验：`go build ./...` / `go vet ./...` 通过；路由 **70 / 27 / 12**，本地独有路由差集为空；
  `git grep misakano7545` 仅命中 module 路径与 import。
- `go test ./...`：**59 条 FAIL，全部是 `fork/exec … Access is denied`**
  （panel 前端用例要 fork `node.exe`、updater 集成用例要 fork 临时 `test.test.exe`），
  已知沙箱限制。硬比对：`git worktree` 到 `pre-sync-20261113-095408` 跑同样两个包得 **60 条**，
  新版反而少 1 条 → **零回归**。`node --check internal/panel/app.js` 在 shell 里手跑通过。
- 推送：`origin/local` 已包含这 47 条；`origin/main` 纯 ff 到 `74456c8`（不产生提交）。

#### 待跟 B 批（下一批，预计 +8 路由 → 75 / 30）

| 上游提交 | 内容 | 备注 |
|---|---|---|
| `8519ea2` + `74456c8`（merge `982deea`） | 模型规则：`pool/modelrules.go` 441 + `panel/modelrules.go` 140，面板 +5 路由 | 需成对搬 |
| `557b3d5`（merge `4974ccf`） | 混元 3D：`server/three_d.go` 760 + `upstream/three_d.go` 306 + `three_d_credential.go` 222 + MCP 工具，服务端 +3 路由 | 新配置键 `features.three_d_enabled`（默认 false）；依赖外部云凭证签发，**开关先别开** |
| `1ad68a0` | 日柱状图/折线共用色板 + `models.allowed` 断言 | 必须先搬 `ff39878` 与 `b957e32`（后者已随本批跟入） |
| `fa4d62c`（merge `16fa2d8`） | `/v1/messages` 转发 `output_config.format` 为 `response_format` | 独立新功能 |
| `ff39878`（merge `1a294b7`） | 余额趋势折线/柱状图对失效账号用灰线 | 纯前端，引入 `barColor`，须先于 `1ad68a0` |

### 2026-11-13 10:00 部署到 192.168.2.22（8 条上线，含运营活动领奖）

- 服务器 `0cfd8c5 → 18805b2`（`git pull --ff-only`；第 1 次 TLS 抖动、第 2 次成功）。
- 镜像回滚点：**`pre-20261113-0957`**；配置备份 `config.json.bak-20261113-0957`（本批无配置变更）。
- 重建 1m38s。
- 验证：容器 `running/healthy`；`/healthz` 5 个号、cn + global 可服务；面板响应头已带
  **`X-Robots-Tag: noindex, nofollow`**（`35228b3` 生效）；`GET /panel/api/campaign` **200** 且读到真实进度——
  5 个账号里 4 个在活动期内，各有 1 个 `邀请好友/joined` 可领阶段，国际版账号 `in_period=false`；
  3 分钟日志 `WARN|ERROR` 0 条；真实对话 200 / 1.60s / 返回「收到」。
- **未执行领奖**：`POST /panel/api/campaign/claim` 会真实改变账号状态，留待确认后再点。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261113-0957 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或服务器 `git reset --hard 0cfd8c5` 后重建。

### 2026-11-13 09:56 跟入上游 8 个提交（运营活动领奖 / 免费号模型预筛 / 出口归属 / 脱敏），零收窄

- 巡检：上次同步点 `8125831`（11-12 10:00 部署完），`inspect.sh` 自动 ff `main` → **`7a48d72`**
  （tag `v2026.11.12.1729`），`local` @ `0cfd8c5`，工作区干净。新提交 **8 条（含 1 merge）**，44 文件 +1464/−1015。
- 收窄判定：**零收窄**。本地独有路由为空、无删除文件、无新增配置键。基线 **68 / 27 → 70 / 27**
  （新增 `GET /panel/api/campaign`、`POST /panel/api/campaign/claim`）。
- 回滚 tag：**`pre-sync-20261113-095408`**（= `0cfd8c5`）。
- 搬入 7 条 `port:` 提交，**零冲突**：
  - `0fadf98` + `1c007bb` 运营活动批量读进度 + 一键领奖（新增 `upstream/campaign.go` 299 行 +
    面板两条路由；活动路径不带模块段，星巴克这期是 `/portal/activity/tasks`）
  - `7a48d72` 免费号事前不派「免费调不通」的模型（`modelTiers` 的 `accessMode`），从源头减少必然失败的请求
  - `3d0f293` 代理池记下每个出口归属（国家 / 住宅或机房 / ISP，新增 `proxypool/intel.go` 175 行）
  - `35228b3` 面板响应头禁搜索引擎收录
  - `e5bf2c5` + `2b7ac6d`（merge `c33799d` 的内容由它们覆盖）测试夹具脱敏：真机 `uin` 与第三方路径
- 校验：`go build ./...` / `go vet ./...` 通过；`go test ./...` **31 包全绿、0 FAIL**
  （panel 51.9s / server 30.0s / scheduler 29.6s / updater 25.6s）；路由 70 / 27 / 12、差集空；`git status` 空。
- 昨日观察点结论：① **签到四态已生效**——11-13 09:00 日志能区分「签到成功」×4、「国际版签到活动未开启，
  跳过」×1、「活动状态查询失败（照常签到）」后仍签到成功；② **cache miss 24h 2 次**（1 次在 11-12 部署前，
  1 次在部署后），说明 `2b210e9` 只是不再「一次报错永久解绑」，大前缀 miss 仍有上游 TTL 到期的固有原因，
  频次极低，暂不处理。

### 2026-11-12 10:00 部署到 192.168.2.22（7 条上线）

- 服务器 `837857f → 40f6875`（`git pull --ff-only`；首次撞 `gnutls_handshake()`，重试即通）。
- 镜像回滚点：**`workbuddy2api-panel-wb2api:pre-20261112-0959`**；配置备份 `config.json.bak-20261112-0959`
  （本批无配置变更，备份只为留档）。
- 重建 1m14s，未触发基础镜像源故障。
- 验证：容器 `running/healthy`；`/healthz` 5 个号、cn + global 可服务；`/panel/` 200；`/v1/models` 200；
  3 分钟日志 `WARN|ERROR` 0 条。**长回答专项验证**（本批动了 narration 长度闸门与续写分流）：
  请求 200 / 3.3s，`finish_reason=stop`，正文 211 字且结尾是完整句（「……需要在显存占用与缓存命中收益
  之间做权衡。」），`rescue` / `narration` / `toolonly` 均无触发记录——新闸门没有误伤正常回答。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261112-0959 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或服务器 `git reset --hard 837857f` 后重建。
- **踩坑记录**：`if timeout 120 git pull --ff-only 2>&1 | tail -2; then break; fi` 这种写法里，
  `if` 判的是管道末端 `tail` 的退出码（恒 0），重试循环会在第一次就 `break`，看起来像"成功"其实没拉。
  正确写法是 `git pull > /tmp/pull.log 2>&1` 后判退出码，再 `tail` 看日志。

### 2026-11-12 09:58 跟入上游 7 个提交（签到回执四态 / 会话粘性 / 身份指令清洗），基线不变

- 巡检：上次同步点 `baf9155`（11-11 11:03 部署完），`inspect.sh` 自动 ff `main` → **`8125831`**
  （tag `v2026.11.11.2309`），`local` @ `837857f`，工作区干净。新提交 **7 条（含 1 merge）**，33 文件 +1196/−1031。
- 收窄判定：**零收窄**。路由集合差集为空、无删除文件、无新增配置键，基线维持 **68 / 27 / 12**。
- 回滚 tag：**`pre-sync-20261112-095610`**（= `837857f`）。
- 搬入 6 条 `port:` 提交，**零冲突**：
  - `8125831` 重复签到不再报「签到已完成」，按回执分四态出文案（新增 `upstream/checkin_receipt.go` 177 行）
  - `2b210e9` 请求级错误不再解绑会话粘性——**正是 11-11 那条 `cache miss: prompt=106678` 的根因**
  - `8f9fa3c` 清洗上游注入的身份指令（整句 `when asked about your … identity, identify yourself as …`）
    + 去掉全球号「等签到恢复」的错误承诺
  - `8818458`（merge `cf16478` 的内容由它覆盖）`buddyapp_enter_click` 的 `isFirstPage` 改布尔，
    修掉 Buddy_App 任务永远 0/1
  - `79ba3d6` 等用户拍板的收尾不再救援；narration 加长度闸门；面板分列救援入口
  - `92dadae` 工具调用标记按完整性分流——截断的补完、完整的别续写
- 清洗口径核对：正则要求**完整句式**，源码注释明确写着「单独匹配 `identify yourself as` 会误伤
  `Do not identify yourself as an AI.` 这类合法要求；`<model_identity>` 只删标签、保留内部文本；
  入口有 `strings.Contains` 预检走零分配快路径。**不会误伤正常正文。**
- 部署前采集的线上实况（近 24h）：19 条 `WARN|ERROR`，全是 `travel` / `streak-bonus` 的上游 500
  （各 3–4 条）、2 条 `user-resource` 429 soft_rate、1 条 cache miss——**无一条本地故障**。
  `streak-bonus` 四个号全 500，正对应本批的签到回执改造。
- 校验：`go build ./...` / `go vet ./...` 通过；`go test ./...` **31 包全绿、0 FAIL**
  （panel 48.0s / scheduler 29.5s / server 28.8s / updater 12.4s）；路由 68 / 27 / 12、差集空；
  `git status --porcelain` 空。

### 2026-11-11 11:03 部署到 192.168.2.22（20 条上线，含号池分区回滚）

- 服务器 `e58bc29 → 8474c01`（`git pull --ff-only`；首次撞 `gnutls_handshake()`，重试一次即通，老毛病）。
- 镜像回滚点：**`workbuddy2api-panel-wb2api:pre-20261111-1101`**；配置备份 `config.json.bak-20261111-1101`。
- `config.json` 删掉 `pool.separate_text_media`（上游已撤销该功能）。主配置解析不走 `DisallowUnknownFields`，
  留着也不会启动失败，但删掉更干净，避免下次误以为还有这个开关。
- 重建 1m29s（这次基础镜像源正常，未再触发 503/429）。
- 验证：容器 `running/healthy`；`/healthz` 5 个号、cn + global 可服务；`/panel/` 200；`/v1/models` 200
  且响应里出现 **`promo_label`**（`b64773e` 生效）；新路由 `POST /panel/api/accounts/reload`、
  `POST /panel/api/update/probe` 未鉴权均 **401**（存在且走鉴权）；**已撤销的 `POST /panel/api/accounts/{uid}/scope`
  带 api_key 访问为 404**，确证路由已随回滚删除；配置回读 `separate_text_media=None`、
  `selection_strategy=weighted`、`window_probe_enabled=True`；3 分钟日志 `WARN|ERROR` 0 条；内存 15.6MiB；
  真实对话 200 / 1.73s / 返回「收到」。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261111-1101 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或服务器 `git reset --hard e58bc29` 后重建。

### 2026-11-11 11:00 跟入上游 20 个提交（回滚号池分区 / 签到补签 / 依赖漏洞 / 账号热重载），零收窄

- 巡检：上次同步点 `592fb01`（11-10 10:36 部署完），本次 `inspect.sh` 自动 ff `main` → **`baf9155`**
  （tag `v2026.11.11.832`），`local` @ `e58bc29`，工作区干净。新提交 **20 条（含 1 merge）**，72 文件 +4989/−1637。
- **上游撤销了 11-10 刚跟入的号池分区**（`65e644e`）：理由与我们 11-10 的建议一致——分池要运维逐号标
  text/media，代价（人工维护 + 号少时两边更容易 503）大于收益。撤销 21 文件、净删 607 行：
  `pool/scope.go` 与测试、`panel/account_scope_test.go`、`POST /panel/api/accounts/{uid}/scope`、
  `pool.separate_text_media` 全部删除，`pick` 恢复三参数签名。**额度窗口探针与代理订阅导入保留**。
  回看 11-10：那次跟入时 `separate_text_media` 设的是 `false`、从未启用，所以本次回滚零损失。
- 收窄判定：**零收窄**。路由集合差集为空（脚本报的「本地独有 scope 路由」是上游删掉了它）。
  基线 **67 / 27 → 68 / 27**（撤 1 条、增 2 条：`POST /panel/api/accounts/reload`、`POST /panel/api/update/probe`）。
- 回滚 tag：**`pre-sync-20261111-105733`**（= `e58bc29`）。
- **`go.mod` 同步以来首次变动**：`klauspost/compress v1.17.4 → v1.20.2`，修可达漏洞 GO-2026-6865（`849d338`）。
  module 路径未动。
- 搬入 **19 条 `port:` 提交，零冲突**：
  - 号池与计费 4 条：`1adfa52`（签到遇「请稍后重试」10 / 40 分钟后自动补签）、`cfef70d`（国际版到期批次按
    PackageCode + 周期聚合）、`cf2b80f` / `d011fc8`（计费用例锚到日界，修掉 CST 00:00–12:00 必红）
  - 续写与救援 4 条：`baf9155`（「已写完的答复」不救）、`2e30d7d`（扩大「说一句就停」救援覆盖 + 面板统计）、
    `910d851`（安全续写正文上限 240B → 2000B）、`e8df35b`（正文里的 DSML 文本不触发续写）
  - 上游兼容 2 条：`afb5f22`（一个 data 行多 JSON 时拆分）、`8df99ac`（等首帧期间补 SSE 注释帧）
  - 账号与热重载 3 条：`9e5c2cd`（账号目录热重载 + 更新代理/镜像/失败归因）、`c54c517`（落盘与热重载串行化）、
    `4f6adc0`（`reload_delete_confirm>1` 时永不删号；merge `a439202` 的内容由它覆盖）
  - 面板与代理 2 条：`cfac370`（单选框宽度）、`7366740`（订阅 proxies 流式数组不再被丢）
  - 其他 4 条：`d7ffe42`（缺函数名告警不算已发出的调用）、`b64773e`（`/v1/models` 透出 promo_factor /
    promo_credits / promo_label）、`65e644e`（回滚分区）、`849d338`（依赖升级）
- 校验：
  - `go build ./...` / `go vet ./...` 通过（首次构建会下载 compress v1.20.2）。
  - `go test ./...` **31 包全绿、0 FAIL**（panel 42.7s / scheduler 28.8s / server 26.4s / updater 11.9s）。
  - 路由 68 / 27、白名单 12、`git status --porcelain` 空。
  - 分区残留核对：`pool/scope.go` 已不存在，代码 / 配置 / 前端 grep `separate_text_media` 为 **0**；
    仅 `md/SYNC-LOG.md` 与本机 `.workbuddy/memory` 的历史记录里还提到（append-only，正常）。
  - 生产 `config.json` 里遗留的 `pool.separate_text_media` 会被忽略（主配置解析不走
    `DisallowUnknownFields`，只有 `panel/proxies.go` 的请求体用），部署时顺手删干净。

### 2026-11-10 10:36 部署到 192.168.2.22（9 条上线；基础镜像源两次故障）

- 服务器 `d910a60 → 33b0007`（`git pull --ff-only`，10 提交，无冲突）。
- 镜像回滚点：**`workbuddy2api-panel-wb2api:pre-20261110-1027`**；配置备份 `config.json.bak-20261110-1027`。
- `config.json` 补 8 个新键（值即采纳的默认值；`schedule.makeup_cards_per_round` 原本已是 0）：
  `logging.request_archive_context=false` / `panel_log_enabled=true` / `panel_log_retention_days=7` /
  `panel_log_max_mb=50`、`schedule.window_probe_enabled=true`、
  `pool.selection_strategy="weighted"` / `separate_text_media=false`。diff 只新增这三段，JSON 复验合法。
- **第一次 build 失败**：`docker compose up -d --build` 在 `FROM alpine:3.20` 处报
  `docker.1ms.run … 503 Service Unavailable`；直接 `docker pull` 又撞 `docker-0.unsee.tech … 429`。
  处理方式：**不动 daemon.json**（改它要重启 docker，会带走所有容器），改为从 `docker.m.daocloud.io`
  拉 `alpine:3.20` 与 `golang:1.26.10-alpine`，`docker tag` 回标准名，第二次 build 3m52s 成功。
  期间旧容器全程 `Up (healthy)`，服务零中断。
- 验证：容器 `running/healthy`；`/healthz` → `{"healthy":5,"realm_servable":{"cn":true,"global":true}}`；
  `/panel/` 200；`/v1/models` 200；`/panel/api/logs/export` 未鉴权 **401**（新路由存在且走鉴权）；
  6 项新配置经 `/panel/api/config` 回读全部生效；3 分钟日志 `WARN|ERROR` 0 条；内存 13.9MiB；
  真实对话 200 / 1.82s / 返回「收到」，`[budget] max_tokens 64 -> 8192` 抬额机制正常。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261110-1027 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或服务器 `git reset --hard d910a60` 后重建。
- 运维经验：**国内镜像源不稳时的标准解法**——`docker pull docker.m.daocloud.io/library/<name>:<tag>`
  再 `docker tag` 回标准名，比改 daemon.json 安全（不重启 docker、不影响别的容器）。2026-11-10 实测可用。

### 2026-11-10 10:30 跟入上游 9 个提交（额度窗口探针 / 号池分区 / 选号策略 / 运行日志落盘），零收窄

- 巡检：上次同步点 `24d0b61`（11-09 10:40 部署完），本次 `inspect.sh` 自动 ff `main` → **`592fb01`**
  （tag `v2026.11.9.1131`），`local` @ `d910a60`，工作区干净。新提交 **9 条、零 merge**，68 文件 +5969/−949。
- 收窄判定：**零收窄**。本地独有路由为空；上游新增两条面板路由 `GET /panel/api/logs/export`、
  `POST /panel/api/accounts/{uid}/scope`。基线随之上移 **65 / 27 → 67 / 27**（服务端 27、白名单 12 不变）。
- 回滚 tag：**`pre-sync-20261110-102404`**（= `d910a60`）。
- 搬入 9 条 `port:` 提交，**零冲突**：
  - 号池调度 3 条：`592fb01`（额度窗口探针 + 号池分区 + 代理订阅导入；`internal/pool` 新增
    `scope.go` / `strategy.go` / `window.go` / `egress.go`）、`18a6776`（选号策略可配 + 运行日志落盘导出 +
    上游劣化滑窗告警）、`bfdba51`（直连传输层失败记到出口，不再按轮转逐号记连败）
  - 续写与工具轮 3 条：`c2003af`（正文停在预告句就收尾时续写）、`1037397`（工具轮「说一句就停」试续一次、
    只采纳工具调用）、`44bc059`（工具调用缺函数名被丢弃时留 WARN）
  - 面板与上游 2 条：`c5ce29b`（账号导入支持多文件、选中先预览再写入）、`d78131b`（资料接口空昵称不再静默成功）
  - 诊断 1 条：`4bdbd60`（narration/toolonly 记录尾部片段与续写结果）
- 新增配置键（默认值即采纳值）：`logging.panel_log_enabled=true` / `panel_log_retention_days=7` /
  `panel_log_max_mb=50` / `request_archive_context=false`、`schedule.window_probe_enabled=true` /
  `makeup_cards_per_round=0`、`pool.selection_strategy="weighted"` / `separate_text_media=false`。
  **分区默认关、策略默认 weighted = 分区前的行为逐字不变**；探针只在「429 已登记重置时刻」到点发一次
  `Hi` / 16 token，刻意不做按账号×模型扇出的配额扫描。
- 校验：
  - `go build ./...` / `go vet ./...` 通过。
  - `go test ./...` **31 包全绿、0 FAIL**（panel 43.8s / server 26.4s / scheduler 23.5s / updater 12.0s）。
    11-09 那批在沙箱里挂掉的 52 + 4 条子进程用例这次全部通过——同一台机器、同一批代码，差别只在沙箱策略，
    已在 GUIDE §4 把这条说明改写为「先复跑再判断」。
  - 路由 67 / 27、白名单 12、`git status --porcelain` 空、`go.mod` module 路径未变。
  - `git grep misakano7545` 只剩 `go.mod` 的 module 路径。

### 2026-11-09 10:40 部署到 192.168.2.22（57 条上线）

- 服务器 `3bfdd2c → 68303fe`（`git pull --ff-only`，50 提交，无冲突）。首次 `git fetch` 撞
  `gnutls_handshake() failed`，重试即通（mihomo Up 6 天、`curl github` 200，属 GnuTLS 偶发抖动）。
- 镜像回滚点：**`workbuddy2api-panel-wb2api:pre-20261109-1038`**（= 旧 `cb87e90a60b0`）。
- `config.json` 三处调整（备份 `config.json.bak-20261109-1038`）：`restriction_hold_seconds` **300**（默认 1800
  会把 3 个号的池子在 2 个号中 11140 后整停 30 分钟）、`server.max_payload_bytes` 显式写 **67108864**、
  `thinking.default_effort` **max → high**。改完 diff 只动这三行，JSON 复验合法。
- 重建：`docker compose up -d --build` 1m27s → 容器 Recreated / Started → `running/healthy`。
- 验证：`/healthz` → `{"healthy":5,"realm_servable":{"cn":true,"global":true},"total":5}`；`/panel/` 200；
  `/v1/models` 200（0.24s）；真实对话 200（1.45s，返回「收到」）；近 5 分钟 `WARN|ERROR` **0 条**；
  内存 14MiB；面板 `/panel/api/config` 回读确认三处配置已生效。
- 新能力实证：日志打出 `[budget] max_tokens 64 -> 8192（effort=high 的输出预算下限……）`，
  请求记录行带 `effort=high`、`cache=99%`。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261109-1038 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或服务器 `git reset --hard 3bfdd2c` 后重建。

### 2026-11-09 10:25 跟入上游 57 个提交（长文续接 / 输出预算 / 号池自救 / 面板 reqlog 区分），零收窄

- 巡检：上次同步点 `dab1b08`（11-06 10:53），本次 `inspect.sh` 自动 ff `main` → **`24d0b61`**
  （最新 tag `v2026.11.9.827`），`local` @ `9386585`，工作区干净。新提交 **57 条**（48 单提交 + 9 merge），
  110 文件，+8968 / −328。
- 收窄判定：**零收窄**。路由集合双向差集为空（`comm -3` 无输出）、无删除文件、无新增写死
  `misakano7545` 的地址。面板路由 65 / 服务端路由 27 / `NormalizeAllowedModels` 12，与上游同值。
- 回滚 tag：**`pre-sync-20261109-101507`**（= `9386585`，`git reset --hard` 可整段退回）。
- 搬入 **48 条 `port:` 提交，零冲突**：
  - 长文续接与输出预算 8 条：`2b9b773`（输出预算下限）、`e54c6e0`（救援段继承下限）、`34a3ae6`（length 处续接）、
    `29db878`（闸门从「最多 3 段」改成累计上限）、`562d0d8`（思考吃光也续写）、`6e7fe62`（客户端 ≥32k 直接续接）、
    `84a48d9`（断流补截断终态）、`07f8ae0`（思考完直接收尾时救援，空回复不再 502）
  - 号池健康 3 条：`4830686`（11134 供应商过载不罚号、保会话粘性）、`f987bac`（11151 归请求级；
    Kimi/GLM 补 reasoning 镜像）、`4fb7cb4`（盲盒消费 + 10105 活跃会话自救）
  - 凭据与导入 5 条：`c7cc216`（新版桌面端 `$wbEncrypted` 自动解密）、`97d3f25`（回写只封读入时确实加密的字段）、
    `e36ad07`（覆盖凭据前先求证新凭据还活着）、`585ae7f` / `cd88450`（cockpit 导入兼容嵌套/驼峰/字典形态）
  - 面板与 reqlog 7 条：`6671b8d` / `efe64fd` / `b674f71`（`model_eff` 全链路区分降级前后模型）、
    `4f37ffa` / `69248a6` / `1b3361a` / `f6335ce`（控件尺寸、配置页错位、筛选偏好、余额筛选器绑定）、
    `e4e6f5c`（兜底 system 只写行为约定、不声明身份）
  - 加固 3 条：`b494426`（入站体上限 64MiB + 11140 风控连坐保护）、`c6f953a`（慢上传可见性 + 在途名额回归）、
    `81b806c`（成品直链只认产物域、不跟随重定向）
  - 性能 3 条：`4b0a3b4`（请求体只解析一次）、`fe51fd6`（去掉 RE2 折叠，省 ~20ms CPU/请求）、
    `89c9b7d`（流式按缓冲批量 flush）
  - 诊断与脚本 4 条：`b42712c`（`WB2API_PPROF`，默认关）、`478d2aa`（抓「声明工具却只说一句」样本，默认关）、
    `24d0b61`（`cache_audit.py`）、`7028676`（构建产物不入库）
  - 其余 5 条：`ffca1da` / `1df3b83` / `877324f`（默认档统一到 high）、`d165e6e`（只发 `user_id` 也派生会话键）、
    `771c887`（`<think:SUF>` 拆回 thinking 块）、`29d9879`（`/v1/search` 卡片改等价检索链接）、`7297824`（WARN body 200→512）、
    `f0ca4d3` / `fa5d614`（image_generation 积分闸与断连语义）、AutoBot 4 条、`df988aa`（README Windows 常驻）
- **9 个 merge 节点未单独搬**：逐条比对 `git diff <merge>^1 <merge>` 的文件清单后确认，48 条单提交已完整覆盖其内容
  ——搬完 `git diff main..HEAD` 的代码层**只剩 `Dockerfile` + `docker-compose.yml`**（= 11-06 刻意剥离的两条）。
  11-06 那次「merge 独有内容缺失」本次**没有复现**，但「pick 完跑全量测试」这条做法继续保留。
- 剥离：**无新增**。`6724698`（compose 默认 GHCR 上游镜像）、`fdcbdc7`（Dockerfile GOPROXY 官方源）继续不跟。
- 校验：
  - `go build ./...` / `go vet ./...` 通过。
  - `go test ./...`：**28 包 ok**；`internal/panel` 52 条、`internal/updater` 4 条失败，错误全是
    `fork/exec …: Access is denied`——沙箱禁止 fork `node.exe` 与临时编出的 `test.test.exe`，不是代码问题。
    **已用 worktree 对照上一 tag 证伪回归**：同步前该包 50 条失败 → 同步后 52 条，增量正是本次新增的 2 条 node 用例。
  - 绕过沙箱直验前端：`node --check internal/panel/app.js` 通过。
  - 路由 65 / 27、白名单 12、`git status --porcelain` 空、`go.mod` module 路径未变。
  - `git grep misakano7545` 仅命中 module 路径、import、`appRepository` / updater 默认仓、测试夹具（历史既有，非本次引入）。
- 文档修正：`SYNC-GUIDE.md` §4 清单里过期的 `63 / 19` → `65 / 27`、`222 个测试文件` → `282`，
  并补了「沙箱里跑不了的用例怎么判回归」的说明。
- **部署待办（本次未做）**：① 服务器 `data/config.json` 把 `restriction_hold_seconds` 从默认 1800 调到 **300**
  ——我们只有 3 个号，15 分钟内 2 个号中 11140 就全池停 30 分钟；② `thinking.default_effort` 显式写 **high**
  （上游实测 max 正文 1906 token vs high 3236）；③ 按老规矩先 `docker tag …:pre-<时间>` 再 `up -d --build`。
  → **已于 10:40 部署完成，见上一条**。

### 2026-11-06 10:53 跟入上游 38 个提交（视频 + MCP + 水印裁切），退役本地 updater 补丁

- 巡检：上次同步点 `abca6fc`（11-02 11:20），本次 `inspect.sh` 自动 ff `main` → **`dab1b08`**
  （上游最新 tag `v2026.11.5.2306`），`local` @ `5bca715`，工作区干净。新提交 40 条（无 merge），
  83 个代码文件，上游净增约 8400 行。
- 收窄判定：**零收窄**。路由集合差集实测——上游新增 10 条、**本地独有 0 条**：
  `POST/GET /mcp`、`POST /v1/videos`、`/v1/videos/generations`、`/v1/videos/tasks`、
  `GET /v1/videos/{task_id}`、`GET /v1/videos/{task_id}/content`、`POST /v1/images/strip-watermark`、
  `POST /panel/api/accounts/{uid}/group`、`POST /panel/api/request_logs/clear`。
  （`inspect.sh` 报的 65/27 vs 63/19 是含测试文件重复注册的出现次数，不是净增；已在 GUIDE §2 补口径说明。）
- 回滚 tag：**`pre-sync-20261106-105300`**（= `5bca715`，`git reset --hard pre-sync-20261106-105300` 可整段退回）。
- 搬入 **38 条 port 提交 + 1 条收尾**（`git cherry-pick -x` 逐条，重写为 `port:` 前缀，保留溯源行）：
  - 修复 25 条：`24b8f39`（默认档位误落 off 关思考）、`02b941e`（流式连接无法复用）、
    `5866d6f`（#149 成长任务 24 次列表查询撞 429）、`a8be846` / `66e5344`（客户端断开归类）、
    `b08e606`（心跳帧吞 Responses 事件）、`2af7de6`、`8d48ee5`（#150 代理全停回落直连）、
    `8f761c1` / `e65f786`（reqlog）、`6d534c5`（#155 幽灵账号）、`77d4762`、`526e959`、
    `6ddbaf8` / `f6c4a45`（企业版 / 签到判据）、`f595ed1` / `5169381`（水印裁切）、
    AutoBot 6 条（`9a122b6` / `edcfdf8` / `ac22925` / `d8cb1db` 等）
  - 新能力 9 条：`5fba8aa`（出视频端点 + MCP 端点，5 个工具）、`8a86156`（可选水印裁切，**默认关闭**）、
    `6df19e5`（OpenAI 资源形状 / `b64_json`）、`dab1b08`（托管 `image_generation` 工具）、
    `f75b91c`（国际版出片）、`e6dd088`（账号分组 + 事件日志清空）、`7be4c3b`（#147 保留积分按域）、
    `dd01a52`（tools 描述脱敏 + 轮询指纹跳过）、视频台账 4 条（`b119835` / `51d8173` / `fbb01f7` / `aa9d58d`）
  - 测试 2 条：`e5afc3f` / `d596fa7`；chore 2 条：`40d98f9`（删 404 上游仓）、`e1436d1`（AutoBot 停每日定时）
- **剥离 2 条**（判定见「已判定不跟」表）：`6724698`（compose 默认 GHCR 上游镜像）、
  `fdcbdc7`（Dockerfile GOPROXY 默认官方源）。
- **本地补丁退役**：`110d0e6`（`local_build` 字段修「本地构建误报有新版本」）被上游 `2bf4587`
  （`current_known` 字段，同逻辑但测试覆盖更全）取代。冲突时四个文件（`internal/updater/updater.go`、
  `updater_test.go`、`internal/panel/update_test.go`、`app.js`）整体取上游版；
  `git grep local_build/LocalBuild` 已零残留。**注意前端文案随之变成上游措辞**，
  原先那句「本地构建（未注入版本号）· 跳过版本检查」不再存在。
- 冲突处理共 2 处：
  1. `2bf4587`：4 个文件如上，取上游（theirs）。
  2. **merge 节点整合内容缺失**：`24b8f39` 走 PR 分支合并，其 `app.js` 侧 41 行
     （`CFG_MAP` 的 `thinking_default_effort` 条目、`loadConfig` 回填后与下拉 change 时调
     `refreshEffortDowngradeNote`、以及该函数本体）**只存在于 merge 节点**，`2bf4587` 单提交的树里没有。
     直接 pick 单提交后 `TestConfigFormMatchesCFGMap` 报「`thinking_default_effort` 在 CFG_MAP 里没有条目
     （保存时会被静默丢弃）」。收尾提交 `d799009` 按 `main` 的 `app.js` 补齐。
     **教训：上游有 merge 提交时，被合并分支的单提交树可能不含主线文件的最新状态，pick 后必须跑全量测试。**
- 校验：`go build ./...` / `go vet ./...` 通过；`go test ./...` **27 包全绿、0 FAIL**（含新包
  `internal/media`）；面板路由 **65** / 服务端路由 **27**（= 上游同值）；`NormalizeAllowedModels` 12；
  `git status --porcelain` 空；`go.mod` module 路径未变。
- **代码层残差**：`git diff main..local -- '*.go' '*.js' '*.html' 'go.mod' 'go.sum' '*.yml' '*.json'`
  只剩 `Dockerfile` + `docker-compose.yml` 两个文件——即上面刻意剥离的两条，
  **除这两条外与上游完全对齐**。其余全量残差均为本地独有文件
  （`.fork-sync.*`、`README.local.md`、`README.md` 顶部标注、`md/SYNC-*`、`sync-upstream.cmd.disabled`）。
- `misakano7545` 检查：命中仅 module 路径、import、测试夹具，以及 `cmd/server/main.go`
  与 `internal/updater/updater.go` 的默认 `appRepository`（上游默认值，历史既有，未本次引入）。
- 新端点的鉴权已核对：`POST /mcp`、三条 videos 路由全部走 `withAuth`，`GET /mcp` 直接 405，无未鉴权入口。
- 推送：`origin/local` `5bca715..3bfdd2c`（含 39 个 port 提交 + 1 个 local 日志提交）。

### 2026-11-06 11:07 部署到 192.168.2.22（38 提交 + 视频/MCP 上线）

- 服务器 `/home/appsrv/workbuddy2api-panel`：`5bca715 → 3bfdd2c`（`git fetch origin local` +
  `git merge --ff-only`，未走 bundle；mihomo 代理在位，GitHub 拉取一次成功）。
- 镜像回滚点：**`workbuddy2api-panel-wb2api:pre-20261106-1108`**（上一版 `:pre-20261102-1115` 仍在）。
- 重建：`docker compose up -d --build` → 容器 Recreated / Started，**`Up (healthy)`，`RestartCount=0`**。
- 部署前基线（对照用）：`/healthz` `{"healthy":4,...}`、`/panel/` 200、RestartCount 0、
  日志有 `WARN: [continue] 段无 finish 结束（疑似上游断流，按截断终态降级）` 一条。
- 部署后验证：
  - `/healthz` → `{"healthy":4,"realm_servable":{"cn":true,"global":false},"total":4}`；`/panel/` **200**；
    `WARN|ERROR` **0 条**；启动恢复 132 个用量桶 / 656 条积分流水 / 4 个账号全部在线。
  - 启动日志 **`[upstream] TLS 指纹复刻已启用（JA3 71dc8c533dd919ae9f4963224a4ba8fd / JA4 t13d0a1200_5d04281c6031_b76c5ee2507d）`**
    在；`夜猫子` 命中 **0**（删净）。
  - 真实流量：#001–#005 全 `200 / out=success`，**非 200 零条**（`src=192.168.2.127` 正常客户端）。
  - **新端点实测**：`POST /mcp` 无 key → **401**（鉴权包住）；带 key `initialize` 正常握手并返回
    `tools` capability + 中文 instructions；`tools/list` → `list_generation_models` / `generate_image` /
    `edit_image` / `generate_video` / `get_video_task` 五个工具；`GET /mcp` → **405**；
    `POST /v1/images/strip-watermark` → **403 `watermark_strip_disabled`**（默认关，符合设计）；
    `/v1/models` 里 `video_generation:true` **2 个**（视频模型已进目录）。
  - 版本：`/panel/api/update` → `{"current_version":"dev","current_known":false,
    "latest_version":"2026.11.5.2306",...}` —— **`current_known:false` 说明 `2bf4587` 生效**，
    dev 构建不再声称「发现新版本」，只报查到的最新 release。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261106-1108 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或代码侧 `git reset --hard pre-sync-20261106-105300` 后重建。
- 待观察：① 视频端点与 `generate_video` 会真实扣积分，注意 `data/credit-history.json` 消耗速率；
  ② `WARN: [continue] 段无 finish 结束` 这类日志在本轮 `b08e606` / `a8be846` / `66e5344` 之后
  是否消失（部署后 0 条，需更长时间观察）；③ 面板仍显示 `dev`，如需真实版本号在 22 的 `.env`
  写 `APP_VERSION=2026.11.6.1053` 再重建。

### 2026-11-02 11:20 补跟上 4 条（代理池 TLS 隧道修复）+ 二次部署

- 触发：上一轮同步完成后 6 分钟，上游又推 6 条（`8903487 → abca6fc`）。其中 `673a446` 直接修刚上线的
  代理池：SOCKS 分支下 https 请求**整条不经代理、从本机 IP 出网**，HTTP/HTTPS 代理下**指纹与头顺序全部失效**
  （代理池 Transport 克隆自 `upstream.New()` 时连直连的 `DialTLSContext` 一起继承）。属必须跟。
- 回滚 tag：**`pre-sync-20261102-111337`**（= `09fc5f8`）。
- 搬入 4 条（`f909de7` / `410398f` 两条 PR merge 内容分别等同 `673a446` / `76727b8`，不重复搬）：
  - `673a446` port: fix(proxypool): 经代理的 HTTPS 先建隧道再走指纹握手（#135）
  - `76727b8` port: fix(panel): 按域降级键命中与锁池表「已路由至」标注
  - `bbf2bb9` port: feat(autobot): 给 CI 的 Hermes 装上 humanize 技能
  - `abca6fc` port: fix(autobot): 分析阶段也带 GH_TOKEN
- 冲突 1 处：`bbf2bb9` 的 `.gitignore` —— 上游加 `!.github/autobot-skills/**/*.md`，我们本地有
  `!README.local.md` + `!md/SYNC-*.md`，**两边都留**。
- 校验：build / vet 通过；`go test ./...` 27 包全绿；`internal/proxypool` 含新增
  `tlsover_test.go`（173 行 TLS-over-proxy 用例）通过；代码层与上游差异仍是那 4 个文件的更新误报修复。
- 部署：`origin/local` `09fc5f8..575fc40` 推送；服务器 `git fetch` 首次无输出（GitHub 抖动），
  重跑即通（未用 bundle）；镜像回滚点 **`pre-20261102-1115`**；
  `docker compose up -d --build` → `Up (healthy)`，`RestartCount=0`，
  `/healthz` `{"healthy":2,...}`、`/panel/` 200、`WARN|ERROR` 0 条；
  curl 真实对话 `cn:fast-model` 返回 `content:"OK"`，近 5 分钟 3 条请求全 `out=success`、非 200 零条。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261102-1115 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或 `git reset --hard pre-sync-20261102-111337` 后重建。

### 2026-11-02 10:50 跟入上游 43 个提交，并改判 `96a33f1`（删夜猫子）跟入

- 巡检：上游新增 3 个 tag（`v2026.10.30.1049` / `v2026.10.31.845` / `v2026.11.1.905`），
  `inspect.sh` 自动 ff `main` → **`8903487`**（快进前落后 43 个提交）；`local` @ `4b5f304`，工作区干净。
- 回滚 tag：**`pre-sync-20261102-104803`**（= `4b5f304`，`git reset --hard pre-sync-20261102-104803` 可整段退回）。
- 搬入 **45 个 port 提交**（`cherry-pick -n` + 重写为 `port:` 前缀，保留 `(cherry picked from commit …)` 溯源）：
  - 上游 43 条里跟 43 条、跳过 0 条（原先圈定跳过的 `cbc8aaa` / `5caddab` 两条「文案收尾」在删掉夜猫子后
    反而成了必须补的收尾，一并跟入，见下）；
  - `96a33f1` 改判跟入（依据见本节末尾「改判实证」）；
  - 1 条本地收尾（`4c6ba8c`）：`autotask.go` 跳过逻辑的注释还挂着已删任务名，直接取上游版。
- 冲突处理（共 4 处，全部手解）：
  - `2d23068`：`cmd/server/main.go` 与 `internal/scheduler/scheduler.go` —— 上游删 `BlackcatDisabled` 又加
    `WebActivityDisabled`，此步**两个都留**（夜猫子当时还在）。
  - `96a33f1`：同两处反向 —— **取上游**：删 `BlackcatDisabled`，保留 `WebActivityDisabled`。
  - `b2df95d` 零冲突：发版条件由「`v*` 标签 或 workflow_dispatch」收紧为**只认 `v*` 标签**，
    与 AGENTS.md「工作流看到 v* 才创建 Release」一致，直接接受。
- 校验：`go build ./...` / `go vet ./...` 通过；`go test ./...` **27 包全绿、0 FAIL**；
  面板路由 **63** / 服务端路由 **19**（= 上游同值，随 `56bef12` + `2d23068` + `8903487` 增长，非收窄）；
  `NormalizeAllowedModels` 12；`autoActions` 条目 37→33（随 `96a33f1`）。
- 代码层残差：`git diff main..local -- '*.go' '*.js' '*.html' 'go.mod' 'go.sum'` 只剩 **4 个文件**
  （`internal/updater/{updater.go,updater_test.go}`、`internal/panel/{app.js,update_test.go}`），
  即我们自己的 `110d0e6` 修「发现新版本」误报那一条（`local_build`）。**除这一条外与上游完全对齐**，
  以后再同步的冲突面基本归零。
- 改判实证（推翻 10-30 的不跟理由）：
  - 生产 `config.json`：`blackcat_enabled=true`、`blackcat_hours=[23]`、`night_account_cap=0`，开关确实开着；
  - 但 `data/task-logs.json` 里 `black_cat` / `Model_chat_GLM5.2` / `Buddy_App_QQ` / `create_canvas`
    只在 **10-29** 出现，且 3 次全是 `status=skipped`（「该账号没有此任务」），10-30 之后零出现；
  - 排程 23:00 连续三夜（10-30 / 10-31 / 11-01）**零日志** → `BlackcatNeed` 恒 ≤0，夜猫子每夜只白打查询；
  - `data/credit-history.json` 中 `black_cat` / `night` / `夜猫子` **0 次**——从未产出积分；
  - 结论：「已启用」只说明开关开着，任务已从上游下架，代码是死重量；且夜猫子是「整任务都是真实模型对话」，
    深夜全池同 IP 齐做真实对话本身是最好认的机器人形状，删掉反而降低指纹风险。
- 推送与部署：`origin/local` `4b5f304..a6ae90b` 已推；生产已上线（见下一条 11:05 记录）。

### 2026-11-02 11:05 部署到 192.168.2.22（43 提交 + 删夜猫子上线）

- 服务器 `/home/appsrv/workbuddy2api-panel`：`4b5f304 → a6ae90b`（`git pull --ff-only`，本次 GitHub 拉取未失败，
  没走 bundle 通道）。
- 镜像回滚点：`workbuddy2api-panel-wb2api:pre-20261102-1101`（上一版 `:pre-20261030-1040` 仍在）。
- 重建：`docker compose up -d --build` → 容器 `workbuddy2api` Recreated / Started，`Up (healthy)`，**RestartCount=0**。
- 验证：
  - `/healthz` → `{"healthy":2,"realm_servable":{"cn":true,"global":false},"service":"workbuddy2api","total":2}`；`/panel/` HTTP 200。
  - 启动日志出现 **`[upstream] TLS 指纹复刻已启用（JA3 71dc8c533dd919ae9f4963224a4ba8fd / JA4 t13d0a1200_5d04281c6031_b76c5ee2507d）`**，
    即 JA3+JA4、头顺序、Connection 头这组对齐真正生效；`夜猫子已启用` 那行**已消失**，排程只剩签到 / 旅行 / 活跃 / 保活 / 成长 + 补领清扫。
  - `WARN|ERROR` **0 条**；运行 5 分钟内 **7 条请求全部 200、全 `out=success`**，非 200 零条。
  - 其中 `#004 | cn:fast-model | sync | 200 | tok=1 | total=1.9s | out=success` 是我们主动用 curl 打的一次真实对话，
    走的就是新的 TLS 指纹客户端，端到端通；其余 6 条是 `src=192.168.2.127` 的正常客户端流量。
  - 面板 `app.js`：`代理池` 命中 2、`请求上下文` 命中 2、`realm 级默认出口（issue #39）` 在；`夜猫子` / `blackcat` **命中 0**。
  - 数据恢复：44 个用量桶 / 333 条积分流水 / 3 个余额基线，未见异常。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261102-1101 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或服务器 `git reset --hard 4b5f304` 后重建。
- 注意：生产 `config.json` 里 `blackcat_enabled` / `blackcat_hours` / `night_account_cap` 三个键仍留着，
  JSON 未知名会被忽略，面板保存一次配置即自动清掉；不影响运行。

### 2026-10-30 10:48 修「发现新版本」误报并重新部署

- 症状：面板长期提示「发现新版本 v2026.10.29.2131」。线上 `/panel/api/update` 回
  `current_version=dev`、`update_available=true`、`can_install=false`。
- 根因两条：① `Dockerfile` 的 `ARG APP_VERSION=dev`，compose 没传 build arg，二进制 `appVersion=dev`；
  ② `updater.Check` 里 `UpdateAvailable = !currentOK || newest > current`，把「版本号解析失败」（dev）
  直接当成「一定比 release 旧」→ 上游每打一个 tag 就误报一次，而 dev 构建永远没有可比对的版本。
- 改法（提交 `110d0e6`，前缀 `local:`）：`Status` 增加 `local_build`；`Check` 里
  `UpdateAvailable = currentOK && newest > current`，解析失败只报查到的最新 release；
  `canInstallLocked` 复用新增的 `isTimestampedVersion()`；前端 `local_build` 显示
  「本地构建（未注入版本号）· 跳过版本检查」，toast 同步。新增
  `TestCheckLocalBuildDoesNotReportUpdate` + 前端断言。
- 校验：`go build` / `node --check` / `go test ./...` 全绿；线上复查
  `local_build=true`、`update_available=false`、`can_install=false`，面板文案已换。
- 部署：服务器 github 拉取连续失败（`GnuTLS recv error` / `curl 28` 超时）→ 改用
  `git bundle` + `scp` 走文件通道：本地 `git bundle create c39b589..local` →
  `scp /tmp/wb2api-110d0e6.bundle` → 服务器 `git fetch <bundle> local:sync-incoming` →
  `git merge --ff-only sync-incoming`，**以后再遇服务器拉不动可照这条走**。
- 镜像回滚点：`workbuddy2api-panel-wb2api:pre-20261030-1040`（上一版 `:pre-20261030-1029` 仍在）。
- 部署后状态：容器 `Up (healthy)`、`/panel/` 200、请求 7 条全 200、`WARN|ERROR` 0 条。
- ⚠️ 观察到账号数从 3 掉到 2：`auths/` 里 `892aa042`（zhipeng970218@gmail.com）的
  `.json` 与 `.json.bak` 在 **10:36** 一起消失（目录 mtime 记录），两个容器启动点之间；
  两次部署只重建镜像、不碰 `auths/`，`admin_audit.log` 因 `admin.enabled=false` 无记录，
  疑似面板上手动删除。需要该号时重新登录即可。

### 2026-10-30 10:13 跟进上游 9 个提交（`v2026.10.29.2131` 之后），跳过删除类 1 条

- 巡检：`main` 落后 14 个提交，`inspect.sh` 自动 ff `9232c89 → 5373578`（未产生提交）；
  `local` @ `eaf09e7`，工作区干净，上游可达（8 heads）。
- 回滚 tag：**`pre-sync-20261030-101335`**（= `eaf09e7`，`git reset --hard pre-sync-20261030-101335` 可整段退回）。
- 搬入（`cherry-pick -x -n` + 重写为 `port:` 前缀，保留 `(cherry picked from commit …)` 溯源，**9 条全部零冲突**）：
  - `8403247` port: fix: preserve routing policy and validate embedding responses ← `5ad7b35`
  - `69e697e` port: feat(panel): 账号池支持「国内版 / 国际版」分类切换与标签自适应布局修复 ← `6cdc6fb`
  - `2344e13` port: fix: isolate chat soft rate limits by model and normalize CN Kimi tools ← `e8eca81`
  - `ea7ee7c` port: test(panel): 账号池渲染桩补 accRealmFilter/lastAccountsList ← `4850b45`
  - `2ccfa0d` port: fix(embeddings): 6020/6021 改 429 + Retry-After，并与 chat 同口径带上等待时长 ← `6d595fa`
  - `d737c78` port: fix(upstream): Kimi 工具兼容只展开 $ref，去掉按工具名硬编码裁剪 ← `854e74c`
  - `bd2fd76` port: fix(server): 非流式「调用方断开」不再记成 502 upstream_parse，改记 499 ← `7d43b96`
  - `329e8d0` port: fix(server): 号都在途占满时等一个名额，不再直接 503（issue #117）← `9f70e00`
  - `211ad1c` port: fix(panel): 账号任务列表里没有的 code 不再白打上游（下架任务的空转）← `046b1fd`
- 跳过：`96a33f1`（删 4 个下架任务 + 夜猫子排程）、`5373578`（依赖上一条的纯注释）。
  3 个 PR merge（`a5e8e9c`/`22868bb`/`fd91f42`）内容分别等同 `5ad7b35`/`e8eca81`/`6cdc6fb`，不重复搬。
- 收窄判定：**零收窄**。`5ad7b35` 在降级链加的两道护栏（`allowedModel` / `hiddenModel`）拦的是
  「降级到白名单外或隐藏模型」，属修 bug；`e8eca81` 把普通 429 从整号冷却改为（账号+模型）冷却，
  是放宽不是收窄；`854e74c` 去掉 `mcp__rea__` / `mcp__tencent_docs__` 前缀裁剪同样是放宽。
- 校验：`go build ./...`、`go vet ./...` 通过；`go test ./...` **26 包全绿**（panel 31s / scheduler 22s / server 21s / updater 11s）；
  面板路由 **54** / 服务端路由 **17** / `NormalizeAllowedModels` **12** / `autoActions` 条目 **37**（= 同步前，未随 `96a33f1` 减少）；
  `git grep misakano7545` 仅命中 module 路径、import 与 `appRepository` / updater 仓库常量（后两者同步前既在，非本次引入）。
- 残留差异：`git diff main..local -- '*.go' '*.js' '*.html'` 恰好等于 `96a33f1` 的文件集
  （21 个代码文件，+565/−105），即「刻意保留的删除反面」，不多不少。
- 未推远端：`origin/local` 尚停在 `eaf09e7`，需要时 `git push origin local`。
- 待办（下次同步时一起做，避免在同步前弄脏工作区）：`.fork-sync-baseline` 是 **CRLF** 行尾，
  `inspect.sh` 第 6 段用 `read -r` 读出的 `path` / 正则各带一个 `\r`，三项计数全部输出 `0`（假 0）；
  本次靠手工 grep 核对（数值与基线一致）。修法二选一：`sed -i 's/\r$//' .fork-sync-baseline`，
  或让脚本在 `read` 后剥掉 `\r`（更耐造，别人用 Windows 编辑器改这文件不会再中招）。

### 2026-10-30 10:33 部署到 192.168.2.22（上游 9 提交上线）

- 服务器 `/home/appsrv/workbuddy2api-panel`：`eaf09e7 → 465960c`（`git pull --ff-only`，27 文件 +1162/−45，无冲突）。
- 镜像回滚点：`docker tag workbuddy2api-panel-wb2api:latest ...:pre-20261030-1029`（旧镜像 `09fc921` 保留）。
- 重建：`docker compose up -d --build` → 容器 `workbuddy2api` Recreated / Started，`Up (healthy)`。
- 验证：`/healthz` → `{"healthy":3,"realm_servable":{"cn":true,"global":true},"total":3}`；
  `/panel/` 200；`app.js` 中 `openRemarks` 命中 3（备注入口在）；近 5 分钟 `WARN|ERROR` **0 条**；请求日志 3 条全 200。
- 顺带实证「夜猫子」：启动日志打出「夜猫子已启用：[23] 点」，坐实 `96a33f1` 不能跟（见上表）。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261030-1029 workbuddy2api-panel-wb2api:latest`
  + `docker compose up -d --force-recreate`；或 `git reset --hard pre-sync-20261030-101335` 后重建。
- 服务器访问方式（记一笔，别再走密码）：本机密钥 `~/.ssh/id_wb_222`，`ssh -i ~/.ssh/id_wb_222 root@192.168.2.22`。
  `app` 账户无密钥、密码认证也不通。

### 2026-10-29 15:41 服务器仓库规范化：`origin` 改指本 fork，日常同步只剩 `git pull`

- 服务器 `/home/appsrv/workbuddy2api-panel` 原先 `origin` = **上游**（clone 时就留下的），
  我们的 fork 只能另起名 `fork`，每次同步得写 `git fetch fork local && git merge --ff-only fork/local`。
- 改为：`git remote rename origin upstream && git remote rename fork origin`。
  现在与本地仓库命名一致：`origin` = 本 fork，`upstream` = 上游；
  `local` 跟踪 `origin/local`，`main` 跟踪 `upstream/main`。
- 日常更新流程因此收敛为两条：
  ```bash
  git pull --ff-only          # 服务器：只同步代码/文档
  docker compose up -d --build   # 只有动到 Go / 前端 / Dockerfile 才需要
  ```
- 实测：`git pull --ff-only` 把 `2bdac00 → 6849152` 拉平（此前 GitHub TLS 抖动失败的补拉），
  容器仍 `Up (healthy)`；顺带 `git fetch upstream main:main` 把服务器的 `main` 也快进到 `9232c89`。
- 服务器 `main` 不参与部署，只作为上游镜像存在；部署永远由 `local` 构建。

### 2026-10-29 15:33 fork 的 `main` 快进到上游并推送

- 现象：fork 页面上 `main` 一直停在 `bb6d581`，看起来「上游没更新」。
- 实际：上游今天推了 6 个提交（`4d643b1` 07:13 → `9232c89` 14:16），其中 `a25192e`、`9232c89`
  是下午 14 点前后才进的；fork 的 `main` 只是本地镜像分支，**不会自动跟进**。
- 本地 `main` 在 15:17 已被巡检脚本快进到 `9232c89`，但**从没 push 过**，所以远端仍是 `bb6d581`。
- 本次：`git switch main && git merge --ff-only upstream/main && git push origin main`
  → `bb6d581..9232c89`（纯 ff，未产生提交）。
- 现状：`main` = `upstream/main` = `origin/main` = **9232c89**；`local` = `2bdac00`（内容等价，见上一条）。
- 提醒：fork 页面上 `main` 显示的日期是「最后一次推送时间」，不是上游最后一次提交时间——
  判断上游有没有更新要 `git fetch upstream` 后看 `upstream/main`，别看 fork 页面。

### 2026-10-29 15:26 推送 fork + 部署到 192.168.2.22

- 推送：`origin/local` `235269a → db41877`（含 2 个 port 提交、Dockerfile 修复、文档与日志）。
- 服务器仓库原先的坑：`/home/appsrv/workbuddy2api-panel` 的 `origin` 指的是**上游**仓库，
  且跑在 `main` @ bb6d581（4 小时前构建，没有本次两个修复）。新增远端 `fork` 指向本 fork 后切到 `local`。
- **Dockerfile 的 GOPROXY 三行此前只存在于服务器工作区**（`Dockerfile.orig.bak` 旁证），从未入库；
  README 4.2 却写着「已内置」。本次补提交 `f4c6d3e` 入库，并在服务器 `git checkout -- Dockerfile`
  丢掉那份未纳管的手改，避免下次 pull 冲突。
- 部署步骤（已写进 `README.local.md` §5「更新到服务器」）：
  `docker tag …:pre-20261029-1525`（旧镜像留作回滚点）→ `git fetch fork local && git merge --ff-only fork/local`
  → `docker compose up -d --build`。
- 结果：HEAD `db41877`，镜像重建完成，容器 `Up (healthy)`；
  `/healthz` → `{"healthy":2,"realm_servable":{"cn":true,"global":false},"total":2}`；
  `curl /panel/app.js | grep -c openRemarks` = 3（行内「备注」入口已上线）；
  日志无异常，恢复 6 个用量桶 / 29 条积分流水。
- 回滚：`docker tag workbuddy2api-panel-wb2api:pre-20261029-1525 workbuddy2api-panel-wb2api:latest` +
  `docker compose up -d --force-recreate`；或 `git checkout c605270 && docker compose up -d --build`。

### 2026-10-29 15:20 移植上游 2 个修复（updater exe 重试 / 账号池行内备注）

- 巡检：`upstream/main` @ 9232c89，`local` 领先 4 / 落后 2，工作区干净，上游可达（8 heads）。
- 回滚 tag：**`pre-sync-20261029-151858`**（= `86af9ac`，`git reset --hard pre-sync-20261029-151858` 可整段退回）。
- 搬入（`cherry-pick -n` + 重写提交信息，保留 `(cherry picked from commit …)` 溯源）：
  - `f43d867` port: fix(updater): 删刚跑过的 exe 要重试 ← `a25192e`
  - `156c618` port: fix(panel): 账号池每行补「备注」按钮 ← `9232c89`
- 收窄判定：**零收窄**。两提交只动 `internal/updater/{updater.go,integration_test.go,remove_test.go}` 与
  `internal/panel/{app.js,index.html,frontend_test.go}`，无 HandleFunc 增删、无白名单逻辑改动，hunk 原样保留。
- 校验：`go build ./...` 通过；`go test ./...` 26 个包全过（1m02s）；
  面板路由 54 / 服务端路由 17 / `NormalizeAllowedModels` 12（与上游同值）；
  `git grep misakano7545` 仅命中 module 路径与 import。
- 结果：`git diff upstream/main..local -- '*.go' '*.js' '*.html'` 为空 —— **代码层与上游完全对齐**；
  剩余差异 8 个文件全是本地独有（`.fork-sync.*`、`md/SYNC-*.md`、`README.local.md`、`README.md` 顶部标注、
  `.gitignore` 放行、`sync-upstream.cmd`）。
- 备注：cherry-pick 后 `local..upstream/main` 仍显示「落后 2」是正常的——搬的是内容不是 SHA，
  判"跟上了"要看上面的代码层 diff 是否为空，不看 rev-list 计数。
- 未推远端：`origin/local` 尚未包含这 2 个 port 提交，需要时 `git push origin local`。

### 2026-10-29 15:18 基线改指 main（不再用 upstream/main 比较）

- `BASE_REF` 由 `upstream/main` 改为 `main` —— 本仓库既有约定是 main 只做 ff 等于 upstream/main，
  没必要在比较时绕过它。
- `inspect.sh` 已支持「基线是本地镜像分支时自动快进」：本次实测 `main` bb6d581 -> 9232c89，未产生提交。
- 说明：`upstream/main` 是 remote-tracking 引用（fetch 自动生成），不是我们建的分支；本地分支始终只有 main / local。

### 2026-10-29 15:05 接入 fork-upstream-sync（首次基线）

- 基线：`local` @ 235269a / `upstream/main` @ bb6d581（分叉点 bb6d581，**local 领先 0 / 落后 2**）
- `local` 独有 2 个提交，全是文档与脚本：
  - `802e532` chore: 增加 sync-upstream.cmd（拉上游 main 并 rebase local）
  - `235269a` docs: 增加 README.local.md（分支模型/构建/部署/排程/踩坑）
- 能力基线：面板路由 54 / 服务端路由 17 / `NormalizeAllowedModels` 在
- 基线 tag：`base-20261029`
- 备注：`sync-upstream.cmd` 的 rebase 策略已弃用（`local` 已推远端，rebase 需 force push），
  后续同步改用 `cherry-pick -x`
