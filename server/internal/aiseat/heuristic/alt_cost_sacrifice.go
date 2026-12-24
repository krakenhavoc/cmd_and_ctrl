package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// alt_cost_sacrifice.go is Config.AltCostSacrificeLoss (#7976): an
// alternative cost that sacrifices a permanent of the bot's (Flare of
// Denial's "sacrifice a nontoken blue creature rather than pay this
// spell's mana cost") is priced as the sacrifice it is.
//
// The cast's card half was priced like a pitched card: fuelValue
// charged the permanent's board price, permanentValue. Three things
// were missing, and bot74's games show each:
//
//   - A sacrifice is priced by sacrificeLoss, as an edict's is: the
//     untapped body, the card, and for the bot's own commander
//     CommanderBonus and the recast's tax. permanentValue takes off for
//     a tapped creature and adds nothing for a commander, so in 7400203
//     turn 5 the bot sacrificed its tapped Dragonlord Ojutai to counter
//     an Imperiosaur (+3.48). Like an additional cost's sacrifice
//     (sacrificeCost), it is less the chance the permanent dies anyway.
//   - A counter credits saving the permanents of the bot's that the
//     countered spell targets. One its own cost sacrifices is not saved:
//     in 7400404 turn 4 the bot sacrificed Faerie Mastermind to counter
//     the Infernal Grasp aimed at that Mastermind (+0.60 over a pass).
//     counterThreatOf leaves out every permanent in st.altPaid.
//   - keepsCounter's reserve counts the cards a counter spends, and read
//     only the bot's hand: a sacrificed nontoken permanent is a second
//     card, as Force of Negation's pitched one.

// altCostSacrifices reports whether the alternative cost keyed `key` on
// c sacrifices its `alt_cost_ids`: its card half is sacrifice_options.
func altCostSacrifices(c *protocol.CardView, key string) bool {
	if c == nil || key == "" {
		return false
	}
	for i := range c.AlternativeCosts {
		if ac := &c.AlternativeCosts[i]; ac.Key == key {
			return ac.SacrificeOptions != nil
		}
	}
	return false
}

// altSacrificed is the bot's permanents that cast cp of card sacrifices
// for its alternative cost, nil when it sacrifices none or the switch is
// off.
func (p *Policy) altSacrificed(st *state, card *protocol.CardView, cp castParams) map[string]bool {
	if !p.cfg.AltCostSacrificeLoss || !altCostSacrifices(card, cp.AlternativeCost) {
		return nil
	}
	var out map[string]bool
	for _, id := range cp.AltCostIDs {
		if c := st.bf[id]; c != nil && c.Controller == st.me {
			if out == nil {
				out = map[string]bool{}
			}
			out[id] = true
		}
	}
	return out
}

// altSacrificeCost is what sacrificing permanent `id` to an alternative
// cost costs the bot: sacrificeLoss, less the chance it dies anyway.
func (p *Policy) altSacrificeCost(st *state, id string) float64 {
	c := st.bf[id]
	keep := 1.0
	if p.cfg.SacrificeDyingAnyway {
		keep -= p.dyingAnyway(st, c)
	}
	return keep * st.sacrificeLoss(p.cfg, c)
}

// altSacrificedCards is the cards among the sacrificed permanents: each
// nontoken one is a card spent, for keepsCounter's reserve.
func altSacrificedCards(st *state, paid map[string]bool) int {
	n := 0
	for id := range paid {
		if c := st.bf[id]; c != nil && !c.IsToken {
			n++
		}
	}
	return n
}
