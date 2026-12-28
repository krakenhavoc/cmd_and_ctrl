package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9677 and #9678 (bot276): graveyard_exile_stack.go.

// opposingVacuum is seat 2's Ghost Vacuum with its exile row, as the wire
// shows it.
func opposingVacuum(id string, seat int) protocol.CardView {
	c := protocol.CardView{InstanceID: id, Name: "Ghost Vacuum", TypeLine: "Artifact", ManaCost: "{1}",
		Owner: seatID(seat).String(), Controller: seatID(seat).String(), KnownByYou: true}
	a := []string{"graveyard"}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{T}: Exile target card from a graveyard.", TapCost: true,
		Purpose: &protocol.PurposeView{Answers: &a, Targets: &[]protocol.TargetPurposeView{{Slot: 0, Exiles: true}}},
	}}
	return c
}

// vacuumAt is Ghost Vacuum's activation on the stack, aimed at card.
func vacuumAt(vacuum protocol.CardView, card string) protocol.StackItemView {
	return protocol.StackItemView{ID: "item-v", Kind: "activated", Controller: vacuum.Controller, SourceCardID: vacuum.InstanceID,
		Label: vacuum.ActivatedAbilities[0].Label, Targets: []protocol.TargetRefView{{Kind: "card", ID: card}}}
}

func withoutStackExileIsNoReanimation() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.StackExileIsNoReanimation = false
	return heuristic.NewWithConfig(cfg)
}

// Seed 2760006, turn 6: Ghost Vacuum is exiling Garruk's Uprising, the only
// card in seat 1's graveyard. The one-shot exile is kept.
func TestGraveyardExileIgnoresAnOpposingExileOnTheStack(t *testing.T) {
	crypt := tormodsCrypt(cardID(1))
	uprising := enchantment(cardID(20), 1, "Garruk's Uprising", "{2}{G}")
	vacuum := opposingVacuum(cardID(30), 2)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withGraveyard(uprising)), newSeat(2), newSeat(3)},
		withBattlefield(append(manaLands(1, 0, 100), crypt, vacuum)...), withStackItems(vacuumAt(vacuum, uprising.InstanceID)),
		withTurn(6, 2, "precombat_main"))
	m := cryptAt(t, crypt.InstanceID, 1)
	in := input(0, v, passMove(0), m)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("chose %q, want pass: Ghost Vacuum is exiling the card already", got)
	}
	if got := chose(t, in, decide(t, withoutStackExileIsNoReanimation(), in)); got != m.Label {
		t.Errorf("switch off chose %q; the test no longer shows the old answer", got)
	}
}

// A Scavenging Ooze row declares only that it exiles its pick: it is no
// reanimation either.
func TestGraveyardExileIgnoresAnOozeOnTheStack(t *testing.T) {
	crypt := tormodsCrypt(cardID(1))
	target := enchantment(cardID(20), 1, "Garruk's Uprising", "{2}{G}")
	ooze := creature(cardID(30), 2, "Scavenging Ooze", 2, 2)
	ooze.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "{G}: Exile target card from a graveyard.",
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Exiles: true}}}}}
	item := protocol.StackItemView{ID: "item-o", Kind: "activated", Controller: ooze.Controller, SourceCardID: ooze.InstanceID,
		Label: ooze.ActivatedAbilities[0].Label, Targets: []protocol.TargetRefView{{Kind: "card", ID: target.InstanceID}}}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withGraveyard(target)), newSeat(2), newSeat(3)},
		withBattlefield(append(manaLands(1, 0, 100), crypt, ooze)...), withStackItems(item), withTurn(6, 2, "precombat_main"))
	in := input(0, v, passMove(0), cryptAt(t, crypt.InstanceID, 1))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("chose %q, want pass: the Ooze is exiling the card already", got)
	}
}

