package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// victim_dies_test.go — #6917: a kill is worth less by the tokens the
// victim's own death makes.

func noVictimDies() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceVictimDies = false
	cfg.PriceCountedTokens = false
	return heuristic.NewWithConfig(cfg)
}

// selfDiesTokens gives c a self_dies row making 1/1 tokens counted by
// count, or n fixed tokens of size p/t when count is "".
func selfDiesTokens(c protocol.CardView, count string, n, p, t int) protocol.CardView {
	c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: "When this dies, create tokens", Dies: true,
		Purpose: &protocol.PurposeView{Fires: "self_dies", TokensCounted: count, Tokens: n, CreatureTokens: n,
			CreatureTokenPower: p, CreatureTokenToughness: t}})
	return c
}

// killChoice: the bot's main phase, a Murder in hand, and two opposing
// creatures to aim it at: victim and other.
func killChoice(t *testing.T, victim, other protocol.CardView) aiseat.Input {
	t.Helper()
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(30), withHand(mySorceryRemoval(cardID(20)))), newSeat(1, withLife(30)), newSeat(2, withLife(30))},
		withBattlefield(append([]protocol.CardView{victim, other}, manaLands(5, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(20), "Murder "+victim.Name, cardTarget(victim.InstanceID)),
		castMove(t, 0, cardID(20), "Murder "+other.Name, cardTarget(other.InstanceID)))
}

// D 13005 ns R10: Feed the Swarm on Elenda, the Dusk Rose at 24 power
// made 24 lifelink Vampires. With a Vampire Nighthawk beside her, the
// kill goes at the Nighthawk; without the price it went at Elenda.
func TestKillLeavesElendaForTheNighthawk(t *testing.T) {
	elenda := selfDiesTokens(creature(cardID(1), 1, "Elenda, the Dusk Rose", 12, 12, keywords("lifelink")), "source_power", 0, 1, 1)
	hawk := creature(cardID(2), 1, "Vampire Nighthawk", 2, 3, keywords("flying", "deathtouch", "lifelink"))
	in := killChoice(t, elenda, hawk)
	if got := chose(t, in, decide(t, noVictimDies(), in)); got != "Murder Elenda, the Dusk Rose" {
		t.Fatalf("without the price chose %q; the test no longer shows the difference", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Murder Vampire Nighthawk" {
		t.Errorf("chose %q, want the Nighthawk: Elenda's death makes twelve lifelink Vampires", got)
	}
}

// C 13017 ns R11: Generous Gift on a Hangarback Walker with five
// counters made five Thopters, over a Mycoloth.
func TestKillGoesPastHangarbackWalker(t *testing.T) {
	walker := creature(cardID(1), 1, "Hangarback Walker", 5, 5)
	walker.Counters = map[string]int{"+1/+1": 5}
	walker = selfDiesTokens(walker, "source_plus_one_counters", 0, 1, 1)
	myco := creature(cardID(2), 1, "Mycoloth", 4, 4)
	in := killChoice(t, walker, myco)
	if got := chose(t, in, decide(t, noVictimDies(), in)); got != "Murder Hangarback Walker" {
		t.Fatalf("without the price chose %q; the test no longer shows the difference", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Murder Mycoloth" {
		t.Errorf("chose %q, want Mycoloth: the Walker's death makes five Thopters", got)
	}
}

// Round 12's judged study: Wurmcoil Engine was the destroy's pick over a
// creature that leaves nothing. Its two 3/3s are declared.
func TestKillGoesPastWurmcoilEngine(t *testing.T) {
	wurm := selfDiesTokens(creature(cardID(1), 1, "Wurmcoil Engine", 6, 6, keywords("deathtouch", "lifelink")), "", 2, 3, 3)
	baloths := creature(cardID(2), 1, "Rampaging Baloths", 6, 6, keywords("trample"))
	in := killChoice(t, wurm, baloths)
	if got := chose(t, in, decide(t, noVictimDies(), in)); got != "Murder Wurmcoil Engine" {
		t.Fatalf("without the price chose %q; the test no longer shows the difference", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Murder Rampaging Baloths" {
		t.Errorf("chose %q, want the Baloths: Wurmcoil leaves two 3/3s", got)
	}
}

// #6665: Twitching Doll's "{T}, Sacrifice this creature: Create a 2/2
// green Spider creature token with reach for each counter on this
// creature" was never used: declared tokens were a flat weight, so three
// Spiders priced below the Doll. With three nest counters it is used
// after combat; with none it is not.
func TestTwitchingDollMakesItsSpiders(t *testing.T) {
	const label = "{T}, Sacrifice this creature: Create a 2/2 green Spider creature token with reach for each counter on this creature."
	board := func(counters int) aiseat.Input {
		doll := creature(cardID(1), 0, "Twitching Doll", 2, 2)
		doll.ManaCost = "{1}{G}"
		if counters > 0 {
			doll.Counters = map[string]int{"nest": counters}
		}
		doll.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: label, TapCost: true, SacrificeSelf: true,
			Purpose: &protocol.PurposeView{TokensCounted: "source_counters", CreatureTokenPower: 2, CreatureTokenToughness: 2}}}
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(append(forests(4, 40), doll)...), withTurn(6, 0, "postcombat_main"))
		v.Turn.PriorityHolder = 0
		return input(0, v, passMove(0), activateMove(t, 0, cardID(1), "Twitching Doll: "+label, nil))
	}
	in := board(3)
	d := decide(t, heuristic.New(), in)
	t.Logf("three counters %.2f, chose %q (%s)", rankValue(t, heuristic.New(), in, in.Moves[1].Label), in.Moves[d.Index].Label, d.Reason)
	if d.Index != 1 {
		t.Errorf("three counters: chose %q (%s), want the Spiders", in.Moves[d.Index].Label, d.Reason)
	}
	if d := decide(t, noVictimDies(), in); d.Index != 0 {
		t.Errorf("switch off: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
	if d := decide(t, heuristic.New(), board(0)); d.Index != 0 {
		t.Errorf("no counters: chose %q, want a pass", board(0).Moves[d.Index].Label)
	}
}
