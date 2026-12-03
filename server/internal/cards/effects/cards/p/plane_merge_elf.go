package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Plane-Merge Elf — Creature — Elf Warrior {4}{G}, 3/3 (Mystery Booster 2 playtest, #6479):
//
//	"Landship — At the beginning of your upkeep, you may look at the top card of
//	 your library. If it's a land, you may reveal it. If you do, create a 1/1
//	 green Elf Warrior creature token.
//	 Kinfall — Whenever a creature enters the battlefield under your control, if
//	 it shares a creature type with Plane-Merge Elf, creatures you control get
//	 +1/+1 until end of turn."
//
// Two ability-word triggers. Landship is Wolf-Skull Shaman's kinship shape with
// a land in place of a shared type. Kinfall watches every creature of yours
// (itself included), judged as it enters and again as the trigger resolves
// (CR 603.4); the boost is chosen once, as it resolves (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "45f94525-84f6-462d-99da-14735f2c273c",
		Name:         "Plane-Merge Elf",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.OldF041LandshipUpkeep("Plane-Merge Elf", planeMergeElfLandship, "create a 1/1 green Elf Warrior creature token"),
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && c.IsCreature() && effects.OldF041EnteredSharesTypeWithSource(g, ev.CardID, source)
			}, "Plane-Merge Elf — kinfall: creatures you control get +1/+1 until end of turn",
				effects.Do(effects.If{
					Cond: effects.CondBoard{Name: "the creature shares a creature type with Plane-Merge Elf", Test: func(ctx *effects.Context) bool {
						src, ok := ctx.Game.LookupCardForEffect(ctx.Source())
						if !ok {
							return true
						}
						return effects.OldF041EnteredSharesTypeWithSource(ctx.Game, ctx.Trigger().Event.CardID, &src)
					}},
					Then: []effects.Applier{effects.BoostUntilEOT{
						Match: effects.And(effects.Creature(), effects.YouControl()), Power: 1, Toughness: 1,
						Label: "Plane-Merge Elf — creatures you control get +1/+1",
					}},
				})),
		},
	})
}

// planeMergeElfLandship is the consequence of the reveal. An on-disk key: never renamed, never reused.
var planeMergeElfLandship = effects.AskedPick("choose-cards/s82-old-f041-plane-merge-elf-landship", func(ctx *effects.Context, r game.CardsChosen) error {
	if ok, err := effects.KinshipReveal(ctx, r, "Plane-Merge Elf"); !ok || err != nil {
		return err
	}
	return effects.CreateToken{Template: effects.TokenCard("1/1 green Elf Warrior"), N: 1}.Apply(ctx)
})
