package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ownSpellTaxTable is judged141's seed 14110302 shape (#10162): the bot
// (seat 0) in its own precombat main with its own Assassin's Trophy on
// the stack at an opponent's 8/8 flier, two Forests untapped and Beast
// Within in hand, castable at seat 3's tapped Dragon. Seat 3 has three
// Islands, untapped when `open`, and `hand` cards.
func ownSpellTaxTable(t *testing.T, open bool, hand int) aiseat.Input {
	t.Helper()
	beast := spell(cardID(1), 0, "Beast Within", "{2}{G}")
	beast.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	trophy := spell(cardID(2), 0, "Assassin's Trophy", "{B}{G}")
	trophy.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	flier := creature(cardID(20), 1, "Wan Shi Tong", 8, 8, keywords("flying"))
	dragon := creature(cardID(30), 3, "Dragonlord Ojutai", 5, 4, keywords("flying"), tapped())
	cards := []protocol.CardView{flier, dragon}
	for i := range 3 {
		f := land(cardID(100+i), 0)
		f.Name, f.TypeLine = "Forest", "Basic Land — Forest"
		f.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{G}"}}
		cards = append(cards, f)
	}
	for i := range 3 {
		is := land(cardID(200+i), 3)
		is.Name, is.TypeLine, is.Tapped = "Island", "Basic Land — Island", !open
		is.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{U}"}}
		cards = append(cards, is)
	}
	third := newSeat(3)
	if hand > 0 {
		third = newSeat(3, withHandCount(hand))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(beast), withLife(8)), newSeat(1), newSeat(2, withEliminated()), third},
		withBattlefield(cards...),
		withStack(trophy),
		withStackItems(protocol.StackItemView{ID: "item-trophy", Kind: "spell", Controller: trophy.Controller, SourceCardID: trophy.InstanceID,
			Targets: []protocol.TargetRefView{{Kind: "card", ID: flier.InstanceID}}}),
		withTurn(11, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, beast.InstanceID, "Cast Beast Within targeting Dragonlord Ojutai", cardTarget(dragon.InstanceID)))
}

// ownSpellTaxConfig is ownStackConfig with HoldInstantRemoval off: the
// table's Beast Within would otherwise wait for an opponent's turn
// whatever the stack holds (the seed's cast was #10007's release, which
// reads Ojutai's untap hexproof). These tests isolate the own-spell wait;
// judged-b15e6dbe-1764-s2 is the seed's window.
func ownSpellTaxConfig() heuristic.Config {
	c := ownStackConfig()
	c.HoldInstantRemoval = false
	return c
}

func ownSpellTaxPolicy() *heuristic.Policy { return heuristic.NewWithConfig(ownSpellTaxConfig()) }

func withoutCastWaitsBesideOwnSpell() *heuristic.Policy {
	c := ownSpellTaxConfig()
	c.CastWaitsBesideOwnSpell = false
	return heuristic.NewWithConfig(c)
}

// With the Trophy on the stack and seat 3's Islands open beside a hand of
// cards, Beast Within waits: priority comes back once the Trophy
// resolves, and the mana stays for a pay-unless counter's tax.
func TestCastWaitsBesideOwnSpellAgainstOpenMana(t *testing.T) {
	in := ownSpellTaxTable(t, true, 4)
	if d := decide(t, withoutCastWaitsBesideOwnSpell(), in); d.Index != 1 {
		t.Fatalf("switch off: chose %q (%s), want Beast Within cast: the test shows nothing", in.Moves[d.Index].Label, d.Reason)
	}
	if d := decide(t, ownSpellTaxPolicy(), in); d.Index != 0 {
		t.Errorf("chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
}

// Seat 3's Islands tapped, or its hand empty: nobody can answer the
// Trophy, so Beast Within is cast as before.
func TestCastBesideOwnSpellWhenNoOpponentCanAnswer(t *testing.T) {
	for _, tc := range []struct {
		name string
		open bool
		hand int
	}{{"islands tapped", false, 4}, {"no cards", true, 0}} {
		in := ownSpellTaxTable(t, tc.open, tc.hand)
		if d := decide(t, ownSpellTaxPolicy(), in); d.Index != 1 {
			t.Errorf("%s: chose %q (%s), want Beast Within cast", tc.name, in.Moves[d.Index].Label, d.Reason)
		}
	}
}

func TestCastWaitsBesideOwnSpellIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().CastWaitsBesideOwnSpell || !heuristic.DefaultConfig().CastWaitsBesideOwnSpell {
		t.Error("CastWaitsBesideOwnSpell: want on in DefaultConfig and off in BaselineConfig")
	}
}
