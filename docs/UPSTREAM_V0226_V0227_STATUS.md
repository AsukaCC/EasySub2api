# v0.2.26 与 v0.2.27 适配清单

适配基线为 EasySub2api `5d1fcccab`，对照上游 `v0.2.25..v0.2.27`。每个发布条目单独列出，包括上游在行为变化中重复说明的条目。「已接入」表示本地代码已有对应入口。「待适配或核验」表示尚未确认本地行为覆盖该条目。

## v0.2.26

[上游发布说明](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.26)

| 序号 | 发布条目 | 本地进度 |
| --- | --- | --- |
| 1 | Codex：同步 v0.172.0 内置基础提示词，补齐 GPT-5.6 / 6.0 模板 | 已接入 |
| 2 | Codex 账号：支持声明哪些模型可接收图片输入 | 待适配或核验 |
| 3 | Kimi：支持 K3.1 Pro 路由、Codex 推理强度，并内置参考定价 | 部分接入（路由、思考历史和定价，Codex 强度待核验） |
| 4 | 渠道：新增「向用户显示实际响应模型」开关（默认关闭），开启后用户使用记录展示最终响应模型 | 待适配或核验 |
| 5 | OpenAI API Key 账号：可通过账号额外配置 `openai_chat_reasoning_content`，在原生 Chat Completions 上输出 `reasoning_content` | 已接入 |
| 6 | Antigravity：新增 `gateway.antigravity_gemini_omit_include_thoughts` 配置，由上游决定是否返回 Gemini 思考摘要 | 待适配或核验 |
| 7 | 代理列表：显示出口 IP 与最后检测时间；账号弹窗的代理下拉框右侧显示账号数，并在打开弹窗时刷新 | 待适配或核验 |
| 8 | 账号管理：今日统计与用量趋势展示上游错误次数；显示 Antigravity 本地用量统计 | 待适配或核验 |
| 9 | 管理后台使用记录：新增可切换的用户名列，导出同步包含 | 已接入 |
| 10 | 风控中心：生图被上游安全系统拒绝的请求纳入风控中心（仅留证，不拉黑、不计入自动封禁、不发邮件） | 待适配或核验 |
| 11 | 长会话 / 大请求的内存分配与持有减少 | 部分接入（OpenCode 会话提示减少请求体持有） |
| 12 | Antigravity：QUOTA_EXHAUSTED 429 立即冷却并切换账号，不再在同一耗尽账号上退避重试 | 已接入 |
| 13 | 智谱平台过载 429 改用秒级短冷却 | 已接入 |
| 14 | 上游传输不可达故障后更快恢复调度 | 待适配或核验 |
| 15 | Sol / Terra 工具请求在仅支持 Chat 的账号上自动 failover | 待适配或核验 |
| 16 | Anthropic 桥接下 DeepSeek 默认推理强度设为 high | 待适配或核验 |
| 17 | OpenCode 上游 User-Agent 版本更新至 1.19.6，支持 `OPENCODE_USER_AGENT_VERSION` 环境变量覆盖 | 已接入 |
| 18 | Anthropic 账号经 Chat Completions / Responses 访问时输出 reasoning_tokens（计费不变） | 已接入 |
| 19 | 异步内容审核队列改为按需分配 | 待适配或核验 |
| 20 | 运维请求错误详情显示请求者 | 待适配或核验 |
| 21 | Antigravity 配额利用率保留小数精度；账号配额档位变化时自动重新拉取 Gemini 用量 | 部分接入（用量精度；档位变化刷新待适配） |
| 22 | Command Code 模型目录补齐图片能力 | 待适配或核验 |
| 23 | 帮助提示框在移动端和滚动后保持在视口内且位置对齐；长配额标签不再与进度条重叠；MCP 授权下拉框跟随主题 | 部分接入（帮助框定位） |
| 24 | 修复 AI Studio 历史 tool_calls 缺少 Gemini thought_signature 导致请求失败的问题 | 已接入 |
| 25 | 修复无 index 的并行 tool_calls 在流式转换中被合并为同一项的问题 | 已接入 |
| 26 | 修复紧跟 tool_call 之后的 assistant 文本消息未合并的问题 | 已接入 |
| 27 | 修复 Responses 输入中 JSON 对象格式的 arguments 无法解析的问题 | 已接入 |
| 28 | 修复流式 delta 中被拆分的工具名未能还原的问题 | 待适配或核验 |
| 29 | 修复 Anthropic URL 图片源在协议转换中丢失、且未进入内容审核的问题 | 已接入 |
| 30 | 修复 Claude 经 Chat Completions / Responses 桥接时用量未采样的问题 | 待适配或核验 |
| 31 | 修复原生 Anthropic 流丢失 message_start 已上报 output_tokens 的问题 | 待适配或核验 |
| 32 | 修复 Gemini 流在空 metadata 后丢失用量的问题 | 已接入 |
| 33 | 修复 SSE keepalive 字节在 failover 多次尝试间统计不准的问题 | 待适配或核验 |
| 34 | 修复长时间转发后覆盖粘性会话重绑定结果的问题 | 待适配或核验 |
| 35 | 修复 Antigravity 最终重试的 reset 时间未用于模型冷却的问题 | 已接入 |
| 36 | 修复 Antigravity 分组 mcp_xml_inject 在 Claude 转换中未生效的问题 | 待适配或核验 |
| 37 | 修复 Antigravity 并行工具结果被提示信息打断不连续的问题 | 已接入 |
| 38 | 修复 Antigravity 无版本号的系统身份开头未被识别的问题 | 待适配或核验 |
| 39 | 修复 Gemini CLI（js-genai < 1.32）收到 SSE 注释 keepalive 报错的问题 | 已接入 |
| 40 | 修复独立的终端上下文未规范化的问题 | 待适配或核验 |
| 41 | 修复 compact 失败事件缺少模型字段的问题 | 待适配或核验 |
| 42 | 修复 OpenCode 会话提示可能生成非法 JSON 的问题 | 已接入 |
| 43 | 修复第三方首次登录建号表单按全局邮箱验证开关隐藏验证码的问题 | 已接入 |
| 44 | Chat→Responses 流因 length 截断时，改以 `response.incomplete` 收尾（此前为 `response.completed`） | 已接入 |
| 45 | Antigravity：全池配额耗尽时返回 503/502，原 429 响应体透传规则对该场景不再生效 | 待适配或核验 |
| 46 | 原生 Anthropic 流中断时，message_start 已上报的 output_tokens 计入用量与计费 | 待适配或核验 |
| 47 | Kimi：`k3.1-pro` 裸模型 ID 由 $0 改为按官方参考价计费 | 已接入 |

