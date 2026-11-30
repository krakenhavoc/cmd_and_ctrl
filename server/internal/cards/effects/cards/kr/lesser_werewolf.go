package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lesser Werewolf — Creature — Werewolf {3}{B}, 2/4 (Legends, S82 OLD batch 873, #5639):
//
//	"{B}: If this creature's power is 1 or more, it gets -1/-0 until end of turn
//	 and put a -0/-1 counter on target creature blocking or blocked by this
//	 creature. Activate only during the declare blockers step."
//
// The power test is read as the ability resolves (CR 608.2c), through the layers,
// and gates both halves: a Werewolf at 0 power or less does neither. The target is
// one of the creatures in combat with it, chosen as the ability is put on the stack
// and judged again on resolution (CR 608.2b), so a partner removed from combat
// fizzles the whole ability.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5542afeb-285f-4889-9d09-46ce20d0d189",
		Name:         "Lesser Werewolf",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     "{B}: If this creature's power is 1 or more, it gets -1/-0 until end of turn and put a -0/-1 counter on target creature blocking or blocked by this creature. Activate only during the declare blockers step.",
			Cost:      effects.ManaCost("{B}"),
			Condition: effects.DuringStep(game.StepDeclareBlockers),
			Targets:   effects.BlockingOrBlockedBySource(effects.TargetCreature("target creature blocking or blocked by this creature")),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				me, ok := g.LookupCardForEffect(item.SourceCardID)
				if !ok || me.CurrentPower() < 1 {
					return nil
				}
				t, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				if err := (effects.BoostUntilEOT{Target: item.SourceCardID, Power: -1, Label: "Lesser Werewolf — -1/-0"}).Apply(ctx); err != nil {
					return err
				}
				return effects.AddCounter{Target: t, Kind: "-0/-1", N: 1}.Apply(ctx)
			},
		}},
	})
}
