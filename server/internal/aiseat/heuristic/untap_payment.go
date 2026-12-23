package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_payment.go is Config.IdleUntapPayments (#7425, tapaudit18): Mana
// Vault's "At the beginning of your upkeep, you may pay {4}. If you do,
// untap this artifact." The bot said yes while the Vault was untapped,
// and the auto-tapper tapped four lands or rocks in the upkeep for an
// untap that did nothing (6 upkeeps in 64 games).
//
// A "you may pay … to untap it?" of the bot's own permanent (Mana Vault,
// Brass Man, Jasconian Isle, Island Fish Jasconius) is declined while
// that permanent is already untapped: the payment buys nothing. A tapped
// one is answered as before. Players keep the prompt: paying is legal,
// it just does nothing.

// idleUntapPayment reports a may-pay of the bot's own whose only effect
// untaps its source, while the source is untapped.
func (p *Policy) idleUntapPayment(st *state, ch *protocol.PendingChoiceView) bool {
	if !p.cfg.IdleUntapPayments || ch == nil || ch.Kind != choicePayUnless || ch.Chooser != st.me || ch.AnyPlayerOffer != nil {
		return false
	}
	if !strings.HasSuffix(strings.ToLower(strings.TrimSpace(ch.Reason)), " to untap it?") {
		return false
	}
	src := st.bf[ch.Source]
	return src != nil && src.Controller == st.me && !src.Tapped
}
