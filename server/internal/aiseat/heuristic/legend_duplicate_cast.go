package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// legend_duplicate_cast.go is Config.DuplicateLegendCasts (#7936).
//
// In data73's Standard games (seed 7307509, turn 6, 7 life) the bot
// controlled an untapped Krenko, Mob Boss and cast a second one from its
// hand for 4 mana ("plan: Krenko, Mob Boss → Viashino Pyromancer
// (+4.62)"). The legend rule (CR 704.5j) put one of the two into the
// graveyard at once: the card and the mana bought nothing. The copy picks
// already read the legend rule (copy_opposing_pick.go, ring_bearer.go,
// #7575's heldLegendCopy); a plain cast did not.
//
// A legendary permanent spell whose name a legendary permanent the bot
// controls already has is priced like #7461's doomed body
// (doomed_cast_body.go): no lasting body, and none of the yields a
// permanent that stays is worth. Its enters effect rides its purpose and
// keeps its price, since it resolves before the legend rule is checked.

// duplicateLegendCast reports that card, a legendary permanent spell, has
// the name of a legendary permanent the bot controls, so the legend rule
// takes one of the two as it enters.
func (p *Policy) duplicateLegendCast(st *state, card *protocol.CardView) bool {
	if !p.cfg.DuplicateLegendCasts || card == nil || card.IsToken || !isLegendaryLine(card.TypeLine) || !isPermanentSpell(card) {
		return false
	}
	for _, b := range st.bfCards() {
		if b.Controller == st.me && b.InstanceID != card.InstanceID && b.Name == card.Name && isLegendaryLine(b.TypeLine) {
			return true
		}
	}
	return false
}
