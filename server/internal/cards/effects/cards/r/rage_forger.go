package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rage Forger — Creature — Elemental Shaman {2}{R}, 2/2 (Morningtide, #5592):
//
//	"When this creature enters, put a +1/+1 counter on each other Shaman creature you
//	 control.
//	 Whenever a creature you control with a +1/+1 counter on it attacks, you may have
//	 that creature deal 1 damage to target player or planeswalker."
//
// The enters trigger puts one counter on each other Shaman its controller controls as it
// resolves (the type read through the effective subtypes, a changeling counting), through
// the counter pipeline. The attack trigger is Raid Bombardment's: one per attacking creature
// of yours that has a +1/+1 counter as it is declared, targeting a player or planeswalker,
// optional, with the attacker as the damage's source (read as it last existed if it has
// left, CR 608.2h).
//
// No simplification.
func init() {
	const (
		name    = "Rage Forger"
		pingLbl = name + " — that creature deals 1 damage to target player or planeswalker"
	)
	effects.Register(effects.Spec{
		OracleID:     "669830ea-f55c-447a-aa3a-8965fa6d2a33",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — put a +1/+1 counter on each other Shaman creature you control",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					src, ok := g.LookupCardForEffect(item.SourceCardID)
					if !ok {
						return nil
					}
					var ids []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == item.Controller && c.IsCreature() && c.InstanceID != item.SourceCardID && c.HasSubtype(src.TextSubtype("Shaman")) {
							ids = append(ids, c.InstanceID)
						}
					}
					for _, id := range ids {
						if !effects.OnBattlefield(g, id) {
							continue
						}
						if err := (effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
					}
					return nil
				}),
			effects.Optional(game.TriggeredAbility{
				Watches: []game.EventKind{game.EventAttack},
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					if !effects.AttackDeclaredByYou(ev, source.Controller) {
						return false
					}
					c, ok := g.LookupCardForEffect(ev.CardID)
					return ok && c.IsCreature() && c.Counters[game.CounterPlusOne] > 0
				},
				TargetsFrom: func(_ game.TriggerContext, _ *game.Card, _ *game.Game) *game.TargetSpec {
					return effects.TargetPlayerOrPlaneswalker()
				},
				Key: pingLbl,
				Effect: func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					ctx := effects.NewContext(g, item)
					t, ok := effects.FirstLegalTarget(ctx)
					if !ok {
						return nil
					}
					return effects.DealDamage{Source: item.Trigger.Event.CardID, Target: t.ID, Amount: 1}.Apply(ctx)
				},
			}, pingLbl+"?"),
		},
	})
}
