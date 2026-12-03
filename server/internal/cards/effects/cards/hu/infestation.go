package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Infestation — Creature — Elemental Incarnation {3}{B}{B}, 6/5 (Year of
// Lorwyn Eclipsed, Arena Alchemy; #6479):
//
//	"Wither
//	 When this creature enters, conjure a card named Blowfly Infestation onto the
//	 battlefield. Then put a -1/-1 counter on each creature.
//	 Evoke—{1}{B}{B}, Pay 3 life"
//
// The counters follow the conjure as its continuation, so they land once the
// Blowfly Infestation has entered (it watches creatures that die with a -1/-1
// counter, and every counter this puts on a dying creature feeds it). Every
// creature, the Infestation's own and its controller's included, gets one. The
// evoke cost is a mana-and-life alternative cost with the sacrifice trigger
// (CR 702.74a); the life is paid as the spell is cast.
//
// No simplification.
func init() {
	evoke := effects.Evoke("{1}{B}{B}")
	evoke.Label = "Evoke—{1}{B}{B}, Pay 3 life"
	evoke.Life = 3
	effects.Register(effects.Spec{
		OracleID:         "deacfee3-ced5-4b85-b680-d1619ac022c8",
		Name:             "Infestation",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"wither"},
		AlternativeCosts: []game.AlternativeCost{evoke},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Infestation — conjure a card named Blowfly Infestation onto the battlefield, then put a -1/-1 counter on each creature",
				effects.Do(effects.CheckConjure("Infestation", effects.Conjure{Names: []string{"Blowfly Infestation"}, Zone: game.ZoneBattlefield, ThenTail: infestationCounters}))),
		},
	})
}

// infestationCounters puts a -1/-1 counter on each creature once the conjure is
// done. An on-disk key: never renamed, never reused.
var infestationCounters = effects.CardTail("conjure/infestation-minus-one-counters", func(ctx *effects.Context, _ game.TailOutcome) error {
	var ids []uuid.UUID
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.IsCreature() {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if err := (effects.AddCounter{Target: id, Kind: game.CounterMinusOne, N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
