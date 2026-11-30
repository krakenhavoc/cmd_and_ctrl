package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tourach's Gate — Enchantment — Aura {1}{B}{B} (Fallen Empires, #5637):
//
//	"Enchant land you control
//	 Sacrifice a Thrull: Put three time counters on this Aura.
//	 At the beginning of your upkeep, remove a time counter from this Aura.
//	 If there are no time counters on this Aura, sacrifice it.
//	 Tap enchanted land: Attacking creatures you control get +2/-1 until end
//	 of turn. Activate only if enchanted land is untapped."
//
// The Aura enters with no time counters, so it is sacrificed at its
// controller's next upkeep unless a Thrull was sacrificed for it first, as
// printed. The upkeep trigger removes a counter if there is one and then
// checks the count as it resolves (CR 608.2c), sacrificing the Aura at none.
// The pump is locked to the creatures attacking as it resolves (CR 611.2c);
// a creature at 0 toughness dies as state-based actions are checked.
//
// No simplification.
func init() {
	const name = "Tourach's Gate"
	effects.Register(effects.Spec{
		OracleID:     "03e27ebd-6141-4002-b41f-0bf9d6ec2908",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(effects.YouControl()),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep(name+" — remove a time counter from this Aura; if there are none, sacrifice it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if c, ok := g.LookupCardForEffect(item.SourceCardID); ok && c.Counters[game.CounterTime] > 0 {
						if err := effects.RemoveACounterFromThis(game.CounterTime)(g, item); err != nil {
							return err
						}
					}
					c, ok := g.LookupCardForEffect(item.SourceCardID)
					if !ok || !effects.OnBattlefield(g, item.SourceCardID) || c.Counters[game.CounterTime] > 0 {
						return nil
					}
					return effects.SacrificePermanent{Target: item.SourceCardID}.Apply(ctx)
				}),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "Sacrifice a Thrull: Put three time counters on this Aura.",
				Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
				Cost:    effects.SacrificeN(1, "a Thrull", effects.HasSubtype("Thrull")),
				Effect: func(g *game.Game, item *game.StackItem) error {
					if !effects.OnBattlefield(g, item.SourceCardID) {
						return nil
					}
					return effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterTime, N: 3}.Apply(effects.NewContext(g, item))
				},
			},
			{
				Label:   "Tap enchanted land: Attacking creatures you control get +2/-1 until end of turn. Activate only if enchanted land is untapped.",
				Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
				Cost:    effects.TapEnchantedLand(),
				Condition: func(g *game.Game, _, source uuid.UUID) bool {
					return effects.OldB816EnchantedCreatureIsUntapped(g, source)
				},
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.BoostUntilEOT{
						Match:     effects.And(effects.AttackingCreature(), effects.YouControl()),
						Power:     2,
						Toughness: -1,
						Label:     name + " — attacking creatures +2/-1",
					}.Apply(effects.NewContext(g, item))
				},
			},
		},
	})
}
