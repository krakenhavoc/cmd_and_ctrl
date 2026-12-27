package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Elenda's Hierophant — Creature — Vampire Cleric {2}{W}, 1/1 (Commander,
// #5368):
//
//	"Flying
//	 Whenever you gain life, put a +1/+1 counter on this creature.
//	 When this creature dies, create X 1/1 white Vampire creature tokens
//	 with lifelink, where X is its power."
//
// The counter trigger is Ajani's Pridemate's (once per gain event). The
// dies trigger counts the Hierophant's last-known power (CR 603.10a), so
// its counters and any pump count; a power of zero or less makes none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "cb99c675-adc5-4dad-8be8-524f5f921213",
		Name:            "Elenda's Hierophant",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.LifeGainPaying(
				effects.WheneverYouGainLife("Elenda's Hierophant — put a +1/+1 counter on it", effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
				game.LifeGainPayoff{Counters: 1}),
			elendasHierophantDiesRow(),
		},
	})
}

// elendasHierophantDiesRow is "When this creature dies, create X 1/1 white
// Vampire creature tokens with lifelink, where X is its power". X is frozen
// into the item as the trigger is put on the stack, from its last-known
// power (CR 603.10a, 608.2h), as Elenda, the Dusk Rose's row does (#8298),
// so the row declares its footprint: tokens counted off the item, which no
// other item of a batch can change (#8609). An item saved before X was
// frozen reads the power as it resolves, as the row did then.
func elendasHierophantDiesRow() game.TriggeredAbility {
	const key = "Elenda's Hierophant — create X 1/1 white Vampire creature tokens with lifelink, where X is its power"
	// #8834: a Vampire per point of its power, declared.
	t := effects.TriggerWithPurpose(effects.WhenThisDies(key, effects.Do(effects.CreateTokensForItemAmount{Template: effects.B36WhiteVampireLifelinkToken(), OrSourcePower: true})),
		game.Purpose{Fires: game.FiresSelfDies, TokensCounted: game.TokenCountSourcePower, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "lifelink"})
	t.Build = func(_ game.Event, source *game.Card, lki game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, key)
		item.Params.Amount = effects.B13LastKnownPower(g, source.InstanceID, lki)
		return item
	}
	return t
}
