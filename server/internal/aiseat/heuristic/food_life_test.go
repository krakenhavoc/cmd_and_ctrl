package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// food_life_test.go pins #7080's Config.FoodFeedsLifePayoffs
// (food_life.go).

func food(id string, controller int) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: "Food", IsToken: true, KnownByYou: true,
		Owner: seatID(controller).String(), Controller: seatID(controller).String(), TypeLine: "Token Artifact — Food",
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Label: "{2}, {T}, Sacrifice this artifact: You gain 3 life",
			ManaCost: "{2}", TapCost: true, SacrificeSelf: true,
			Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, LifeGain: 3},
		}},
	}
}

func foodsBlind() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.FoodFeedsLifePayoffs = false })
}

// Gourmand's level 2 with two Foods and no other life gain is priced by
// the Raccoons they make, and at the flat price with the switch off.
func TestGourmandsLevelTwoCountsFoods(t *testing.T) {
	src := cardID(1)
	price := func(p *heuristic.Policy, foods ...protocol.CardView) float64 {
		board := append(manaLands(3, 0, 90), gourmandsTalent(src))
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(append(board, foods...)...), withTurn(9, 0, "precombat_main"))
		moves := []legal.Move{passMove(0), levelUpMove(t, src)}
		return rankValue(t, p, input(0, v, moves...), moves[1].Label)
	}
	none := price(heuristic.New())
	two := price(heuristic.New(), food(cardID(3), 0), food(cardID(4), 0))
	if two <= none+2 {
		t.Errorf("level 2 priced %.2f with two Foods, %.2f with none; want the Raccoons counted", two, none)
	}
	// A Treasure or a Lander the Talent made a Food is as good.
	lander := food(cardID(3), 0)
	lander.Name, lander.TypeLine = "Lander", "Token Artifact — Lander Food"
	lander.ActivatedAbilities[0].GrantedBy = &protocol.GrantedByView{ID: src}
	if one := price(heuristic.New(), lander); one <= none+1 {
		t.Errorf("level 2 priced %.2f with a granted Lander, %.2f with none; want it counted", one, none)
	}
	card := food(cardID(3), 0)
	card.Name, card.IsToken, card.ActivatedAbilities[0].GrantedBy = "Sol Ring", false, &protocol.GrantedByView{ID: src}
	if one := price(heuristic.New(), card); one != none {
		t.Errorf("a granted Sol Ring priced level 2 %.2f, want the flat %.2f", one, none)
	}
	if off := price(foodsBlind(), food(cardID(3), 0), food(cardID(4), 0)); off != none {
		t.Errorf("switch off: priced %.2f with two Foods, want the flat %.2f", off, none)
	}
	if theirs := price(heuristic.New(), food(cardID(3), 1), food(cardID(4), 1)); theirs != none {
		t.Errorf("an opponent's Foods priced it %.2f, want the flat %.2f", theirs, none)
	}
}

// foodWindow is the bot's main phase with a Food, two lands and board.
func foodWindow(t *testing.T, life int, gained bool, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	me := newSeat(0)
	me.Life = life
	board = append(append(manaLands(2, 0, 90), food(cardID(3), 0)), board...)
	v := newView([]protocol.PlayerView{me, newSeat(1)}, withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	if gained {
		v.Log = []protocol.LogEvent{{Seq: 1, Kind: protocol.LogLife, Turn: v.Turn.Seq, Seat: 0, Amount: 3}}
	}
	return input(0, v, passMove(0), activateMove(t, 0, cardID(3), "Eat it", &legal.MoveCost{Mana: "{2}"}))
}

func TestEatingAFoodIsPricedByItsPayoff(t *testing.T) {
	raccoons := gourmandsTalent(cardID(1))
	raccoons.ClassLevel = 2
	raccoons.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &raccoons.ActivatedAbilities[0].LevelAdds[0]}}
	raccoons.ActivatedAbilities = nil

	plain := rankValue(t, heuristic.New(), foodWindow(t, 40, false), "Eat it")
	if off := rankValue(t, foodsBlind(), foodWindow(t, 40, false), "Eat it"); plain != off {
		t.Errorf("a Food with nothing to feed priced %.2f on, %.2f off; want no change", plain, off)
	}
	if fed := rankValue(t, heuristic.New(), foodWindow(t, 40, false, raccoons), "Eat it"); fed <= plain+2 {
		t.Errorf("a Food that makes a Raccoon priced %.2f, one that feeds nothing %.2f; want the 3/3 counted", fed, plain)
	}
	// The Raccoon has been made this turn: the Food waits for the next.
	in := foodWindow(t, 40, true, raccoons)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("after this turn's Raccoon the heuristic chose %q, want the Food kept", got)
	}
	if got := chose(t, in, decide(t, foodsBlind(), in)); got != "Eat it" {
		t.Errorf("switch off: chose %q, want the Food eaten; the test shows nothing", got)
	}
	// Nor before the level that makes the Raccoons is gained.
	early := foodWindow(t, 40, false, gourmandsTalent(cardID(1)))
	if got := chose(t, early, decide(t, heuristic.New(), early)); got != "Pass priority" {
		t.Errorf("at level 1 the heuristic chose %q, want the Food kept for level 2", got)
	}
	// Not at low life.
	in = foodWindow(t, 6, true, raccoons)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Eat it" {
		t.Errorf("at 6 life the heuristic chose %q, want the Food eaten", got)
	}
}
