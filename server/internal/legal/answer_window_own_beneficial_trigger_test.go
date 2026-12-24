package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_own_beneficial_trigger_test.go — #7822. Under the seat's
// own trigger, #7434's hold keeps every verdict when the trigger targets
// a permanent the seat controls (ownTriggerThreatens), since a save is
// lost once it resolves. A trigger whose clause is declared Beneficial
// (Satya, Aetherflux Genius's token copy of target creature you control)
// takes nothing from what it picks, so a combat move that matched only
// through the window holds nothing there. pass35's audit counted 4 such
// stops in 32 games (seeds 7995003 and 7998001).

func TestAnswersNowOwnBeneficialTriggerAtYourCreatureHoldsNoCombatMatch(t *testing.T) {
	satya := game.Card{Name: "Satya, Aetherflux Genius", TypeLine: "Legendary Creature — Human Artificer",
		OracleID: "ce8af7dd-49df-4419-9776-4157efc60b0f", ManaCost: "{1}{U}{R}{W}", Power: 3, Toughness: 5}
	sunfrill := game.Card{Name: "Sunfrill Imitator", TypeLine: "Creature — Dinosaur",
		OracleID: "2f618a4a-8b76-4c87-baa7-fb6a17f6f51c", ManaCost: "{2}{G}", Power: 3, Toughness: 3}
	cases := []struct {
		name string
		push func(t *testing.T, b *kindBoard, striker uuid.UUID)
		want string
	}{
		{"your Satya trigger copying your attacker", func(t *testing.T, b *kindBoard, striker uuid.UUID) {
			src := battlefieldCard(b.g, b.seat, satya)
			ref, label := triggerRefAW(t, satya, "token copy")
			pushAbilityAW(b.g, b.seat, src, game.StackItemTriggered, label, ref,
				game.TargetRef{Kind: game.TargetCard, ID: striker})
		}, "false"},
		{"your Sunfrill Imitator trigger copying your attacker", func(t *testing.T, b *kindBoard, striker uuid.UUID) {
			src := battlefieldCard(b.g, b.seat, sunfrill)
			ref, label := triggerRefAW(t, sunfrill, "become a copy")
			pushAbilityAW(b.g, b.seat, src, game.StackItemTriggered, label, ref,
				game.TargetRef{Kind: game.TargetCard, ID: striker})
		}, "false"},
		// Unchanged: a trigger of yours that harms your creature keeps
		// the save.
		{"your trigger destroying your attacker", func(t *testing.T, b *kindBoard, striker uuid.UUID) {
			pushAbilityAW(b.g, b.seat, b.bear, game.StackItemTriggered, "Own Trigger — destroy target creature", nil,
				game.TargetRef{Kind: game.TargetCard, ID: striker})
		}, "true"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b, striker := strikerAttackBoard(t)
			tc.push(t, b, striker)
			if got := strikerVerdict(t, b.g, b.seat, striker, legal.KindActivate); got != tc.want {
				t.Errorf("first strike on your attacker under %s: answers_now %s, want %s", tc.name, got, tc.want)
			}
		})
	}
}
