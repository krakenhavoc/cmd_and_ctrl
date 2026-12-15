package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6595, the second slice: an engine permanent is priced by what its
// declared rows and counter statics yield over the bot's next turns
// (engine_yield.go).

func engineCard(id, name, cost string) protocol.CardView {
	c := spell(id, 0, name, cost)
	c.TypeLine = "Enchantment"
	return c
}

func firingRow(p protocol.PurposeView) protocol.AbilityRowView {
	return protocol.AbilityRowView{Kind: "triggered", Label: "a firing row", Purpose: &p}
}

func thopterSpyNetwork(id string) protocol.CardView {
	c := engineCard(id, "Thopter Spy Network", "{2}{U}{U}")
	c.AbilityRows = []protocol.AbilityRowView{
		firingRow(protocol.PurposeView{Fires: "your_upkeep", Tokens: 1, CreatureTokens: 1}),
		firingRow(protocol.PurposeView{Fires: "combat_damage_to_player", Draws: 1}),
	}
	return c
}

func smotheringTithe(id string) protocol.CardView {
	c := engineCard(id, "Smothering Tithe", "{3}{W}")
	c.AbilityRows = []protocol.AbilityRowView{firingRow(protocol.PurposeView{Fires: "opponent_draw", Tokens: 1})}
	return c
}

func tributeToTheWorldTree(id string) protocol.CardView {
	c := engineCard(id, "Tribute to the World Tree", "{G}{G}{G}")
	c.AbilityRows = []protocol.AbilityRowView{firingRow(protocol.PurposeView{Fires: "creature_enters", Draws: 1, EnteringCounters: 2, DrawsAtPower: 3})}
	return c
}

func sanguineBond(id string) protocol.CardView {
	c := engineCard(id, "Sanguine Bond", "{3}{B}{B}")
	c.AbilityRows = []protocol.AbilityRowView{firingRow(protocol.PurposeView{Fires: "life_gain", LoseLifeThatMuch: true})}
	return c
}

func branchingEvolution(id string) protocol.CardView {
	c := engineCard(id, "Branching Evolution", "{2}{G}")
	c.Purpose = &protocol.PurposeView{DoublesPlusOneCounters: true}
	return c
}

func rhythmOfTheWild(id string) protocol.CardView {
	c := engineCard(id, "Rhythm of the Wild", "{1}{R}{G}")
	c.Purpose = &protocol.PurposeView{CreatureEntryCounters: 1}
	return c
}

// counterCreature is a creature card that enters with n +1/+1 counters.
func counterCreature(id string, power, n int) protocol.CardView {
	c := creature(id, 0, "Counter Creature", power, power)
	c.ManaCost = "{2}{G}"
	c.Purpose = &protocol.PurposeView{EntryCounters: &[]protocol.EntryCounterView{{Kind: "+1/+1", Amount: n}}}
	return c
}

// engineRank is castRank with more cards in hand: the cast of the first
// hand card, its pass, and the cast of each other hand card by index.
func engineRank(t *testing.T, cfg heuristic.Config, hand []protocol.CardView, bf ...protocol.CardView) []float64 {
	t.Helper()
	bf = append([]protocol.CardView{}, bf...)
	for i := range 5 {
		bf = append(bf, land(cardID(40+i), 0))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(5, 0, "precombat_main"))
	in := input(0, v, passMove(0))
	for _, c := range hand {
		in.Moves = append(in.Moves, castMove(t, 0, c.InstanceID, "Cast "+c.Name))
	}
	vals := make([]float64, len(in.Moves))
	for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		vals[r.Index] = r.Value
	}
	return vals[1:]
}

func noYield() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceEngineYield = false
	return c
}

func TestEngineYieldSwitch(t *testing.T) {
	if heuristic.BaselineConfig().PriceEngineYield || !heuristic.DefaultConfig().PriceEngineYield {
		t.Error("want PriceEngineYield on in DefaultConfig and off in BaselineConfig")
	}
}

// Thopter Spy Network: a Thopter in each of the next two upkeeps, and a
// card on half of the next two turns once there is a creature to
// connect with (the Thopters).
func TestThopterSpyNetworkIsPricedByItsUpkeepsAndDraws(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	c := thopterSpyNetwork(cardID(1))
	on, _ := castRank(t, cfg, c)
	off, _ := castRank(t, noYield(), c)
	want := 2*cfg.TokenWeight + 2*0.5*cfg.Weights.Hand
	if !near(on-off, want) {
		t.Errorf("Thopter Spy Network adds %.2f, want %.2f (two Thopters, one card)", on-off, want)
	}
}

// Smothering Tithe: a Treasure for each of three opponents' draws over
// two rounds.
func TestSmotheringTitheIsPricedByOpponentsDraws(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	c := smotheringTithe(cardID(1))
	on, _ := castRank(t, cfg, c)
	off, _ := castRank(t, noYield(), c)
	if want := 3 * 2 * cfg.TokenWeight; !near(on-off, want) {
		t.Errorf("Smothering Tithe adds %.2f, want %.2f (six Treasures)", on-off, want)
	}
}

