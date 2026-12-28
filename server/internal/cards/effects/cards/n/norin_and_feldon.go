package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const norinAndFeldonGrant = "norin-and-feldon/exile-token"

// Norin and Feldon — Legendary Creature — Human Warrior Artificer {1}{R}, 2/2
// (Unknown Event playtest, gap7 f064, #6479):
//
//	"{2}{R}, {T}: Create a token that's a copy of target creature card in your
//	 graveyard, except it's an artifact in addition to its other types, gains haste,
//	 and has "Whenever a player casts a spell or a creature attacks, exile this
//	 token." Activate only as a sorcery."
//
// A token copy of a card in a graveyard (Hashaton's, CR 707.2) with Molten
// Duplication's artifact exception, haste as part of the copy (Splinter Twin's
// TokenCopyGainsHaste) and a granted triggered ability that is part of the copy's
// copiable text (CR 707.9a, TokenCopyGainsAbility). The trigger watches every
// spell cast by any player and every creature that attacks, the token itself
// included, and exiles the token it is on. The target is chosen as the ability is
// put on the stack; a card that has left the graveyard by resolution makes none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9f47b337-ef45-4936-9dfa-b64289e5f422",
		Name:         "Norin and Feldon",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: norinAndFeldonGrant,
			Triggered: []game.TriggeredAbility{
				effects.OnAny([]game.EventKind{game.EventCast, game.EventAttack}, func(ev game.Event, source *game.Card, c game.Characteristic, g *game.Game) bool {
					return ev.Kind == game.EventCast || effects.ACreatureAttacked(ev, source, c, g)
				}, "Norin and Feldon's token — exile this token", func(g *game.Game, item *game.StackItem) error {
					return effects.ExileTarget{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
				}),
			},
			Text: "Whenever a player casts a spell or a creature attacks, exile this token.",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:        "{2}{R}, {T}: Create a token that's a copy of target creature card in your graveyard, except it's an artifact in addition to its other types, gains haste, and has \"Whenever a player casts a spell or a creature attacks, exile this token.\" Activate only as a sorcery.",
			Cost:         effects.Plus(effects.ManaCost("{2}{R}"), effects.TapCost()),
			SorcerySpeed: true,
			Targets:      effects.TargetCardInGraveyard("target creature card in your graveyard", effects.Creature(), effects.YouOwn()),
			Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := effects.FirstLegalTarget(ctx)
				if !ok || t.Kind != game.TargetCard {
					return nil
				}
				return effects.CreateTokenCopy{
					Controller: ctx.Controller(),
					Copy:       t.ID,
					AsCard:     true,
					N:          1,
					Except: func(tok *game.Card) {
						effects.TokenCopyIsAlsoAnArtifact(tok)
						effects.TokenCopyGainsHaste(tok)
						effects.TokenCopyGainsAbility(tok, norinAndFeldonGrant)
					},
				}.Apply(ctx)
			},
		}},
	})
}
