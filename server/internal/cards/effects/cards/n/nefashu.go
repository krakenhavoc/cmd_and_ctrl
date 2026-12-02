package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nefashu — Creature — Zombie Mutant {4}{B}{B}, 5/3 (Scourge, S82 gap batch
// d029, #5608):
//
//	"Whenever this creature attacks, up to five target creatures each get
//	 -1/-1 until end of turn."
//
// One trigger with up to five targets (CR 115.1d); each creature that is
// still a legal target at resolution gets the -1/-1 (CR 608.2b).
//
// No simplification.
func init() {
	const label = "Nefashu — up to five target creatures each get -1/-1 until end of turn"
	trigger := effects.On(game.EventAttack, effects.Self, label, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		for _, t := range ctx.LegalTargets() {
			if t.Kind != game.TargetCard {
				continue
			}
			if err := (effects.BoostUntilEOT{Target: t.ID, Power: -1, Toughness: -1, Label: "Nefashu — -1/-1"}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
	trigger.Targets = effects.TargetCreature("up to five target creatures").WithCount(0, 5)
	effects.Register(effects.Spec{
		OracleID:     "9391f8ee-3435-400c-8a50-79a75de18a90",
		Name:         "Nefashu",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{trigger},
	})
}
