package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rahilda, Wanted Cutthroat // Rahilda, Feral Outlaw — Legendary Creature —
// Human Werewolf {1}{R}, 2/2 // Legendary Creature — Werewolf 2/2 (Alchemy:
// Innistrad, S82 GAP7 f097, #6479):
//
//	Front: "First strike
//	        When Rahilda, Wanted Cutthroat deals combat damage to a player,
//	        exile a nonland card from their library at random. During any turn
//	        you attacked with a Wolf or Werewolf, you may cast that card and
//	        you may spend mana as though it were mana of any color to cast
//	        that spell.
//	        Daybound"
//	Back:  "Double strike
//	        When Rahilda, Feral Outlaw deals combat damage to a player, [the
//	        same]
//	        Nightbound"
//
// Both faces share the combat-damage body (Ballista Watcher's two rows, the
// back face under the same oracle ID with a "#1" suffix). A nonland card is
// picked at random from the damaged player's library (the keyed pick stream)
// and exiled; nothing happens when it holds none. The controller gets a
// cast-only permission over it, with mana of any color, for as long as it stays
// exiled, live only during a turn they attacked with a Wolf or a Werewolf
// (game.CondAttackedWithSubtype read off each attacker as it was declared; a
// changeling is both).
//
// No simplification.
func init() {
	const oracle = "651a726b-2a2b-4a4e-bf80-72b3c6264687"
	effects.Register(effects.Spec{
		OracleID:        oracle,
		Name:            "Rahilda, Wanted Cutthroat",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "daybound"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Rahilda, Wanted Cutthroat — exile a nonland card from their library at random; you may cast it during any turn you attacked with a Wolf or Werewolf", RahildaExileRandom),
		},
	})
	effects.Register(effects.Spec{
		OracleID:        oracle + "#1",
		Name:            "Rahilda, Feral Outlaw",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"double strike", "nightbound"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Rahilda, Feral Outlaw — exile a nonland card from their library at random; you may cast it during any turn you attacked with a Wolf or Werewolf", RahildaExileRandom),
		},
	})
}

// RahildaExileRandom is both faces' combat-damage body.
func RahildaExileRandom(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	defender := item.Trigger.Event.Target
	p := g.PlayerByIDForEffect(defender)
	if p == nil {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range p.Library.Cards {
		if !c.IsLand() {
			ids = append(ids, c.InstanceID)
		}
	}
	pick := effects.RandomPick(ctx, ids, 1)
	if len(pick) == 0 {
		return nil
	}
	// "A Wolf or Werewolf" are words of the source's text, fixed as the
	// permission is granted (CR 612.2).
	perm := effects.ExileTopWithPermission{
		CastOnly: true, AnyColor: true, WhileExiled: true,
		Condition: &game.PermissionCondition{
			Key:       game.CondAttackedWithSubtype,
			Subtype:   ctx.TextSubtype("Wolf"),
			OrSubtype: ctx.TextSubtype("Werewolf"),
		},
	}.Permission()
	perm.Player = item.Controller
	perm.Source = item.SourceCardID
	return g.ExileCardWithPermissionForEffect(pick[0], perm)
}
