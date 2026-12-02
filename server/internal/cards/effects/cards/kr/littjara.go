package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Littjara — Plane — Kaldheim (March of the Machine Commander, S82 gap7 f002,
// #6479):
//
//	"When you planeswalk to Littjara and at the beginning of your upkeep,
//	 create a 2/2 blue Shapeshifter creature token with changeling. (It is
//	 every creature type.)
//	 Whenever chaos ensues, choose a creature type. Put a +1/+1 counter on
//	 each creature you control of that type."
//
// A plane (ADR 0216 §6), controlled by the planar controller (CR 901.6). The
// first is ONE triggered ability with two trigger conditions. The chaos
// ability (CR 311.7) asks for the creature type as it resolves (a keyed
// prompt) and then puts one counter on each creature the planar controller
// controls of that type, read then: a changeling is every type (CR
// 702.73a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0ff2bbed-e435-4108-b02a-564a75abba40",
		Name:         "Littjara",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Littjara — create a 2/2 blue Shapeshifter creature token with changeling",
				effects.Do(effects.CreateToken{Template: effects.BlueShapeshifterToken(), N: 1})),
			effects.WheneverChaosEnsues("Littjara — choose a creature type; put a +1/+1 counter on each creature you control of that type",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					effects.ChooseCreatureTypeTail(g, ctx.Controller(), ctx.Source(), "Littjara — choose a creature type", ctx.ItemTail(littjaraTypeChosen))
					return nil
				}),
		},
	})
}

// littjaraTypeChosen puts the counters once the type is named. An on-disk
// key: never renamed, never reused.
var littjaraTypeChosen = effects.CreatureTypeChosen("littjara/counters-on-chosen-type", func(ctx *effects.Context, creatureType string, _ game.TailOutcome) error {
	for _, id := range effects.CreaturesOfTypeYouControl(ctx.Game, ctx.Controller(), creatureType) {
		if err := (effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
