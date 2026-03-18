package llm_agent

import (
	"code_research/internal/llm_message"
	"code_research/internal/llm_trace"
	"context"
	"log"
	"os"
	"testing"

	"github.com/cloudwego/eino-ext/callbacks/cozeloop"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/schema"
)

func TestNewDeepAgent(t *testing.T) {
	ctx := context.Background()

	// 在服务 init 时 once 调用
	handler := cozeloop.NewLoopHandler(llm_trace.CozeLoopClient)
	callbacks.AppendGlobalHandlers(handler)
	defer llm_trace.CozeLoopClient.Close(ctx)

	_ = os.Setenv("EINO_EXT_SKILLS_DIR", "/Users/silhouette/work-practice/code_research/research_skill")
	agent, err := NewDeepAgent(ctx)
	if err != nil {
		log.Fatalf("failed to build agent: %v", err)
	}

	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent:           agent,
		EnableStreaming: true,
		CheckPointStore: NewInMemoryStore(),
	})

	iter := runner.Run(ctx, []*schema.Message{
		schema.UserMessage("分析一下仓库依赖信息，不要写入任何本地文件，直接消息中返回。如果当前目录未找到，你应该向上层找1-5层，如果还是没有就返回错误给我"),
	})
	var lastEvent *adk.AgentEvent
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			log.Fatalf("error: %v", event.Err)
		}
		lastEvent = event
		// llm_message.Event(event)
	}
	if lastEvent != nil {
		llm_message.Event(lastEvent)
	}
}
