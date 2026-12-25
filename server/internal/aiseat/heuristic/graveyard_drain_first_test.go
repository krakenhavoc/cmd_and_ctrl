package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_drain_first_test.go is #7631's Config.GraveyardDrainFirst
// (graveyard_drain_first.go).

const bloomLabel = "Cast Morbid Bloom"

// drainWidow is Black Widow, Daring Operative as the view shows her, with
// the drain declared.
func drainWidow(id string) protocol.CardView {
	c := creature(id, 0, "Black Widow", 3, 4, keywords("menace"))
	c.AbilityRows = []protocol.AbilityRowView{{
		Kind: "triggered", Label: "Each opponent loses life equal to the number of creature cards in your graveyard",
		Purpose: &protocol.PurposeView{Fires: "combat_damage_to_player", LoseLifeEachOpponentCounted: "creature_cards_in_your_graveyard"},
	}}
	return c
}

// bloomTable has the bot, three creature cards in its graveyard, able to
// cast a sorcery at one of them before it attacks with atk into two
// opponents with no blockers.
func bloomTable(t *testing.T, atk protocol.CardView, edit ...func(*protocol.GameView)) aiseat.Input {
	t.Helper()
	bloom := spell(cardID(20), 0, "Morbid Bloom", "{4}{B}{G}")
	bloom.TypeLine = "Sorcery"
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(bloom), withGraveyard(
			creature(cardID(30), 0, "Company", 5, 3), creature(cardID(31), 0, "Broker", 2, 2), creature(cardID(32), 0, "Innkeeper", 1, 1))),
		newSeat(1), newSeat(2)},
		withBattlefield(append(manaLands(6, 0, 100), atk)...),
		withTurn(9, 0, "precombat_main"),
		withUpcoming("begin_combat", "declare_attackers", "declare_blockers", "combat_damage", "end_combat", "postcombat_main", "end", "cleanup"))
	for _, e := range edit {
		e(&v)
	}
	return input(0, v, passMove(0), castMove(t, 0, cardID(20), bloomLabel, cardTarget(cardID(30))))
}

func drainFirstOff() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.GraveyardDrainFirst = false })
}

func TestACastWaitsForTheHitThatCountsItsCard(t *testing.T) {
	stick := creature(cardID(10), 0, "Old Stickfingers", 3, 3)
	stick.Purpose = &protocol.PurposeView{SizeCounts: "graveyard_creature"}
	for name, atk := range map[string]protocol.CardView{"a drain": drainWidow(cardID(10)), "its own power": stick} {
		in := bloomTable(t, atk)
		d := decide(t, heuristic.New(), in)
		if got := chose(t, in, d); got != "Pass priority" || !strings.Contains(d.Reason, "waits for the second main phase") {
			t.Errorf("%s: chose %q (%s), want the attack first", name, got, d.Reason)
		}
		if got := chose(t, in, decide(t, drainFirstOff(), in)); got != bloomLabel {
			t.Errorf("%s: with GraveyardDrainFirst off it chose %q; the test no longer shows the difference", name, got)
		}
	}
}

// Everything the wait would not help is cast as before.
func TestACastThatCostsTheHitNothingIsMadeNow(t *testing.T) {
	sick := drainWidow(cardID(10))
	sick.SummoningSick = true
	undeclared := drainWidow(cardID(10))
	undeclared.AbilityRows[0].Purpose = nil
	bloomDeclares := func(e protocol.TargetPurposeView) func(*protocol.GameView) {
		return func(v *protocol.GameView) {
			v.Seats[0].Hand.Cards[0].Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{e}}
		}
	}
	for _, tc := range []struct {
		name string
		atk  protocol.CardView
		edit func(*protocol.GameView)
	}{
		{"an attacker that counts nothing", creature(cardID(10), 0, "Bear", 3, 4), nil},
		{"a drain no row declares", undeclared, nil},
		{"a Widow that cannot attack yet", sick, nil},
		{"a Widow the blockers stop", drainWidow(cardID(10)), func(v *protocol.GameView) {
			for i := 0; i < 4; i++ {
				v.Battlefield.Cards = append(v.Battlefield.Cards, creature(cardID(50+i), 1+i%2, "Wall", 6, 6))
			}
		}},
		{"an opponent's graveyard card", drainWidow(cardID(10)), func(v *protocol.GameView) {
			mine := v.Seats[0].Graveyard.Cards
			theirs := mine[0]
			theirs.Owner, theirs.Controller = seatID(1).String(), seatID(1).String()
			v.Seats[0].Graveyard.Cards = mine[1:]
			v.Seats[1].Graveyard.Cards = []protocol.CardView{theirs}
		}},
		{"no creature card", drainWidow(cardID(10)), func(v *protocol.GameView) {
			v.Seats[0].Graveyard.Cards[0].TypeLine = "Sorcery"
		}},
		{"a creature that comes back", drainWidow(cardID(10)), bloomDeclares(protocol.TargetPurposeView{Reanimates: true})},
		{"the second main phase", drainWidow(cardID(10)), func(v *protocol.GameView) {
			withTurn(9, 0, "postcombat_main")(v)
			withUpcoming("end", "cleanup")(v)
		}},
		{"no second main phase", drainWidow(cardID(10)), withUpcoming("begin_combat", "declare_attackers", "combat_damage", "end")},
	} {
		var edits []func(*protocol.GameView)
		if tc.edit != nil {
			edits = append(edits, tc.edit)
		}
		in := bloomTable(t, tc.atk, edits...)
		on, off := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, drainFirstOff(), in))
		if on != bloomLabel || off != bloomLabel {
			t.Errorf("%s: chose %q (%q with the switch off), want the cast", tc.name, on, off)
		}
	}
}

func TestGraveyardDrainFirstSwitch(t *testing.T) {
	if heuristic.BaselineConfig().GraveyardDrainFirst || !heuristic.DefaultConfig().GraveyardDrainFirst {
		t.Error("want GraveyardDrainFirst on in DefaultConfig and off in BaselineConfig")
	}
}
