package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wall of Dust — Creature — Wall {2}{R}, 1/4 (Legends, S82 OLD batch 875, #5639):
//
//	"Defender
//	 Whenever this creature blocks a creature, that creature can't attack during
//	 its controller's next turn."
//
// One trigger per attacker blocked (CR 509.3b, Labyrinth Minotaur's shape). The trigger stamps the attacker's object
// (CR 400.7), so one that left and came back is not marked. The restriction is a layer-6 "can't attack" pinned
// to that creature until the end of its controller's next turn (UntilEndOfItsControllersNextTurn),
// following it through a change of control.
// No simplification.
func init() {
	const label = "Wall of Dust — that creature can't attack during its controller's next turn"
	t := effects.On(game.EventBlock, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return effects.B28SelfBlocked(ev, source)
	}, label, func(g *game.Game, item *game.StackItem) error {
		attacker := item.Params.Object
		if attacker.ID == uuid.Nil || !effects.OnBattlefield(g, attacker.ID) || g.ObjectEpochForEffect(attacker.ID) != attacker.Epoch {
			return nil
		}
		d, ok := g.UntilEndOfItsControllersNextTurnDuration(attacker.ID)
		if !ok {
			return nil
		}
		return effects.ScopedEffectFor{
			Target:   attacker.ID,
			Mods:     []game.Mod{game.AddRestrictionsMod(game.CantAttack)},
			Duration: d,
			Label:    label,
		}.Apply(effects.NewContext(g, item))
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.Target, Epoch: g.ObjectEpochForEffect(ev.Target)}
		return item
	}
	effects.Register(effects.Spec{
		OracleID:        "14895574-9c87-4e80-9bc9-cc3dd22a42b8",
		Name:            "Wall of Dust",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Triggered:       []game.TriggeredAbility{t},
	})
}
