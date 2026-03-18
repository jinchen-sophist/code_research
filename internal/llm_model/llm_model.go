package llm_model

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/cloudwego/eino-ext/components/model/ark"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
	arkModel "github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
)

const (
	defaultArk = "ark"
	arkModelId = "ep-20260130221519-lp67v"
	arkBaseUrl = "https://ark.cn-beijing.volces.com/api/v3"
)

func NewChatModel(ctx context.Context) (model.ToolCallingChatModel, error) {
	modelType := strings.ToLower(os.Getenv("MODEL_TYPE"))
	if modelType == "" {
		modelType = defaultArk
	}

	// Create Ark ChatModel when MODEL_TYPE is "ark"
	if modelType == defaultArk {
		cm, err := ark.NewChatModel(ctx, &ark.ChatModelConfig{
			// Add Ark-specific configuration from environment variables
			APIKey:  os.Getenv("ARK_API_KEY"),
			Model:   arkModelId,
			BaseURL: arkBaseUrl,
			Thinking: &arkModel.Thinking{
				Type: arkModel.ThinkingTypeDisabled,
			},
		})
		if err != nil {
			log.Fatalf("ark.NewChatModel failed: %v", err)
			return nil, err
		}
		return cm, nil
	}

	// Create OpenAI ChatModel (default)
	cm, err := openai.NewChatModel(context.Background(), &openai.ChatModelConfig{
		APIKey:  os.Getenv("OPENAI_API_KEY"),
		Model:   os.Getenv("OPENAI_MODEL"),
		BaseURL: os.Getenv("OPENAI_BASE_URL"),
		ByAzure: func() bool {
			return os.Getenv("OPENAI_BY_AZURE") == "true"
		}(),
	})
	if err != nil {
		log.Fatalf("openai.NewChatModel failed: %v", err)
		return nil, err
	}
	return cm, nil
}
