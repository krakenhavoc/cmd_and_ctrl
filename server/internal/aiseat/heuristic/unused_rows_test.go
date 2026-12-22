package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// unused_rows_test.go is #6665's Config.PriceUnusedRows.

func unusedRows() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceUnusedRows = false })
}

// checkRow decides in with today's bot and with the switch off.
func checkRow(t *testing.T, name string, in aiseat.Input, want, off string) {
	t.Helper()
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != want {
		t.Errorf("%s: chose %q (%s), want %q", name, chose(t, in, d), d.Reason, want)
	}
	if got := chose(t, in, decide(t, unusedRows(), in)); got != off {
		t.Errorf("%s: with the switch off chose %q, want %q", name, got, off)
	}
}

func withAbility(c protocol.CardView, row protocol.ActivatedAbilityView) protocol.CardView {
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{row}
	return c
}

const passLabel = "Pass priority"

func voidCard(id int, name, cost string, power, toughness int) protocol.CardView {
	c := creature(cardID(id), 1, name, power, toughness)
	c.ManaCost, c.Counters = cost, map[string]int{"void": 1}
	return c
}

// Dauthi Voidwalker is given up for a card worth more than it, and not with
// nothing or little in exile.
func TestVoidwalkerPlaysTheDearestVoidCard(t *testing.T) {
	build := func(exile ...protocol.CardView) aiseat.Input {
		dauthi := withAbility(creature(cardID(1), 0, "Dauthi Voidwalker", 3, 2), protocol.ActivatedAbilityView{
			Label: "{T}, Sacrifice this creature: play a void card", TapCost: true, SacrificeSelf: true, Purpose: &protocol.PurposeView{FreePlayExiled: "void"}})
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withTurn(9, 0, "postcombat_main"), withBattlefield(append([]protocol.CardView{dauthi}, lands(3)...)...))
		v.Exile.Cards = exile
		return input(0, v, passMove(0), activateMove(t, 0, dauthi.InstanceID, "dauthi", nil))
	}
	checkRow(t, "a ten-drop", build(voidCard(20, "Titan", "{8}{R}{R}", 10, 10)), "dauthi", passLabel)
	checkRow(t, "nothing exiled", build(), passLabel, passLabel)
	mine := voidCard(20, "Titan", "{8}{R}{R}", 10, 10)
	mine.Owner = seatID(0).String()
	checkRow(t, "the bot's own card", build(mine), passLabel, passLabel)
}

// Eladamri puts in a creature the bot cannot pay for.
func TestEladamriPutsInTheDearCreature(t *testing.T) {
	build := func(hand ...protocol.CardView) aiseat.Input {
		e := withAbility(creature(cardID(1), 0, "Eladamri, Korvecdal", 3, 3), protocol.ActivatedAbilityView{
			Label: "{G}, {T}, Tap two untapped creatures you control: Reveal", TapCost: true, ManaCost: "{G}", Purpose: &protocol.PurposeView{PutsCreatureFromHandOrTop: true}})
		v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withTurn(9, 0, "postcombat_main"), withBattlefield(append([]protocol.CardView{e}, lands(3)...)...))
		return input(0, v, passMove(0), activateMove(t, 0, e.InstanceID, "eladamri", &legal.MoveCost{Mana: "{G}"}))
	}
	big := creature(cardID(20), 0, "Colossus", 9, 9, keywords("trample"))
	big.ManaCost = "{7}{G}{G}"
	checkRow(t, "a nine-drop in hand", build(big), "eladamri", passLabel)
	spell := permanent(cardID(40), "Monument", "Artifact")
	spell.ManaCost = "{9}"
	checkRow(t, "no creature", build(spell), passLabel, passLabel)
}

// Lobelia's modes: a free play of what it exiled, else the drain.
func TestLobeliaPicksItsMode(t *testing.T) {
	build := func(life int, exile ...protocol.CardView) aiseat.Input {
		l := withAbility(creature(cardID(1), 0, "Lobelia", 2, 2), protocol.ActivatedAbilityView{Label: "{T}, Sacrifice an artifact: Choose one", TapCost: true,
			Modes: &protocol.ModeSpecView{Options: []protocol.ModeOptionView{
				{Label: "play", Purpose: &protocol.PurposeView{FreePlayExiled: "source"}},
				{Label: "drain", Purpose: &protocol.PurposeView{LoseLifeEachOpponent: 2, LifeGain: 2}}}}})
		clue := permanent(cardID(10), "Clue", "Token Artifact — Clue")
		clue.IsToken = true
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(life)), newSeat(2, withLife(life)), newSeat(3, withLife(life))}, withTurn(9, 0, "postcombat_main"), withBattlefield(append([]protocol.CardView{l, clue}, lands(3)...)...))
		v.Exile.Cards = exile
		moves := []legal.Move{passMove(0)}
		for i, label := range []string{"play", "drain"} {
			m := activateMove(t, 0, l.InstanceID, label, nil)
			m.Params = mustJSON(t, map[string]any{"source_card_id": l.InstanceID, "ability_index": 0, "modes": []int{i}, "sacrifice_ids": []string{clue.InstanceID}})
			moves = append(moves, m)
		}
		return input(0, v, moves...)
	}
	titan := creature(cardID(20), 1, "Titan", 10, 10)
	titan.ManaCost, titan.ExiledWith = "{8}{R}{R}", cardID(1)
	checkRow(t, "a Titan exiled", build(40, titan), "play", passLabel)
	checkRow(t, "nothing exiled, low opponents", build(4), "drain", passLabel)
	checkRow(t, "nothing exiled, healthy opponents", build(40), passLabel, passLabel)
}

// Perception Bobblehead looks at one card for each Bobblehead.
func TestBobbleheadLookGrowsWithBobbleheads(t *testing.T) {
	price := func(p *heuristic.Policy, n int) float64 {
		var bf []protocol.CardView
		for i := range n {
			bf = append(bf, permanent(cardID(1+i), "Perception Bobblehead", "Artifact — Bobblehead"))
		}
		bf[0] = withAbility(bf[0], protocol.ActivatedAbilityView{Label: "{3}, {T}: Look at the top X cards of your library", TapCost: true, ManaCost: "{3}",
			Purpose: &protocol.PurposeView{FreeCastTop: "Bobblehead", FreeCastMaxManaValue: 3}})
		v := newView([]protocol.PlayerView{newSeat(0, withLibraryCount(60)), newSeat(1)}, withTurn(9, 0, "postcombat_main"),
			withBattlefield(append(bf, lands(5)...)...))
		in := input(0, v, passMove(0), activateMove(t, 0, cardID(1), "look", &legal.MoveCost{Mana: "{3}"}))
		return rankValue(t, p, in, "look")
	}
	if one, three := price(heuristic.New(), 1), price(heuristic.New(), 3); three <= one || one <= 0 {
		t.Errorf("one Bobblehead prices %.2f and three %.2f, want more for three and something for one", one, three)
	}
	if one, three := price(unusedRows(), 1), price(unusedRows(), 3); one != three {
		t.Errorf("with the switch off the look prices %.2f and %.2f; the test shows no difference", one, three)
	}
}
