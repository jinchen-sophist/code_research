package cmd

import (
	"code_research/internal/llm_agent"
	"code_research/internal/llm_message"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
	"github.com/spf13/cobra"
)

var askCmd = &cobra.Command{
	Use:   "ask [question]",
	Short: "Ask the LLM a question with streaming output",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runAsk,
}

func runAsk(cmd *cobra.Command, args []string) error {
	question := strings.Join(args, " ")
	messages := []*schema.Message{
		schema.UserMessage(question),
	}

	agent, err := llm_agent.NewDeepAgent(cmd.Context())
	if err != nil {
		return fmt.Errorf("init agent: %w", err)
	}

	runner := adk.NewRunner(cmd.Context(), adk.RunnerConfig{
		Agent:           agent,
		EnableStreaming: true,
		CheckPointStore: llm_agent.NewInMemoryStore(),
	})

	iter := runner.Run(cmd.Context(), messages)
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			return fmt.Errorf("agent error: %w", event.Err)
		}
		llm_message.Event(event)
	}
	return nil
}
