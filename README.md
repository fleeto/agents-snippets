# Agent Rules Pack / agent-rules-pack

Agent Rules Pack is a small Go command-line tool for composing `AGENTS.md` from reusable snippets. It keeps generated content inside a managed block, so project-specific notes outside that block stay untouched.

Agent Rules Pack 是一个用 Go 编写的小型命令行工具，用可复用片段组合生成 `AGENTS.md`。它只管理指定的 managed block，因此 block 外的项目手写内容会被保留。

The CLI uses Cobra for commands and Viper for project configuration.

命令行部分使用 Cobra，项目配置读取使用 Viper。

## Features / 功能

- Generate `AGENTS.md` from reusable snippets.
- Update only the managed block between `<!-- agent-rules-pack:start -->` and `<!-- agent-rules-pack:end -->`.
- Manage project snippets with `.agents.yml`.
- Work offline as a single binary.
- Include ready-to-use snippets for `git`, `docker`, `golang`, and `python`.
- Keep reusable snippet source files in `snippets/`.

- 基于可复用片段生成 `AGENTS.md`。
- 只更新 `<!-- agent-rules-pack:start -->` 到 `<!-- agent-rules-pack:end -->` 之间的内容。
- 使用 `.agents.yml` 管理项目启用的片段。
- 离线优先，单二进制运行。
- 内置 `git`、`docker`、`golang`、`python` 片段。
- 在 `snippets/` 目录保留可复用片段源文件。

## Install / 安装

```bash
go build -o agent-rules-pack .
```

Move the binary into a directory on your `PATH` if you want to use it globally.

如果需要全局使用，可将生成的 `agent-rules-pack` 二进制移动到 `PATH` 中的目录。

## Usage / 使用

```bash
agent-rules-pack init git docker golang
agent-rules-pack add python
agent-rules-pack remove docker
agent-rules-pack update
agent-rules-pack list
agent-rules-pack show git
agent-rules-pack search go
```

`agent-rules-pack init` creates `.agents.yml` and `AGENTS.md`. If no snippet is provided, it starts with `git`.

`agent-rules-pack init` 会创建 `.agents.yml` 和 `AGENTS.md`。如果未指定片段，默认启用 `git`。

## Project Config / 项目配置

```yaml
snippets:
  - git
  - docker
  - golang
  - python
```

Run `agent-rules-pack update` after editing `.agents.yml`.

修改 `.agents.yml` 后运行 `agent-rules-pack update`。

## Managed Block / 托管区块

Agent Rules Pack writes generated content into:

Agent Rules Pack 会把生成内容写入：

```markdown
<!-- agent-rules-pack:start -->
...
<!-- agent-rules-pack:end -->
```

Content before or after the block is preserved during updates.

更新时会保留该区块之前和之后的内容。

## Local Snippets / 本地片段

In addition to built-in snippets, `agent-rules-pack` can read local snippets from:

除内置片段外，`agent-rules-pack` 也会读取本地片段：

```text
$XDG_DATA_HOME/agent-rules-pack/snippets/<name>.md
```

If `XDG_DATA_HOME` is not set, the fallback path is:

如果未设置 `XDG_DATA_HOME`，回退路径为：

```text
~/.local/share/agent-rules-pack/snippets/<name>.md
```

For example, create `~/.local/share/agent-rules-pack/snippets/testing.md`, then run:

例如创建 `~/.local/share/agent-rules-pack/snippets/testing.md` 后运行：

```bash
agent-rules-pack add testing
```

Local snippets may include YAML front matter:

本地片段可以包含 YAML front matter：

```markdown
---
name: testing
description: Test workflow guidance.
version: 0.1.0
tags:
  - testing
dependencies: []
---
## Testing

- Run the focused test first.
```

Built-in snippet source files are available in `snippets/git.md`, `snippets/docker.md`, `snippets/golang.md`, and `snippets/python.md`.

内置片段源文件位于 `snippets/git.md`、`snippets/docker.md`、`snippets/golang.md` 和 `snippets/python.md`。

## Development / 开发

```bash
go test ./...
go build -o agent-rules-pack .
```

## Roadmap / 路线图

- Registry support / 片段仓库支持
- Git source support / Git 来源支持
- Auto detection / 自动检测项目技术栈
- Multi-target output / 多目标输出

## License / 许可证

MIT
