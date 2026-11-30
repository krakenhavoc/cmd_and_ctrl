package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Elder Spawn — Creature — Spawn {4}{U}{U}{U}, 6/6 (Legends, S82 OLD batch
// 867, #5639):
//
//	"At the beginning of your upkeep, unless you sacrifice an Island, sacrifice
//	 this creature and it deals 6 damage to you.
//	 This creature can't be blocked by red creatures."
//
// The upkeep is Minion of Leshrac's sacrifice-or-else with an Island as the
// payment; on the decline branch the Spawn is sacrificed and, as it last
// existed (CR 608.2h), deals 6 damage to you. A Spawn that has left, or come
// back as a new object, does nothing (CR 400.7). The block rule is Basalt
// Golem's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "363b2213-4c70-4cb0-b895-81393c1082a7",
		Name:         "Elder Spawn",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedBy(effects.OnSelf(), effects.And(effects.Creature(), effects.OfColor("R")), "red creatures"),
		},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Elder Spawn — sacrifice an Island, or sacrifice it and it deals 6 damage to you", elderSpawnUpkeep),
		},
	})
}

func elderSpawnUpkeep(g *game.Game, item *game.StackItem) error {
	if !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
		return nil
	}
	pay := effects.SacrificePayment(1, "Island", "Islands", effects.QuerySubtype("Island"))
	return effects.UpkeepPayUnless{
		Chooser:  item.Controller,
		Cost:     pay.Words,
		Action:   pay.Action,
		Question: "Elder Spawn — sacrifice an Island, or sacrifice Elder Spawn and take 6 damage?",
		Else:     elderSpawnDecline,
	}.Apply(effects.NewContext(g, item))
}

// elderSpawnDecline is the decline branch: sacrifice the Spawn, which then
// deals 6 damage to you. An on-disk key: never renamed, never reused.
var elderSpawnDecline = effects.PayUnlessBranches("pay-unless/s82-old-b867-elder-spawn", nil,
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		if err := (effects.SacrificePermanent{Target: r.Source}).Apply(ctx); err != nil {
			return err
		}
		return effects.DealDamage{Source: r.Source, Target: r.Chooser, Amount: 6}.Apply(ctx)
	})
