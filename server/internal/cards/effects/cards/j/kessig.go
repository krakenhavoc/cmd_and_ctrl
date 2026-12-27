package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kessig — Plane — Innistrad (Planechase Anthology, S82 gap8 g053, S8-32):
//
//	"Prevent all combat damage that would be dealt by non-Werewolf
//	 creatures.
//	 Whenever chaos ensues, each creature you control gets +2/+2, gains
//	 trample, and becomes a Werewolf in addition to its other types until
//	 end of turn."
//
// A plane (ADR 0216 §6). The first sentence is a static CR 615.1a
// prevention over every combat damage event whose source is a creature
// that is not a Werewolf, read as the damage would be dealt; the
// replacement works from the command zone while the plane is face up (CR
// 901.7). A changeling is every creature type (CR 702.73a), so it is a
// Werewolf and its damage is dealt. The chaos ability (CR 311.7) locks
// its set as it resolves (CR 611.2c): the creatures the planar controller
// controls then get the three changes at one timestamp, so a creature
// made a Werewolf this way deals its combat damage this turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b54d9a4a-1d55-4ceb-96fd-2b1d5e46de14",
		Name:         "Kessig",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches:         []game.EventKind{game.EventDealDamage},
			Prevention:      true,                       // CR 615.1a
			PreventionNames: game.PreventionNamesSource, // CR 801.13b
			PreventsAll:     true,
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 || !ev.IsCombatDamage {
					return false
				}
				return kessigNonWerewolfCreature(ev, g, src)
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.Cancel()
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
			Label:      "Kessig — prevent all combat damage that would be dealt by non-Werewolf creatures",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Kessig — each creature you control gets +2/+2, gains trample, and becomes a Werewolf until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.ScopedEffectFor{
						Match: effects.And(effects.Creature(), effects.YouControl()),
						Mods: []game.Mod{
							game.ModifyPTMod(2, 2),
							game.AddKeywordsMod("trample"),
							game.AddSubtypesMod(ctx.TextSubtype("Werewolf")),
						},
						Duration: effects.DurationUntilEndOfTurn(ctx),
						Label:    "Kessig — +2/+2, trample and Werewolf until end of turn",
					}.Apply(ctx)
				}),
		},
	})
}

// kessigNonWerewolfCreature reports whether the damage's source is a
// creature that is not a Werewolf, as it is while it deals the damage:
// combat damage is dealt only by a creature on the battlefield (CR 510.1).
func kessigNonWerewolfCreature(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
	if !g.Battlefield.Contains(ev.DamageSource) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.DamageSource)
	return ok && c.IsCreature() && !c.HasSubtype(src.TextSubtype("Werewolf"))
}
