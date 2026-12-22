package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_you_prevent_test.go is #7313: a row or spell whose only
// prevention is of damage dealt to its controller (Thought Lash's
// "Prevent the next 1 damage that would be dealt to you this turn", Riot
// Control) declared a bare `prevent`, one of the saving kinds, so it
// matched wherever a threat to anything of the seat's did: an opponent's
// item aimed only at one of the seat's permanents, and a fight of the
// seat's blocked or blocking creatures. It saves no permanent.
//
// Such a row now declares PreventsOnlyDamageToYou, and its `prevent`
// matches only where a threat reaches the player: an opponent's item that
// targets the seat, an untargeted item that could reach it, or an
// attacker unblocked at it. A plain `prevent` row is unchanged.

const (
	oracleRiotControlAW = "a189e20f-1072-4608-9e50-da2a9d7a7ee3"
	oracleThoughtLashAW = "81fe7c5e-503e-488c-b06c-1615ed38e5a3"
)

// youShieldRelic is a free row declaring a prevention of damage to you.
func youShieldRelic() game.Card {
	return game.Card{
		Name: "You Shield Relic", TypeLine: "Artifact",
		ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label:   "Prevent the next 1 damage that would be dealt to you this turn",
			Purpose: game.Purpose{Answers: game.AnswerPrevent, PreventsOnlyDamageToYou: true},
			Effect:  func(*game.Game, *game.StackItem) error { return nil },
		}},
	}
}

func TestAnswersNowYouOnlyPreventMatchesOnlyAThreatToYou(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	bolt := game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt}
	wrath := game.Card{Name: "Wrath of God", TypeLine: "Sorcery", ManaCost: "{2}{W}{W}", OracleID: oracleWrathOfGodAW}
	onTheirMain := func(push func(b *kindBoard)) func(t *testing.T, b *kindBoard) {
		return func(t *testing.T, b *kindBoard) {
			advanceTo(t, b.g, game.StepPrecombatMain)
			push(b)
		}
	}
	for _, tc := range []struct {
		name   string
		offset int
		setup  func(t *testing.T, b *kindBoard)
		want   bool // the you-only row
		plain  bool // a plain prevent row beside it
	}{
		{"an opponent's Murder on your creature", 1, onTheirMain(func(b *kindBoard) {
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}), false, true},
		{"an opponent's Lightning Bolt at you", 1, onTheirMain(func(b *kindBoard) {
			pushSpellAW(b.g, b.active, bolt, game.TargetRef{Kind: game.TargetPlayer, ID: b.seat.ID})
		}), true, true},
		{"an opponent's untargeted sweep", 1, onTheirMain(func(b *kindBoard) {
			pushSpellAW(b.g, b.active, wrath)
		}), true, true},
		{"an opponent attacks you, your bear blocks", 1, func(t *testing.T, b *kindBoard) {
			atk := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
			b.attack(t, atk, b.seat.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.bear: atk}, b.seat)
		}, false, true},
		{"an opponent attacks you, unblocked", 1, func(t *testing.T, b *kindBoard) {
			atk := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
			b.attack(t, atk, b.seat.ID)
			b.toBlockers(t, nil, b.seat)
		}, true, true},
		{"your attacker is blocked", 0, func(t *testing.T, b *kindBoard) {
			b.attack(t, b.bear, b.other.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: b.bear}, b.other)
		}, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, tc.offset, false)
			relic := battlefieldCard(b.g, b.seat, youShieldRelic())
			tc.setup(t, b)
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "You Shield Relic", relic, legal.KindActivate, verdict(tc.want))
			wantVerdict(t, moves, "prevent relic", b.rows[game.AnswerPrevent], legal.KindActivate, verdict(tc.plain))
		})
	}
}

// TestAnswersNowRiotControlAndThoughtLashOnlyForYou is the issue's shape
// on the catalog cards: P1 seed 400004 turn 21 (Riot Control under an
// opponent's tap aimed at the seat's permanent) and K3 seed 400804 turn 5
// (Thought Lash under an opponent's untap aimed at the seat's artifact).
func TestAnswersNowRiotControlAndThoughtLashOnlyForYou(t *testing.T) {
	for _, tc := range []struct {
		name  string
		atYou bool
	}{
		{"an opponent's item aimed at your creature", false},
		{"an opponent's item aimed at you", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			for range 3 {
				battlefieldCard(b.g, b.seat, basic("Plains", "Plains"))
			}
			riot := handCard(b.seat, game.Card{Name: "Riot Control", TypeLine: "Instant", ManaCost: "{2}{W}", OracleID: oracleRiotControlAW})
			lash := battlefieldCard(b.g, b.seat, game.Card{Name: "Thought Lash", TypeLine: "Enchantment", ManaCost: "{2}{U}{U}", OracleID: oracleThoughtLashAW})
			b.g.WithWriteLock(func() {
				b.seat.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Library Card", TypeLine: "Instant", Owner: b.seat.ID})
			})
			advanceTo(t, b.g, game.StepPrecombatMain)
			target := game.TargetRef{Kind: game.TargetCard, ID: b.bear}
			if tc.atYou {
				target = game.TargetRef{Kind: game.TargetPlayer, ID: b.seat.ID}
			}
			pushAbilityAW(b.g, b.active, b.otherBear, game.StackItemActivated, "Tap target permanent", nil, target)
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Riot Control", riot, legal.KindCast, verdict(tc.atYou))
			wantVerdict(t, moves, "Thought Lash", lash, legal.KindActivate, verdict(tc.atYou))
		})
	}
}
