package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Divine Purge — Sorcery {1}{W}{W} (Alchemy: Innistrad, S82 GAP8 g007, #6479):
//
//	"Exile all artifacts and creatures with mana value 3 or less. They
//	 perpetually gain 'This spell costs {2} more to cast' and 'This permanent
//	 enters the battlefield tapped.' For as long as each of them remain
//	 exiled, its owner may play it."
//
// One simultaneous exile. The changes and the permission are given to each
// card that landed in exile (a token ceases to exist; a commander whose owner
// chose the command zone did not land), from the exile's continuation, so a
// table waiting on a commander's choice is a restore point. The cost change is
// S7-04's perpetual cost kind; "enters tapped" is a bundle this card registers
// whose replacement the entering card reads from any zone (game/
// perpetual_entry.go). The permission lasts while the card stays in exile and
// belongs to its owner.
//
// No simplification.
func init() {
	const key = "divine-purge/enters-tapped"
	landed := game.RegisterTail("divine-purge/exiled", func(g *game.Game, o game.TailOutcome) error {
		for _, id := range o.IDs {
			if err := g.PerpetuallyModifyForEffect(id, "Divine Purge", game.PerpetualCostMoreMod(2), game.GrantAbilitiesMod(key)); err != nil {
				return err
			}
			g.GrantCastPermissionOverCardForEffect(id, game.CastPermission{Zone: game.ZoneExile, Duration: game.WhileInZoneDuration()})
		}
		return nil
	})
	effects.Register(effects.Spec{
		OracleID:     "4d84c88d-684b-4fe9-96fb-d5398516b667",
		Name:         "Divine Purge",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepExile, Partial: true}},
		Grants: []effects.AbilityGrant{{
			Key:          key,
			Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
			Text:         "This permanent enters the battlefield tapped.",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			var ids []uuid.UUID
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if (c.IsArtifact() || c.IsCreature()) && c.ManaValue() <= 3 {
					ids = append(ids, c.InstanceID)
				}
			}
			if len(ids) == 0 {
				return nil
			}
			return ctx.Game.ExileCardsKeyedForEffect(ids, game.KeyedTail{Ref: landed})
		},
	})
}
