package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Joraga Peach — Artifact — Food {G} (Unknown Event playtest, gap7 f061,
// #6479):
//
//	"Landfall — Whenever a land you control enters, put a +1/+1 counter on
//	 this artifact.
//	 {2}, {T}, Sacrifice this artifact: You gain 1 life for each counter on
//	 this artifact. Put its +1/+1 counters onto up to one target creature.
//	 Activate only as a sorcery."
//
// Sacrificing the Peach is a cost, so both halves read the counters it last
// had from its departure record (CR 608.2h, Wickersmith's Tools' read): the
// life is one per counter of any kind, and only the +1/+1 counters move. The
// target is "up to one", chosen as the ability is put on the stack; with none
// chosen, or the creature gone by resolution, the life is still gained and
// the counters are lost (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fd110426-620f-4b75-9d0b-a5358da3ef18",
		Name:         "Joraga Peach",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Landfall("Joraga Peach — put a +1/+1 counter on this artifact",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:        "{2}, {T}, Sacrifice this artifact: You gain 1 life for each counter on this artifact. Put its +1/+1 counters onto up to one target creature. Activate only as a sorcery.",
			Cost:         effects.Plus(effects.ManaCost("{2}"), effects.TapCost(), effects.SacrificeThis()),
			SorcerySpeed: true,
			Targets:      effects.Beneficial(effects.TargetCreature("up to one target creature").WithCount(0, 1)),
			Purpose:      game.Purpose{LifeGain: 1},
			Effect: func(g *game.Game, item *game.StackItem) error {
				info, ok := g.LastKnownPermanentForEffect(item.SourceCardID)
				if !ok {
					return nil
				}
				ctx := effects.NewContext(g, item)
				total := 0
				for _, n := range info.Counters {
					total += n
				}
				if total > 0 {
					if err := (effects.GainLife{Player: ctx.Controller(), Amount: total}).Apply(ctx); err != nil {
						return err
					}
				}
				plus := info.Counters[game.CounterPlusOne]
				if plus <= 0 {
					return nil
				}
				for _, t := range ctx.LegalTargets() {
					if t.Kind == game.TargetCard {
						return effects.AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: plus}.Apply(ctx)
					}
				}
				return nil
			},
		}},
	})
}
