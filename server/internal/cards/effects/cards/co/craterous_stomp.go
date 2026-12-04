package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Craterous Stomp — Kindred Instant — Giant {1}{R} (Alchemy: Eldraine, S82
// GAP7 f094, #6479):
//
//	"Craterous Stomp deals 3 damage to target creature an opponent controls.
//	 Each other creature that player controls becomes a Coward in addition
//	 to its other types and gains "This creature can't block Giants or
//	 Warriors.""
//
// "That player" is the target's controller as it was when the spell
// resolved (CR 608.2h). The set of other creatures is locked as the spell
// resolves (CR 611.2c) and the Coward type and the granted block rule last
// with no stated duration (CR 611.2a), so they follow each creature while it
// stays on the battlefield. The granted rule is a CR 509.1b pair rule on the
// recipient's own blocks (AbilityGrant.BlockRules).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e0aa676e-2a3a-4ed5-93f9-65e53a8fcb96",
		Name:         "Craterous Stomp",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
		Grants: []effects.AbilityGrant{{
			Key: craterousStompGrant,
			BlockRules: []game.BlockRule{
				effects.CantBlockAttackers(effects.OnSelf(), effects.OnMatching(effects.Or(effects.OfSubtype("Giant"), effects.OfSubtype("Warrior"))),
					"it can't block Giants or Warriors"),
			},
			Text: "This creature can't block Giants or Warriors.",
		}},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard {
				return nil
			}
			victim, ok := ctx.Game.LookupCardForEffect(t.ID)
			if !ok {
				return nil
			}
			player := victim.Controller
			if err := (effects.DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: 3}).Apply(ctx); err != nil {
				return err
			}
			return effects.GrantAbilitiesFor{
				Match: craterousStompOthers(player, t.ID),
				Keys:  []string{craterousStompGrant},
				Also:  []game.Mod{game.AddSubtypesMod(ctx.TextSubtype("Coward"))},
				// No stated duration (CR 611.2a).
				Duration: game.IndefiniteDuration(),
				Label:    "Craterous Stomp — each other creature that player controls becomes a Coward and can't block Giants or Warriors",
			}.Apply(ctx)
		},
	})
}

// craterousStompGrant is the granted bundle's key. An on-disk identity:
// never renamed, never reused.
const craterousStompGrant = "craterous-stomp/cant-block-giants-or-warriors"

// craterousStompOthers is each creature `player` controls other than `not`.
func craterousStompOthers(player, not uuid.UUID) effects.CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return c.IsCreature() && c.Controller == player && c.InstanceID != not
	}
}