// Tribute to the World Tree: two counters for the small creature, a card
// for the big one, the two cheapest creatures in hand.
func TestTributeIsPricedByTheCreaturesInHand(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	trib := tributeToTheWorldTree(cardID(1))
	small := creature(cardID(2), 0, "Small", 2, 2)
	big := creature(cardID(3), 0, "Big", 4, 4)
	big.ManaCost = "{3}{G}"
	hand := []protocol.CardView{trib, small, big}
	on, off := engineRank(t, cfg, hand), engineRank(t, noYield(), hand)
	want := 2*(cfg.Weights.Power+cfg.Weights.Toughness) + cfg.Weights.Hand
	if !near(on[0]-off[0], want) {
		t.Errorf("Tribute adds %.2f, want %.2f", on[0]-off[0], want)
	}
	if on[0] <= on[1] || on[0] <= on[2] {
		t.Errorf("Tribute %.2f, creatures %.2f and %.2f — want Tribute first", on[0], on[1], on[2])
	}
	// With no creature in hand it yields nothing.
	if a, b := engineRank(t, cfg, hand[:1]), engineRank(t, noYield(), hand[:1]); !near(a[0], b[0]) {
		t.Errorf("Tribute with no creatures in hand %.2f, want %.2f", a[0], b[0])
	}
}

// Sanguine Bond drains what the bot's lifelink gains, and nothing
// without it.
func TestSanguineBondIsPricedByTheLifeTheBotGains(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	b := sanguineBond(cardID(1))
	on, _ := castRank(t, cfg, b)
	off, _ := castRank(t, noYield(), b)
	if !near(on, off) {
		t.Errorf("Sanguine Bond with no lifegain %.2f, want %.2f", on, off)
	}
	link := creature(cardID(2), 0, "Vampire", 4, 4, keywords("lifelink"))
	on, _ = castRank(t, cfg, b, link)
	off, _ = castRank(t, noYield(), b, link)
	if want := 2 * 0.5 * 4 * cfg.DamageToOpponent; !near(on-off, want) {
		t.Errorf("Sanguine Bond with a 4-power lifelinker adds %.2f, want %.2f", on-off, want)
	}
}

// The issue's window: Branching Evolution at 0.80 lost to a creature in
// a hand of +1/+1-counter creatures.
func TestBranchingEvolutionIsPricedByTheCountersInHand(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	be := branchingEvolution(cardID(1))
	denizen := creature(cardID(2), 0, "Ivy Lane Denizen", 2, 3)
	denizen.ManaCost = "{3}{G}"
	hand := []protocol.CardView{be, denizen, counterCreature(cardID(3), 0, 3), counterCreature(cardID(4), 0, 2)}
	on, off := engineRank(t, cfg, hand), engineRank(t, noYield(), hand)
	t.Logf("Branching Evolution %.2f (was %.2f), Ivy Lane Denizen %.2f", on[0], off[0], on[1])
	if off[0] >= off[1] {
		t.Fatalf("the repro: Branching Evolution %.2f was already above Ivy Lane Denizen %.2f", off[0], off[1])
	}
	if want := 5 * (cfg.Weights.Power + cfg.Weights.Toughness); !near(on[0]-off[0], want) {
		t.Errorf("Branching Evolution adds %.2f, want %.2f (five counters doubled)", on[0]-off[0], want)
	}
	if on[0] <= on[1] {
		t.Errorf("Branching Evolution %.2f, Ivy Lane Denizen %.2f — want the doubler first", on[0], on[1])
	}
	// Riot on the board counts as a counter for each cast.
	on2 := engineRank(t, cfg, hand, rhythmOfTheWild(cardID(5)))
	if want := 7 * (cfg.Weights.Power + cfg.Weights.Toughness); !near(on2[0]-off[0], want) {
		t.Errorf("Branching Evolution with Rhythm out adds %.2f, want %.2f", on2[0]-off[0], want)
	}
	// Nothing to double, nothing added.
	if a, b := engineRank(t, cfg, hand[:2]), engineRank(t, noYield(), hand[:2]); !near(a[0], b[0]) {
		t.Errorf("Branching Evolution with vanilla creatures %.2f, want %.2f", a[0], b[0])
	}
}

// Rhythm of the Wild: a counter for each of the two creatures it expects
// to cast, doubled with a doubler out.
func TestRhythmOfTheWildIsPricedByTheCreaturesInHand(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	r := rhythmOfTheWild(cardID(1))
	hand := []protocol.CardView{r, creature(cardID(2), 0, "A", 2, 2), creature(cardID(3), 0, "B", 3, 3), creature(cardID(4), 0, "C", 3, 3)}
	on, off := engineRank(t, cfg, hand), engineRank(t, noYield(), hand)
	counter := cfg.Weights.Power + cfg.Weights.Toughness
	if want := 2 * counter; !near(on[0]-off[0], want) {
		t.Errorf("Rhythm adds %.2f, want %.2f", on[0]-off[0], want)
	}
	on = engineRank(t, cfg, hand, branchingEvolution(cardID(5)))
	off = engineRank(t, noYield(), hand, branchingEvolution(cardID(5)))
	if want := 4 * counter; !near(on[0]-off[0], want) {
		t.Errorf("Rhythm with Branching Evolution out adds %.2f, want %.2f", on[0]-off[0], want)
	}
}

// An opponent's engines are not the bot's: their doubler doubles nothing
// of the bot's.
func TestEngineYieldReadsOnlyTheBotsBoard(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	theirs := branchingEvolution(cardID(5))
	theirs.Controller = seatID(1).String()
	hand := []protocol.CardView{rhythmOfTheWild(cardID(1)), creature(cardID(2), 0, "A", 2, 2)}
	a := engineRank(t, cfg, hand)
	b := engineRank(t, cfg, hand, theirs)
	if !near(a[0], b[0]) {
		t.Errorf("an opponent's doubler moves Rhythm %.2f -> %.2f", a[0], b[0])
	}
}
