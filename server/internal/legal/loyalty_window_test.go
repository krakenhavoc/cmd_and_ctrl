package legal_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// loyalty_window_test.go is #7751 and #7759 (the owner's decisions of
// 2026-12-24): an untargeted loyalty ability the seat may activate at
// instant speed answers now at any opponent's empty end step while its
// planeswalker has activated none this turn, and is no response elsewhere.
// A targeted row keeps its class.

func walkerLW(name, oracle string, loyalty int) game.Card {
	return game.Card{Name: name, TypeLine: "Legendary Planeswalker — Teferi", OracleID: oracle, Counters: map[string]int{game.CounterLoyalty: loyalty}}
}

var (
	masterOfTimeLW = walkerLW("Teferi, Master of Time", oracleTeferiMasterOfTimeIL, 4)
	heroLW         = walkerLW("Teferi, Hero of Dominaria", "f2f165b6-ef0a-42ad-9352-ba68be8248b0", 4)
)

// giveArchmageEmblem gives p Teferi, Temporal Archmage's emblem.
func giveArchmageEmblem(t *testing.T, g *game.Game, p *game.Player) {
	t.Helper()
	id := uuid.New()
	p.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Teferi, Temporal Archmage", TypeLine: "Legendary Planeswalker — Teferi",
		OracleID: oracleTemporalArchmage, Owner: p.ID, Controller: p.ID})
	var err error
	g.WithWriteLock(func() { err = g.CreateEmblemForEffect(p.ID, id) })
	if err != nil {
		t.Fatalf("CreateEmblemForEffect: %v", err)
	}
}

// loyaltyMove is source's first activation whose label has `text`.
func loyaltyMove(t *testing.T, moves []legal.Move, source uuid.UUID, text string) legal.Move {
	t.Helper()
	for _, m := range movesFrom(moves, source, legal.KindActivate) {
		if strings.Contains(m.Label, text) {
			return m
		}
	}
	t.Fatalf("no %q move: %v", text, labels(moves))
	return legal.Move{}
}

func TestAnswersNowInstantLoyaltyWindow(t *testing.T) {
	opt := func(b *kindBoard) {
		pushSpellAW(b.g, b.active, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO})
	}
	drawTrigger := func(b *kindBoard) {
		pushAbilityAW(b.g, b.active, b.otherBear, game.StackItemTriggered, "Other Bear — draw a card", nil)
	}
	for _, tc := range []struct {
		name   string
		offset int
		step   game.Step
		setup  func(*kindBoard)
		want   string
	}{
		{"the end step just before the seat's turn", 1, game.StepEnd, nil, "true"},
		{"an earlier opponent's end step", 3, game.StepEnd, nil, "true"},
		{"that end step with a spell on the stack", 1, game.StepEnd, opt, "absent"},
		{"an opponent's upkeep", 2, game.StepUpkeep, nil, "absent"}, // turn 2's: the table starts past turn 1's
		{"an opponent's precombat main", 1, game.StepPrecombatMain, nil, "absent"},
		{"under an opponent's draw spell", 1, game.StepPrecombatMain, opt, "absent"},
		{"under an opponent's untargeted draw trigger", 1, game.StepPrecombatMain, drawTrigger, "absent"},
		{"the seat's own end step", 0, game.StepEnd, nil, "absent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, ids := lastTapBoard(t, tc.offset, masterOfTimeLW, heroLW)
			giveArchmageEmblem(t, b.g, b.seat)
			advanceTo(t, b.g, tc.step)
			if tc.setup != nil {
				tc.setup(b)
			}
			givePriority(b.g, b.seat)
			if own := b.g.Seats[b.g.Turn.ActiveSeat] == b.seat; own != (tc.offset == 0) {
				t.Fatalf("setup: the seat is the active player: %v", own)
			}
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			for _, id := range ids {
				plus := loyaltyMove(t, moves, id, "+1:")
				if got := verdictString(plus.AnswersNow); got != tc.want {
					t.Errorf("%s: answers_now %s, want %s", plus.Label, got, tc.want)
				}
				if plus.Interacts || plus.CombatInteracts || plus.HasTargets {
					t.Errorf("%s: interacts %v combat %v targets %v, want none", plus.Label, plus.Interacts, plus.CombatInteracts, plus.HasTargets)
				}
				// The targeted −3 keeps its class everywhere.
				minus := loyaltyMove(t, moves, id, "−3:")
				if minus.AnswersNow != nil || !minus.HasTargets {
					t.Errorf("%s: answers_now %s, has_targets %v, want absent and true", minus.Label, verdictString(minus.AnswersNow), minus.HasTargets)
				}
			}
		})
	}
}

