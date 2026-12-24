package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const (
	oracleDarkRitualMO = "53f7c868-b03e-4fc2-8dcf-a75bbfa3272b"
	oracleUpwellingMO  = "420ff0f4-6056-4b40-9a28-fd4c23d6b81c"
)

// TestAnswersNowARitualWhereItsManaIsLost is #7417, the owner's decision
// of 2026-12-23: a spell that only adds mana is no play with nothing on
// the stack outside the seat's own main phases. Opt, a value instant too,
// keeps no verdict (#2877) but in the seat's own combat (#7816). Under an opponent's spell the
// ritual is value_only as before, and with Upwelling its mana is kept.
func TestAnswersNowARitualWhereItsManaIsLost(t *testing.T) {
	no := verdict(false)
	for _, tc := range []struct {
		name                string
		offset              int
		step                game.Step
		oppSpell, upwelling bool
		ritual              *bool
		opt                 *bool
	}{
		{"an opponent's empty end step", 2, game.StepEnd, false, false, no, nil},
		{"an opponent's beginning of combat", 2, game.StepBeginCombat, false, false, no, nil},
		{"the seat's own beginning of combat", 0, game.StepBeginCombat, false, false, no, no},
		{"the seat's own end step", 0, game.StepEnd, false, false, no, nil},
		{"the seat's own main phase", 0, game.StepPrecombatMain, false, false, nil, nil},
		{"an opponent's end step with their Opt on the stack", 2, game.StepEnd, true, false, nil, nil},
		{"an opponent's end step with Upwelling", 2, game.StepEnd, false, true, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, tc.offset, false)
			lands(b.g, b.seat, "Swamp", "Swamp", 1)
			lands(b.g, b.seat, "Island", "Island", 1)
			opt := game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO}
			ritual := handCard(b.seat, game.Card{Name: "Dark Ritual", TypeLine: "Instant", ManaCost: "{B}", OracleID: oracleDarkRitualMO})
			mine := handCard(b.seat, opt)
			if tc.upwelling {
				battlefieldCard(b.g, b.active, game.Card{Name: "Upwelling", TypeLine: "Enchantment", ManaCost: "{3}{G}", OracleID: oracleUpwellingMO})
			}
			advanceTo(t, b.g, tc.step)
			if tc.oppSpell {
				pushSpellAW(b.g, b.active, opt)
			}
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Dark Ritual", ritual, legal.KindCast, tc.ritual)
			wantVerdict(t, moves, "Opt", mine, legal.KindCast, tc.opt)
		})
	}
}
