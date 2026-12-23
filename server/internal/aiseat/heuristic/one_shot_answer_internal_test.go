package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_shot_answer_internal_test.go is #6719's Config.OneShotAnswersWait
// (one_shot.go).

// TestSealOfCleansingWaitsForAThreat is judged-c5463711-258-s0
// (mkc-blame-game, seed 157508, round 2): in its own postcombat main
// phase the bot cracked Seal of Cleansing, its only artifact and
// enchantment answer, at an opponent's Talisman of Curiosity. The pin
// holds it. With the switch the Seal keeps its board value and the bot
// passes; without it the leftover window cracks it free.
func TestSealOfCleansingWaitsForAThreat(t *testing.T) {
	in := loadStrengthPosition(t, "judged-c5463711-258-s0")
	if got := decideLabel(t, DefaultConfig(), in); got != "Pass priority" {
		t.Errorf("with OneShotAnswersWait the bot chose %q, want Pass priority", got)
	}
	off := DefaultConfig()
	off.OneShotAnswersWait = false
	if got := decideLabel(t, off, in); !strings.HasPrefix(got, "Seal of Cleansing") {
		t.Errorf("without OneShotAnswersWait the bot chose %q; the switch is not what keeps the Seal", got)
	}
}

// TestOneShotAnswerReadsTheRow: a sacrifice-itself row is an answer only
// when it targets an opponent's permanent and declares no benefit. A
// Bauble (no target), a row at the bot's own permanent and a Beneficial
// pick stay cracked free.
func TestOneShotAnswerReadsTheRow(t *testing.T) {
	theirs := protocol.CardView{InstanceID: "t", Controller: "opp"}
	mine := protocol.CardView{InstanceID: "m", Controller: "me"}
	st := &state{me: "me", bf: map[string]*protocol.CardView{"t": &theirs, "m": &mine}}
	row := func(lt *protocol.LegalTargetsView) *protocol.CardView {
		return &protocol.CardView{Controller: "me", ActivatedAbilities: []protocol.ActivatedAbilityView{{SacrificeSelf: true, LegalTargets: lt}}}
	}
	for _, tc := range []struct {
		name string
		c    *protocol.CardView
		want bool
	}{
		{"Seal at an opponent's artifact", row(&protocol.LegalTargetsView{Cards: []string{"m", "t"}}), true},
		{"Bauble, no target", row(nil), false},
		{"its own permanent only", row(&protocol.LegalTargetsView{Cards: []string{"m"}}), false},
		{"a Beneficial pick", row(&protocol.LegalTargetsView{Cards: []string{"t"}, Beneficial: true}), false},
		{"no card", nil, false},
	} {
		if got := st.oneShotAnswer(tc.c); got != tc.want {
			t.Errorf("%s: oneShotAnswer = %v, want %v", tc.name, got, tc.want)
		}
	}
}
