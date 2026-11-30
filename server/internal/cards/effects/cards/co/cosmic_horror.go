package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cosmic Horror — Creature — Horror {3}{B}{B}{B}, 7/7 (Legends, S82 OLD batch
// 868, #5639):
//
//	"First strike
//	 At the beginning of your upkeep, destroy this creature unless you pay
//	 {3}{B}{B}{B}. If this creature is destroyed this way, it deals 7 damage to
//	 you."
//
// Musician's "destroy this creature unless you pay" upkeep trigger. The decline
// destroys it through the keyed batch destroy (Break the Spell's), whose tail is
// told what was actually destroyed: a regeneration shield or indestructible
// leaves it on the battlefield, so no damage is dealt (CR 701.19). The damage is
// dealt by the Horror as it last existed (CR 608.2h) to the trigger's controller.
//
// No simplification.
func init() {
	const label = "Cosmic Horror — destroy it unless you pay {3}{B}{B}{B}"
	effects.Register(effects.Spec{
		OracleID:        "d73df13d-942a-4104-ac9d-de7c100c086f",
		Name:            "Cosmic Horror",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep(label, func(g *game.Game, item *game.StackItem) error {
				return effects.UpkeepPayUnless{
					Chooser:  item.Controller,
					Cost:     "{3}{B}{B}{B}",
					Question: "Cosmic Horror — pay {3}{B}{B}{B} or destroy this creature?",
					Else:     cosmicHorrorDecline,
				}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}

// cosmicHorrorDecline is the decline: destroy the Horror, and tell the tail
// whether it was. Keyed (#4264); an on-disk identity.
var cosmicHorrorDecline = effects.PayUnlessElse("pay-unless/cosmic-horror-destroy", func(ctx *effects.Context, r game.PayUnlessAnswer) error {
	if r.Source == uuid.Nil || ctx.IsNewSourceObject(r.Source) || !effects.OnBattlefield(ctx.Game, r.Source) {
		return nil
	}
	return ctx.Game.DestroyPermanentsKeyedForEffect([]uuid.UUID{r.Source}, ctx.Tail(cosmicHorrorDamage))
})

// cosmicHorrorDamage is "if this creature is destroyed this way, it deals 7
// damage to you", told the destroyed cards. An on-disk key: never renamed,
// never reused.
var cosmicHorrorDamage = effects.CardTail("card/cosmic-horror-damage", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 || ctx.Game.PlayerByIDForEffect(ctx.Controller()) == nil {
		return nil
	}
	return ctx.Game.DealDamageToPlayerForEffect(o.IDs[0], ctx.Controller(), 7)
})
