package teststo

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const hoodedHydraOracle = "637ddd65-112d-40f7-9bab-a61724d9165c"

// #7635: a card that gets a printed number of +1/+1 counters as it is
// turned face up says so in purpose.turned_face_up. The count is read off
// the catalog's own replacement; a count computed as the permanent turns
// up is not sent.
func TestTurnedUpCountersAreProjected(t *testing.T) {
	for _, tc := range []struct {
		name, oracle string
		want         int
	}{
		{"Hooded Hydra", hoodedHydraOracle, 5},
		{"Bubble Smuggler", "ca22fa33-5460-4d31-a9c8-4115d35b994c", 4},
		{"Unstable Hulk", effectstest.UnstableHulkOracle, 0},
	} {
		up := game.CardPurposeOf(game.Card{Name: tc.name, OracleID: tc.oracle, TypeLine: "Creature"}).FaceUp
		if up == nil {
			t.Fatalf("%s: no FaceUp purpose", tc.name)
		}
		got := 0
		if up.EntryCounters != nil {
			for _, e := range *up.EntryCounters {
				got += e.Amount
			}
		}
		if got != tc.want {
			t.Errorf("%s: turned-up counters = %d, want %d", tc.name, got, tc.want)
		}
	}
}

// The Hydra's controller is told what turning it up does and what that
// costs, in hand and face down on the battlefield. An opponent is told
// nothing in either place (CR 708.2a, 708.5): not its name, not its
// purpose, not its morph cost.
func TestHoodedHydraTurnUpFactsReachOnlyItsController(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	held := effectstest.HandCardOf(g, me, "Hooded Hydra", "Creature — Snake Hydra", "{X}{G}{G}", hoodedHydraOracle)
	effectstest.FloatMana(t, g, me, "{G}{G}{G}")

	var hand *protocol.CardView
	mine := protocol.ViewOfGameFor(g, me.ID.String())
	for _, s := range mine.Seats {
		for i := range s.Hand.Cards {
			if s.Hand.Cards[i].InstanceID == held.String() {
				hand = &s.Hand.Cards[i]
			}
		}
	}
	if hand == nil || hand.Purpose == nil || hand.Purpose.TurnedFaceUp == nil || hand.Purpose.TurnedFaceUp.EntryCounters == nil {
		t.Fatalf("the hand card does not say what turning it up does: %+v", hand)
	}
	if len(hand.AlternativeCosts) != 1 || hand.AlternativeCosts[0].TurnUpCost != "{3}{G}{G}" {
		t.Errorf("morph offer = %+v, want turn_up_cost {3}{G}{G}", hand.AlternativeCosts)
	}
	noTell(t, g, me.ID, "with the Hydra in hand")

	down := effectstest.CastWithAltCost(t, g, "Hooded Hydra", "Creature — Snake Hydra", hoodedHydraOracle, "morph")
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range protocol.ViewOfGameFor(g, me.ID.String()).Battlefield.Cards {
		if c.InstanceID != down.String() {
			continue
		}
		if !c.FaceDown || c.Purpose == nil || c.Purpose.TurnedFaceUp == nil || c.Purpose.TurnedFaceUp.EntryCounters == nil {
			t.Errorf("the controller's face-down Hydra = %+v, want turned_face_up with its counters", c.Purpose)
		}
	}
	noTell(t, g, me.ID, "with the Hydra face down")
}

// noTell fails when a view of any seat but owner's carries a field that
// only a card with a turned-face-up payoff has.
func noTell(t *testing.T, g *game.Game, owner uuid.UUID, when string) {
	t.Helper()
	for _, s := range g.Seats {
		if s.ID == owner {
			continue
		}
		b, err := json.Marshal(protocol.ViewOfGameFor(g, s.ID.String()))
		if err != nil {
			t.Fatal(err)
		}
		for _, leak := range []string{"turned_face_up", "turn_up_cost", "Hooded Hydra"} {
			if strings.Contains(string(b), `"`+leak) {
				t.Errorf("%s, an opponent's view contains %q", when, leak)
			}
		}
	}
}
