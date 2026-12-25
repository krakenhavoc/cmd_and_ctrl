package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// TestAnswersNowIndestructibleOnlyWaitsForBlocks is #7985: a row whose
// only effect on a creature is indestructible declares survive, not pump
// (`game.AnswerPump` raises power or toughness). #7111's amendment makes
// survive wait for declare blockers with nothing on the stack, and keeps
// pump matching before blocks because power changes the blocks. With pump
// declared, Inspiring Call and Oblivion's Hunger stopped you in every
// opponent's declare attackers step that attacked you, and for an
// unblocked attacker of yours, where indestructible changes nothing.
// Necromancer's Familiar's grant declared pump alone, so a removal spell
// aimed at it never matched.
const (
	oracleInspiringCallIO      = "9b9a10ff-5a5d-4df8-88aa-18d84ff9117c"
	oracleOblivionsHungerIO    = "517be4da-9aa0-4a83-a559-962df0450f2c"
	oracleNecromancersFamiliar = "ce8833ea-5f58-4ab9-b33d-8972f2215574"
)

func TestAnswersNowIndestructibleOnlyWaitsForBlocks(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	type hand struct{ call, hunger uuid.UUID }
	setup := func(t *testing.T, offset int) (*kindBoard, hand) {
		t.Helper()
		b := newKindBoard(t, offset, false)
		b.g.WithWriteLock(func() {
			for i := range b.g.Battlefield.Cards {
				if c := &b.g.Battlefield.Cards[i]; c.InstanceID == b.bear {
					c.Counters = map[string]int{game.CounterPlusOne: 1}
				}
			}
		})
		lands(b.g, b.seat, "Forest", "Forest", 3)
		lands(b.g, b.seat, "Swamp", "Swamp", 1)
		return b, hand{
			call:   handCard(b.seat, game.Card{Name: "Inspiring Call", TypeLine: "Instant", ManaCost: "{2}{G}", OracleID: oracleInspiringCallIO}),
			hunger: handCard(b.seat, game.Card{Name: "Oblivion's Hunger", TypeLine: "Instant", ManaCost: "{B}", OracleID: oracleOblivionsHungerIO}),
		}
	}
	attacker := func(b *kindBoard) uuid.UUID {
		return battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
	}
	for _, tc := range []struct {
		name  string
		build func(t *testing.T) (*kindBoard, hand)
		want  bool
	}{
		{"an attack on you, before blocks", func(t *testing.T) (*kindBoard, hand) {
			b, h := setup(t, 1)
			b.attack(t, attacker(b), b.seat.ID)
			givePriority(b.g, b.seat)
			return b, h
		}, false},
		{"your attack, before blocks", func(t *testing.T) (*kindBoard, hand) {
			b, h := setup(t, 0)
			b.attack(t, b.bear, b.other.ID)
			return b, h
		}, false},
		{"declare blockers: your attacker, unblocked", func(t *testing.T) (*kindBoard, hand) {
			b, h := setup(t, 0)
			b.attack(t, b.bear, b.other.ID)
			b.toBlockers(t, nil, b.other)
			return b, h
		}, false},
		{"declare blockers: your blocker", func(t *testing.T) (*kindBoard, hand) {
			b, h := setup(t, 1)
			a := attacker(b)
			b.attack(t, a, b.seat.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.bear: a}, b.seat)
			givePriority(b.g, b.seat)
			return b, h
		}, true},
		{"an opponent's Murder at your creature", func(t *testing.T) (*kindBoard, hand) {
			b, h := setup(t, 1)
			advanceTo(t, b.g, game.StepPrecombatMain)
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
			givePriority(b.g, b.seat)
			return b, h
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, h := tc.build(t)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Inspiring Call", h.call, legal.KindCast, verdict(tc.want))
			wantVerdict(t, moves, "Oblivion's Hunger", h.hunger, legal.KindCast, verdict(tc.want))
		})
	}
}

// TestAnswersNowNecromancersFamiliarGrantIsSurvive: the Familiar's
// "{B}, Discard a card: This creature gains indestructible until end of
// turn. Tap it." keeps it on the battlefield (survive) and raises nothing,
// so it waits for blocks when the Familiar attacks, and still answers an
// opponent's Murder aimed at it.
func TestAnswersNowNecromancersFamiliarGrantIsSurvive(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	familiar := func(b *kindBoard) uuid.UUID {
		fam := battlefieldCard(b.g, b.seat, game.Card{
			Name: "Necromancer's Familiar", TypeLine: "Creature — Bird Spirit", ManaCost: "{3}{B}",
			Power: 3, Toughness: 1, Keywords: []string{"flying"}, OracleID: oracleNecromancersFamiliar,
		})
		lands(b.g, b.seat, "Swamp", "Swamp", 1)
		handCard(b.seat, creature("Discard Fodder", "{1}{G}", 2, 2))
		return fam
	}
	t.Run("attacking, before blocks", func(t *testing.T) {
		b := newKindBoard(t, 0, false)
		fam := familiar(b)
		b.attack(t, fam, b.other.ID)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Necromancer's Familiar", fam, legal.KindActivate, verdict(false))
	})
	t.Run("an opponent's Murder at it", func(t *testing.T) {
		b := newKindBoard(t, 1, false)
		advanceTo(t, b.g, game.StepPrecombatMain)
		fam := familiar(b)
		pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: fam})
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Necromancer's Familiar", fam, legal.KindActivate, verdict(true))
	})
}
