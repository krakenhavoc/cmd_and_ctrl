package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6654: between untapped land drops the price was flat, so the move
// order chose. Round 7's judged windows played a Mountain into a green
// hand, Rogue's Passage over a Forest and Silent Clearing over
// Scrubland.

func namedLand(id, name, typeLine string, abilities ...protocol.ManaAbilityView) protocol.CardView {
	return land(id, 0, func(c *protocol.CardView) {
		c.Name, c.TypeLine, c.ManaAbilities = name, typeLine, abilities
	})
}

func tapsFor(produced string) protocol.ManaAbilityView {
	return protocol.ManaAbilityView{Index: 0, TapCost: true, Produced: produced}
}

// chooseLand asks the policy for the turn-3 drop between the lands, with
// the spells in hand and the lands already down.
func chooseLand(t *testing.T, p *heuristic.Policy, lands, spells, bf []protocol.CardView) string {
	t.Helper()
	hand := append(append([]protocol.CardView(nil), lands...), spells...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withBattlefield(bf...), withTurn(3, 0, "precombat_main"))
	moves := []legal.Move{passMove(0)}
	for i := range lands {
		moves = append(moves, landMove(t, 0, lands[i].InstanceID))
	}
	in := input(0, v, moves...)
	d := decide(t, p, in)
	for i := range lands {
		if moves[d.Index].Source.String() == lands[i].InstanceID {
			return lands[i].Name
		}
	}
	return moves[d.Index].Label
}

func noLandColours() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.LandDropColours = false
	return heuristic.NewWithConfig(cfg)
}

func TestLandDropMakesTheColourTheHandLacks(t *testing.T) {
	// cd4ba2ab-316-s3: red and green on the board, a hand of green.
	lands := []protocol.CardView{
		namedLand(cardID(1), "Mountain", "Basic Land — Mountain", tapsFor("{R}")),
		namedLand(cardID(2), "Forest", "Basic Land — Forest", tapsFor("{G}")),
	}
	spells := []protocol.CardView{
		creature(cardID(3), 0, "Hydra Broodmaster", 7, 7, withCost("{4}{G}{G}")),
		spell(cardID(4), 0, "Beast Within", "{2}{G}"),
	}
	bf := []protocol.CardView{
		namedLand(cardID(5), "Oran-Rief, the Vastwood", "Land", tapsFor("{G}")),
		namedLand(cardID(6), "Mountain", "Basic Land — Mountain", tapsFor("{R}")),
	}
	if got := chooseLand(t, heuristic.New(), lands, spells, bf); got != "Forest" {
		t.Fatalf("played %s into a green hand", got)
	}
	if got := chooseLand(t, noLandColours(), lands, spells, bf); got != "Mountain" {
		t.Fatalf("with LandDropColours off played %s; the first land offered was the old answer", got)
	}
}

func TestLandDropPrefersAColouredLandToAColourlessOne(t *testing.T) {
	// e96c9333-430-s3: three Forests down, a green hand, Rogue's Passage
	// offered first.
	lands := []protocol.CardView{
		namedLand(cardID(1), "Rogue's Passage", "Land", tapsFor("{C}")),
		namedLand(cardID(2), "Forest", "Basic Land — Forest", tapsFor("{G}")),
	}
	spells := []protocol.CardView{creature(cardID(3), 0, "Kalonian Hydra", 4, 4, withCost("{3}{G}{G}"))}
	var bf []protocol.CardView
	for i := range 3 {
		bf = append(bf, namedLand(cardID(10+i), "Forest", "Basic Land — Forest", tapsFor("{G}")))
	}
	if got := chooseLand(t, heuristic.New(), lands, spells, bf); got != "Forest" {
		t.Fatalf("played %s over a Forest", got)
	}
}

func TestLandDropPrefersMoreOfTheColoursAsked(t *testing.T) {
	// 791dca7d-354-s3: Volcanic Island over a basic Island in an Izzet hand.
	lands := []protocol.CardView{
		namedLand(cardID(1), "Island", "Basic Land — Island", tapsFor("{U}")),
		namedLand(cardID(2), "Volcanic Island", "Land — Island Mountain", tapsFor("{U|R}")),
	}
	spells := []protocol.CardView{
		creature(cardID(3), 0, "Young Pyromancer", 2, 1, withCost("{1}{R}")),
		spell(cardID(4), 0, "Counterspell", "{U}{U}"),
	}
	bf := []protocol.CardView{namedLand(cardID(5), "Mountain", "Basic Land — Mountain", tapsFor("{R}"))}
	if got := chooseLand(t, heuristic.New(), lands, spells, bf); got != "Volcanic Island" {
		t.Fatalf("played %s over the dual", got)
	}
}

func TestLandDropAvoidsPayingLifeForTheSameColours(t *testing.T) {
	// 2485a7fe-445-s1: Silent Clearing's mana costs 1 life, Scrubland's
	// does not.
	clearing := namedLand(cardID(1), "Silent Clearing", "Land", protocol.ManaAbilityView{Index: 0, TapCost: true, Produced: "{W|B}", LifeCost: 1})
	lands := []protocol.CardView{clearing, namedLand(cardID(2), "Scrubland", "Land — Plains Swamp", tapsFor("{W|B}"))}
	spells := []protocol.CardView{
		spell(cardID(3), 0, "Path to Exile", "{W}"),
		creature(cardID(4), 0, "Blood Artist", 0, 1, withCost("{1}{B}")),
	}
	bf := []protocol.CardView{namedLand(cardID(5), "Swamp", "Basic Land — Swamp", tapsFor("{B}"))}
	if got := chooseLand(t, heuristic.New(), lands, spells, bf); got != "Scrubland" {
		t.Fatalf("played %s over the painless dual", got)
	}
}

func TestLandDropColourDoesNotOutbidTheTempoPrices(t *testing.T) {
	// An idle turn plays the tapped dual the hand needs less than the
	// basic it needs more: the colour is a tie-break under #6625.
	tapland := namedLand(cardID(1), "Tapland", "Land", tapsFor("{U|B}"))
	tapland.Purpose = &protocol.PurposeView{LandEntry: "tapped"}
	lands := []protocol.CardView{tapland, namedLand(cardID(2), "Forest", "Basic Land — Forest", tapsFor("{G}"))}
	spells := []protocol.CardView{creature(cardID(3), 0, "Big Green", 6, 6, withCost("{5}{G}{G}"))}
	bf := []protocol.CardView{namedLand(cardID(5), "Island", "Basic Land — Island", tapsFor("{U}"))}
	if got := chooseLand(t, heuristic.New(), lands, spells, bf); got != "Tapland" {
		t.Fatalf("played %s; nothing is cast this turn, so the tapped land goes now", got)
	}
}