// A reanimation aimed at the same card is still answered beside the
// Vacuum's exile of another.
func TestGraveyardExileStillAnswersAReanimationBesideAnExile(t *testing.T) {
	crypt := tormodsCrypt(cardID(1))
	target := ogre(cardID(20))
	target.Owner, target.Controller = seatID(1).String(), seatID(1).String()
	other := enchantment(cardID(21), 1, "Garruk's Uprising", "{2}{G}")
	reanimate := sorcery(cardID(40), 1, "Reanimate", "{B}", nil)
	vacuum := opposingVacuum(cardID(30), 2)
	item := protocol.StackItemView{ID: "item-r", Kind: "spell", Controller: seatID(1).String(), SourceCardID: reanimate.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: target.InstanceID}}}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withGraveyard(target, other)), newSeat(2), newSeat(3)},
		withBattlefield(append(manaLands(1, 0, 100), crypt, vacuum)...), withStack(reanimate),
		withStackItems(item, vacuumAt(vacuum, other.InstanceID)), withTurn(6, 1, "precombat_main"))
	want := cryptAt(t, crypt.InstanceID, 1)
	in := input(0, v, passMove(0), want)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != want.Label {
		t.Errorf("chose %q, want the Crypt in response to Reanimate", got)
	}
}

// relicTap is seat 0's Relic of Progenitus with its {T} row at index 0.
func relicTap(id string) protocol.CardView {
	c := protocol.CardView{InstanceID: id, Name: "Relic of Progenitus", TypeLine: "Artifact", ManaCost: "{1}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	a := []string{"graveyard"}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{T}: Target player exiles a card from their graveyard.", TapCost: true,
		Purpose: &protocol.PurposeView{Answers: &a},
	}}
	return c
}

func relicAt(t *testing.T, relic string, seat int) legal.Move {
	return activate(t, 0, relic, "Relic of Progenitus: target player exiles a card, at seat "+string(rune('0'+seat)), map[string]any{
		"targets": []map[string]string{{"kind": "player", "id": seatID(seat).String()}},
	})
}

func withoutPriceOneCardGraveyardExile() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceOneCardGraveyardExile = false
	return heuristic.NewWithConfig(cfg)
}

// Seed 2760002, turns 1 to 4: the tap was made at empty graveyards at
// +2.30. Every graveyard empty: pass.
func TestRelicTapWaitsForACard(t *testing.T) {
	relic := relicTap(cardID(1))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(manaLands(1, 0, 100), relic)...), withTurn(2, 0, "upkeep"))
	moves := []legal.Move{passMove(0)}
	for s := 0; s <= 3; s++ {
		moves = append(moves, relicAt(t, relic.InstanceID, s))
	}
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("chose %q, want pass: every graveyard is empty", got)
	}
	if got := chose(t, in, decide(t, withoutPriceOneCardGraveyardExile(), in)); got == passMove(0).Label {
		t.Errorf("switch off passed; the test no longer shows the old tap")
	}
}

// Seed 2760002, turn 3: one opposing graveyard holds a card, the others
// none. The tap goes there, not at the bot's own card. (In the main phase:
// at instant speed 0.3 is under InstantThreshold, so it waits.)
func TestRelicTapPicksTheGraveyardWithACard(t *testing.T) {
	relic := relicTap(cardID(1))
	own := withGraveyard(spell(cardID(10), 0, "Cultivate", "{2}{G}"))
	theirs := withGraveyard(spell(cardID(20), 2, "Night's Whisper", "{1}{B}"))
	v := newView([]protocol.PlayerView{newSeat(0, own), newSeat(1), newSeat(2, theirs), newSeat(3)},
		withBattlefield(append(manaLands(1, 0, 100), relic)...), withTurn(3, 0, "precombat_main"))
	want := relicAt(t, relic.InstanceID, 2)
	in := input(0, v, passMove(0), relicAt(t, relic.InstanceID, 0), relicAt(t, relic.InstanceID, 1), want, relicAt(t, relic.InstanceID, 3))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != want.Label {
		t.Errorf("chose %q, want the tap at the graveyard holding a card", got)
	}
}
