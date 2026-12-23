package protocol

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7535: the wire marks a legacy "goad — the goad ends" trigger, and no
// other item.
func TestStackItemMarksAGoadEnding(t *testing.T) {
	g := buildActiveGame(t)
	ends := pushStackSpell(g, "Agitator Ant", "ant", game.PaidCost{}, game.StackItemTriggered)
	other := pushStackSpell(g, "Agitator Ant", "ant", game.PaidCost{}, game.StackItemTriggered)
	g.WithWriteLock(func() { g.StackMeta[ends].Body = game.GoadEndsBody })

	if !stackItemView(t, g, ends).EndsOnlyExpiredGoads {
		t.Error("the goad's own ending is not marked")
	}
	v := stackItemView(t, g, other)
	if v.EndsOnlyExpiredGoads {
		t.Error("another trigger is marked as a goad ending")
	}
	if raw, err := json.Marshal(v); err != nil || strings.Contains(string(raw), "ends_only_expired_goads") {
		t.Errorf("the field is on the wire when false: %s (%v)", raw, err)
	}
}
