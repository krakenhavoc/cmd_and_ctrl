package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Helldozer — Creature — Zombie Giant {3}{B}{B}{B} 6/5 (Ravnica, #5600):
//
//	"{B}{B}{B}, {T}: Destroy target land. If that land was nonbasic, untap this
//	 creature."
//
// Whether the land was basic is read as the ability resolves, before it is
// destroyed (it is the land that was destroyed that counts, CR 608.2h). The
// land must really be destroyed for the "if" to be answered: a land that is
// already gone, or an illegal target, does nothing. The untap is Helldozer
// itself, and does nothing if Helldozer has left the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d0b17b41-bf8e-4ffd-9301-8db745b01112",
		Name:         "Helldozer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{B}{B}{B}, {T}: Destroy target land. If that land was nonbasic, untap this creature.",
			Cost:    effects.Plus(effects.ManaCost("{B}{B}{B}"), effects.TapCost()),
			Targets: effects.TargetPermanent("target land", effects.Land()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				land, found := g.LookupCardForEffect(id)
				if !found || !effects.OnBattlefield(g, id) {
					return nil
				}
				nonbasic := 0
				if !effects.IsBasicLand(land) {
					nonbasic = 1
				}
				// The untap is the ability's next sentence: a keyed tail after the
				// destruction, gated on what the land was as it was destroyed.
				return g.DestroyPermanentsKeyedForEffect([]uuid.UUID{id}, ctx.TailN(helldozerUntap, nonbasic))
			},
		}},
	})
}

// helldozerUntap is "if that land was nonbasic, untap this creature": N is 1
// when the destroyed land was nonbasic. Helldozer is untapped only while it is
// still on the battlefield (UntapTarget does nothing for a card that has left).
// An on-disk key: never renamed, never reused.
var helldozerUntap = effects.CardTail("then/s82-old-c022-helldozer-untap", func(ctx *effects.Context, o game.TailOutcome) error {
	if o.Tail.N == 0 {
		return nil
	}
	return effects.UntapTarget{Target: ctx.Source()}.Apply(ctx)
})
