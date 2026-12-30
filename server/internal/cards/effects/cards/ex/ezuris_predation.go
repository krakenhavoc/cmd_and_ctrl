package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ezuri's Predation — Sorcery {5}{G}{G}{G} (EDHREC rank 1192):
//
//	"For each creature your opponents control, create a 4/4 green
//	 Phyrexian Beast creature token. Each of those tokens fights a
//	 different one of those creatures."
//
// Green's board wipe. The opponents' creatures are snapshotted at
// resolution (CR 608.2), one Beast is created per creature, and the
// N-th Beast fights the N-th creature — fight being CR 701.14, each
// deals damage equal to its power to the other, both amounts read
// before either lands (b10Fight). Lethal damage is the SBA's business
// at the next check, so a Beast that traded with a 4-power creature
// and the creature it fought die together. A creature gone by the
// time its Beast would fight it fights nothing, and the Beast stays.
//
// No simplification.
//
// Its Purpose declares what it removes (#10170): each creature an
// opponent controls takes 4 from a 4/4 Beast, an opponents-only damage
// sweep of 4, so a reader charges it the deaths it sets off (the
// opponents' Blood Artist and Syr Konrad, sweep_drains.go) as it does
// any wipe. The Beasts a 4-power creature kills back die too, and that
// declaration leaves them out: what it reads is a lower bound.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d0dd425b-fdba-41b4-b9e6-f5161610bd7e",
		Name:         "Ezuri's Predation",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 4, OpponentsOnly: true}},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			victims := effects.MatchingBattlefield(ctx, effects.And(effects.Creature(), effects.OpponentControls()))
			if len(victims) == 0 {
				return nil
			}
			ids := make([]uuid.UUID, len(victims))
			for i, v := range victims {
				ids[i] = v.InstanceID
			}
			return effects.CreateToken{
				Controller: item.Controller, Template: effects.TokenCard("4/4 green Phyrexian Beast"), N: len(victims),
				Then: effects.WithCarry(ctx.ItemTail(ezurisPredationFights), ids...),
			}.Apply(ctx)
		},
	})
}

// ezurisPredationFights is "each of those Beasts fights a different one of
// those creatures" (Carry), once the tokens have entered: a doubler's extra
// ones find no creature left. An on-disk key: never renamed, never reused.
var ezurisPredationFights = effects.CardTail("then/ezuris-predation-fights", func(ctx *effects.Context, o game.TailOutcome) error {
	for i, victim := range o.Tail.Carry {
		if i >= len(o.IDs) {
			break
		}
		if err := effects.B10Fight(ctx, o.IDs[i], victim); err != nil {
			return err
		}
	}
	return nil
})
