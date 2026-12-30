package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goad_aura_heads_up.go is Config.HeadsUpGoadAuraIsGift (judged143): a
// goad Aura's pump, heads-up, is a gift to the creature that attacks the
// bot.
//
// The Impetus cycle (Martial, Coercive, Shiny, Psychic, Predatory, …)
// declares no Purpose.Aura: at four seats it is a fair play at an
// opponent's creature, which then attacks somebody else. With none
// declared, moves.go priced the Aura at its pick through targetsValue, as
// removal of that creature. Heads-up there is nobody else: the creature
// attacks the bot each combat, one or more bigger. In judged143's seed
// 14310101 (mkc-blame-game against blc-squirreled-away, round 4, seq 245)
// the bot cast Martial Impetus on the opponent's 10/8 Grothama,
// All-Devouring at +17.78, over Unexplained Absence exiling it (+13.60),
// and Grothama hit it for 11 the next turn.
//
// With the switch on, heads-up, such an Aura at the only opponent's
// creature is priced by its goad, not as removal. When none of the bot's
// creatures holds the attack (holdsAttack, goad_heads_up.go) it is priced
// as helpful_cast_pick.go prices a pump at another player's creature:
// below nothing, the removal price taken back, and with every pick such a
// gift the card's own value is not credited. When one does, the pick is
// worth what goading it stops (goadPickValue, the price a goad row's pick
// gets): on the replay of seed 14310101 the first version moved the Aura
// to Jolrael, a 1/2 that Nelly Borca holds, still at Jolrael's removal
// price (a +9.40 plan), and the bot tapped out again under Grothama. With
// two or more opponents left, or at a team table, nothing changes.

// headsUpGoadAuraPick prices casting card, an Aura, at c heads-up. ok is
// false, and the pick keeps its ordinary price, for any other cast or with
// the switch off. gift reports a pick whose goaded attack comes at the bot
// unheld; otherwise goadV is what the goad stops.
func (p *Policy) headsUpGoadAuraPick(st *state, card, c *protocol.CardView) (goadV float64, gift, ok bool) {
	if !p.cfg.HeadsUpGoadAuraIsGift || card == nil || c == nil || auraPurposeOf(card) != "" || !hasSubtypeWord(card, "aura") {
		return 0, false, false
	}
	if c.Controller == st.me || !isCreature(c) || len(st.mates) > 0 || !st.headsUpWith(c.Controller) {
		return 0, false, false
	}
	if !goadsAndPumpsAttached(card) {
		return 0, false, false
	}
	if !st.holdsAttack(c) {
		return 0, true, true
	}
	return p.goadPickValue(st, c), false, true
}

// goadsAndPumpsAttached reports whether card's rows goad what it is
// attached to and give it a pump that lowers neither power nor toughness
// ("Attached creature gets +1/+1." beside "Attached creature is goaded.").
func goadsAndPumpsAttached(card *protocol.CardView) bool {
	goads, pumps := false, false
	for _, r := range card.AbilityRows {
		if r.Kind != "static" {
			continue
		}
		l := strings.ToLower(r.Label)
		switch {
		case strings.HasPrefix(l, "attached creature is goaded"):
			goads = true
		case strings.HasPrefix(l, "attached creature gets +"):
			pt := strings.TrimPrefix(l, "attached creature gets ")
			if strings.Contains(strings.Fields(pt)[0], "-") {
				return false
			}
			pumps = true
		}
	}
	return goads && pumps
}
