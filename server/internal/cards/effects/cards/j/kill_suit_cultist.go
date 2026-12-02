package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kill-Suit Cultist — Creature — Goblin Berserker {R}, 1/1 (Ravnica:
// City of Guilds, #5598):
//
//	"This creature attacks each combat if able.
//	 {B}, Sacrifice this creature: The next time damage would be dealt to
//	 target creature this turn, destroy that creature instead."
//
// The activation leaves a one-shot replacement on the target
// (game.NextDamageInsteadThisTurnForEffect): the next time damage would be
// dealt to it this turn, the damage is not dealt and the creature is
// destroyed instead — regeneration or indestructible can still save it
// (CR 701.8). It is a replacement, not a prevention effect, so damage that
// can't be prevented is replaced all the same. Several sources dealing it
// damage at once are one instance: one destruction. The replacement ends
// with the turn, or if the creature leaves the battlefield first.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "52ddf96d-3d6a-439c-b486-d806cbc32d77",
		Name:         "Kill-Suit Cultist",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.AttacksEachCombat()},
		Activated: []effects.ActivatedAbility{{
			Label:   "{B}, Sacrifice this creature: The next time damage would be dealt to target creature this turn, destroy that creature instead.",
			Cost:    effects.Plus(effects.ManaCost("{B}"), effects.SacrificeThis()),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				g.NextDamageInsteadThisTurnForEffect(ctx.Source(), ctx.Controller(), id, killSuitCultistDestroy,
					"Kill-Suit Cultist — the next time damage would be dealt to it this turn, destroy it instead")
				return nil
			},
		}},
	})
}

// killSuitCultistDestroy is "destroy that creature": the permanent the
// damage would have been dealt to, while it is still that object. An
// on-disk key: never renamed, never reused.
var killSuitCultistDestroy = game.DelayedBody("kill-suit-cultist/destroy-instead", func(g *game.Game, item *game.StackItem, _ game.EffectParams) error {
	id, ok := effects.FollowUpRecipient(g, item)
	if !ok {
		return nil
	}
	return g.DestroyPermanentForEffect(id)
})
