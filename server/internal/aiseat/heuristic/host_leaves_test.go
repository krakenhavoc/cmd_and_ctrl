package heuristic_test

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// host_leaves_test.go — #7865: an attachment on a creature that a delayed
// trigger takes away this turn.

func withoutLeavingHosts() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceLeavingHosts = false })
}

// leaving is Echoing Assault's delayed trigger on the creature id.
func leaving(id, how string) viewOpt {
	return withDelayed(protocol.DelayedTriggerView{
		ID: "d1", Controller: seatID(0).String(), At: "end", Cards: []string{id},
		Removes: &protocol.DelayedRemovalView{How: how, Cards: []string{id}},
	})
}

func onHost(id string) cardOpt {
	return func(c *protocol.CardView) { c.AttachedTo = &protocol.TargetRefView{Kind: "card", ID: id} }
}

// theToken is seed 7862001, turn 11, cut down: Equipment on Scion of
// Calamity, and Echoing Assault's 8/8 token copy beside it.
func theToken(t *testing.T, step string, eq protocol.CardView, tokenOpts []cardOpt, opts ...viewOpt) (protocol.GameView, []legal.Move) {
	t.Helper()
	all := append([]viewOpt{
		withTurn(11, 0, step),
		withBattlefield(
			creature(cardID(1), 0, "Scion of Calamity", 5, 4),
			creature(cardID(2), 0, "Rolling Hamsphere", 8, 8, tokenOpts...),
			eq,
			creature(cardID(20), 1, "Grizzly Bears", 2, 2),
			land(cardID(10), 0),
		),
	}, opts...)
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, all...),
		[]legal.Move{passMove(0), equipOnto(t, cardID(4), cardID(2), "the token")}
}

func collar(opts ...cardOpt) protocol.CardView {
	c := grantingEquipment(cardID(4), "Basilisk Collar", "{2}", "Attached creature has deathtouch and lifelink.")
	for _, o := range opts {
		o(&c)
	}
	return c
}

func pickLeaving(t *testing.T, p *heuristic.Policy, v protocol.GameView, moves []legal.Move) string {
	t.Helper()
	in := input(0, v, moves...)
	return chose(t, in, decide(t, p, in))
}

func TestNoEquipOntoACreatureThatLeavesAfterCombat(t *testing.T) {
	for _, how := range []string{"sacrifice", "exile", "hand"} {
		for name, eq := range map[string]protocol.CardView{
			"move":        collar(onHost(cardID(1))),
			"first equip": collar(),
		} {
			v, moves := theToken(t, "postcombat_main", eq, []cardOpt{tapped()}, leaving(cardID(2), how))
			if got := pickLeaving(t, heuristic.New(), v, moves); got == "Equip onto the token" {
				t.Errorf("%s, %s: the bot chose %q, and the Collar falls off at the end step", how, name, got)
			}
			if got := pickLeaving(t, withoutLeavingHosts(), v, moves); got != "Equip onto the token" {
				t.Errorf("%s, %s: with the switch off the bot chose %q; the switch is not what fixes it", how, name, got)
			}
		}
	}
}

// Without the declaration (an older server or a trigger that declares
// nothing) the move is priced as before.
func TestAHostNothingRemovesKeepsItsPrice(t *testing.T) {
	v, moves := theToken(t, "postcombat_main", collar(onHost(cardID(1))), []cardOpt{tapped()},
		withDelayed(protocol.DelayedTriggerView{ID: "d1", At: "end", Label: "Echoing Assault — sacrifice the token", Cards: []string{cardID(2)}}))
	if got := pickLeaving(t, heuristic.New(), v, moves); got != "Equip onto the token" {
		t.Errorf("the bot chose %q", got)
	}
}

