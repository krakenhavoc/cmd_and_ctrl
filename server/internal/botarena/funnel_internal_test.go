package botarena

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/model"
)

func TestMergeFunnelAddsPromptTruncations(t *testing.T) {
	var dst model.Stats
	mergeFunnel(&dst, model.Stats{PromptTruncations: 2})
	mergeFunnel(&dst, model.Stats{PromptTruncations: 3})
	if dst.PromptTruncations != 5 {
		t.Errorf("PromptTruncations = %d, want 5", dst.PromptTruncations)
	}
}
