# AGENTS.md

- 中文沟通，简洁清晰；设计简洁陈列。
- 设计实现取“较小闭环、较佳实践”；按风险做最小充分测试。
- 未明确要求不部署。
- 保持上游核心可更新；通用修复、兼容及安全稳定改进独立提交，优先回馈上游。
- 私有能力在独立 feature 内闭环，以最小 contract、registry、slot、provider 或 middleware 单点接入；
  不复制核心、散落私有判断或修改历史 migration。
- 公共代码仅留接入点；提交保持单一意图；冲突优先上游核心与安全修复。
- 品牌与日常上游合并遵循 [品牌约定](docs/品牌约定.md)；对外名称读取站点配置，不全仓替换上游标识。
- my4g 的 Codex App「生成提交信息」依赖 `gpt-6-luna`。调整「标准计费」分组或渠道时保留该模型，按 [my4g 部署说明](deploy/private/my4g-deployment.md#codex-app-生成提交信息) 验证。
