package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// flash_hold_player_targets.go is #10117's Config.HoldPlayerTargetTokens
// (bot325's instant-timing audit, round 11).
//
// HoldFlashCreatures (flash_hold.go, #6680) holds an instant that makes
// creature tokens for the end step before the bot's turn: tokens made in
// its own main phase are summoning sick anyway. isFlashHold skips any
// cast with targets, which is right for a creature or permanent target
// that can change before the end step. Call the Coppercoats ("Choose any
// number of target opponents. Create X 1/1 white Human Soldier creature
// tokens, where X is the number of creatures those opponents control")
// targets only players, and declared no tokens, so it was never held:
// mono-white-weenie cast it in its own precombat main (seeds 3251502
// round 4, 3251505 round 8), every Soldier sick, with the mana it could
// have kept up through the opponents' turns.
//
// The card now declares TokensCounted target_opponents_creatures with
// the token's 1/1 body. With the switch on, a cast of such an instant
// whose targets are all players is held like an untargeted token
// instant, and cast in the end step before the bot's turn (ADR 0126 §5's
// leftover window), when the opponents' creatures are counted as they
// are then. Off (BaselineConfig and
// `heuristic-without:HoldPlayerTargetTokens`) it is cast whenever it
// clears the bar.

// tokensCountedTargetOpponents is protocol.PurposeView.TokensCounted for
// "X tokens, X the creatures its target opponents control".
const tokensCountedTargetOpponents = "target_opponents_creatures"

// playerTargetTokens reports whether casting card with cp makes creature
// tokens counted from its target players, and every target is a player.
func (st *state) playerTargetTokens(card *protocol.CardView, cp castParams) bool {
	if !st.holdPlayerTargetTokens || card == nil || card.Purpose == nil || card.Purpose.TokensCounted != tokensCountedTargetOpponents {
		return false
	}
	if !isType(card, "instant") || isPermanentSpell(card) {
		return false
	}
	for _, t := range spellTargets(card, cp) {
		if t.Kind != "player" {
			return false
		}
	}
	return true
}
