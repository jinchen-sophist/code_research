# code_research

LLM 研究 CLI 工具，基于 [eino](https://github.com/cloudwego/eino) 框架，支持 Ark（火山方舟）和 OpenAI 兼容模型。

## 环境变量

### 使用 Ark 模型（默认）

| 变量 | 说明 |
|------|------|
| `ARK_API_KEY` | 火山方舟 API Key |
| `ARK_MODEL` | 模型 ID（如 `ep-xxxx`） |
| `ARK_BASE_URL` | 可选，自定义 Base URL |

### 使用 OpenAI 兼容模型

设置 `MODEL_TYPE=openai` 后使用以下变量：

| 变量 | 说明 |
|------|------|
| `OPENAI_API_KEY` | API Key |
| `OPENAI_MODEL` | 模型名（如 `gpt-4o`） |
| `OPENAI_BASE_URL` | 可选，自定义 Base URL |
| `OPENAI_BY_AZURE` | 设为 `true` 则走 Azure OpenAI |

## 安装

```bash
go install code_research@latest
```

或直接编译：

```bash
go build -o code_research .
```

## 使用

### ask — 提问并流式输出

```bash
code_research ask <问题>
```

**示例：**

```bash
# 单个词组成的问题
code_research ask "什么是 eino 框架"

# 多个词作为参数（自动拼接）
code_research ask Go 语言的 goroutine 是什么

# 结合环境变量
ARK_API_KEY=xxx ARK_MODEL=ep-xxxx code_research ask "介绍一下大语言模型"
```

回答会逐 token 实时打印到终端，无需等待完整响应。

### 查看帮助

```bash
code_research --help
code_research ask --help
```

## 项目结构

```
.
├── main.go                          # 入口
├── cmd/
│   ├── root.go                      # cobra 根命令
│   └── ask.go                       # ask 子命令（流式问答）
└── internal/
    ├── llm_model/llm_model.go       # 模型初始化（Ark / OpenAI）
    ├── llm_agent/deep_agent.go      # Deep Agent 实现
    ├── llm_message/llm_message.go   # Agent 事件打印工具
    └── llm_trace/cozeloop.go        # CozeLoop 链路追踪
```
