package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// death_grant_pick.go is #8192's Config.DeathGrantOnCheapest: a trigger
// that grants one of the bot's own creatures a "when this creature dies"
// payoff puts it on the creature the bot loses most cheaply.
//
// own_pick_gain.go (#6895) prices a helping grant by the host's body, so
// the biggest creature wins. That is right for a pump or a keyword, which
// pays while the creature lives, and backwards for a payoff its death
// cashes. Clavileño, First of the Blessed makes an attacking Vampire a
// Demon that "gains 'When this creature dies, draw a card and create a
// tapped 4/3 … Vampire Demon creature token with flying.'" Offered
// Viscera Seer, which can sacrifice itself at will, and Clavileño, the
// commander, the bot took the commander (judged-516c6d6a-538-s3). The
// payoff then came only if the commander died, at the price of its tax.
//
// With the switch, such a grant's gain is deathGrantCap less what losing
// the creature costs (sacrificeLoss, the commander's recast included),
// halved for a host none of the bot's own sacrifice outlets can take. So
// the pick is the cheapest host the bot can cash at will: in
// judged-b6ea36f1-977-s3 the Vampire token Master of Dark Rites can
// sacrifice, not Master itself ("another creature"). The rule reads the
// granted wording and the view's sacrifice options, never a card's name.

// deathGrantCap is the gain of a host whose loss costs nothing:
// ownPickTie's ceiling.
const deathGrantCap = 10.0

// deathGrantText reports whether text grants the pick a "when this
// creature dies" payoff: the row's own summary ("gains a dies trigger",
// Clavileño's), or a quoted grant of that trigger that draws or creates.
// A granted death trigger that only costs ("you lose 2 life") is no
// payoff, and one that returns or exiles the creature never reaches here
// (ownPickMovesOrHurts).
func deathGrantText(text string) bool {
	if strings.Contains(text, "gains a dies trigger") {
		return true
	}
	quoted := strings.Contains(text, "gains \"when this creature dies") ||
		strings.Contains(text, "gains 'when this creature dies") ||
		strings.Contains(text, "gains “when this creature dies")
	return quoted && (strings.Contains(text, "draw") || strings.Contains(text, "create"))
}

// deathGrantGain is the gain of putting a granted death payoff on c; ok
// is false when the switch is off or text grants none. A host one of the
// bot's own sacrifice outlets can take (cashable) keeps the whole margin
// below deathGrantCap; any other keeps half, since its payoff waits on
// combat or an opponent's removal.
func (st *state) deathGrantGain(cfg Config, c *protocol.CardView, text string) (float64, bool) {
	if !cfg.DeathGrantOnCheapest || c == nil || !deathGrantText(text) {
		return 0, false
	}
	g := max(deathGrantCap-st.sacrificeLoss(cfg, c), 0)
	if !st.ownOutletTakes(c) {
		g /= 2
	}
	return g, true
}

// ownOutletTakes reports whether an activated row of one of the bot's own
// permanents lists c among what its sacrifice cost can take: Viscera
// Seer's "Sacrifice a creature" lists the Seer itself, Master of Dark
// Rites' "Sacrifice another creature" lists every creature but it.
func (st *state) ownOutletTakes(c *protocol.CardView) bool {
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if b.Controller != st.me || b.Unimplemented {
			continue
		}
		for j := range b.ActivatedAbilities {
			if o := b.ActivatedAbilities[j].SacrificeOptions; o != nil && slices.Contains(o.Cards, c.InstanceID) {
				return true
			}
		}
		for j := range b.ManaAbilities {
			if o := b.ManaAbilities[j].SacrificeOptions; o != nil && slices.Contains(o.Cards, c.InstanceID) {
				return true
			}
		}
	}
	return false
}
