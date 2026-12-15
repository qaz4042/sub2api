# API 数据处理说明

## 请求内容与上游服务

本站为所选模型转发 API 请求，并向调用方返回模型响应。请求可能包含提示词、代码、附件及工具调用数据。实际处理方随所用模型和渠道而定，包括 OpenAI、Anthropic、Google 或 DeepSeek。上游的留存、训练用途和有状态功能适用实际接入渠道的条款及账户设置。 [OpenAI](https://developers.openai.com/api/docs/guides/your-data) · [Anthropic](https://platform.claude.com/docs/en/manage-claude/api-and-data-retention) · [Google](https://ai.google.dev/gemini-api/terms) · [DeepSeek](https://cdn.deepseek.com/policies/en-US/deepseek-privacy-policy.html)

## 本站的用量与故障记录

本站为计费、运行监控和故障排查记录必要的调用信息，例如账户与请求编号、模型、Token 用量、费用、耗时、状态码及客户端 IP。为诊断失败调用，运维日志可能保留错误描述，以及经脱敏和截断的错误正文或上游错误响应摘要。这些记录仍可能包含上游错误引用的请求内容片段。

启用内容安全或滥用防控功能时，相关检测和处置记录可能包含内容片段或上游拒绝详情。用户主动提交给客服的资料用于处理相应请求。

## 隐私咨询

如需确认某个接口、模型或渠道的留存范围，或提出数据相关请求，请通过本站提供的客服入口联系运营方。排查时可提供请求编号，避免发送 API Key 或请求正文。
