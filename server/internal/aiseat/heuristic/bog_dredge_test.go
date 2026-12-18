package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// bog_dredge_test.go pins #6900's dredge engine (Config.ExileReadsDredge):
// Bojuka Bog's drop reads the dredge N a graveyard card carries on the
// wire (CardView.Dredge), as it reads a reanimation target.

// The Swamp would unlock a spell this turn; an opponent's graveyard holds
// Stinkweed Imp (dredge 5, a 1/2 of mana value 3: no reanimation target).
func TestBojukaBogExilesADredgeEngine(t *testing.T) {
	bog := namedLand(cardID(2), "Bojuka Bog", "Land", tapsFor("{B}"))
	bog.Purpose = &protocol.PurposeView{LandEntry: "tapped"}
	bog.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Exile target player's graveyard"}}
	swamp := namedLand(cardID(1), "Swamp", "Basic Land — Swamp", tapsFor("{B}"))
	swamp.Purpose = &protocol.PurposeView{LandEntry: "untapped"}
	imp := creature(cardID(900), 1, "Stinkweed Imp", 1, 2, withCost("{2}{B}"))
	imp.Dredge = 5
	choose := func(p *heuristic.Policy, yard []protocol.CardView) string {
		t.Helper()
		hand := []protocol.CardView{swamp, bog, spell(cardID(3), 0, "Damnable Pact", "{1}{B}{B}")}
		v := newView([]protocol.PlayerView{
			newSeat(0, withHand(hand...)),
			newSeat(1, func(s *protocol.PlayerView) { s.Graveyard.Cards = yard }),
		}, withBattlefield(
			namedLand(cardID(5), "Swamp", "Basic Land — Swamp", tapsFor("{B}")),
			namedLand(cardID(6), "Island", "Basic Land — Island", tapsFor("{U}")),
		), withTurn(5, 0, "precombat_main"))
		in := input(0, v, passMove(0), landMove(t, 0, swamp.InstanceID), landMove(t, 0, bog.InstanceID))
		d := decide(t, p, in)
		return []string{"pass", "Swamp", "Bojuka Bog"}[d.Index]
	}
	yard := []protocol.CardView{imp}
	if got := choose(heuristic.New(), yard); got != "Bojuka Bog" {
		t.Fatalf("played %s; want Bojuka Bog on the dredge engine", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.ExileReadsDredge = false
	if got := choose(heuristic.NewWithConfig(cfg), yard); got != "Swamp" {
		t.Fatalf("with ExileReadsDredge off played %s; the Swamp was the old answer", got)
	}
	plain := imp
	plain.Dredge = 0
	if got := choose(heuristic.New(), []protocol.CardView{plain}); got != "Swamp" {
		t.Fatalf("with a graveyard 1/2 and no dredge played %s; want the Swamp", got)
	}
}
