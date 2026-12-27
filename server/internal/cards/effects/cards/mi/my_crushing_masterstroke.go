package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// My Crushing Masterstroke — Scheme (Duskmourn Commander, GAP7 batch f215,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, gain control of all nonland
//	 permanents your opponents control until end of turn. Untap those
//	 permanents. They gain haste until end of turn. Each of them attacks its
//	 owner this turn if able."
//
// Insurrection's three steps over the nonland permanents the archenemy's
// opponents control as it resolves (snapshotted before anything moves, CR
// 611.2c), then Encore's requirement on each: "attacks <its owner> this turn
// if able" (game.AttackPlayerIfAbleMod, CR 508.1d), naming the owner as the
// effect began. A noncreature permanent has no attack to make; one that
// can't attack its owner is owed nothing.
//
// No simplification.
func init() {
	const name = "My Crushing Masterstroke"
	effects.Register(effects.Spec{
		OracleID:     "b5a2ada4-6142-4f0b-9dff-265aac440eac",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — gain control of all nonland permanents your opponents control until end of turn; untap them; they gain haste and attack their owners this turn if able",
				func(g *game.Game, item *game.StackItem) error {
					// Each member of the set is affected; the scheme is never one
					// of them, but the group context is what the set reads with.
					ctx := effects.NewContext(g, item).AsGroupMember()
					type taken struct{ id, owner uuid.UUID }
					var all []taken
					for _, p := range g.Seats {
						if p == nil || p.Eliminated || !g.IsOpponent(item.Controller, p.ID) {
							continue
						}
						for _, id := range effects.NonlandPermanentsControlledBy(g, p.ID) {
							if c, ok := g.LookupCardForEffect(id); ok {
								all = append(all, taken{id, c.Owner})
							}
						}
					}
					for _, t := range all {
						if err := (effects.GainControl{Target: t.id, Duration: effects.DurationUntilEndOfTurn(ctx),
							Label: name + " — gain control until end of turn"}).Apply(ctx); err != nil {
							return err
						}
					}
					for _, t := range all {
						if err := (effects.UntapTarget{Target: t.id}).Apply(ctx); err != nil {
							return err
						}
					}
					for _, t := range all {
						if err := (effects.GrantKeywordUntilEOT{Target: t.id, Keywords: []string{"haste"},
							Label: name + " — haste until end of turn"}).Apply(ctx); err != nil {
							return err
						}
						if err := (effects.ScopedEffectFor{
							Target:   t.id,
							Mods:     []game.Mod{game.AttackPlayerIfAbleMod(t.owner)},
							Duration: effects.DurationUntilEndOfTurn(ctx),
							Label:    name + " — attacks its owner this turn if able",
						}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
