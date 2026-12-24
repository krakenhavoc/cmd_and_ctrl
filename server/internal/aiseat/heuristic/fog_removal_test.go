package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/rules"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fog_removal_test.go is #7172's Config.FogBeforeRemoval
// (fog_removal.go): a creature whose own sacrifice is a Fog is
// sacrificed in response to removal on an opponent's turn when the
// attack that opponent can make this turn would kill the bot.

func noFogBeforeRemoval() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.FogBeforeRemoval = false })
}

// sporeFrog is Spore Frog as the catalog declares it: "Sacrifice this
// creature: Prevent all combat damage that would be dealt this turn."
func sporeFrog(id string) protocol.CardView {
	a := []string{"prevent"}
	return creature(id, 0, "Spore Frog", 1, 1, func(c *protocol.CardView) {
		c.ActivatedAbilities = append(c.ActivatedAbilities, protocol.ActivatedAbilityView{
			Label:         "Sacrifice this creature: Prevent all combat damage that would be dealt this turn.",
			SacrificeSelf: true,
			Purpose:       &protocol.PurposeView{Answers: &a},
		})
	})
}

const frogSac = "Spore Frog: sacrifice it"

// frogTable is 153500 round 14 cut down: mkc-deep-clue-sea's precombat
// main, Ephara's Dispersal at group-hug's Spore Frog, group-hug on life
// with no flier, and two untapped flying Erdwal Illuminators of power p1
// and p2 on the active seat's side.
func frogTable(t *testing.T, life, p1, p2 int, step string, mods ...func(*protocol.GameView)) aiseat.Input {
	t.Helper()
	frog := sporeFrog(cardID(1))
	bear := creature(cardID(2), 0, "Bear", 2, 2)
	il1 := creature(cardID(3), 1, "Erdwal Illuminator", p1, p1+2, keywords("flying"))
	il2 := creature(cardID(4), 1, "Erdwal Illuminator", p2, p2+2, keywords("flying"))
	bounce, item := removal(1, cardID(9), cardID(1))
	bounce.Name = "Ephara's Dispersal"
	// As the catalog declares it (#8054 reads the bounce).
	bounce.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByBounce: true}
	v := newView([]protocol.PlayerView{
		newSeat(0, withLife(life), withHandCount(2)),
		newSeat(1, withHandCount(3)),
		newSeat(2, withHandCount(3)),
	}, withBattlefield(frog, bear, il1, il2), withStack(bounce), withStackItems(item), withTurn(14, 1, step))
	v.Turn.PriorityHolder = 0
	for _, m := range mods {
		m(&v)
	}
	return input(0, v, passMove(0), activate(t, 0, cardID(1), frogSac, nil))
}

