package heuristic

import (
	"regexp"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pump_sign.go is the other half of #6715's Config.PriceBeneficialRows: an
// option pick whose branches are a pump and a shrink of one permanent
// ("+X/+X or -X/-X", Liliana of the Dark Realms' −3) is answered by whose
// permanent it is. The prompt names it as its subject (the wire's
// `subject`, game.OptionPickPrompt.Subject): the bot's own gets the pump,
// an opponent's the shrink. The round-9 logs had Liliana grow an
// opponent's Lotus Cobra and an opponent's animated Swamp, because an
// option pick nothing else prices keeps the enumerator's first answer.

// ptChange matches a branch that is a power/toughness change: "+X/+X",
// "-2/-2", "−X/−X".
var ptChange = regexp.MustCompile(`^\s*([+\-−])[0-9XxYy]+/([+\-−])[0-9XxYy]+\s*$`)

// pumpSignValue prices branch i of an option pick that asks the sign of a
// change to its subject. ok is false when the Config does not price it,
// the prompt names no subject, or its branches are not one pump and one
// shrink.
func (st *state) pumpSignValue(cfg Config, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	if !cfg.PriceBeneficialRows || ch == nil || ch.Subject == nil || index == nil || *index < 0 || *index >= len(ch.PickOptions) {
		return 0, "", false
	}
	i := *index
	signs := make([]int, len(ch.PickOptions))
	pumps, shrinks := 0, 0
	for j, o := range ch.PickOptions {
		m := ptChange.FindStringSubmatch(o.Label)
		if m == nil || m[1] != m[2] {
			return 0, "", false
		}
		if m[1] == "+" {
			signs[j] = 1
			pumps++
		} else {
			signs[j] = -1
			shrinks++
		}
	}
	if pumps == 0 || shrinks == 0 {
		return 0, "", false
	}
	controller := ch.Subject.Controller
	if c := st.bf[ch.Subject.InstanceID]; c != nil {
		controller = c.Controller
	}
	if controller == st.me {
		return float64(signs[i]), "pump our own, shrink theirs", true
	}
	return -float64(signs[i]), "pump our own, shrink theirs", true
}
