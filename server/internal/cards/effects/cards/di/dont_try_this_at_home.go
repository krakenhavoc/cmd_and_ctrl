package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Don't Try This at Home — Enchantment {1}{R} (Unfinity, S82 GAP9 h042,
// owner answer Q25 (b), #6479):
//
//	"If a hot source you control would deal damage to a permanent or player,
//	 it deals that much damage plus 1 instead. (Something is hot if it has
//	 hot things in its art, like fire or explosions.)
//	 {1}{R}, Sacrifice this enchantment: It deals damage equal to twice the
//	 number of hot cards in your graveyard to target creature or
//	 planeswalker."
//
// "Hot" is the Scryfall Tagger slug hot on the art (cards/art_tags.json).
// The replacement reads the source as the damage event snapshotted it, so a
// spell, a permanent, a token (judged by the art it is drawn with; one with
// no printed art is not hot) and a permanent that has left (as it last
// existed) are all asked; an artwork whose tags are unknown is not hot. The
// sacrifice ability counts the hot cards in its controller's graveyard as it
// resolves, the sacrificed enchantment included, and the enchantment deals
// the damage as it last existed (CR 608.2h), so its own replacement no
// longer applies.
//
// No simplification.
func init() {
	const name = "Don't Try This at Home"
	effects.Register(effects.Spec{
		OracleID:     "850e5010-9cd1-42bf-9309-14058714cc75",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 || ev.DamageSource == uuid.Nil {
					return false
				}
				return effects.DamageSourceArtShowsControlledBy(ev, g, src.Controller, "hot")
			},
			Commutes: game.CommuteDamageAdd,
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.DamageAmount++
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: name + ": +1 damage from a hot source",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{R}, Sacrifice this enchantment: It deals damage equal to twice the number of hot cards in your graveyard to target creature or planeswalker.",
			Cost:    effects.Plus(effects.ManaCost("{1}{R}"), effects.SacrificeThis()),
			Targets: effects.TargetPermanent("target creature or planeswalker", effects.Or(effects.Creature(), effects.Planeswalker())),
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				legal := ctx.LegalTargets()
				n := 2 * effects.ArtShowsCardsInGraveyard(g, item.Controller, "hot")
				if len(legal) == 0 || n <= 0 {
					return nil
				}
				return effects.DealDamage{Source: item.SourceCardID, Target: legal[0].ID, Amount: n}.Apply(ctx)
			},
		}},
	})
}
