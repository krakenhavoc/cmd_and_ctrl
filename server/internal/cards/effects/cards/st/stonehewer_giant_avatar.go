package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stonehewer Giant Avatar — Vanguard (MTGO Vanguard, hand +1, life -5):
//
//	"Whenever a creature you control enters, create a token that's a copy of a
//	 random Equipment card with mana value less than that creature's mana
//	 value. Attach that Equipment to that creature."
//
// A trigger of a vanguard, working from its owner's command zone (CR 902.7,
// ADR 0232), for each creature its owner controls that enters, a token too. The
// creature's mana value is read as the trigger resolves (CR 608.2h, as last
// known if it has gone; a token that is no copy has 0). The Equipment card is
// drawn at random from the C2 catalog (Q2: every card the engine implements,
// S7-17) with a strictly lower mana value, from the keyed pick stream; the token
// copies its copiable values (CR 707.2) and then is attached to the creature
// (CR 701.3). A creature that has left the battlefield, or that the Equipment
// can't be attached to, leaves the token unattached (CR 301.5c). Mana value 0
// has no lower Equipment. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c11d27dc-ce50-450d-8632-6c3665be2577",
		Name:         "Stonehewer Giant Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.CreatureEnteredUnderYourControl,
				"Stonehewer Giant Avatar — create a token that's a copy of a random Equipment card with lesser mana value and attach it to that creature",
				stonehewerGiantAvatarEquip),
		},
	})
}

func stonehewerGiantAvatarEquip(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	ctx := effects.NewContext(g, item)
	creature := item.Trigger.Event.CardID
	c, ok := g.LookupCardForEffect(creature)
	if !ok {
		return nil
	}
	mv, _ := g.ManaValueForEffect(c)
	card, ok := g.RandomCatalogCardForEffect(effects.RandomDraw(ctx), game.CatalogCardFilter{
		Subtype: "Equipment", LessThanManaValue: mv, HasLessThanManaValue: true,
	})
	if !ok {
		return nil
	}
	return effects.CreateTokenCopiesThen(ctx, ctx.Controller(), effects.TokenCopyTemplateFromCard(card), 1,
		effects.WithCarry(ctx.ItemTail(stonehewerGiantAvatarAttach), creature))
}

// stonehewerGiantAvatarAttach is "attach that Equipment to that creature"
// (Carry), once the token has entered. A token that isn't an Equipment (another
// effect changed what was created) isn't attached. An on-disk key: never
// renamed, never reused.
var stonehewerGiantAvatarAttach = effects.CardTail("then/stonehewer-giant-avatar-attach", func(ctx *effects.Context, o game.TailOutcome) error {
	// The Equipment is made either way; a creature that has gone, or come
	// back as a new object, does not get it (CR 400.7).
	if !ctx.TriggerSubjectHere(effects.TailCarry0(o)) {
		return nil
	}
	for _, id := range o.IDs {
		if c, ok := ctx.Game.LookupCardForEffect(id); !ok || !c.HasSubtype("Equipment") {
			continue
		}
		if err := attachTokenTo(ctx.Game, id, effects.TailCarry0(o)); err != nil {
			return err
		}
	}
	return nil
})

func attachTokenTo(g *game.Game, equipment, creature uuid.UUID) error {
	return g.AttachForEffect(equipment, game.TargetRef{Kind: game.TargetCard, ID: creature})
}
