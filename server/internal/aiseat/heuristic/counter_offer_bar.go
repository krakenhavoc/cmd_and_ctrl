package heuristic

import (
	"regexp"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_offer_bar.go is Config.CounterOfferBarsAttacks (#7208): an opponent's
// "each player may put two +1/+1 counters on a creature they control" whose
// rider shuts the bot's attacks out of that opponent until the opponent's
// next turn is priced with the attacks it gives up.
//
// Orzhov Advokist: "If a player does, creatures that player controls can't
// attack you or planeswalkers you control until your next turn." Noble
// Heritage: "For each opponent who does, you gain protection from that
// player until your next turn" (CR 702.16k: the damage the bot's creatures
// would deal that player is prevented). free_value.go priced the offer as
// two counters on the creature named and nothing else, so the bot took it
// every time: 25 of 25 offers in the endgame1 games, heads-up against the
// group-hug seat included. Seed 210606 (round 20): mono-blue-artifacts, on
// 46 life with 32 power against group hug on 16, took the counters on a
// Memnite, could not attack with its 11/11 Hangarback Walker the next turn,
// spent {4} making it unblockable anyway, and lost to its own library three
// rounds later.
//
// With the switch, accepting such an offer costs, for each creature the bot
// controls that could attack the offering seat (power above zero, not a
// defender, no "can't attack" restriction, not already barred from that
// seat), one hit of it at DamageToOpponent: the one turn of attacks the
// rider takes away. Heads-up that is the bot's whole attack; with more
// opponents alive it is divided among them, since the bot can still attack
// the others. Agitator Ant's goad rider, which forces an attack rather than
// barring one, is not read. Off, the arena's `heuristic-counteroffersfree`,
// the offer is priced by its counters alone, as before.

// counterOfferBarRe matches the trigger row of a counter offer whose rider
// keeps the accepting player's damage off the offering player.
var counterOfferBarRe = regexp.MustCompile(`(?i)may put (?:one|two|three|a|an|\d+) \+1/\+1 counters? on a creature they control.*(?:can't attack you|gain protection from each opponent who does)`)

// counterOfferBars reports whether permanent src carries a counter offer
// whose rider bars the accepting player's attacks at src's controller.
func counterOfferBars(src *protocol.CardView) bool {
	if src == nil {
		return false
	}
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind == "triggered" && counterOfferBarRe.MatchString(strings.TrimSpace(r.Label)) {
			return true
		}
	}
	return false
}

// counterOfferAttackCost is what accepting the counter offer of the pending
// choice ch costs the bot in attacks at the offering seat. Zero when the
// switch is off, the offer has no such rider or it is the bot's own.
func (p *Policy) counterOfferAttackCost(st *state, ch *protocol.PendingChoiceView) float64 {
	if !p.cfg.CounterOfferBarsAttacks || ch == nil || st.view == nil {
		return 0
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller == st.me || !counterOfferBars(src) {
		return 0
	}
	live := 0
	offerer := false
	for _, o := range st.opps {
		live++
		if o.ID == src.Controller {
			offerer = true
		}
	}
	if !offerer || live == 0 {
		return 0
	}
	hit := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) || hasKeyword(c, "defender") || hasRestriction(c, "cant_attack") {
			continue
		}
		if slices.ContainsFunc(c.AttackTargetRestrictions, func(r protocol.AttackTargetRestrictionView) bool { return r.Player == src.Controller }) {
			continue
		}
		hit += max(swingHit(c), 0)
	}
	return p.cfg.DamageToOpponent * float64(hit) / float64(live)
}
