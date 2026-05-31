
# Product Requirements Document (PRD)

## 项目名称
Agent Rules Pack

一个用于管理、组合、生成和更新 AGENTS.md 的可复用片段管理工具。

## 1. 背景与问题定义
随着 Claude Code、Codex CLI、Cursor、Cline、Aider 等 AI Coding Agent 的普及，越来越多项目开始维护 AGENTS.md。
核心问题：重复维护、技术栈组合复杂、上下文浪费、更新困难。

## 2. 产品目标
- 将 AGENTS.md 拆分为可复用模块
- 在项目中按需组合
- 安全更新已有 AGENTS.md
- 复用团队最佳实践
- 避免重复维护

## 3. 用户画像
- AI Coding Agent 重度用户
- 平台工程师
- 独立开发者

## 4. 用户故事
- agent-rules-pack init python docker
- agent-rules-pack add testing
- agent-rules-pack update
- 维护共享 Snippet

## 5. 产品范围
In Scope:
- Snippet 管理
- AGENTS.md 生成
- AGENTS.md 更新
- 本地 Snippet 库

Out of Scope:
- Web UI
- SaaS 服务
- 云同步

## 6. 产品设计原则
- 模块化
- 最小上下文
- 安全更新
- 离线优先

## 7. 信息架构
$XDG_DATA_HOME/agent-rules-pack/snippets/
Fallback: ~/.local/share/agent-rules-pack/snippets/
repo/.agents.yml
repo/AGENTS.md

## 8. Snippet 模型
Metadata:
name, description, version, tags, dependencies

## 9. AGENTS.md 生成策略
使用 managed block:
<!-- agent-rules-pack:start -->
<!-- agent-rules-pack:end -->

## 10. 更新机制
仅更新 managed block，保留用户内容。

## 11. CLI 设计
agent-rules-pack init
agent-rules-pack add
agent-rules-pack remove
agent-rules-pack update
agent-rules-pack list
agent-rules-pack show
agent-rules-pack search

## 12. 项目配置
.agents.yml

## 13. 错误处理
提供建议和安全提示。

## 14. 非功能需求
- Single Binary
- Linux/macOS/Windows
- 无运行时依赖

## 15. 技术架构
推荐 Go + Cobra + Viper

## 16. MVP
- init/add/remove/update/list/show
- 本地 Snippet 管理
- Managed Block

## 17. V2
- Registry
- Git Source
- Auto Detect
- 多目标输出

## 18. 成功指标
- 5分钟内生成首个 AGENTS.md
- 减少 80% 重复编辑
- AGENTS.md 长度降低 50%+
