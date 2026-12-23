package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// empty_activations_test.go pins Config.RefuseEmptyActivations (#7183):
// an activation whose only result on this board is a loss is not made.

func emptyActivationsOff() *heuristic.Policy {
	off := heuristic.DefaultConfig()
	off.RefuseEmptyActivations = false
	return heuristic.NewWithConfig(off)
}

const hourglassRow = "{T}, Remove X time counters from this artifact and exile it: Return each nonland permanent card with mana value X from your graveyard to the battlefield. Activate only as a sorcery."

// hourglass is Hourglass of the Lost as the wire sends it: an undeclared
// row that taps, removes X time counters and exiles the artifact.
func hourglass(id string, timeCounters int) protocol.CardView {
	c := artifact(id, 0, "Hourglass of the Lost")
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: hourglassRow, TapCost: true, SorcerySpeed: true,
		CounterCostView: protocol.CounterCostView{CounterCostKind: "time", CounterCostSelf: true, CounterCostVariable: true},
		ExileSelf:       true,
	}}
	if timeCounters > 0 {
		c.Counters = map[string]int{"time": timeCounters}
	}
	return c
}

// judged-9d3d033c-616-s0: Hourglass of the Lost had just entered with no
// time counters, and the bot exiled it at X = 0.
func TestHourglassIsNotExiledAtXZero(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(hourglass(cardID(1), 0), land(cardID(10), 0)), withTurn(1, 0, "precombat_main"))
	move := activate(t, 0, cardID(1), "Hourglass of the Lost: "+hourglassRow, nil)
	in := input(0, v, passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("chose %q: at X = 0 the Hourglass only exiles itself", got)
	}
	if got := chose(t, in, decide(t, emptyActivationsOff(), in)); got != move.Label {
		t.Errorf("RefuseEmptyActivations off chose %q, want the flat activation", got)
	}
}

// With time counters on it the row keeps its old price.
func TestHourglassWithCountersKeepsItsPrice(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(hourglass(cardID(1), 3), land(cardID(10), 0)), withTurn(1, 0, "precombat_main"))
	move := activate(t, 0, cardID(1), "Hourglass of the Lost: "+hourglassRow, nil)
	in := input(0, v, passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != move.Label {
		t.Errorf("chose %q, want the activation with three time counters to remove", got)
	}
}

const heartRow = "{B}, {T}, Pay 1 life: Create a 1/1 white and black Vampire creature token with lifelink."

// glassCastHeart is Glass-Cast Heart with its Vampire row declared as the
// catalog declares it.
func glassCastHeart(id string) protocol.CardView {
	c := artifact(id, 0, "Glass-Cast Heart")
	c.ManaAbilities = nil
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: heartRow, TapCost: true, ManaCost: "{B}", LifeCost: 1,
		Purpose: &protocol.PurposeView{Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1,
			CreatureTokenKeywords: "lifelink"},
	}}
	return c
}

// maraudingRaptor is Marauding Raptor with its creature_enters row
// declaring the 2 damage.
func maraudingRaptor(id string) protocol.CardView {
	c := creature(id, 0, "Marauding Raptor", 2, 3)
	c.AbilityRows = []protocol.AbilityRowView{{
		Kind: "triggered", Label: "2 damage to the creature that entered; +2/+0 if it is a Dinosaur",
		Purpose: &protocol.PurposeView{Fires: "creature_enters", EnteringDamage: 2},
	}}
	return c
}

// judged-9dc5766f-1253-s0: Glass-Cast Heart made a 1/1 Vampire that the
// bot's own Marauding Raptor killed as it entered.
func TestNoTokenIsMadeIntoTheBotsOwnRaptor(t *testing.T) {
	board := func(extra ...protocol.CardView) protocol.GameView {
		bf := append([]protocol.CardView{glassCastHeart(cardID(1)), manaLand(cardID(10), 0, "Swamp", "Basic Land — Swamp", "{B}")}, extra...)
		return newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(bf...), withTurn(1, 0, "precombat_main"))
	}
	move := activate(t, 0, cardID(1), "Glass-Cast Heart: "+heartRow, nil)
	in := input(0, board(maraudingRaptor(cardID(2))), passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("chose %q: the Vampire dies to the Raptor as it enters", got)
	}
	if got := chose(t, in, decide(t, emptyActivationsOff(), in)); got != move.Label {
		t.Errorf("RefuseEmptyActivations off chose %q, want the token", got)
	}
	alone := input(0, board(), passMove(0), move)
	if got := chose(t, alone, decide(t, heuristic.New(), alone)); got != move.Label {
		t.Errorf("without the Raptor chose %q, want the token", got)
	}
}

const vatRow = "{3}, {T}: Create a token that's a copy of a card exiled with this artifact. It gains haste. Exile it at the beginning of the next end step."

// mimicVat is Mimic Vat as the wire sends it: the row declared as the
// catalog declares it, a hasty creature token.
func mimicVat(id string) protocol.CardView {
	c := artifact(id, 0, "Mimic Vat")
	c.ManaAbilities = nil
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: vatRow, TapCost: true, ManaCost: "{3}",
		Purpose: &protocol.PurposeView{Tokens: 1, CreatureTokens: 1, Answers: &[]string{"makes_blocker"}},
	}}
	return c
}

func emptyVatCopiesOff() *heuristic.Policy {
	off := heuristic.DefaultConfig()
	off.RefuseEmptyImprintCopies = false
	return heuristic.NewWithConfig(off)
}

// judged-ea036c30-2047-s1 (#7439): the bot paid {3} and tapped Mimic Vat
// with no card exiled with it, and the row made nothing. The exile held
// one creature card not exiled with the Vat (Wildsear, Scouring Maw).
func TestAnEmptyMimicVatIsNotActivated(t *testing.T) {
	wildsear := creature(cardID(21), 1, "Wildsear, Scouring Maw", 3, 3)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(mimicVat(cardID(1)), land(cardID(10), 0), land(cardID(11), 0), land(cardID(12), 0)),
		withExile(wildsear), withTurn(1, 0, "precombat_main"))
	move := activate(t, 0, cardID(1), "Mimic Vat: "+vatRow, nil)
	in := input(0, v, passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("chose %q: nothing is exiled with the Vat, so the row makes nothing", got)
	}
	if got := chose(t, in, decide(t, emptyVatCopiesOff(), in)); got != move.Label {
		t.Errorf("RefuseEmptyImprintCopies off chose %q, want the activation as played", got)
	}
}

// With a creature card exiled with it the Vat keeps its price.
func TestAnImprintedMimicVatIsActivated(t *testing.T) {
	imprint := creature(cardID(20), 1, "Craterhoof Behemoth", 5, 5)
	imprint.ExiledWith = cardID(1)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(mimicVat(cardID(1)), land(cardID(10), 0), land(cardID(11), 0), land(cardID(12), 0)),
		withExile(imprint), withTurn(1, 0, "precombat_main"))
	move := activate(t, 0, cardID(1), "Mimic Vat: "+vatRow, nil)
	in := input(0, v, passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != move.Label {
		t.Errorf("chose %q, want the Vat's copy of the imprinted creature", got)
	}
}
