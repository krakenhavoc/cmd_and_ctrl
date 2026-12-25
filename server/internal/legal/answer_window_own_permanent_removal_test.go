package legal_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_own_permanent_removal_test.go is #8180, pass50: Staff of
// Compleation's "{T}, Pay 1 life: Destroy target permanent you own."
// declared no answers, so it kept the old targeted class and stopped
// smart auto-pass under every opponent's item and at every opponent's end
// step (48 idle stops in 2 precon games, seeds 5512001 and 5512003). It
// gives up its controller's own permanent, as a sacrifice outlet does, so
// it now declares `sac_outlet`: false where nothing threatens what the
// seat owns, true under an opponent's removal at it. Tel-Jilad Stylus's
// "put target permanent you own on the bottom of your library" is the
// same shape.

const (
	oracleStaffOfCompleationAW = "11c7662f-e688-40a6-98fd-6ae89d231b44"
	oracleTelJiladStylusAW     = "75a7fdd4-046a-433b-b16f-a0424a05c904"
)

func ownPermanentRemovalBoard(t *testing.T) (b *kindBoard, staff, stylus uuid.UUID) {
	t.Helper()
	b = newKindBoard(t, 1, false)
	staff = battlefieldCard(b.g, b.seat, game.Card{Name: "Staff of Compleation",
		TypeLine: "Artifact", ManaCost: "{3}", OracleID: oracleStaffOfCompleationAW})
	stylus = battlefieldCard(b.g, b.seat, game.Card{Name: "Tel-Jilad Stylus",
		TypeLine: "Artifact", ManaCost: "{1}", OracleID: oracleTelJiladStylusAW})
	return b, staff, stylus
}

// wantStaffDestroy asserts the verdict of Staff's destroy row alone: its
// draw row declares `value` and its proliferate row `pump`.
func wantStaffDestroy(t *testing.T, moves []legal.Move, staff uuid.UUID, want *bool) {
	t.Helper()
	var rows []legal.Move
	for _, m := range movesFrom(moves, staff, legal.KindActivate) {
		if strings.Contains(m.Label, "Destroy target permanent you own") {
			rows = append(rows, m)
		}
	}
	if len(rows) == 0 {
		t.Fatalf("Staff of Compleation offered no destroy move: %v", labels(moves))
	}
	for _, m := range rows {
		if verdictString(m.AnswersNow) != verdictString(want) {
			t.Errorf("Staff of Compleation: answers_now %s, want %s (%s)", verdictString(m.AnswersNow), verdictString(want), m.Label)
		}
	}
}

func TestAnswersNowOwnPermanentRemovalRows(t *testing.T) {
	t.Run("an opponent's untargeted draw trigger", func(t *testing.T) {
		b, staff, stylus := ownPermanentRemovalBoard(t)
		pushAbilityAW(b.g, b.active, b.otherBear, game.StackItemTriggered, "draw a card", nil)
		givePriority(b.g, b.seat)
		moves := legal.EnumerateFor(b.g, b.seat.ID)
		wantStaffDestroy(t, moves, staff, verdict(false))
		wantVerdict(t, moves, "Tel-Jilad Stylus", stylus, legal.KindActivate, verdict(false))
	})
	t.Run("an opponent's Lightning Bolt at your creature", func(t *testing.T) {
		b, staff, stylus := ownPermanentRemovalBoard(t)
		pushSpellAW(b.g, b.active, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}",
			OracleID: oracleLightningBolt}, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		givePriority(b.g, b.seat)
		moves := legal.EnumerateFor(b.g, b.seat.ID)
		wantStaffDestroy(t, moves, staff, verdict(true))
		wantVerdict(t, moves, "Tel-Jilad Stylus", stylus, legal.KindActivate, verdict(true))
	})
}