// 153500 round 14: the bounce at the Frog in precombat main, 26 flying
// power against 26 life. The Frog is sacrificed in response.
func TestSporeFrogIsSacrificedUnderTheBounceBeforeALethalAttack(t *testing.T) {
	in := frogTable(t, 26, 14, 12, "precombat_main")
	if vd := rules.Resolve(in); vd.Absorbed() {
		t.Fatalf("Layer A took the window (%s), want it escalated", vd.Rule)
	}
	if got := chose(t, in, decide(t, noFogBeforeRemoval(), in)); got == frogSac {
		t.Fatalf("with FogBeforeRemoval off chose %q; the test no longer shows #7172", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != frogSac {
		t.Errorf("chose %q (%q), want the Frog sacrificed in response", got, d.Reason)
	}
}

// Far below the bot's life, the possible attack is no reason to spend
// the Fog: the price is as before.
func TestSporeFrogIsKeptWhenTheAttackIsFarFromLethal(t *testing.T) {
	in := frogTable(t, 26, 3, 2, "precombat_main")
	on := rankValue(t, heuristic.New(), in, frogSac)
	off := rankValue(t, noFogBeforeRemoval(), in, frogSac)
	if on != off {
		t.Errorf("the sacrifice priced %.3f, want %.3f as with the switch off", on, off)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == frogSac {
		t.Errorf("chose %q, want the Frog kept", got)
	}
}

// Ground attackers the bot's untapped Bear can block: one of the two is
// blocked, the rest is not lethal, and the Fog is not spent.
func TestSporeFrogCountsTheBlockersLeftAtHome(t *testing.T) {
	in := frogTable(t, 15, 14, 12, "precombat_main", func(v *protocol.GameView) {
		for i := range v.Battlefield.Cards {
			c := &v.Battlefield.Cards[i]
			if c.Name == "Erdwal Illuminator" {
				c.Abilities = nil
			}
		}
	})
	on := rankValue(t, heuristic.New(), in, frogSac)
	off := rankValue(t, noFogBeforeRemoval(), in, frogSac)
	if on != off {
		t.Errorf("the sacrifice priced %.3f, want %.3f: the Bear blocks the 14, 12 is short of 15", on, off)
	}
}

// Tapped or summoning-sick creatures can't attack this turn.
func TestSporeFrogIgnoresCreaturesThatCannotAttack(t *testing.T) {
	in := frogTable(t, 26, 14, 12, "precombat_main", func(v *protocol.GameView) {
		v.Battlefield.Cards[2].Tapped = true
		v.Battlefield.Cards[3].SummoningSick = true
	})
	on := rankValue(t, heuristic.New(), in, frogSac)
	off := rankValue(t, noFogBeforeRemoval(), in, frogSac)
	if on != off {
		t.Errorf("the sacrifice priced %.3f, want %.3f as with the switch off", on, off)
	}
}

// After combat damage there is nothing left to prevent this turn.
func TestSporeFrogIsNotCreditedAfterCombat(t *testing.T) {
	in := frogTable(t, 26, 14, 12, "postcombat_main")
	on := rankValue(t, heuristic.New(), in, frogSac)
	off := rankValue(t, noFogBeforeRemoval(), in, frogSac)
	if on != off {
		t.Errorf("the sacrifice priced %.3f, want %.3f as with the switch off", on, off)
	}
}

// Once attackers are declared only the ones at the bot count: the same
// creatures attacking another seat leave the Fog unspent.
func TestSporeFrogReadsTheDeclaredAttack(t *testing.T) {
	at := func(seat int) func(*protocol.GameView) {
		return func(v *protocol.GameView) {
			v.Battlefield.Cards[2].AttackingTarget = seatID(seat).String()
			v.Battlefield.Cards[2].Tapped = true
			v.Battlefield.Cards[3].AttackingTarget = seatID(seat).String()
			v.Battlefield.Cards[3].Tapped = true
		}
	}
	in := frogTable(t, 26, 14, 12, "declare_attackers", at(0))
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != frogSac {
		t.Errorf("attacked for 26 at 26 chose %q (%q), want the Frog sacrificed", chose(t, in, d), d.Reason)
	}
	in = frogTable(t, 26, 14, 12, "declare_attackers", at(2))
	on := rankValue(t, heuristic.New(), in, frogSac)
	off := rankValue(t, noFogBeforeRemoval(), in, frogSac)
	if on != off {
		t.Errorf("with the attack at another seat the sacrifice priced %.3f, want %.3f", on, off)
	}
}

// frogBlocksTable is an opponent's declare blockers step with nothing on
// the stack: the bot on life, Spore Frog untapped, and one flying 14/16
// attacking it unblocked.
func frogBlocksTable(t *testing.T, life int, stack ...protocol.StackItemView) aiseat.Input {
	t.Helper()
	frog := sporeFrog(cardID(1))
	il := creature(cardID(3), 1, "Erdwal Illuminator", 14, 16, keywords("flying"))
	il.AttackingTarget = seatID(0).String()
	il.Tapped = true
	opts := []viewOpt{withBattlefield(frog, il), withTurn(14, 1, "declare_blockers")}
	var seat0 []seatOpt
	seat0 = append(seat0, withLife(life))
	if len(stack) > 0 {
		gone := sporeFrog(cardID(5))
		seat0 = append(seat0, func(p *protocol.PlayerView) {
			p.Graveyard = protocol.ZoneView{Kind: "graveyard", Owner: p.ID, Count: 1, Cards: []protocol.CardView{gone}}
		})
		opts = append(opts, withStackItems(stack...))
	}
	v := newView([]protocol.PlayerView{newSeat(0, seat0...), newSeat(1), newSeat(2)}, opts...)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), activate(t, 0, cardID(1), frogSac, nil))
}

// Blocks known, nothing on the stack, 14 unblocked at 10 life: the Frog
// is sacrificed. It was held as a defensive answer with nothing to answer.
func TestSporeFrogIsSacrificedAgainstLethalOnceBlocksAreKnown(t *testing.T) {
	in := frogBlocksTable(t, 10)
	if vd := rules.Resolve(in); vd.Absorbed() {
		t.Fatalf("Layer A took the window (%s), want it escalated", vd.Rule)
	}
	if got := chose(t, in, decide(t, noFogBeforeRemoval(), in)); got == frogSac {
		t.Fatalf("with FogBeforeRemoval off chose %q; the test no longer shows the hold", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != frogSac {
		t.Errorf("chose %q (%q), want the Frog sacrificed", got, d.Reason)
	}
}

// 14 at 30 life is not lethal: the Frog waits, priced as before.
func TestSporeFrogWaitsWhenTheBlockedAttackIsNotLethal(t *testing.T) {
	in := frogBlocksTable(t, 30)
	on := rankValue(t, heuristic.New(), in, frogSac)
	off := rankValue(t, noFogBeforeRemoval(), in, frogSac)
	if on != off {
		t.Errorf("the sacrifice priced %.3f, want %.3f as with the switch off", on, off)
	}
}

// A second Frog is not sacrificed on top of the first's Fog.
func TestSporeFrogIsNotStackedOnAFogAlreadyOnTheStack(t *testing.T) {
	item := protocol.StackItemView{ID: "item-fog", Kind: "ability", Controller: seatID(0).String(), SourceCardID: cardID(5)}
	in := frogBlocksTable(t, 10, item)
	on := rankValue(t, heuristic.New(), in, frogSac)
	off := rankValue(t, noFogBeforeRemoval(), in, frogSac)
	if on != off {
		t.Errorf("with a Fog on the stack the sacrifice priced %.3f, want %.3f as with the switch off", on, off)
	}
}
