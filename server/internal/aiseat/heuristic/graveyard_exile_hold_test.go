package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8219 (bot122): a one-shot graveyard exile waits for a graveyard worth
// it (graveyard_exile_hold.go).

// tormodsCrypt is seat 0's Tormod's Crypt, as the wire shows it.
func tormodsCrypt(id string) protocol.CardView {
	c := protocol.CardView{InstanceID: id, Name: "Tormod's Crypt", TypeLine: "Artifact", ManaCost: "{0}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	a := []string{"graveyard"}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{T}, Sacrifice Tormod's Crypt: Exile target player's graveyard",
		TapCost: true, SacrificeSelf: true,
		Purpose: &protocol.PurposeView{Answers: &a, ExilesTargetGraveyard: true},
	}}
	return c
}

// relicOfProgenitus is seat 0's Relic, its exile-all row at index 0.
func relicOfProgenitus(id string) protocol.CardView {
	c := protocol.CardView{InstanceID: id, Name: "Relic of Progenitus", TypeLine: "Artifact", ManaCost: "{1}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	a := []string{"graveyard"}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{1}, Exile this artifact: Exile all graveyards. Draw a card.",
		ManaCost: "{1}", ExileSelf: true,
		Purpose: &protocol.PurposeView{Answers: &a, Draws: 1},
	}}
	return c
}

func cryptAt(t *testing.T, crypt string, seat int) legal.Move {
	return activate(t, 0, crypt, "Tormod's Crypt: exile target player's graveyard", map[string]any{
		"targets": []map[string]string{{"kind": "player", "id": seatID(seat).String()}},
	})
}

func withoutGraveyardExileHold() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.HoldGraveyardExileRows = false
	return heuristic.NewWithConfig(cfg)
}

// Seed 12212102 turn 1: the Crypt was sacrificed into four empty
// graveyards at +0.70.
func TestTormodsCryptWaitsForAGraveyardWorthIt(t *testing.T) {
	crypt := tormodsCrypt(cardID(1))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(manaLands(1, 0, 100), crypt)...), withTurn(1, 0, "precombat_main"))
	moves := []legal.Move{passMove(0)}
	for s := 1; s <= 3; s++ {
		moves = append(moves, cryptAt(t, crypt.InstanceID, s))
	}
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("chose %q, want pass: every graveyard is empty", got)
	}
	if got := chose(t, in, decide(t, withoutGraveyardExileHold(), in)); got == passMove(0).Label {
		t.Errorf("switch off passed; the test no longer shows the old sacrifice")
	}
}

// A graveyard worth exiling (three creature cards) is exiled, and the
// fuller of two is the one picked.
func TestTormodsCryptExilesTheGraveyardWorthIt(t *testing.T) {
	crypt := tormodsCrypt(cardID(1))
	full := withGraveyard(ogre(cardID(20)), ogre(cardID(21)), ogre(cardID(22)))
	thin := withGraveyard(spell(cardID(30), 2, "Cultivate", "{2}{G}"))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, full), newSeat(2, thin), newSeat(3)},
		withBattlefield(append(manaLands(1, 0, 100), crypt)...), withTurn(6, 0, "precombat_main"))
	want := cryptAt(t, crypt.InstanceID, 1)
	in := input(0, v, passMove(0), cryptAt(t, crypt.InstanceID, 2), want)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != want.Label {
		t.Errorf("chose %q, want the Crypt at the three creature cards", got)
	}
}

// An opposing reanimation aimed at a graveyard card is answered at once.
func TestTormodsCryptAnswersAReanimationOnTheStack(t *testing.T) {
	crypt := tormodsCrypt(cardID(1))
	target := ogre(cardID(20))
	target.Owner, target.Controller = seatID(1).String(), seatID(1).String()
	reanimate := sorcery(cardID(40), 1, "Reanimate", "{B}", nil)
	item := protocol.StackItemView{ID: "item-r", Kind: "spell", Controller: seatID(1).String(), SourceCardID: reanimate.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: target.InstanceID}}}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withGraveyard(target)), newSeat(2), newSeat(3)},
		withBattlefield(append(manaLands(1, 0, 100), crypt)...), withStack(reanimate), withStackItems(item), withTurn(6, 1, "precombat_main"))
	want := cryptAt(t, crypt.InstanceID, 1)
	in := input(0, v, passMove(0), want)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != want.Label {
		t.Errorf("chose %q, want the Crypt in response to Reanimate", got)
	}
}

// Seed 12212300 turn 3: Relic's exile-all took the bot's own Three
// Visits and nothing else.
func TestRelicExileAllWaitsForAGraveyardWorthIt(t *testing.T) {
	relic := relicOfProgenitus(cardID(1))
	own := withGraveyard(spell(cardID(30), 0, "Three Visits", "{1}{G}"))
	v := newView([]protocol.PlayerView{newSeat(0, own), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(manaLands(2, 0, 100), relic)...), withTurn(3, 0, "precombat_main"))
	m := activate(t, 0, relic.InstanceID, "Relic of Progenitus: exile all graveyards", nil)
	in := input(0, v, passMove(0), m)
	if got := rankValue(t, heuristic.New(), in, m.Label); got >= 0 {
		t.Errorf("exile-all into one own card scores %g, want below pass", got)
	}
	if got := rankValue(t, withoutGraveyardExileHold(), in, m.Label); got <= 0 {
		t.Errorf("switch off scores %g; the test no longer shows the old exile", got)
	}
	// A reanimator's five cards are worth it.
	opp := withGraveyard(ogre(cardID(20)), ogre(cardID(21)), spell(cardID(22), 1, "A", "{1}"), spell(cardID(23), 1, "B", "{1}"), spell(cardID(24), 1, "C", "{1}"))
	v = newView([]protocol.PlayerView{newSeat(0, own), newSeat(1, opp), newSeat(2), newSeat(3)},
		withBattlefield(append(manaLands(2, 0, 100), relic)...), withTurn(8, 0, "precombat_main"))
	in = input(0, v, passMove(0), m)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != m.Label {
		t.Errorf("chose %q, want the exile-all at five cards", got)
	}
}
