package heuristic_test

import (
	"context"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lasting_pump_test.go is #8250's Config.PriceLastingPumps: counters put on
// a creature in combat (Gift of the Viper), priced by the fight they
// change.

// giftOfTheViper is the card as the catalog declares it: its answers and
// the +1/+1, reach and deathtouch its one target keeps.
func giftOfTheViper(id string) protocol.CardView {
	c := spell(id, 0, "Gift of the Viper", "{G}")
	c.Purpose = &protocol.PurposeView{
		Answers: &[]string{"pump", "combat_grant"},
		Targets: &[]protocol.TargetPurposeView{{Slot: 0, Lasting: "benefit",
			Pump: &protocol.PumpView{Power: 1, Toughness: 1, Keywords: []string{"reach", "deathtouch"}}}},
	}
	return c
}

func noLastingPumps() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceLastingPumps = false })
}

// viperWindow is one window with Gift of the Viper in seat 0's hand and a
// Forest to pay for it, the cast offered at each of picks.
func viperWindow(t *testing.T, turn int, step string, board []protocol.CardView, picks ...string) (protocol.GameView, []legal.Move) {
	t.Helper()
	gift := giftOfTheViper(cardID(90))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(gift)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append([]protocol.CardView{land(cardID(91), 0)}, board...)...), withTurn(11, turn, step))
	moves := []legal.Move{passMove(0)}
	for _, id := range picks {
		moves = append(moves, castMove(t, 0, gift.InstanceID, "Cast Gift of the Viper", cardTarget(id)))
	}
	return v, moves
}

// Seed 11900203, round 11: Goreclaw 7/6 attacks and Aurelia 6/6, with
// protection from red and blue, blocks. As an 8/7 with deathtouch Goreclaw
// lives and kills her.
func TestGiftOfTheViperSavesGoreclaw(t *testing.T) {
	goreclaw := colored(creature(cardID(1), 0, "Goreclaw, Terror of Qal Sisma", 7, 6, tapped(), attacking(1)), "G")
	aurelia := colored(creature(cardID(2), 1, "Aurelia, the Law Above", 6, 6, blocking(goreclaw.InstanceID), protection(proColor("R", "red"), proColor("U", "blue"))), "R", "W")
	v, moves := viperWindow(t, 0, "declare_blockers", []protocol.CardView{goreclaw, aurelia}, goreclaw.InstanceID, aurelia.InstanceID)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("chose %d (%s), want Gift of the Viper on Goreclaw", i, why)
	}
	if i, _ := decideOn(t, noLastingPumps(), v, moves...); i != 0 {
		t.Errorf("with PriceLastingPumps off the bot chose %d; it is meant to keep the old price", i)
	}
}

// Seed 11900403, round 13: Lurking Green Dragon 4/4 blocks a 5/5 lifelink
// Vampire. With deathtouch it takes the Vampire with it.
func TestGiftOfTheViperTradesABlocker(t *testing.T) {
	vampire := colored(creature(cardID(1), 1, "Vampire", 5, 5, keywords("lifelink"), tapped(), attacking(0)), "B")
	dragon := colored(creature(cardID(2), 0, "Lurking Green Dragon", 4, 4, blocking(vampire.InstanceID)), "G")
	v, moves := viperWindow(t, 1, "declare_blockers", []protocol.CardView{vampire, dragon}, vampire.InstanceID, dragon.InstanceID)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 {
		t.Errorf("chose %d (%s), want Gift of the Viper on the Dragon", i, why)
	}
	if i, _ := decideOn(t, noLastingPumps(), v, moves...); i != 0 {
		t.Errorf("with PriceLastingPumps off the bot chose %d; it is meant to keep the old price", i)
	}
}

