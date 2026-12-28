package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Doran, Besieged by Time — Legendary Creature — Treefolk Druid {1}{W}{B}{G}
// (Lorwyn Eclipsed, #4458):
//
//	"Each creature spell you cast with toughness greater than its power
//	 costs {1} less to cast.
//	 Whenever a creature you control attacks or blocks, it gets +X/+X until
//	 end of turn, where X is the difference between its power and toughness."
//
// The reduction takes off generic mana only (the ruling). A
// characteristic-defining ability works in every zone (CR 604.3), so
// Tarmogoyf's own power and toughness are the ones compared (#9405). X is counted once,
// as the trigger resolves, from the creature's power and toughness then
// (CR 608.2h if it has left: nothing to pump). A creature blocking several
// attackers triggers once (CR 509.3a).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dd35a377-0865-4b25-bd0f-aaead29a9f0e",
		Name:         "Doran, Besieged by Time",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Each creature spell you cast with toughness greater than its power costs {1} less to cast.",
				effects.YourSpell(), effects.CreatureSpell(), toughnessGreaterThanPower),
		},
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventAttack, game.EventBlock},
				func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					if ev.Kind == game.EventAttack {
						return effects.AttackDeclaredByYou(ev, source.Controller)
					}
					return ev.Kind == game.EventBlock && ev.Actor == source.Controller && ev.Amount <= 1
				},
				"Doran, Besieged by Time — that creature gets +X/+X until end of turn, X the difference between its power and toughness",
				doranPump),
		},
	})
}

// toughnessGreaterThanPower compares the spell's own power and toughness,
// characteristic-defining abilities included.
func toughnessGreaterThanPower(q game.CostQuery) bool {
	return q.Game != nil && q.Game.ToughnessAnywhereForEffect(q.Card) > q.Game.PowerAnywhereForEffect(q.Card)
}

func doranPump(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	obj := ctx.Trigger().Object
	info, ok := ctx.TriggeringPermanent()
	if obj == nil || !ok || info.Left {
		return nil
	}
	x := info.Power - info.Toughness
	if x < 0 {
		x = -x
	}
	if x == 0 {
		return nil
	}
	return effects.BoostUntilEOT{Target: obj.ID, Power: x, Toughness: x, Label: "Doran — +X/+X until end of turn"}.Apply(ctx)
}