## v0.2.27

[上游发布说明](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.27)

| 序号 | 发布条目 | 本地进度 |
| --- | --- | --- |
| 1 | 风控：内容审计支持配置排除账户，命中排除账户的请求豁免内容审计，同时优化同步前置拦截性能 | 待适配或核验 |
| 2 | 分组：Codex 模型清单新增"保留上游隐藏的自动模式"开关（默认关闭），开启后 codex-auto-review 等上游隐藏模式原样下发 | 待适配或核验 |
| 3 | OpenAI：API Key 账号可通过 openai_chat_session_id 在 Chat Completions 上游发送按 API Key 隔离的 X-Session-ID，便于 vllm-router 等自建路由保持会话粘性 | 已接入 |
| 4 | 账号：所有支持账号级自动停调阈值的平台（Kimi / 智谱 GLM / MiniMax / OpenCode Go / Command Code 等）均可在创建与编辑弹窗中配置该阈值 | 待适配或核验 |
| 5 | 网关：429/503 限流与号池冷却错误返回 Retry-After，新增配置 gateway.retry_after_max_seconds（默认 300 秒）限制最大值 | 已接入 |
| 6 | OpenAI 上游 HTTP/2 连接在向客户端输出任何内容前被重置时，同账号自动重试一次，避免整批请求 502 或无谓切号 | 待适配或核验 |
| 7 | 调度缓存刷新时跳过内容未变化的账号，降低多实例共享 Redis 时的写入与复制流量 | 待适配或核验 |
| 8 | Antigravity：会话中途的 system 消息保留在原位置，提升 Gemini 隐式前缀缓存命中率 | 已接入 |
| 9 | Codex：/models 目录 ETag 与 codex.response.metadata 保持一致，避免每轮重新下载模型目录 | 待适配或核验 |
| 10 | OpenAI 手动重置额度时优先消耗最早到期的重置卡 | 已接入 |
| 11 | WebSocket HTTP 桥接回放历史设置上限，避免历史无限增长 | 待适配或核验 |
| 12 | 管理端联网搜索测试失败时显示具体原因 | 已接入 |
| 13 | Docker Compose 支持透传 Antigravity 转发地址与 429 冷却时间环境变量 | 已接入 |
| 14 | 修复 Responses 转 Anthropic 时 high 及以上推理强度因 max_tokens 不大于 thinking 预算而被拒的问题 | 已接入 |
| 15 | 修复 Tavily 联网搜索鉴权方式错误（改用 Bearer 头） | 已接入 |
| 16 | 修复 Codex browser_tabs 等无 call_id 的 agent 上下文被 400 拒绝的问题 | 已有本地兼容 |
| 17 | 修复 Codex WS 上游 input 为字符串时被拒（"Input must be a list"）的问题 | 已接入 |
| 18 | 修复客户端可见的 failed 事件中泄露安全审查详情的问题（覆盖 HTTP/SSE/WS 各路径） | 已接入 |
| 19 | 修复 alpha search 在 API Key 上游返回 400 时不切号的问题 | 待适配或核验 |
| 20 | 修复 Gemini Vertex 工具参数携带不支持的 Schema 字段导致请求失败的问题 | 已接入 |
| 21 | 修复 Antigravity 渠道定价同步遗漏映射后的 Gemini 模型 | 已接入 |
| 22 | 修复 Antigravity 账号通过 refresh token 导入时丢失原有选项的问题 | 待适配或核验 |
| 23 | 修复 Grok 账号订阅等级在调度元数据投影中丢失的问题 | 已接入 |
| 24 | 修复管理端用量导出 Excel 中图片费用明细不是数值的问题 | 已接入 |
| 25 | 修复前端用量展示可能串到其他请求数据的问题 | 部分接入（用户统计与错误列表已隔离，管理端其余查询待核验） |
| 26 | 修复生成的 Codex config.toml 含已被上游移除的配置项导致报错的问题 | 已接入 |
| 27 | 计费：Gemini 4 Argon / Carbon 调整为正式价，输入、输出、缓存读取单价均翻倍（输入 $2→$4/M，输出 $10→$20/M） | 已接入 |
| 28 | 风控：配置任一排除账户后，审计范围内请求的内容审计推迟到选号之后执行；被拦截的请求已占用的 RPM、预占额度与并发槽位不会回滚 | 待适配或核验 |
| 29 | 网关：OpenAI 上游出字前连接重置会同账号重试一次，若首次请求已被上游接收，上游侧可能重复计费 | 待适配或核验 |
| 30 | Responses 转 Anthropic：未指定 max_output_tokens 且启用 thinking 时，max_tokens 会被自动抬高到 budget+1000 | 已接入 |
| 31 | Codex 配置模板：生成的 config.toml 中沙箱联网改为 [sandbox_workspace_write] network_access = true | 已接入 |
| 32 | 分组开启"保留上游隐藏的自动模式"后，Codex 自动审查等模式的流量会按对应模型正常计费 | 待适配或核验 |
| 33 | Antigravity：system 消息保持原位后缓存读取（cache_read）token 占比会上升，计费构成随之变化 | 已接入（实际缓存比例取决于上游） |
