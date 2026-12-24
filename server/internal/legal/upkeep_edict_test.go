package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// upkeep_edict_test.go — #7595. "At the beginning of each player's upkeep,
// that player sacrifices ..." declared nothing, so a held save carried
// answers_now false in the seat's own upkeep under an opponent's Braids,
// Cabal Minion. The rows now declare the edict and that it takes from the
// upkeep's player (Purpose.EdictPlayer), so the saving kinds match in the
// seat's own upkeep and not in another player's.

const upkeepSaves = game.AnswerProtect | game.AnswerSurvive | game.AnswerPump | game.AnswerPrevent | game.AnswerSacOutlet

var upkeepEdicts = []game.Card{
	{Name: "Braids, Cabal Minion", TypeLine: "Legendary Creature — Human Minion", ManaCost: "{2}{B}{B}", OracleID: "d85aa59b-c6aa-4b2f-885c-59d6e5e6e8b9", Power: 2, Toughness: 2},
	{Name: "Smokestack", TypeLine: "Artifact", ManaCost: "{4}", OracleID: "fda61506-ed79-47fd-badd-639185297913", Counters: map[string]int{"soot": 1}},
	{Name: "Ruthless Winnower", TypeLine: "Creature — Elf Rogue", ManaCost: "{3}{B}{B}", OracleID: "61f68cf6-e083-4264-89b4-cc17749b2a8b", Power: 4, Toughness: 4},
	{Name: "Call to the Grave", TypeLine: "Enchantment", ManaCost: "{4}{B}", OracleID: "db5a4c25-5ae5-4a04-be79-bdee39b9152c"},
	{Name: "Sheoldred, Whispering One", TypeLine: "Legendary Creature — Phyrexian Praetor", ManaCost: "{5}{B}{B}", OracleID: "9218b56d-aaec-482f-99e9-d95d227bfe25", Power: 6, Toughness: 6},
}

// toUpkeepTrigger gives `controller` the card and walks to the next
// player's upkeep, where its trigger goes on the stack naming that player.
func toUpkeepTrigger(t *testing.T, b *kindBoard, controller *game.Player, card game.Card, upkeepOf *game.Player) {
	t.Helper()
	battlefieldCard(b.g, controller, card)
	advanceTo(t, b.g, game.StepUpkeep)
	if got := b.g.Seats[b.g.Turn.ActiveSeat]; got != upkeepOf {
		t.Fatalf("the upkeep is %s's, want %s's", got.Name, upkeepOf.Name)
	}
	b.g.WithWriteLock(func() {
		if len(b.g.StackMeta) != 1 {
			t.Fatalf("%d items on the stack, want the one upkeep trigger", len(b.g.StackMeta))
		}
		for _, item := range b.g.StackMeta {
			if item.Trigger == nil || item.Trigger.Event.Actor != upkeepOf.ID {
				t.Fatalf("the trigger's event does not name the upkeep's player: %+v", item.Trigger)
			}
		}
	})
	givePriority(b.g, b.seat)
}

func TestUpkeepEdictThreatensOnlyTheUpkeepsPlayer(t *testing.T) {
	for _, card := range upkeepEdicts {
		t.Run(card.Name+" in the seat's own upkeep", func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			toUpkeepTrigger(t, b, b.active, card, b.seat)
			b.check(t, upkeepSaves)
		})
		t.Run(card.Name+" in another player's upkeep", func(t *testing.T) {
			b := newKindBoard(t, 2, false)
			// `other` is the seat after the active player here. Only
			// restrict matches, as in any opponent's upkeep.
			toUpkeepTrigger(t, b, b.active, card, b.other)
			b.check(t, game.AnswerRestrict)
		})
	}
}

// The older flags read the same edict (stackThreatens).
func TestUpkeepEdictGatesInteractsByTheUpkeepsPlayer(t *testing.T) {
	for _, tc := range []struct {
		name   string
		offset int
		want   bool
	}{{"the seat's own upkeep", 1, true}, {"another player's upkeep", 2, false}} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, tc.offset, false)
			next := b.g.Seats[(b.g.Turn.ActiveSeat+1)%4]
			toUpkeepTrigger(t, b, b.active, upkeepEdicts[0], next)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			for _, k := range []game.Answers{game.AnswerSurvive, game.AnswerSacOutlet} {
				got := movesFrom(moves, b.rows[k], legal.KindActivate)
				if len(got) == 0 {
					t.Fatalf("%s offered no activation", k)
				}
				for _, m := range got {
					if m.Interacts != tc.want {
						t.Errorf("%s: interacts=%v, want %v", k, m.Interacts, tc.want)
					}
				}
			}
		})
	}
}

// Wasitora's "deals combat damage to a player, that player sacrifices a
// creature" takes from the player dealt the damage, the event's Target.
func TestDamageEdictThreatensOnlyTheDamagedPlayer(t *testing.T) {
	wasitora := game.Card{Name: "Wasitora, Nekoru Queen", TypeLine: "Legendary Creature — Cat Dragon", ManaCost: "{2}{B}{R}{G}", OracleID: "13fc4168-fcc2-4011-804f-211d5d86b7dd", Power: 5, Toughness: 4}
	for _, tc := range []struct {
		name   string
		victim func(b *threatBoard) uuid.UUID
		want   bool
	}{
		{"the seat was dealt the damage", func(b *threatBoard) uuid.UUID { return b.seat.ID }, true},
		{"another player was", func(b *threatBoard) uuid.UUID { return b.g.Seats[(b.seat.Seat+2)%4].ID }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newThreatBoard(t, game.StepPrecombatMain)
			b.pushTriggered(t, b.opp, b.oppCard(wasitora), "that player sacrifices")
			b.g.WithWriteLock(func() {
				for _, item := range b.g.StackMeta {
					item.Trigger = &game.TriggerContext{Event: game.Event{Kind: game.EventDealDamage, Actor: b.opp.ID, Target: tc.victim(b)}}
				}
			})
			b.checkGated(t, tc.want)
		})
	}
}
