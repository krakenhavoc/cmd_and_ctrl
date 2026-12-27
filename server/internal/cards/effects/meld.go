package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// meld.go — the printed meld ability (CR 701.42, 712.4; ADR 0145). The
// engine half is game/meld.go.
//
// Every printed meld ability is one sentence with the same tail:
//
//	"If you both own and control <this> and a <type> named <partner>,
//	 exile them, then meld them into <combined back face>."
//
// The head is printed text and varies — Urza, Lord Protector's is an
// activated ability, Graf Rats' a beginning-of-combat trigger whose
// condition is also an intervening "if" (CR 603.4), Mishra, Claimed by
// Gix wants both attacking — so a card writes its own condition with
// YouOwnAndControlThisAndANamed and its effect with MeldWith.

// MeldWith is "exile them, then meld them" said by this permanent's
// ability, with the condition in front of it checked as the ability
// resolves: the source must still be on the battlefield, owned and
// controlled by the ability's controller, and so must a permanent of
// PartnerType named Partner. With either missing nothing happens — the
// sentence is conditional, and a meld ability whose partner died in
// response does not exile its own source.
//
// The partner is found by name, which is what the card says: a Clone
// copying The Mightstone and Weakstone is "an artifact named The
// Mightstone and Weakstone" and is exiled, and then the two cannot be
// melded and stay in exile (CR 701.42c). When more than one permanent
// qualifies, a real meld card is preferred, then the first on the
// battlefield.
type MeldWith struct {
	Partner     string
	PartnerType string
}

func (m MeldWith) Apply(ctx *Context) error {
	src := ctx.Source()
	partner := meldPartnerFor(ctx.Game, src, ctx.Controller(), m.Partner, m.PartnerType)
	if partner == uuid.Nil {
		return nil
	}
	return ctx.Game.MeldForEffect(src, partner, ctx.Controller())
}

// YouOwnAndControlThisAndANamed is the printed condition of a meld
// trigger, as an intervening "if" (CR 603.4): the source and a
// permanent of partnerType named partner are both on the battlefield,
// both owned and controlled by the source's controller. Graf Rats,
// Titania, Voice of Gaea and Gisela, the Broken Blade check it twice,
// as the trigger fires and as it resolves; MeldWith rechecks the same
// thing at resolution, so a card wires this one into the trigger's
// condition only.
func YouOwnAndControlThisAndANamed(partner, partnerType string) func(g *game.Game, source *game.Card) bool {
	return func(g *game.Game, source *game.Card) bool {
		if source == nil {
			return false
		}
		return meldPartnerFor(g, source.InstanceID, source.Controller, partner, partnerType) != uuid.Nil
	}
}

// meldPartnerFor finds the permanent a meld ability of `src` would meld
// with, or uuid.Nil when the condition fails: `src` is on the
// battlefield owned and controlled by `controller`, and so is a
// permanent of `partnerType` named `partner`.
func meldPartnerFor(g *game.Game, src, controller uuid.UUID, partner, partnerType string) uuid.UUID {
	if g.Battlefield == nil {
		return uuid.Nil
	}
	ownsAndControls := func(c *game.Card) bool {
		return c.Owner == controller && c.Controller == controller && !c.FaceDown
	}
	found := false
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID == src {
			found = ownsAndControls(c)
			break
		}
	}
	if !found {
		return uuid.Nil
	}
	best := uuid.Nil
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID == src || !ownsAndControls(c) || !c.HasCardType(partnerType) || !game.CardNameMatches(*c, partner) {
			continue
		}
		if c.IsMeldCard() {
			return c.InstanceID
		}
		if best == uuid.Nil {
			best = c.InstanceID
		}
	}
	return best
}

// whenThisAttacksTokensTappedAndAttacking is the Hanweir pair's attack
// trigger, on Hanweir Garrison and on the permanent it melds into:
// "Whenever this creature attacks, create N <template> tokens that are
// tapped and attacking." The controller chooses what each token attacks,
// what the source attacked asked about first, and the tokens were never
// declared as attackers, so "whenever a creature attacks" does not fire
// for them (CR 508.4), the source's own trigger included.
func WhenThisAttacksTokensTappedAndAttacking(label, template string, n int) game.TriggeredAbility {
	name, _, _ := strings.Cut(label, " — ")
	return WheneverThisAttacks(label, func(g *game.Game, item *game.StackItem) error {
		return TappedAttackingTokensOfYourChoice(NewContext(g, item), name, TokenCard(template), n)
	})
}
