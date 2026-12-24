package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_keep_tokens.go is Config.TapKeepCountsTokens (#7935): an activation
// that taps the bot's creature to make creature tokens leaves those tokens
// at home as blockers, so tapKeepExtra (tap_keep.go, #6791) counts them.
//
// In data73's Standard games Krenko, Mob Boss ("{T}: Create X 1/1 red
// Goblin creature tokens, where X is the number of Goblins you control")
// was priced −25.16 at 7 life with three Goblins (seed 7307509, turn 6):
// tapKeepExtra took Krenko out of the bot's blockers and charged the
// lethal crack-back without him, but never put back the three Goblins the
// same activation makes. A 1/1 token chumps as well as Krenko does, and a
// token made after attackers are declared can still block (CR 509.1a).
// The bot passed the whole turn and the next, with a lethal attack coming.
//
// The tokens are the row's declared creature_tokens plus, for a
// count-at-resolution row (tokens_per_controlled, #3165), the creatures of
// that subtype the bot controls, as tokenPayoffValue counts them. Each is
// the declared token body (token_body.go, #7011) when there is one, else a
// 1/1: the smallest creature token, and the one Krenko makes.

// tapKeepTokens is the creature tokens activation row `index` of src puts
// on the battlefield under the bot's control, as blockers for
// tapKeepExtra. Nil with the switch off or when the row makes none.
func (p *Policy) tapKeepTokens(st *state, src *protocol.CardView, index int) []*protocol.CardView {
	if !p.cfg.TapKeepCountsTokens || src == nil {
		return nil
	}
	pv := rowPurpose(src, index)
	if pv == nil {
		return nil
	}
	n := pv.CreatureTokens
	if pv.TokensPerControlled != "" {
		n += st.controlledOfType(pv.TokensPerControlled)
	}
	if n <= 0 {
		return nil
	}
	power, toughness := 1, 1
	var abilities []string
	if body := tokenBody(pv); body != nil {
		power, toughness, abilities = body.Power, body.Toughness, body.Abilities
	}
	out := make([]*protocol.CardView, n)
	for i := range out {
		out[i] = &protocol.CardView{
			InstanceID: fmt.Sprintf("tap-keep-token-%d", i),
			Controller: st.me, TypeLine: "Token Creature", IsToken: true,
			Power: power, Toughness: toughness, Abilities: abilities,
		}
	}
	return out
}
