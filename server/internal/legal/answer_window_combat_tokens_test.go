package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_combat_tokens_test.go — #8052: a token maker whose
// tokens are all counted by a combat (Purpose.BlockersFromCombat:
// Arachnogenesis's creatures attacking you, Galadhrim Ambush's attacking
// creatures) makes none at an opponent's empty end step, where nothing
// attacks and no combat damage is left in the turn (CR 511.1, 513.1). So
// #6860's end-step match is not its. A token maker whose token comes
// anyway (Druid's Deliverance's populate, Raise the Alarm) keeps it, and
// in combat the declaration changes nothing.

const (
	oracleGaladhrimAmbushCT   = "3b22d21f-e19a-40df-840b-a2b7f11f79c2"
	oracleDruidsDeliveranceCT = "fde7645a-5f02-4d5f-b38c-8390f325899e"
)

func TestCombatTokenMakerAtAnOpponentsEndStep(t *testing.T) {
	ambush := game.Card{Name: "Galadhrim Ambush", TypeLine: "Instant", ManaCost: "{3}{G}", OracleID: oracleGaladhrimAmbushCT}
	deliverance := game.Card{Name: "Druid's Deliverance", TypeLine: "Instant", ManaCost: "{1}{G}", OracleID: oracleDruidsDeliveranceCT}
	alarm := game.Card{Name: "Raise the Alarm", TypeLine: "Instant", ManaCost: "{1}{W}", OracleID: oracleRaiseTheAlarmSP}

	t.Run("an opponent's empty end step", func(t *testing.T) {
		b := newFogBoard(t, 2)
		lands(b.g, b.seat, "Plains", "Plains", 2)
		amb := handCard(b.seat, ambush)
		del := handCard(b.seat, deliverance)
		al := handCard(b.seat, alarm)
		advanceTo(t, b.g, game.StepEnd)
		givePriority(b.g, b.seat)
		moves := legal.EnumerateFor(b.g, b.seat.ID)
		wantVerdict(t, moves, "Arachnogenesis", b.arach, legal.KindCast, verdict(false))
		wantVerdict(t, moves, "Galadhrim Ambush", amb, legal.KindCast, verdict(false))
		wantVerdict(t, moves, "Druid's Deliverance", del, legal.KindCast, verdict(true))
		wantVerdict(t, moves, "Raise the Alarm", al, legal.KindCast, verdict(true))
	})
	// The declaration narrows only the end step: before blocks, an
	// attacker at you still matches Arachnogenesis's makes_blocker
	// (#7111), and after blocks its fog too.
	t.Run("declare attackers, an attacker at you", func(t *testing.T) {
		b := newFogBoard(t, 1)
		a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
		b.attack(t, a, b.seat.ID)
		givePriority(b.g, b.seat)
		b.want(t, false, true, false, false)
	})
	t.Run("declare blockers, an unblocked attacker at you", func(t *testing.T) {
		b := newFogBoard(t, 1)
		a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
		b.attack(t, a, b.seat.ID)
		b.toBlockers(t, nil, b.seat)
		givePriority(b.g, b.seat)
		b.want(t, true, true, true, true)
	})
}
