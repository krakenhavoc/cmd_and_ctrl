package heuristic_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_cost_gains_test.go pins Config.DiscardCostSeesGains (#8544,
// discard_cost_gains.go): a discard cost credits what the creature does in
// the graveyard, here the Exhume in hand that returns it.

const survivalLabel = "{G}, Discard a creature card: Search your library for a creature card, reveal that card, put it into your hand, then shuffle."

func survival(id string) protocol.CardView {
	answers := []string{"value"}
	return protocol.CardView{
		InstanceID: id, Name: "Survival of the Fittest", TypeLine: "Enchantment",
		Owner: seatID(0).String(), Controller: seatID(0).String(), ManaCost: "{1}{G}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: survivalLabel, ManaCost: "{G}",
			Purpose: &protocol.PurposeView{Answers: &answers, Tutors: 1}}},
	}
}

func sheoldredInHand(id string) protocol.CardView {
	c := creature(id, 0, "Sheoldred, Whispering One", 6, 6, keywords("swampwalk"))
	c.TypeLine = "Legendary Creature — Phyrexian Praetor"
	c.ManaCost = "{5}{B}{B}"
	return c
}

// survivalValues is the value of Survival discarding Sheoldred, and of
// passing, on seed 19400004's turn 4: Survival and five lands out, no
// creature card in any graveyard, `extra` in hand beside Sheoldred.
func survivalValues(t *testing.T, pol *heuristic.Policy, extra ...protocol.CardView) (act, pass float64) {
	t.Helper()
	sheo := cardID(40)
	hand := append([]protocol.CardView{sheoldredInHand(sheo)}, extra...)
	bf := append([]protocol.CardView{survival(cardID(1))}, manaLandsAnyColour(5)...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(bf...), withTurn(4, 0, "postcombat_main"))
	in := input(0, v, passMove(0), discardActivation(t, 0, cardID(1), survivalLabel, sheo))
	vals := map[int]float64{}
	for _, c := range pol.Rank(context.Background(), in) {
		vals[c.Index] = c.Value
	}
	return vals[1], vals[0]
}

func noDiscardCostGains() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.DiscardCostSeesGains = false })
}

func TestSurvivalBinsSheoldredWithExhumeInHand(t *testing.T) {
	if act, pass := survivalValues(t, heuristic.New(), exhume(cardID(41))); act <= pass {
		t.Errorf("Survival discarding Sheoldred with Exhume in hand is %.2f, pass %.2f: want it taken", act, pass)
	}
	if act, pass := survivalValues(t, noDiscardCostGains(), exhume(cardID(41))); act > pass {
		t.Errorf("with the switch off Survival is %.2f over pass %.2f: want the old decline", act, pass)
	}
	if act, pass := survivalValues(t, heuristic.New()); act > pass {
		t.Errorf("Survival discarding Sheoldred with no Exhume is %.2f, pass %.2f: want it declined", act, pass)
	}
}

// An opponent's graveyard holding a bigger creature card makes Exhume a
// gift, so binning Sheoldred for it is credited nothing.
func TestSurvivalCreditIsNetOfTheOpponentsReturns(t *testing.T) {
	sheo := cardID(40)
	big := graveyardCardView(cardID(50), 1, "Archon of Cruelty", "Creature — Archon", "{6}{B}{B}", withPT(6, 6))
	big.Abilities = []string{"flying"}
	gift := func(pol *heuristic.Policy) float64 {
		hand := []protocol.CardView{sheoldredInHand(sheo), exhume(cardID(41))}
		bf := append([]protocol.CardView{survival(cardID(1))}, manaLandsAnyColour(5)...)
		v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withGraveyard(big, graveyardCardView(cardID(51), 1, "Grave Titan", "Creature — Giant", "{4}{B}{B}", withPT(6, 6))))},
			withBattlefield(bf...), withTurn(4, 0, "postcombat_main"))
		in := input(0, v, passMove(0), discardActivation(t, 0, cardID(1), survivalLabel, sheo))
		for _, c := range pol.Rank(context.Background(), in) {
			if c.Index == 1 {
				return c.Value
			}
		}
		return 0
	}
	alone, _ := survivalValues(t, heuristic.New(), exhume(cardID(41)))
	if g := gift(heuristic.New()); g >= alone {
		t.Errorf("Survival with the opponents' Archon and Grave Titan to return is %.2f, alone %.2f: want less credit", g, alone)
	}
}

// Living Death in hand returns every creature card of the graveyards, so
// the binned Sheoldred is credited too.
func TestSurvivalBinsSheoldredWithLivingDeathInHand(t *testing.T) {
	ld := spell(cardID(42), 0, "Living Death", "{3}{B}{B}")
	ld.TypeLine = "Sorcery"
	ld.Purpose = &protocol.PurposeView{ReturnsGraveyardCreatures: true}
	if act, pass := survivalValues(t, heuristic.New(), ld); act <= pass {
		t.Errorf("Survival discarding Sheoldred with Living Death in hand is %.2f, pass %.2f: want it taken", act, pass)
	}
	if act, pass := survivalValues(t, noDiscardCostGains(), ld); act > pass {
		t.Errorf("with the switch off Survival is %.2f over pass %.2f: want the old decline", act, pass)
	}
}

// The enumerator offers one discard payment, the seat's cheapest by its
// fuel order (#2016), so the order must see the Exhume too: asked as a
// discard, Sheoldred is cheaper than an Elvish Mystic, and asked as any
// other cost (an exile from hand) she is not.
func TestSurvivalOffersSheoldredWithExhumeInHand(t *testing.T) {
	sheo, mystic := cardID(40), cardID(43)
	m := creature(mystic, 0, "Elvish Mystic", 1, 1)
	m.ManaCost = "{G}"
	hand := []protocol.CardView{sheoldredInHand(sheo), m, exhume(cardID(41))}
	bf := append([]protocol.CardView{survival(cardID(1))}, manaLandsAnyColour(5)...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(bf...), withTurn(4, 0, "postcombat_main"))
	in := input(0, v)
	price := func(pol *heuristic.Policy, id string, discard bool) float64 {
		return pol.CostFuelPrice(in)(legal.TargetCandidate{ID: uuid.MustParse(id), Discard: discard})
	}
	if s, e := price(heuristic.New(), sheo, true), price(heuristic.New(), mystic, true); s >= e {
		t.Errorf("as a discard Sheoldred fuels at %.2f, Elvish Mystic %.2f: want Sheoldred offered first", s, e)
	}
	if s, e := price(heuristic.New(), sheo, false), price(heuristic.New(), mystic, false); s <= e {
		t.Errorf("as an exile Sheoldred fuels at %.2f, Elvish Mystic %.2f: want her kept", s, e)
	}
	if s, e := price(noDiscardCostGains(), sheo, true), price(noDiscardCostGains(), mystic, true); s <= e {
		t.Errorf("switch off, as a discard Sheoldred fuels at %.2f, Elvish Mystic %.2f: want the old order", s, e)
	}
}