// The counters that come too late or kill nothing are no kill: each board
// has the bot's 3/3 in a fight it dies in either way, and the bot keeps
// the card. The same fight without the obstacle is a cast.
func TestGiftOfTheViperPricesNoKillItDoesNotMake(t *testing.T) {
	me, foe := cardID(1), cardID(2)
	for _, tc := range []struct {
		name string
		foe  []cardOpt
		mine []cardOpt
		cast bool
	}{
		{name: "a plain 6/6", cast: true},
		// CR 510.4: the 3/3 is dead before it deals damage.
		{name: "first strike", foe: []cardOpt{keywords("first strike")}},
		// Both deal first-strike damage at once.
		{name: "first strike on both", foe: []cardOpt{keywords("first strike")}, mine: []cardOpt{keywords("first strike")}, cast: true},
		// CR 702.12b.
		{name: "indestructible", foe: []cardOpt{keywords("indestructible")}},
		// CR 702.16e: the green creature's damage is prevented.
		{name: "protection from green", foe: []cardOpt{protection(proColor("G", "green"))}},
		{name: "already has deathtouch", mine: []cardOpt{keywords("deathtouch")}},
	} {
		for _, attacks := range []bool{true, false} {
			name := tc.name + "/blocking"
			turn, foeSide, mySide := 1, attacking(0), blocking(foe)
			if attacks {
				name = tc.name + "/attacking"
				turn, foeSide, mySide = 0, blocking(me), attacking(1)
			}
			t.Run(name, func(t *testing.T) {
				mine := colored(creature(me, 0, "Mine", 3, 3, append(slices.Clone(tc.mine), mySide)...), "G")
				theirs := colored(creature(foe, 1, "Theirs", 6, 6, append(slices.Clone(tc.foe), foeSide)...), "W")
				v, moves := viperWindow(t, turn, "declare_blockers", []protocol.CardView{mine, theirs}, me)
				if i, why := decideOn(t, heuristic.New(), v, moves...); (i == 1) != tc.cast {
					t.Errorf("chose %d (%s), want cast %v", i, why, tc.cast)
				}
			})
		}
	}
}

// With no fight to change the pick keeps the price it had with the switch
// off, so the bot holds the card: before attackers, before blocks, at an
// end step, on an idle creature and an unblocked attacker, and in the
// first-strike damage step, when a dealt blow is past changing.
func TestGiftOfTheViperIsHeldWithNothingToChange(t *testing.T) {
	me, foe := cardID(1), cardID(2)
	idle := creature(me, 0, "Mine", 3, 3)
	bear := creature(foe, 1, "Theirs", 6, 6)
	for _, tc := range []struct {
		name  string
		turn  int
		step  string
		board []protocol.CardView
		same  bool
	}{
		{"my main phase", 0, "precombat_main", []protocol.CardView{idle, bear}, true},
		{"my second main phase", 0, "postcombat_main", []protocol.CardView{idle, bear}, true},
		{"their end step", 1, "end", []protocol.CardView{idle, bear}, true},
		{"the end step before my turn", 3, "end", []protocol.CardView{idle, bear}, true},
		{"their attack, before blocks", 1, "declare_attackers", []protocol.CardView{idle, creature(foe, 1, "Theirs", 6, 6, attacking(0))}, true},
		{"a tapped creature under attack", 1, "declare_attackers", []protocol.CardView{creature(me, 0, "Mine", 3, 3, tapped()), creature(foe, 1, "Theirs", 6, 6, attacking(0))}, true},
		{"an idle creature after blocks", 1, "declare_blockers", []protocol.CardView{idle, creature(foe, 1, "Theirs", 6, 6, attacking(2))}, true},
		{"an unblocked attacker", 0, "declare_blockers", []protocol.CardView{creature(me, 0, "Mine", 3, 3, attacking(1)), bear}, false},
		{"after first-strike damage", 1, "first_strike_damage", []protocol.CardView{creature(me, 0, "Mine", 3, 3, blocking(foe), keywords("first strike")),
			creature(foe, 1, "Theirs", 6, 6, attacking(0))}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, moves := viperWindow(t, tc.turn, tc.step, tc.board, me)
			if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
				t.Errorf("the bot cast Gift of the Viper: %s", why)
			}
			price := func(p *heuristic.Policy) float64 {
				for _, c := range p.Rank(context.Background(), input(0, v, moves...)) {
					if c.Index == 1 {
						return c.Value
					}
				}
				t.Fatal("the cast is not ranked")
				return 0
			}
			if on, off := price(heuristic.New()), price(noLastingPumps()); tc.same && on != off {
				t.Errorf("priced %v, want the %v it had before", on, off)
			}
		})
	}
}

// On the stack the counters are worth the creature they save: a 3/3 lives
// through 3 damage as a 4/4, and not through 4.
func TestGiftOfTheViperOutgrowsABolt(t *testing.T) {
	mine := creature(cardID(1), 0, "Mine", 3, 3)
	for dmg, want := range map[int]int{3: 1, 4: 0} {
		v, moves := viperWindow(t, 1, "precombat_main", []protocol.CardView{mine}, mine.InstanceID)
		src, item := bolt(1, cardID(70), mine.InstanceID, dmg)
		withStack(src)(&v)
		withStackItems(item)(&v)
		if i, why := decideOn(t, heuristic.New(), v, moves...); i != want {
			t.Errorf("%d damage: chose %d (%s), want %d", dmg, i, why, want)
		}
	}
}
