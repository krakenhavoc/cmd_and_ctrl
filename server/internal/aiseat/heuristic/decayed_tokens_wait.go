package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// decayed_tokens_wait.go is Config.DecayedTokensWait (#10172): an
// instant-speed activation of the bot's own whose only result is decayed
// creature tokens waits in the bot's own main phase.
//
// stale3's strength position removal-timing-975d1fb8-1772-s2 (bot246's
// seed 24600102, turn 9, lcc-blood-rites, seven mana open): develop
// activated Crowded Crypt ("{4}{B}{B}, {T}, Sacrifice this artifact:
// Create a 2/2 black Zombie creature token with decayed for each corpse
// counter on this artifact") with two corpse counters, at +3.80 for its
// tokens (countedTokensRowValue). That spent six of the seven mana the
// bot needed for Swords to Plowshares at Laurine and the attack at a seat
// on 8, the position's accepted answer (#9038).
//
// A token made in the bot's own turn is summoning sick (CR 302.6), so it
// can't attack until the bot's next turn, and decayed means it can never
// block (CR 702.147a). Made in the end step before the bot's next turn
// instead, the same tokens attack just as soon, the mana stays up through
// the opponents' turns, a sorcery-speed wipe can't take them first, and
// more counters may have piled up on the source. So in the bot's own main
// phase with the stack empty (sorcerySpeed), with the switch on, such a
// row waits when all of:
//
//   - it is an activated row of a permanent the bot controls, at instant
//     speed (not SorcerySpeed), with no target;
//   - its declared purpose makes creature tokens (CreatureTokens or a
//     TokensCounted count) and every one has decayed and no haste
//     (CreatureTokenKeywords);
//   - the purpose declares nothing priced besides those tokens.
//
// The end step before the bot's turn prices it as before (it is no
// sorcery-speed window), and so do the opponents' turns.

// decayedTokensWait reports whether m is an activation whose only result
// is decayed creature tokens, in the bot's own main phase.
func (p *Policy) decayedTokensWait(st *state, m legal.Move) bool {
	if !p.cfg.DecayedTokensWait || !st.sorcerySpeed || !st.myTurn || m.Kind != legal.KindActivate {
		return false
	}
	ap := decode[activateParams](m.Params)
	if len(ap.Targets) > 0 {
		return false
	}
	src := st.bf[ap.SourceCardID]
	row := rowAt(src, ap.AbilityIndex)
	if src == nil || row == nil || src.Controller != st.me || row.SorcerySpeed || row.Purpose == nil {
		return false
	}
	pp := *row.Purpose
	if pp.CreatureTokens <= 0 && pp.TokensCounted == "" {
		return false
	}
	kws := strings.Split(strings.ToLower(pp.CreatureTokenKeywords), ",")
	decayed := false
	for _, k := range kws {
		switch strings.TrimSpace(k) {
		case "decayed":
			decayed = true
		case "haste":
			return false
		}
	}
	if !decayed {
		return false
	}
	// Nothing else priced: strip the tokens (Answers is never priced).
	pp.CreatureTokens, pp.TokensCounted = 0, ""
	pp.CreatureTokenPower, pp.CreatureTokenToughness, pp.CreatureTokenKeywords = 0, 0, ""
	pp.Tokens = 0
	return !pp.Priced()
}
