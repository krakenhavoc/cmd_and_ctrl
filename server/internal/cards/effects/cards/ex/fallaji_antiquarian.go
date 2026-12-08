package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fallaji Antiquarian — Creature — Human Artificer {3}{R}, 3/3 (Alchemy: The
// Brothers' War, S82 GAP8 g006, #6479):
//
//	"Haste
//	 When Fallaji Antiquarian enters, conjure a duplicate of another target
//	 nontoken creature or artifact you control into your graveyard. The
//	 duplicate perpetually gains unearth {1}{R}."
//
// The duplicate is a new card with the target's printed characteristics and
// perpetual changes (S7-13). Unearth is an activated ability that works from
// the graveyard (CR 702.84a): a graveyard bundle this card registers (ADR
// 0093), granted perpetually, which a card in the graveyard offers
// (game.abilityGrantsOf).
//
// No simplification.
func init() {
	const key = "fallaji-antiquarian/unearth"
	gain := effects.PerpetualOnDuplicates("fallaji-antiquarian/duplicate", func(*effects.Context) []game.Mod {
		return []game.Mod{game.GrantAbilitiesMod(key)}
	})
	effects.Register(effects.Spec{
		OracleID:        "665b00cb-1dac-4b6b-8d5a-7af14275df93",
		Name:            "Fallaji Antiquarian",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Grants: []effects.AbilityGrant{{
			Key:       key,
			Zone:      game.ZoneGraveyard,
			Activated: []effects.ActivatedAbility{effects.Unearth("{1}{R}")},
			Text:      "Unearth {1}{R}",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Fallaji Antiquarian — conjure a duplicate of another target nontoken creature or artifact you control into your graveyard; it perpetually gains unearth {1}{R}",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.FirstLegalTarget(ctx)
					if !ok || t.Kind != game.TargetCard {
						return nil
					}
					_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneGraveyard, ctx.Tail(gain), t.ID)
					return err
				}),
				effects.Another(effects.TargetPermanent("another target nontoken creature or artifact you control",
					effects.Not(effects.IsTokenPredicate()), effects.Or(effects.Creature(), effects.Artifact()), effects.YouControl()))),
		},
	})
}
