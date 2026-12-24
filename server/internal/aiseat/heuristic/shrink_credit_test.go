package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shrink_credit_test.go covers Config.ShrinkPicksCreditDeaths (#7615).

func belcherPick(t *testing.T, on bool, cards ...protocol.CardView) string {
	t.Helper()
	in := input(0, belcherView(cards...))
	for _, c := range cards {
		in.Moves = append(in.Moves, choiceMove(t, 0, "belcher", c.Name, map[string]any{"target": cardTarget(c.InstanceID)}))
	}
	cfg := heuristic.DefaultConfig()
	cfg.ShrinkPicksCreditDeaths = on
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func plagueBelcher() protocol.CardView { return creature(cardID(1), 0, "Plague Belcher", 5, 4, sick()) }

// judged-8fbd636d-1211-s3: killing Bloodghast draws off Morbid Opportunist
// and pings with Syr Konrad; the counters on the Opportunist do neither.
func TestTheCountersKillTheCreatureWhoseDeathPays(t *testing.T) {
	opp := creature(cardID(2), 0, "Morbid Opportunist", 1, 3)
	opp.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw a card",
		Purpose: &protocol.PurposeView{Draws: 1, DeathPayoff: true, DeathPayoffOthersOnly: true}}}
	konrad := creature(cardID(3), 0, "Syr Konrad, the Grim", 5, 4)
	konrad.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to each opponent",
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffOthersOnly: true, DamageEachOpponent: 1}}}
	ghast := creature(cardID(4), 0, "Bloodghast", 2, 1)
	if got := belcherPick(t, false, plagueBelcher(), opp, konrad, ghast); got != opp.Name {
		t.Fatalf("switch off: chose %q; the test no longer shows the difference", got)
	}
	if got := belcherPick(t, true, plagueBelcher(), opp, konrad, ghast); got != ghast.Name {
		t.Errorf("chose %q, want Bloodghast, whose death two rows pay for", got)
	}
	// Guard: with nothing to pay for the death, no creature is killed.
	vanilla := creature(cardID(2), 0, "Vanilla", 1, 3)
	if got := belcherPick(t, true, plagueBelcher(), vanilla, ghast); got != vanilla.Name {
		t.Errorf("no payoffs: chose %q, want the 1/3, which survives", got)
	}
}

// judged-d9191e48-369-s0, with the dies flag the wire has carried since
// #6611 (the frozen view is from before it).
func TestTheCountersKillTheCreatureWithADiesRow(t *testing.T) {
	seer := creature(cardID(2), 0, "Viscera Seer", 1, 1)
	seer.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "Sacrifice a creature: Scry 1."}}
	butler := creature(cardID(3), 0, "Undead Butler", 1, 2)
	butler.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Mill three cards"}, {Kind: "triggered", Label: "Exile it", Dies: true}}
	if got := belcherPick(t, false, plagueBelcher(), seer, butler); got != seer.Name {
		t.Fatalf("switch off: chose %q; the test no longer shows the difference", got)
	}
	if got := belcherPick(t, true, plagueBelcher(), seer, butler); got != butler.Name {
		t.Errorf("chose %q, want Undead Butler, whose death trigger pays", got)
	}
}
