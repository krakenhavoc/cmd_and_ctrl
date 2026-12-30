package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// granted_mana_cast.go is #9899's cast half, under
// Config.SacrificeReadsGrantedMana (granted_mana.go is its sacrifice
// half, granted_mana_removal.go its removal half).
//
// Ring of Unity ("Artifacts you control have '{T}: Add {C}{C}.'") has no
// mana row of its own, so castMana read it as a seven-mana artifact that
// makes nothing: across bot293's Nauctis games every one of its 20 cast
// offers was priced +2.80 "cast permanent", with no other artifact out
// and with three (seed 2930502, turn 13). A card in the bot's hand now
// says what its grant would give out once it resolved
// (CardView.GrantsMana): the row, whether the card carries it itself, and
// for each permanent it would reach what that permanent would then make
// over its own rows (2 on a plain artifact, 1 on a Signet).
//
// The resolved card is priced as the rock that adds all of it
// (grantedManaBody, read by resolvedValueFor), when that beats its price
// as an artifact: Ring of Unity with two plain artifacts out is a
// six-mana rock. castMana, the mana the cast itself makes a tap of,
// counts only the card's own row (grantedManaOnItself): the permanents
// it reaches were most likely tapped to pay for it, so their share is no
// mana this turn. The ramp premium reads castMana too, but it stops at
// RampWantCap (7) sources, which a bot casting a seven-mana Ring already
// has.

// grantedManaOnItself is the mana a tap of card makes through the rows
// its own grant gives it (Ring of Unity's {C}{C}). Zero with
// Config.SacrificeReadsGrantedMana off and for a card whose view declares
// no grant.
func (p *Policy) grantedManaOnItself(card *protocol.CardView) int {
	if !p.cfg.SacrificeReadsGrantedMana || card == nil {
		return 0
	}
	n := 0
	for _, gm := range card.GrantsMana {
		if gm.Self {
			n = max(n, manaAmount(gm.Produced))
		}
	}
	return n
}

// grantedManaOnCast is the mana a turn card's grant would add once it
// resolved: its own row, and what the row adds on each permanent it
// reaches. Zero under the same conditions as grantedManaOnItself.
func (p *Policy) grantedManaOnCast(card *protocol.CardView) int {
	if !p.cfg.SacrificeReadsGrantedMana || card == nil {
		return 0
	}
	n := p.grantedManaOnItself(card)
	for _, gm := range card.GrantsMana {
		for _, to := range gm.To {
			n += to.Adds
		}
	}
	return n
}

// grantedManaBody is body (the resolved card c) priced as the rock its
// grant makes it: a copy with one {T} row adding grantedManaOnCast, when
// permanentValue prices that above body as it is. body comes back as it
// is for a creature, a card with mana rows of its own, and a card whose
// grant adds less than its artifact price.
func (p *Policy) grantedManaBody(st *state, body, c *protocol.CardView) *protocol.CardView {
	if body == nil || isCreature(body) || len(body.ManaAbilities) > 0 {
		return body
	}
	n := p.grantedManaOnCast(c)
	if n <= 0 {
		return body
	}
	rock := *body
	rock.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: strings.Repeat("{C}", n)}}
	if st.w.permanentValue(&rock) <= st.w.permanentValue(body) {
		return body
	}
	return &rock
}
