package effectstest

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// SendTokensAt answers the questions about what tokens "tapped and
// attacking" attack (CR 508.4): none at the first `skip` things offered,
// all of them at the next. The last thing offered is never asked about.
func SendTokensAt(t *testing.T, g *game.Game, p uuid.UUID, skip int) {
	t.Helper()
	for i := 0; i <= skip; i++ {
		ask := PayAmountPrompt(g, p)
		if ask == nil {
			t.Fatalf("question %d about what the tokens attack was not asked", i+1)
		}
		n := 0
		if i == skip {
			n = ask.PayAmount.Max
		}
		if err := g.ResolvePayAmount(ask.ID, p, n); err != nil {
			t.Fatalf("sending the tokens: %v", err)
		}
	}
}
