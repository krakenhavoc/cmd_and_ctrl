package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g006_helpers.go — S82 GAP8 seam S8-02 (#6479), batches g006 to
// g008: the shared vocabulary of the cards whose perpetual grants work off the
// battlefield.

// Gap8CastLoseLifeGrant is the bundle "When you cast this spell, you lose N
// life." (Painful Bond, Putrefying Rotboar, Consuming Oni, Wagon Wrecker). A
// spell on the stack has no layer pass, so the trigger is harvested from the
// card's perpetual grants (game.perpetualFromStackTriggersOf); "you" is the
// player who cast it, and the trigger resolves above the spell even if the
// spell is countered.
func Gap8CastLoseLifeGrant(key string, n int) AbilityGrant {
	text := "When you cast this spell, you lose " + strconv.Itoa(n) + " life."
	return AbilityGrant{
		Key: key,
		Triggered: []game.TriggeredAbility{
			WhenYouCastThisSpell("This spell — you lose "+strconv.Itoa(n)+" life", Do(GainLife{Amount: -n})),
		},
		Text: text,
	}
}

// Gap8NonlandCard is the quality "a nonland card".
func Gap8NonlandCard(c game.Card) bool { return !c.IsLand() }

// Gap8EachCardInHand gives each card in `player`'s hand that `match` accepts
// the same perpetual changes ("each nonland card in defending player's hand
// perpetually gains …"). The hand is read as the effect resolves.
func Gap8EachCardInHand(ctx *Context, player uuid.UUID, match func(game.Card) bool, mods ...game.Mod) error {
	p := ctx.Game.PlayerByIDForEffect(player)
	if p == nil || p.Hand == nil {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range p.Hand.Cards {
		if match == nil || match(c) {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if err := PerpetuallyModifyCard(ctx, id, mods...); err != nil {
			return err
		}
	}
	return nil
}

// Gap8RandomCardInHandGains is "a random <kind> card in <player>'s hand
// perpetually gains …": one matching card, picked from the effect's keyed
// random stream as it resolves. An empty match changes nothing.
func Gap8RandomCardInHandGains(ctx *Context, player uuid.UUID, match func(game.Card) bool, mods ...game.Mod) error {
	return PerpetuallyModifyCard(ctx, RandomHandCard(ctx, player, match), mods...)
}

// Gap8RevealChooseFromHand is "<player> reveals <the matching cards> in their
// hand. You choose one of them. <apply>": the matching cards are revealed to
// the table (only those, not the rest of the hand), and the controller picks
// one (a choice, not a target). With nothing matching nothing is revealed or
// asked. `then` is a pick continuation registered once, with Gap7FirstPickThen.
func Gap8RevealChooseFromHand(ctx *Context, from uuid.UUID, question, reason string, match func(game.Card) bool, then game.ChooseCardsThen) error {
	p := ctx.Game.PlayerByIDForEffect(from)
	if p == nil || p.Hand == nil {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range p.Hand.Cards {
		if match(c) {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	ctx.Game.RevealForEffect(game.RevealSpec{Player: from, Source: ctx.Source(), Reason: reason, Cards: ids, To: game.ZoneHand})
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    ctx.Controller(),
		FromPlayer: from,
		Source:     ctx.Source(),
		Question:   question,
		Cards:      ids,
		Min:        1,
		Max:        1,
		ThenKey:    then,
		LiveZone:   game.ZoneHand,
	})
	return nil
}

// Gap8PayRatherThan is the bundle half of "You may pay <mana> rather than pay
// this spell's mana cost." given to a card perpetually: an alternative cost
// (CR 118.9) the card offers itself, wherever it is cast from. `key` is the
// claim's on-disk identity (StackItem.AltCost): never renamed, never reused.
func Gap8PayRatherThan(key, mana string) game.GrantedAlternativeCost {
	label := "Pay " + mana
	if mana == "" || mana == "{0}" {
		mana, label = "{0}", "Pay {0}"
	}
	return game.GrantedAlternativeCost{Offer: game.AlternativeCost{Key: key, Label: label, ManaCost: mana}}
}

// Gap8HasBlitz reports whether a card has blitz: printed (an alternative cost
// marked Blitz), or one of its perpetual grants gives it one ("choose a
// creature card in your hand without blitz", Riveteers Provocateur).
func Gap8HasBlitz(c game.Card) bool {
	for _, ac := range game.AlternativeCostsFor(game.CatalogKey(c)) {
		if ac.Blitz {
			return true
		}
	}
	for _, p := range c.Perpetual {
		if p.Mod.Kind != game.ModGrantAbilities {
			continue
		}
		for _, k := range p.Mod.Grants {
			if game.CatalogSelfAlternativeCosts == nil {
				continue
			}
			for _, gr := range game.CatalogSelfAlternativeCosts(k) {
				if gr.Offer.Blitz {
					return true
				}
			}
		}
	}
	return false
}
