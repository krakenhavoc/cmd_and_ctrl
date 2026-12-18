package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ninjutsu_bar_test.go — #6879: Mistblade Shinobi's {U} swap is priced
// at about +1, under InstantThreshold (1.50), and was taken 0 of 77
// times on table E. A ninjutsu before combat damage has no later window:
// it clears PassThreshold.

func mistbladeCard(id string) protocol.CardView {
	m := creature(id, 0, "Mistblade Shinobi", 1, 1)
	m.TypeLine = "Creature — Human Ninja"
	m.ManaCost = "{2}{U}"
	m.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Return target creature that player controls to its owner's hand"}}
	m.ZoneAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "Ninjutsu {U}", ManaCost: "{U}"}}
	return m
}

func TestTheBotSwapsAThopterForMistbladeBeforeDamage(t *testing.T) {
	thopter := creature(cardID(2), 0, "Thopter", 1, 1, keywords("flying"))
	thopter.IsToken = true
	v := newView([]protocol.PlayerView{newSeat(0, withHand(mistbladeCard(cardID(1)))), newSeat(1)},
		withBattlefield(append(manaLands(2, 0, 90), unblockedAttacker(thopter))...), withTurn(6, 0, "declare_blockers"))
	move := ninjutsuMove(t, cardID(1), cardID(2))
	in := input(0, v, passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != move.Label {
		t.Errorf("the bot chose %q: Mistblade's swap for a Thopter token, before damage", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.NinjutsuPassBar = false })
	if got := chose(t, in, decide(t, off, in)); got != passMove(0).Label {
		t.Fatalf("with NinjutsuPassBar off the bot chose %q; the control needs the swap under the instant bar", got)
	}
	// After damage the window's bar is the instant one again.
	v = newView([]protocol.PlayerView{newSeat(0, withHand(mistbladeCard(cardID(1)))), newSeat(1)},
		withBattlefield(append(manaLands(2, 0, 90), unblockedAttacker(thopter))...), withTurn(6, 0, "combat_damage"))
	in = input(0, v, passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("after damage the bot chose %q", got)
	}
}

// studentCard is Sakashima's Student in hand: a 0/0 that enters as a
// copy of any creature, with Ninjutsu {1}{U}.
func studentCard(id string) protocol.CardView {
	s := creature(id, 0, "Sakashima's Student", 0, 0)
	s.TypeLine = "Creature — Human Ninja"
	s.ManaCost = "{2}{U}{U}"
	s.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "May enter as a copy of another permanent."}}
	s.ZoneAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "Ninjutsu {1}{U}", ManaCost: "{1}{U}"}}
	return s
}

// #6879: Sakashima's Student was taken 0 of 57 times; its body was a
// 0/0. It is priced as the best creature it could copy.
func TestSakashimasStudentIsPricedByWhatItCopies(t *testing.T) {
	thopter := creature(cardID(2), 0, "Thopter", 1, 1, keywords("flying"))
	thopter.IsToken = true
	dragon := creature(cardID(30), 1, "Dragon", 6, 6, keywords("flying"))
	dragon.ManaCost = "{4}{R}{R}"
	board := func(extra ...protocol.CardView) protocol.GameView {
		bf := append(manaLands(2, 0, 90), unblockedAttacker(thopter))
		return newView([]protocol.PlayerView{newSeat(0, withHand(studentCard(cardID(1)))), newSeat(1)},
			withBattlefield(append(bf, extra...)...), withTurn(6, 0, "declare_blockers"))
	}
	move := ninjutsuMove(t, cardID(1), cardID(2))
	in := input(0, board(dragon), passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != move.Label {
		t.Errorf("with a 6/6 Dragon to copy the bot chose %q", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.NinjutsuPassBar = false })
	if got := chose(t, in, decide(t, off, in)); got != passMove(0).Label {
		t.Fatalf("with NinjutsuPassBar off the bot chose %q; the control prices a 0/0", got)
	}
	// Nothing but the Thopter it returns: the Student would die a 0/0.
	in = input(0, board(), passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("with nothing to copy the bot chose %q", got)
	}
}