// TestAnswersNowInstantLoyaltyUsed: once the planeswalker has activated a
// loyalty ability this turn there is nothing to lose, even while a grant
// leaves it a second one.
func TestAnswersNowInstantLoyaltyUsed(t *testing.T) {
	b, ids := lastTapBoard(t, 1, masterOfTimeLW, heroLW)
	giveArchmageEmblem(t, b.g, b.seat)
	advanceTo(t, b.g, game.StepEnd)
	b.g.WithWriteLock(func() {
		b.g.LoyaltyActivatedThisTurn = map[uuid.UUID]bool{ids[1]: true}
		b.g.LoyaltyPermanentExtraThisTurn = map[uuid.UUID]int{ids[1]: 1}
	})
	givePriority(b.g, b.seat)
	moves := legal.EnumerateFor(b.g, b.seat.ID)
	if got := verdictString(loyaltyMove(t, moves, ids[1], "+1:").AnswersNow); got != "absent" {
		t.Errorf("a second activation this turn: answers_now %s, want absent", got)
	}
	if got := verdictString(loyaltyMove(t, moves, ids[0], "+1:").AnswersNow); got != "true" {
		t.Errorf("the other planeswalker, unused: answers_now %s, want true", got)
	}
}

// TestAnswersNowWanderingEmperorSamurai: her untargeted −1 declares
// makes_blocker, which matches no opponent's end step on its own. The turn
// she entered it is an activation that would be lost.
func TestAnswersNowWanderingEmperorSamurai(t *testing.T) {
	b, ids := lastTapBoard(t, 2, walkerLW("The Wandering Emperor", "0c7f18d5-36cb-4bc6-a358-443b97666215", 4))
	advanceTo(t, b.g, game.StepUpkeep)
	b.g.WithWriteLock(func() { b.g.TurnTally.Entered = map[uuid.UUID]int{ids[0]: 1} })
	if got := verdictString(loyaltyMove(t, b.movesAt(t, game.StepUpkeep), ids[0], "−1:").AnswersNow); got != "false" {
		t.Errorf("the Samurai in an opponent's upkeep: answers_now %s, want false", got)
	}
	if got := verdictString(loyaltyMove(t, b.movesAt(t, game.StepEnd), ids[0], "−1:").AnswersNow); got != "true" {
		t.Errorf("the Samurai at an opponent's end step: answers_now %s, want true", got)
	}
}

// TestAnswersNowGrantedEquipKeepsItsClass: equip under Leonin Shikari
// targets, so it stops the seat as before (#7759).
func TestAnswersNowGrantedEquipKeepsItsClass(t *testing.T) {
	for _, step := range []game.Step{game.StepUpkeep, game.StepPrecombatMain, game.StepEnd} {
		b, ids := lastTapBoard(t, 2,
			game.Card{Name: "Bonesplitter", TypeLine: "Artifact — Equipment", ManaCost: "{1}", OracleID: "452e3f5f-ce17-4682-966b-5cc100210aee"},
			game.Card{Name: "Leonin Shikari", TypeLine: "Creature — Cat Soldier", ManaCost: "{1}{W}", Power: 2, Toughness: 2, OracleID: "857d94f7-113c-45a4-a88a-5d087347d57f"})
		m := loyaltyMove(t, b.movesAt(t, step), ids[0], "Equip")
		if m.AnswersNow != nil || !m.HasTargets {
			t.Errorf("%s: %s answers_now %s, has_targets %v, want absent and true", step, m.Label, verdictString(m.AnswersNow), m.HasTargets)
		}
	}
}
