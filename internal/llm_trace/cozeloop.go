package llm_trace

import (
	"os"

	"github.com/coze-dev/cozeloop-go"
)

const (
	cozeLoopWorkSpaceId = "COZELOOP_WORKSPACE_ID"
	cozeLoopApiToken    = "COZELOOP_API_TOKEN"
)

var CozeLoopClient cozeloop.Client

func init() {
	client, err := cozeloop.NewClient(
		cozeloop.WithWorkspaceID(os.Getenv(cozeLoopWorkSpaceId)),
		cozeloop.WithAPIToken(os.Getenv(cozeLoopApiToken)),
	)
	if err != nil {
		panic(err)
	}
	CozeLoopClient = client
}
