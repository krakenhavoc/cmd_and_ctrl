package legal

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// alt_cost_label_internal_test.go — #9598: the verb after an alternative
// cost's label is the one its named cards are paid with. Before it, every
// component without a case read ", exiling": emerge's sacrifice (CR
// 702.119a), Dread Return's "Flashback—Sacrifice three creatures" and
// jump-start's discard (CR 702.133a) were logged as exiles.
func TestAltCostLabelNamesTheVerbTheCardsArePaidWith(t *testing.T) {
	id := uuid.New()
	g := &game.Game{Battlefield: &game.Zone{Cards: []game.Card{{InstanceID: id, Name: "Viscera Seer"}}}}
	spec := &game.TargetSpec{Min: 1, Max: 1}
	for _, c := range []struct {
		name  string
		offer game.AlternativeCost
		want  string
	}{
		{"emerge's sacrifice", game.AlternativeCost{Label: "Emerge {5}{U}{U}", Sacrifice: spec, ReducedBySacrificedManaValue: true},
			" (Emerge {5}{U}{U}, sacrificing Viscera Seer)"},
		{"a sacrifice flashback", game.AlternativeCost{Label: "Flashback—Sacrifice three creatures", Sacrifice: spec},
			" (Flashback—Sacrifice three creatures, sacrificing Viscera Seer)"},
		{"a discard", game.AlternativeCost{Label: "Jump-start — discard a card", DiscardFromHand: spec},
			" (Jump-start — discard a card, discarding Viscera Seer)"},
		{"a behold", game.AlternativeCost{Label: "Behold a Rat", Behold: &game.RevealCost{}},
			" (Behold a Rat, beholding Viscera Seer)"},
		{"a pitch still exiles", game.AlternativeCost{Label: "Exile a blue card", ExileFromHand: spec},
			" (Exile a blue card, exiling Viscera Seer)"},
		{"escape still exiles", game.AlternativeCost{Label: "Escape", ExileFromGraveyard: spec},
			" (Escape, exiling Viscera Seer)"},
		{"Daze still returns", game.AlternativeCost{Label: "Return an Island", ReturnToHand: spec},
			" (Return an Island, returning Viscera Seer)"},
		{"a tap still taps", game.AlternativeCost{Label: "Tap a creature", TapOthers: &game.TapOthersCost{Count: 1}},
			" (Tap a creature, tapping Viscera Seer)"},
	} {
		if got := altCostLabel(g, &c.offer, []uuid.UUID{id}); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
