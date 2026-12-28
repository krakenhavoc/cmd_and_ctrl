package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// player_harm_own_loss.go is Config.PlayerHarmOwnLossDeclared (#9682).
//
// #8571's playerHarmCast keeps the mana-value proxy for a cast whose priced
// picks only make an opponent discard or lose life, and prices its other
// picks with pricedTargetsValue. That reads a pick of the bot's own
// permanent by a mode that declares nothing as a plain pick, not as the
// loss pricedTargetsHarm makes it. Kolaghan's Command's "Target player
// discards a card." with its bare "Destroy target artifact." at the bot's
// own Treasure (the only artifact) priced +2.80, above every mode pair that
// keeps the declared price (discard and 2 damage at the opponent, -0.00),
// so the bot destroyed its own Treasure (arena seed 14060206, turn 5).
//
// player_harm_cast.go already keeps the declared price for a pick of the
// bot or a teammate. With the switch on, a pick whose removal lands on a
// permanent of the bot's own (or its teammate's) keeps it too.

// playerHarmTakesOwn reports whether one of the cast's picks, other than its
// player-harm picks, removes a permanent pricedTargetsHarm charges to the
// bot.
func (p *Policy) playerHarmTakesOwn(st *state, targets []targetRef, harmful func(targetRef) bool, entryOf func(targetRef) *protocol.TargetPurposeView) bool {
	if !p.cfg.PlayerHarmOwnLossDeclared {
		return false
	}
	for _, t := range targets {
		if t.Kind != "card" || harmsPlayerOnly(entryOf(t)) || !harmful(t) {
			continue
		}
		if c := st.bf[t.ID]; c != nil && (st.countsAsMine(c) || p.teamLossCard(st, c)) {
			return true
		}
	}
	return false
}
