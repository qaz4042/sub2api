# 运维提示

## 兼容上游模型接入

适用于把 OpenAI 兼容上游接入 Sub2API，再通过现有平台 Key 在 Codex 中选用模型。新增模型优先复用上游账号、分组和渠道配置。

```mermaid
flowchart TD
    A[确认模型 ID、凭证类型、接口及能力] --> B[从目标主机测试直连上游]
    B --> C[配置上游账号、精确模型映射和协议]
    C --> D{复用现有 Key 和分组？}
    D -->|是| E[核对分组白名单、渠道定价和旧账号候选范围]
    D -->|否| F[通过专属分组发放平台 Key]
    E --> G[验证模型列表和 Codex 元数据]
    F --> G
    G --> H[实测流式回复、所需能力、账号路由和扣费]
    H --> I{新旧模型均通过？}
    I -->|通过| J[记录验收结果与回滚项]
    I -->|失败| K[按故障环节修正，必要时恢复原配置]
    K --> G
```

### 配置与验收

| 环节 | 操作与验证 |
| --- | --- |
| 上游 | 核对模型 ID、Base URL、凭证类型、套餐用途与到期时间。用目标主机直连所需接口。若启用了上游域名白名单，按需放行对应域名。 |
| 路由 | 账号模型映射明确列出可接收的模型。混合分组须检查旧 OAuth 账号的空映射是否也会接受新模型。保留现有映射语义，先约束候选账号，再开放新模型。 |
| 权限与计费 | 检查分组 `model_allowlist`。渠道启用 `restrict_models` 时，为新模型添加当前平台对应的价格条目。确认费率来源、币种、每 Token 存储单位和分组倍率，并检查公开分组已有 Key 的可见范围。 |
| Codex 菜单 | 用实际平台 Key 检查 `/models?client_version=<版本>`。如果客户端加载了本地 `model_catalog_json`，同步更新对应条目的 `supported_reasoning_levels` 和 `input_modalities`。 |
| 请求与账单 | 用同一把 Key 各跑一次新旧模型的 `/responses` 流式请求。按需求补跑工具调用和附图识别。查用量记录中的模型、账号、推理档位和实际扣费。 |

### Codex App 模型缺失或调用失败

先确认用户操作的是 Codex App 的模型下拉框。CC Switch 的导入弹窗只决定供应商配置写到哪个客户端。排查时用用户当前的网关地址、Key 和分组，同时检查目录和一条真实请求。

```mermaid
flowchart TD
    A["模型缺失或选中后报错"] --> B{"网关 Codex 目录有目标模型？"}
    B -->|无| C["查上游凭证、账号调度、模型映射与分组白名单"]
    B -->|有| D{"重启后的 App 菜单能选中？"}
    D -->|否| E["对照桌面 model/list 和内置目录，检查实际加载的配置"]
    E --> F["备份配置，明确指定网关目录，完全退出后重开"]
    F --> D
    D -->|能| G{"App 实际请求成功？"}
    G -->|失败| H["按请求 ID 查上游错误，对比短请求与完整请求"]
    H --> G
    G -->|成功| I["记录菜单、回复、命中账号和回滚入口"]
```

- **目录缺模型。** 用当前 Key 同查 `/v1/models` 和 `/v1/models?format=codex`。MiMo 曾留在分组白名单和旧目录里，但上游密钥失效且账号不可调度。先恢复有效凭证和调度，再重查网关目录。
- **网关有模型，App 菜单缺失。** DeepSeek 和 Gemini 曾已出现在网关目录及本机缓存中，桌面菜单仍展示内置目录。若确认命中内置目录，可将完整网关目录保存成独立 JSON，在 `~/.codex/config.toml` 顶层配置 `model_catalog_json`，然后按 `⌘Q` 完全退出并重开。快照会覆盖客户端默认目录。网关模型增删后需同步快照，回滚时恢复修改前备份。
- **短请求通过，App 请求报错。** Gemini Flash Lite 的纯文本请求成功，携带 Google 搜索工具时触发上游 `429`。禁用 `web_search` 后完整请求通过。若网关仍处于冷却，先确认普通请求已恢复，再清理对应账号的本地冷却。若在用户级配置里禁用搜索，影响该配置下的其他会话。
- **一次验收到底。** 同一把 Key 核对网关目录和桌面 `model/list`，再在重启后的 App 新建本地对话，实际选中模型并发送一条消息。CLI、短请求和独立启动的桌面服务测试各自只能验证一部分。用户界面尚未确认时，明确写出待验收项。

### MiMo V2.6 实例

- Flash 和 Pro 共用一个 MiMo 上游账号，分别配置精确模型映射。Codex 请求走 `/responses`，账号使用 `force_chat_completions` 由网关转换。流式文本、Shell 工具调用和附图识别均已验证。
- 本机目录向两款模型开放 `None` 和 `High`。小米将各非 `none` 档统一视为开启推理。当前转换链路实测 `None` 也可能产生推理输出，菜单描述沿用上游默认行为。两款模型的 `input_modalities` 均包含 `text`、`image`，图片按输入 Token 计费。 [MiMo Responses 接口](https://mimo.mi.com/docs/en-US/api/chat/responses) · [图片理解](https://mimo.mi.com/docs/en-US/quick-start/usage-guide/multimodal-understanding/image-understanding)
- 「标准计费」示例采用小米海外实时 API 美元价和 `1.0×` 分组倍率，上游 TokenPlan Credits 按套餐结算。复用该方案时以接入当日官方价格和目标分组配置为准。 [MiMo 价格](https://mimo.mi.com/platform/docs/en-US/pricing)

### 可复制任务模板

```text
按《运维提示 → 兼容上游模型接入》完成本次配置并实测。
目标实例和分组：<主机或环境> / <分组>，<复用现有 Key 或仅指定用户可用>
上游：<供应商> / <Base URL> / <模型 ID> / <凭证引用和类型>
能力：流式文本，<推理档位、工具调用、图片输入按需填写>，<是否更新本机 Codex 目录>
计费：<采用的价表、币种、分组倍率>
保留修改前的配置。确认实际平台 Key 可发现并调用新模型，原有模型回归通过。
反馈模型菜单、实际命中账号、用量扣费和回滚入口。凭证通过现有安全渠道提供。
```

## Nginx 反代

Nginx 反代 Sub2API 或 CRS，并配合 Codex CLI 使用时，需要在 `http` 块启用：

```nginx
underscores_in_headers on;
```

Nginx 默认可能丢弃 `session_id` 等含下划线的请求头，导致粘性会话异常。

## URL 与响应头安全

如果关闭 URL allowlist 或响应头过滤，需要在网络层补足限制：

- 限制允许访问的上游域名和 IP。
- 阻断私网、回环、链路本地地址。
- 生产环境强制 HTTPS/TLS 出站。
- 在代理层剥离敏感上游响应头。

允许 HTTP URL 仅建议用于本地开发或可信内网测试，不建议用于生产环境。

## 日志与升级

systemd 部署查看日志：

```bash
sudo journalctl -u sub2api -f
```

Docker Compose 部署查看日志：

```bash
docker compose logs -f sub2api
```

Docker Compose 升级：

```bash
docker compose pull
docker compose up -d
```