// Using the Equipment for this turn's attack stays allowed: moved to it,
// or put on it when it is the only creature. A first equip with a choice
// goes on the creature that stays.
func TestEquipForTheAttackOfACreatureThatLeaves(t *testing.T) {
	hammer := func(opts ...cardOpt) protocol.CardView {
		c := grantingEquipment(cardID(4), "Loxodon Warhammer", "{3}", "Attached creature gets +3/+0.", "Attached creature has trample and lifelink.")
		for _, o := range opts {
			o(&c)
		}
		return c
	}
	v, moves := theToken(t, "precombat_main", hammer(onHost(cardID(1))), nil, leaving(cardID(2), "sacrifice"))
	if got := pickLeaving(t, heuristic.New(), v, moves); got != "Equip onto the token" {
		t.Errorf("move: before combat the bot chose %q, want the equip for the attack", got)
	}
	v, moves = theToken(t, "precombat_main", hammer(), nil, leaving(cardID(2), "sacrifice"))
	alone := v
	alone.Battlefield.Cards = slices.Clone(v.Battlefield.Cards[1:])
	if got := pickLeaving(t, heuristic.New(), alone, moves); got != "Equip onto the token" {
		t.Errorf("only creature: before combat the bot chose %q, want the equip for the attack", got)
	}
	moves = append(moves, equipOnto(t, cardID(4), cardID(1), "Scion"))
	if got := pickLeaving(t, heuristic.New(), v, moves); got != "Equip onto Scion" {
		t.Errorf("first equip: the bot chose %q, want the creature that stays", got)
	}
	v, moves = theToken(t, "precombat_main", hammer(onHost(cardID(1))), []cardOpt{sick()}, leaving(cardID(2), "sacrifice"))
	if got := pickLeaving(t, heuristic.New(), v, moves); got == "Equip onto the token" {
		t.Error("the bot equipped a creature that can't attack before it leaves")
	}
}

// A haste Equipment gives a summoning-sick creature its one attack.
func TestHasteForTheOneAttackOfACreatureThatLeaves(t *testing.T) {
	v, moves := theToken(t, "precombat_main", liveGreaves(cardID(4)), []cardOpt{sick()}, leaving(cardID(2), "exile"))
	if got := pickLeaving(t, heuristic.New(), v, moves); got != "Equip onto the token" {
		t.Errorf("the bot chose %q, want Greaves for the attack", got)
	}
}

// Skullclamp draws two when the token is sacrificed, not when it is exiled.
func TestSkullclampOnASacrificedCreatureKeepsItsPrice(t *testing.T) {
	clamp := grantingEquipment(cardID(4), "Skullclamp", "{1}", "Attached creature gets +1/-1.")
	clamp.AbilityRows = append(clamp.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: "Draw two cards"})
	v, moves := theToken(t, "postcombat_main", clamp, []cardOpt{tapped()}, leaving(cardID(2), "sacrifice"))
	if got := pickLeaving(t, heuristic.New(), v, moves); got != "Equip onto the token" {
		t.Errorf("sacrificed: the bot chose %q", got)
	}
	v, moves = theToken(t, "postcombat_main", clamp, []cardOpt{tapped()}, leaving(cardID(2), "exile"))
	if got := pickLeaving(t, heuristic.New(), v, moves); got == "Equip onto the token" {
		t.Error("exiled: the clamp draws nothing, and the bot equipped it")
	}
}

func TestBuffAuraOnACreatureThatLeaves(t *testing.T) {
	aura := protocol.CardView{
		InstanceID: cardID(5), Name: "Ethereal Armor", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment — Aura", ManaCost: "{W}", KnownByYou: true,
		Purpose: &protocol.PurposeView{Aura: "benefit"},
	}
	statics("Attached creature gets +2/+2.")(&aura)
	board := func(step string, opts ...viewOpt) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0, withHand(aura)), newSeat(1)}, append([]viewOpt{
			withTurn(11, 0, step),
			withBattlefield(
				creature(cardID(1), 0, "Scion of Calamity", 3, 3),
				creature(cardID(2), 0, "Rolling Hamsphere", 8, 8, tapped()),
				land(cardID(10), 0),
			),
		}, opts...)...)
	}
	token := castMove(t, 0, cardID(5), "Aura on the token", cardTarget(cardID(2)))
	scion := castMove(t, 0, cardID(5), "Aura on Scion", cardTarget(cardID(1)))

	v := board("postcombat_main", leaving(cardID(2), "sacrifice"))
	if got := pickLeaving(t, heuristic.New(), v, []legal.Move{passMove(0), token}); got == "Aura on the token" {
		t.Error("the bot enchanted a creature that leaves at the end step")
	}
	if got := pickLeaving(t, withoutLeavingHosts(), v, []legal.Move{passMove(0), token}); got != "Aura on the token" {
		t.Errorf("with the switch off the bot chose %q; the switch is not what fixes it", got)
	}
	if got := pickLeaving(t, heuristic.New(), v, []legal.Move{passMove(0), token, scion}); got != "Aura on Scion" {
		t.Errorf("the bot chose %q, want the creature that stays", got)
	}
}
