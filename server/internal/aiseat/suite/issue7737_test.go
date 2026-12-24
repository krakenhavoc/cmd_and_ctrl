package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestDrainCountsReturns7737Window pins judged-ef0fdf40-1387-s3 (#7737,
// Config.DrainCountsReturns): Reveillark sacrificed to Carrion Feeder
// under Teysa returns four small creature cards, three of them drain
// payoffs, and the deaths after it drain heuristic0 out from 12.
//
// Its frozen view predates two things a live view sends now: the
// graveyard cards' ability rows (#6699) and Reveillark's declared
// return. The test stamps those rows, and nothing else, with the
// purposes the catalog declares; as captured the position stays a known
// miss. It passes today and is missed with the switch off.
func TestDrainCountsReturns7737Window(t *testing.T) {
	const id = "judged-ef0fdf40-1387-s3"
	ctx := context.Background()
	found := false
	for _, shared := range loadStrength(t) {
		if shared.ID != id {
			continue
		}
		found = true
		pos, err := LoadFile(shared.path)
		if err != nil {
			t.Fatal(err)
		}
		if n := stamp7737(&pos); n != 6 {
			t.Fatalf("%s: stamped %d cards, want 6", pos.ID, n)
		}
		for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
			}
		}
		cfg := heuristic.DefaultConfig()
		cfg.DrainCountsReturns = false
		for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: passes with the switch off; the switch is not what fixes it", r.ID)
			}
		}
	}
	if !found {
		t.Fatalf("%s not found in %s", id, strengthDir)
	}
}

// rows7737 is the triggered rows the catalog declares on each card the
// window needs, as a live view sends them.
var rows7737 = map[string][]protocol.AbilityRowView{
	"Reveillark": {{Kind: "triggered", Label: "Return up to two small creature cards to the battlefield",
		Purpose: &protocol.PurposeView{Fires: "self_leaves", GraveyardReturn: &protocol.GraveyardReturnView{Kind: "creature", Cards: 2, MaxPower: 2}}}},
	"Blood Artist": {{Kind: "triggered", Label: "Drain 1",
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, LifeGain: 1,
			Targets: &[]protocol.TargetPurposeView{{Slot: 0, LifeLoss: 1}}}}},
	"Cruel Celebrant": {{Kind: "triggered", Label: "Each opponent loses 1 life, you gain 1 life",
		Purpose: &protocol.PurposeView{DeathPayoff: true, LoseLifeEachOpponent: 1, LifeGain: 1}}},
	"Elas il-Kor, Sadistic Pilgrim": {
		{Kind: "triggered", Label: "You gain 1 life",
			Purpose: &protocol.PurposeView{CreatureEnterPayoff: &protocol.CreatureEnterPayoffView{LifeGain: 1}}},
		{Kind: "triggered", Label: "Each opponent loses 1 life",
			Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffOthersOnly: true, LoseLifeEachOpponent: 1}},
	},
	"Nadier's Nightblade": {{Kind: "triggered", Label: "Each opponent loses 1, you gain 1",
		Purpose: &protocol.PurposeView{DeathPayoff: true}}},
	"Mentor of the Meek": {{Kind: "triggered", Label: "Pay {1} to draw a card"}},
}

// stamp7737 sets rows7737 on the window's cards: Reveillark on the
// battlefield, the rest in the bot's graveyard. It reports how many it
// stamped.
func stamp7737(p *Position) int {
	n := 0
	cs := p.Input.View.Battlefield.Cards
	for i := range cs {
		if cs[i].Name == "Reveillark" {
			cs[i].AbilityRows = rows7737["Reveillark"]
			n++
		}
	}
	for i := range p.Input.View.Seats {
		s := &p.Input.View.Seats[i]
		if s.ID != p.Input.Seat.String() {
			continue
		}
		gy := s.Graveyard.Cards
		for j := range gy {
			if rows, ok := rows7737[gy[j].Name]; ok && gy[j].Name != "Reveillark" {
				gy[j].AbilityRows = rows
				n++
			}
		}
	}
	return n
}
