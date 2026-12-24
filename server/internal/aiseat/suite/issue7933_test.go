package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestMitePump7933WithItsEntryStamped is `judged-1f267d35-871-s2`:
// Hemosymbic Mite's "another target creature you control gets +X/+X until
// end of turn" went on Nazahn, summoning sick and out of combat, over
// Loki, attacking a seat whose creatures were all tapped. Its frozen view
// predates the entry the row now declares (BenefitUntilEOT, #7933), so as
// captured it stays a known miss. With the row as the server sends it
// now, the pick is priced by what it does this turn (trigger_targets.go
// into temporary_effect.go) and goes on Loki.
func TestMitePump7933WithItsEntryStamped(t *testing.T) {
	pos := issue7652Position(t, "judged-1f267d35-871-s2")
	stamped := 0
	cards := pos.Input.View.Battlefield.Cards
	for i := range cards {
		if cards[i].Name == "Hemosymbic Mite" && len(cards[i].AbilityRows) == 1 {
			cards[i].AbilityRows[0].Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, UntilEndOfTurn: "benefit"}}}
			stamped++
		}
	}
	if stamped != 1 {
		t.Fatalf("stamped %d rows, want 1", stamped)
	}
	check7652(t, pos, func(c *heuristic.Config) { c.PriceTemporaryEffects = false })
}
