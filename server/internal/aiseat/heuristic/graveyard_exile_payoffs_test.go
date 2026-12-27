package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8220 (judged-6e67dd6b-2169-s1): a graveyard exile is charged what the
// graveyard's owner is paid for it (graveyard_exile_payoffs.go).

func withoutLeavePayoffs() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.GraveyardExilePaysPayoffs = false
	return heuristic.NewWithConfig(cfg)
}

// leaveKonrad is `seat`'s Syr Konrad with only his graveyard-leaving row.
func leaveKonrad(seat int) protocol.CardView {
	c := konradOthers(cardID(50))
	c.Owner, c.Controller = seatID(seat).String(), seatID(seat).String()
	c.AbilityRows[0].Purpose.GraveyardLeavePayoff = &protocol.GraveyardLeavePayoffView{CreatureCards: true, DamageEachOpponent: 1}
	return c
}

// totemUnderKonrad: the bot, on `life`, may sacrifice an exile-all beside
// Syr Konrad, whose controller is `owner`. Seat 1's graveyard holds four
// creature cards and two others.
func totemUnderKonrad(t *testing.T, life, owner int) (aiseat.Input, string) {
	t.Helper()
	totem := relicOfProgenitus(cardID(1))
	yard := withGraveyard(ogre(cardID(20)), ogre(cardID(21)), ogre(cardID(22)), ogre(cardID(23)),
		spell(cardID(24), 1, "A", "{1}"), spell(cardID(25), 1, "B", "{1}"))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, yard), newSeat(2), newSeat(3)},
		withBattlefield(append(manaLands(2, 0, 100), totem, leaveKonrad(owner))...), withTurn(9, 0, "precombat_main"))
	m := activate(t, 0, totem.InstanceID, "exile all graveyards", nil)
	return input(0, v, passMove(0), m), m.Label
}

func TestAnExileAllIsChargedForSyrKonrad(t *testing.T) {
	for _, life := range []int{4, 5, 8} {
		in, exile := totemUnderKonrad(t, life, 1)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got == exile {
			t.Errorf("at %d life: exiled four creature cards into Syr Konrad", life)
		}
		if got := chose(t, in, decide(t, withoutLeavePayoffs(), in)); got != exile {
			t.Errorf("at %d life, switch off: chose %q; the test no longer shows the old exile", life, got)
		}
	}
	// At 4 life it is the bot's death, not a price.
	in, exile := totemUnderKonrad(t, 4, 1)
	if v := rankValue(t, heuristic.New(), in, exile); v > -500 {
		t.Errorf("lethal exile scores %g, want refused", v)
	}
}

// With life to spare the exile is still made, and a Konrad whose own
// graveyard is not the one exiled, or the bot's own, costs nothing.
func TestAnExileAllTheBotCanAffordIsMade(t *testing.T) {
	in, exile := totemUnderKonrad(t, 40, 1)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != exile {
		t.Errorf("at 40 life chose %q, want the exile", got)
	}
	for _, owner := range []int{0, 2} {
		in, exile := totemUnderKonrad(t, 4, owner)
		on, off := rankValue(t, heuristic.New(), in, exile), rankValue(t, withoutLeavePayoffs(), in, exile)
		if on != off {
			t.Errorf("seat %d's Konrad, seat 1's graveyard: %g with the switch, %g without", owner, on, off)
		}
	}
}

// A single declared pick is charged the same way: the creature card costs
// the bot a life, the noncreature card nothing.
func TestAOneCardExileIsChargedForSyrKonrad(t *testing.T) {
	big := creature(cardID(20), 1, "Ogre", 3, 3)
	tutor := spell(cardID(21), 1, "Demonic Tutor", "{1}{B}")
	vac := ghostVacuum(cardID(1), true)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(1)), newSeat(1, withGraveyard(big, tutor)), newSeat(2), newSeat(3)},
		withBattlefield(append(manaLands(2, 0, 100), vac, leaveKonrad(1))...), withTurn(7, 0, "postcombat_main"))
	at := func(c protocol.CardView) map[string]any {
		return map[string]any{"targets": []map[string]string{{"kind": "card", "id": c.InstanceID}}}
	}
	creaturePick := activate(t, 0, vac.InstanceID, "at the creature card", at(big))
	tutorPick := activate(t, 0, vac.InstanceID, "at the Tutor", at(tutor))
	in := input(0, v, passMove(0), creaturePick, tutorPick)
	if got := rankValue(t, heuristic.New(), in, creaturePick.Label); got > -500 {
		t.Errorf("at 1 life the creature card scores %g, want refused", got)
	}
	if got := rankValue(t, withoutLeavePayoffs(), in, creaturePick.Label); got <= 0 {
		t.Errorf("switch off the creature card scores %g; the test no longer shows the old pick", got)
	}
	on, off := rankValue(t, heuristic.New(), in, tutorPick.Label), rankValue(t, withoutLeavePayoffs(), in, tutorPick.Label)
	if on != off {
		t.Errorf("the Tutor scores %g with the switch, %g without", on, off)
	}
}
