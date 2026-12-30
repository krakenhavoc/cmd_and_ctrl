package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestOwnPaymentGain is #10246: the bot's own "you may pay" is priced by
// the creature tokens its prompt's row declares, and a prompt whose row
// declares no body, or matches no row, is not priced.
func TestOwnPaymentGain(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	st := &state{me: "me", w: p.cfg.Weights}
	rhino := &protocol.PurposeView{Fires: "your_end_step", Tokens: 1, CreatureTokens: 1,
		CreatureTokenPower: 4, CreatureTokenToughness: 4}
	src := &protocol.CardView{Name: "Killer Service", Controller: "me", AbilityRows: []protocol.AbilityRowView{
		{Kind: "triggered", Label: "Create a Food token for each opponent"},
		{Kind: "triggered", Label: "You may pay {2} and sacrifice a token to create a 4/4 Rhino Warrior", Purpose: rhino},
	}}
	ch := &protocol.PendingChoiceView{Kind: choicePayUnless, Chooser: "me", PayCost: "{2}",
		AutoAnswerKey: "x|triggered|Killer Service — you may pay {2} and sacrifice a token to create a 4/4 Rhino Warrior|pay_unless#1"}
	gain, ok := p.ownPaymentGain(st, src, ch)
	if want := st.tokenBodyValue(p.cfg, tokenBody(rhino)); !ok || gain != want || gain <= p.cfg.TokenWeight {
		t.Errorf("Rhino row: gain %.2f (priced %v), want %.2f above TokenWeight", gain, ok, want)
	}
	bare := *src
	bare.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: src.AbilityRows[1].Label,
		Purpose: &protocol.PurposeView{Tokens: 1, CreatureTokens: 1}}}
	if _, ok := p.ownPaymentGain(st, &bare, ch); ok {
		t.Error("a row with no declared body is priced; it should keep the default answer")
	}
	other := *ch
	other.AutoAnswerKey = "x|triggered|Some Other Card — you may pay {1}|pay_unless#1"
	if _, ok := p.ownPaymentGain(st, src, &other); ok {
		t.Error("a prompt that matches no row is priced")
	}
}
