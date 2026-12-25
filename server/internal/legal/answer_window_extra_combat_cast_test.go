package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_extra_combat_cast_test.go is #7705: #7311's rule for an
// extra-combat grant reaches a cast as well as an activation, and Valley
// Floodcaller's cast is a blocker and nothing else.
//
// Take the Bait untaps the attacking creatures, goads them and adds a
// combat phase, all in an opponent's combat (it can be cast nowhere
// else), so before blocks it held 17 idle stops in 64 games.

const (
	oracleTakeTheBaitEC     = "5d39cce9-afa1-422a-8e6c-8f50c710a681"
	oracleValleyFloodcaller = "4879c8f0-8832-4290-bc71-9838940f75cd"
)

const (
	oracleExtraCombatInstant = "test-7705-extra-combat-instant"
	oraclePlainGrantInstant  = "test-7705-plain-grant-instant"
)

func init() {
	nothing := func(*game.StackItem, *effects.Context) error { return nil }
	effects.Register(effects.Spec{
		OracleID: oracleExtraCombatInstant, Name: "Extra Combat Instant", OnResolve: nothing,
		Purpose: game.Purpose{Answers: game.AnswerCombatGrant, ExtraCombat: 1},
	})
	effects.Register(effects.Spec{
		OracleID: oraclePlainGrantInstant, Name: "Plain Grant Instant", OnResolve: nothing,
		Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
	})
}

func TestAnswersNowTakeTheBait(t *testing.T) {
	board := func(t *testing.T) (*kindBoard, uuid.UUID) {
		b := newKindBoard(t, 1, false)
		lands(b.g, b.seat, "Plains", "Plains", 2)
		lands(b.g, b.seat, "Mountain", "Mountain", 2)
		bait := handCard(b.seat, game.Card{Name: "Take the Bait", TypeLine: "Instant", ManaCost: "{2}{R}{W}", OracleID: oracleTakeTheBaitEC})
		b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
		return b, bait
	}
	t.Run("declare attackers, attacked", func(t *testing.T) {
		b, bait := board(t)
		givePriority(b.g, b.seat)
		moves := legal.EnumerateFor(b.g, b.seat.ID)
		wantVerdict(t, moves, "Take the Bait", bait, legal.KindCast, verdict(false))
		// Narrowing this cast's window leaves the other moves' alone.
		wantVerdict(t, moves, "combat_grant relic", b.rows[game.AnswerCombatGrant], legal.KindActivate, verdict(true))
	})
	t.Run("declare attackers, an opponent's Bolt at you", func(t *testing.T) {
		b, bait := board(t)
		pushSpellAW(b.g, b.active, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt},
			game.TargetRef{Kind: game.TargetPlayer, ID: b.seat.ID})
		givePriority(b.g, b.seat)
		// Its `prevent` keeps the match it had: only the grant is narrowed.
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Take the Bait", bait, legal.KindCast, verdict(true))
	})
	t.Run("declare blockers, an unblocked attacker at you", func(t *testing.T) {
		b, bait := board(t)
		b.toBlockers(t, nil, b.seat)
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Take the Bait", bait, legal.KindCast, verdict(true))
	})
}

// TestAnswersNowExtraCombatCastMatchesOnlyTheSeatsOwnCombat is the rule
// itself: a cast whose only answer is an extra-combat grant is false in an
// opponent's attack, not undeclared, and a plain grant keeps its match.
func TestAnswersNowExtraCombatCastMatchesOnlyTheSeatsOwnCombat(t *testing.T) {
	for _, tc := range []struct {
		name   string
		offset int
		oracle string
		want   bool
	}{
		{"your own attack", 0, oracleExtraCombatInstant, true},
		{"an opponent's attack on you", 1, oracleExtraCombatInstant, false},
		{"an opponent's attack on you, a plain grant", 1, oraclePlainGrantInstant, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, tc.offset, false)
			id := handCard(b.seat, game.Card{Name: "Grant Instant", TypeLine: "Instant", ManaCost: "{0}", OracleID: tc.oracle})
			if tc.offset == 0 {
				b.attack(t, b.bear, b.other.ID)
			} else {
				b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
			}
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Grant Instant", id, legal.KindCast, verdict(tc.want))
		})
	}
}

// TestAnswersNowValleyFloodcallerIsABlocker: casting the Otter fires no
// trigger of its own (it is a creature spell, and not on the battlefield),
// so it answers only an attack on the seat.
func TestAnswersNowValleyFloodcallerIsABlocker(t *testing.T) {
	board := func(t *testing.T, offset int) (*kindBoard, uuid.UUID) {
		b := newKindBoard(t, offset, false)
		lands(b.g, b.seat, "Island", "Island", 3)
		return b, handCard(b.seat, game.Card{
			Name: "Valley Floodcaller", TypeLine: "Creature — Otter Wizard", ManaCost: "{2}{U}",
			OracleID: oracleValleyFloodcaller, Power: 2, Toughness: 2, Keywords: []string{"flash"},
		})
	}
	want := func(t *testing.T, b *kindBoard, id uuid.UUID, v bool) {
		t.Helper()
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Valley Floodcaller", id, legal.KindCast, verdict(v))
	}
	t.Run("your own declare attackers and declare blockers", func(t *testing.T) {
		b, id := board(t, 0)
		b.attack(t, b.bear, b.other.ID)
		want(t, b, id, false)
		b.toBlockers(t, nil, b.other)
		want(t, b, id, false)
	})
	t.Run("an opponent's attack on you", func(t *testing.T) {
		b, id := board(t, 1)
		b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
		want(t, b, id, true)
		b.toBlockers(t, nil, b.seat)
		want(t, b, id, false)
	})
	t.Run("an opponent's empty end step", func(t *testing.T) {
		b, id := board(t, 2)
		advanceTo(t, b.g, game.StepEnd)
		want(t, b, id, true)
	})
}

// TestExtraCombatGrantCasts lists the catalog's casts the rule reaches, so
// a new declaration is a decision and not a side effect.
func TestExtraCombatGrantCasts(t *testing.T) {
	var got []string
	for _, s := range effects.All() {
		if s.OracleID == oracleExtraCombatInstant {
			continue
		}
		reached := func(p game.Purpose) bool { return p.Answers.Has(game.AnswerCombatGrant) && p.ExtraCombat > 0 }
		hit := reached(s.Purpose)
		if s.Modes != nil {
			for _, m := range s.Modes.Options {
				hit = hit || reached(m.Purpose)
			}
		}
		for _, c := range s.AlternativeCosts {
			hit = hit || reached(c.Purpose)
		}
		if hit {
			got = append(got, s.Name)
		}
	}
	if len(got) != 1 || got[0] != "Take the Bait" {
		t.Errorf("casts declaring an extra-combat grant: %q, want only Take the Bait", got)
	}
}
