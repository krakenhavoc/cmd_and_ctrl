package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chitinous Crawler — Creature — Insect Horror {2}{B}{B}, 4/4 (Alchemy:
// The Lost Caverns of Ixalan; S82 GAP7 batch f185, #6479):
//
//	"At the beginning of combat on your turn, choose target creature card
//	 in your graveyard. Conjure a duplicate of it into your graveyard.
//	 Descend 8 — Exile a permanent card from your graveyard: You may play
//	 it. Activate only as a sorcery and only if there are eight or more
//	 permanent cards in your graveyard."
//
// The combat trigger's duplicate (S7-13) is the target's printed card and
// perpetual changes, conjured into your graveyard; a target gone by
// resolution conjures nothing (CR 608.2b).
//
// Descend 8 is an ability word (CR 207.2c); the restriction is the
// activation Condition, read before costs are paid. The exiled card is
// the cost's own pick (Context.Exiled). "You may play it" is offered as
// the ability resolves, the reading Chandra, Torch of Defiance's "You may
// cast that card" has (CR 608.2g: a spell an effect allows a player to
// cast during resolution is cast then, timing ignored): a card with a
// spell face is a PAID cast at its own mana cost through the
// resolution_cast prompt (OfferPaidCastFromExileForEffect); a card with a
// land face that wasn't cast is a "you may" land play during the
// resolution that spends a land drop, as either face of a land // land
// (CR 712.12, hideaway's shape), and with no land drop left the
// instruction is ignored (CR 305.2b). A card not played stays in exile.
//
// No simplification.
func init() {
	combat := effects.Targeting(
		effects.AtBeginningOfYourCombat("Chitinous Crawler — conjure a duplicate of target creature card in your graveyard into your graveyard",
			func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := effects.FirstLegalTarget(ctx)
				if !ok || t.Kind != game.TargetCard {
					return nil
				}
				_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneGraveyard, game.KeyedTail{}, t.ID)
				return err
			}),
		effects.TargetCardInGraveyard("target creature card in your graveyard", effects.YouOwn(), effects.Creature()),
	)
	effects.Register(effects.Spec{
		OracleID:     "aa1d3608-675b-459b-a21b-7dd66ca13beb",
		Name:         "Chitinous Crawler",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{combat},
		Activated: []effects.ActivatedAbility{{
			Label:        "Descend 8 — Exile a permanent card from your graveyard: You may play it. Activate only as a sorcery and only if there are eight or more permanent cards in your graveyard.",
			Cost:         effects.ExileFromGraveyard(1, "a permanent card", effects.IsPermanentCard),
			SorcerySpeed: true,
			Condition: func(g *game.Game, controller, _ uuid.UUID) bool {
				return effects.PermanentCardsInGraveyard(g, controller) >= 8
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				exiled := ctx.Exiled()
				if len(exiled) == 0 {
					return nil
				}
				return effects.ChitinousCrawlerMayPlay(g, ctx.Controller(), ctx.Source(), exiled[0])
			},
		}},
	})
}
