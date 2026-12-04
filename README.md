# go-chat-cli

最小化的 OpenAI 兼容 API 命令行聊天工具。用 Go 标准库实现，零第三方依赖。

## 特性

- 🚀 单文件，零依赖，`go run .` 即跑
- 💬 多轮对话历史（内存）
- ⚡️ 流式输出（SSE）
- 🔌 兼容所有 OpenAI 协议的端点（OpenAI / 豆包 / DeepSeek / 通义 / Ollama）
- 🛠 支持 `/reset` 清空对话、`/exit` 退出
- 🧯 流式接口返回错误时明确提示，不静默空响应
- 📜 非交互模式：`--prompt` 或管道传入问题，stdout 只输出回答，可直接进脚本与 CI

## 快速开始

```bash
# 1. 设置 API Key（以豆包为例）
export OPENAI_API_KEY="你的key"
export OPENAI_BASE_URL="https://ark.cn-beijing.volces.com/api/v3"
export OPENAI_MODEL="doubao-pro-4k"

# 2. 运行
go run .
```

## 命令行参数

| 参数 | 环境变量 | 默认值 | 说明 |
|---|---|---|---|
| `--key` | `OPENAI_API_KEY` | （必填） | API Key |
| `--base-url` | `OPENAI_BASE_URL` | `https://api.openai.com/v1` | API 端点 |
| `--model` | `OPENAI_MODEL` | `doubao-pro-4k` | 模型名称 |
| `--system` | — | `你是一个有用的助手。` | 系统提示词（角色 / 输出格式） |
| `--prompt` | — | 空 | 一次性提问后退出；留空且 stdin 是管道时自动读管道内容 |

## 非交互 / 脚本用法

`--prompt` 或管道输入时不会打印 banner 和 `你> ` 提示符，**stdout 只有回答正文**，失败走 stderr 并返回退出码 1，可直接用于 shell 脚本、CI 和 `$(...)`：

```bash
# 一次性提问
go run . --prompt "用一句话解释 goroutine 和线程的区别"

# 管道传入问题
echo "写一个 Go 的 hello world" | go run . 

# 把日志交给模型总结（stdin 整段读取，保留换行）
cat app.log | go run . --prompt "按严重程度列出这个日志里的三个问题"

# 自定义角色：只输出问题清单
go run . --system "你是代码审查员，只输出问题清单，不要总结" --prompt "$(cat main.go)"
```

退出码约定：`0` 拿到回答；`1` 参数缺失、上游 HTTP 非 200 或 API 返回错误。

## 构建

```bash
go build -o go-chat-cli .
./go-chat-cli
```

## 支持的服务商

只要兼容 `/v1/chat/completions` 接口都能用：

| 服务商 | base-url | 示例 model |
|---|---|---|
| OpenAI | `https://api.openai.com/v1` | `gpt-4o-mini` |
| 豆包（火山方舟） | `https://ark.cn-beijing.volces.com/api/v3` | `doubao-pro-4k` |
| DeepSeek | `https://api.deepseek.com/v1` | `deepseek-chat` |
| 通义千问 | `https://dashscope.aliyuncs.com/compatible-mode/v1` | `qwen-turbo` |
| Ollama（本地） | `http://localhost:11434/v1` | `llama3` |

## License

MIT

---

## 关于作者

林壮（[IYABAO](https://github.com/IYABAO)），10 年以上后端经验，关注 Go 后端架构与 AI 工程化。
技术博客：[www.plbear.com](https://www.plbear.com/) （后端架构 / AI 工程 / 云原生，实战踩坑与压测数据）
