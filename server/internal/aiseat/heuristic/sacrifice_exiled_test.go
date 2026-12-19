package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/rules"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_exiled_test.go is #6850's Config.SacrificeExiledAnyway: a
// creature an opponent's exile on the stack is about to take is
// sacrificed in response, for the death triggers the exile would lose.

func noExiledSacrifice() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.SacrificeExiledAnyway = false
	return heuristic.NewWithConfig(c)
}

// selfDeathPayoff is a creature whose own row pays when it or another
// creature dies (Butcher of Malakir, Syr Konrad).
func selfDeathPayoff(id, name string, p, t int) protocol.CardView {
	c := creature(id, 0, name, p, t)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "dies",
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true}}}
	return c
}

// exileSpell is an opponent's exile removal on the stack aimed at target,
// declared as the catalog declares Anguished Unmaking.
func exileSpell(controller int, spellID, name, target string) (protocol.CardView, protocol.StackItemView) {
	c, item := removal(controller, spellID, target)
	c.Name = name
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true}
	return c, item
}

func altarMove(t *testing.T, altar, sac string) legal.Move {
	return legal.Move{
		Type: legal.TypeActivateManaAbility, Player: seatID(0), Kind: legal.KindMana,
		Label: "Ashnod's Altar: add {C}{C}, sacrificing Syr Konrad", Source: uuid.MustParse(altar),
		Params: mustJSON(t, map[string]any{"card_id": altar, "ability_index": 0, "sacrifice_ids": []string{sac}}),
	}
}

// M1 30125: Anguished Unmaking at Butcher of Malakir with an outlet out.
// The bot sacrifices Butcher in response; with the switch off it passed.
func TestButcherIsSacrificedUnderAnguishedUnmaking(t *testing.T) {
	seer := viscera(cardID(1), 0)
	butcher := selfDeathPayoff(cardID(2), "Butcher of Malakir", 5, 4)
	unmaking, item := exileSpell(1, cardID(9), "Anguished Unmaking", cardID(2))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(5)), newSeat(1)},
		withBattlefield(seer, butcher), withStack(unmaking), withStackItems(item),
		withTurn(11, 1, "precombat_main"))
	in := input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Butcher", cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Sacrifice Butcher" {
		t.Errorf("the heuristic chose %q, want to sacrifice Butcher in response", got)
	}
	if got := chose(t, in, decide(t, noExiledSacrifice(), in)); got != "Pass priority" {
		t.Errorf("with SacrificeExiledAnyway off the heuristic chose %q; the test no longer shows #6850", got)
	}
}

// M6 30618: Swords to Plowshares at Syr Konrad with only Ashnod's Altar
// out. Layer A lets the window through and the Altar sacrifices Konrad.
func TestSyrKonradIsSacrificedToTheAltarUnderSwords(t *testing.T) {
	altar := rock(cardID(1), 0, "Ashnod's Altar", "{3}")
	konrad := selfDeathPayoff(cardID(2), "Syr Konrad, the Grim", 5, 4)
	swords, item := exileSpell(1, cardID(9), "Swords to Plowshares", cardID(2))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(altar, konrad), withStack(swords), withStackItems(item),
		withTurn(10, 1, "precombat_main"))
	in := input(0, v, passMove(0), altarMove(t, cardID(1), cardID(2)))
	if vd := rules.ResolveWith(in, rules.Options{ManaSacrificeAnswers: true}); vd.Absorbed() {
		t.Fatalf("Layer A took the window (%s), want it escalated", vd.Rule)
	}
	if vd := rules.Resolve(in); !vd.Absorbed() || vd.Rule != rules.RuleManaOnly {
		t.Errorf("Layer A without the option gave %+v, want mana-only as before", vd)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Ashnod's Altar: add {C}{C}, sacrificing Syr Konrad" {
		t.Errorf("the heuristic chose %q, want the Altar's sacrifice", got)
	}
	if got := chose(t, in, decide(t, noExiledSacrifice(), in)); got != "Pass priority" {
		t.Errorf("with SacrificeExiledAnyway off the heuristic chose %q; the test no longer shows #6850", got)
	}
}

// With no removal on the stack neither is sacrificed, and Layer A passes
// the Altar's float.
func TestNothingIsSacrificedWithoutRemovalOnTheStack(t *testing.T) {
	seer := viscera(cardID(1), 0)
	altar := rock(cardID(3), 0, "Ashnod's Altar", "{3}")
	butcher := selfDeathPayoff(cardID(2), "Butcher of Malakir", 5, 4)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(seer, altar, butcher), withTurn(11, 1, "precombat_main"))
	in := input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Butcher", cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want a pass", got)
	}
	in = input(0, v, passMove(0), altarMove(t, cardID(3), cardID(2)))
	if vd := rules.ResolveWith(in, rules.Options{ManaSacrificeAnswers: true}); !vd.Absorbed() || vd.Rule != rules.RuleManaOnly {
		t.Errorf("Layer A gave %+v, want mana-only", vd)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want a pass", got)
	}
}

// A destroy at the creature keeps the dying-anyway price: its death
// triggers happen either way.
func TestADestroyIsNotReadAsAnExile(t *testing.T) {
	seer := viscera(cardID(1), 0)
	bear := creature(cardID(2), 0, "Bear", 2, 2)
	murder, item := removal(1, cardID(9), cardID(2))
	murder.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(seer, bear), withStack(murder), withStackItems(item),
		withTurn(11, 1, "precombat_main"))
	in := input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Bear", cardID(2)))
	const lbl = "Sacrifice Bear"
	if on, off := rankValue(t, heuristic.New(), in, lbl), rankValue(t, noExiledSacrifice(), in, lbl); on != off {
		t.Errorf("the sacrifice under a destroy priced %.3f, want %.3f as before", on, off)
	}
}

// M3 30305: an opponent's Vraska, Betrayal's Sting −2 at Sun Titan, which
// turns it into a Treasure without it dying. The row declares
// RemovesByExile (#6850's steal, tuck and Treasure clause), so the bot
// sacrifices the creature in response, as under an exile.
func TestSunTitanIsSacrificedUnderVraskasMinusTwo(t *testing.T) {
	const label = "−2: Target creature becomes a Treasure artifact with \"{T}, Sacrifice this artifact: Add one mana of any color\" and loses all other card types and abilities."
	seer := viscera(cardID(1), 0)
	titan := selfDeathPayoff(cardID(2), "Sun Titan", 6, 6)
	vraska := creature(cardID(9), 1, "Vraska, Betrayal's Sting", 0, 0)
	vraska.TypeLine = "Legendary Planeswalker — Vraska"
	vraska.ActivatedAbilities = []protocol.ActivatedAbilityView{{Label: label,
		Purpose: &protocol.PurposeView{RemovesByExile: true}}}
	item := protocol.StackItemView{ID: "item-vraska", Kind: "activated", Controller: seatID(1).String(),
		SourceCardID: vraska.InstanceID, Label: label, Targets: []protocol.TargetRefView{{Kind: "card", ID: titan.InstanceID}}}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(seer, titan, vraska), withStackItems(item),
		withTurn(8, 1, "precombat_main"))
	in := input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Sun Titan", cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Sacrifice Sun Titan" {
		t.Errorf("the heuristic chose %q, want to sacrifice Sun Titan in response", got)
	}
	// Without the declaration the row reads as before: a pass.
	in.View.Battlefield.Cards[2].ActivatedAbilities[0].Purpose = nil
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("with the row undeclared the heuristic chose %q; the test no longer shows #6850", got)
	}
}
