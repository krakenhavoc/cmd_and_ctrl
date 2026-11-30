package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Soul Echo — Enchantment {X}{W}{W} (Mirage, S82 #5633):
//
//	"This enchantment enters with X echo counters on it.
//	 You don't lose the game for having 0 or less life.
//	 At the beginning of your upkeep, sacrifice this enchantment if there
//	 are no echo counters on it. Otherwise, target opponent may choose that
//	 for each 1 damage that would be dealt to you until your next upkeep,
//	 you remove an echo counter from this enchantment instead."
//
// The counters ride the cast (EntersWithCountersFromCast). The second line
// is Phyrexian Unlife's "can't lose" gate narrowed to CR 704.5a. The
// upkeep trigger targets an opponent; at resolution it sacrifices Soul
// Echo when it has no echo counters, and otherwise asks that opponent. A
// yes makes a CR 614.1a replacement lasting until your next upkeep
// (game.ModDamageRemovesCounters): each 1 damage that would be dealt to
// you removes an echo counter from this object instead, as long as
// counters are left; the rest is dealt. It is not prevention, so damage
// that can't be prevented is replaced too. When damage from several
// sources would be dealt to you at once and the counters can't cover it
// all, you choose which damage they replace (the divide_shield prompt).
// A Soul Echo that has left the battlefield has no counters, so nothing
// is replaced.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                   "8bc5546e-554f-430d-80b1-99578b5ea188",
		Name:                       "Soul Echo",
		Completeness:               effects.CompletenessFull,
		XMatters:                   true,
		EntersWithCountersFromCast: []game.EntryCountersFromCast{effects.XCounters(soulEchoCounter)},
		GameEndGates:               []game.GameEndGate{{Scope: game.GateYou, CantLose: true, Causes: []game.LossCause{game.LossLife}}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.AtYourUpkeep("Soul Echo — sacrifice it with no echo counters; otherwise target opponent may have damage to you remove echo counters instead", soulEchoUpkeep),
				effects.TargetPlayer("target opponent", effects.Opponent()),
			),
		},
	})
}

const soulEchoCounter = "echo"

func soulEchoUpkeep(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	src, ok := ctx.SourcePermanent()
	if !ok || src.Left || ctx.IsNewSourceObject(item.SourceCardID) {
		return nil
	}
	if src.Counters[soulEchoCounter] <= 0 {
		return effects.SacrificeThisIfStillOnBattlefield(g, item)
	}
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetPlayer {
			continue
		}
		return effects.MayChoice{
			Player:   t.ID,
			Question: "Soul Echo — until its controller's next upkeep, have each 1 damage to them remove an echo counter instead?",
			YesLabel: "Damage removes echo counters",
			NoLabel:  "Don't",
			Then:     soulEchoAnswer,
		}.Apply(ctx)
	}
	return nil
}

// soulEchoAnswer is the opponent's answer. Keyed.
var soulEchoAnswer = effects.MayYes("confirm/soul-echo-damage-removes-counters", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
	src, ok := ctx.SourcePermanent()
	if !ok || src.Left || ctx.IsNewSourceObject(ctx.Source()) {
		return nil
	}
	ctx.Game.DamageRemovesCountersForEffect(ctx.Source(), ctx.Controller(), ctx.Controller(), ctx.Source(),
		soulEchoCounter, ctx.Game.UntilYourNextUpkeepDuration(ctx.Controller()),
		"Soul Echo — each 1 damage to you removes an echo counter instead")
	return nil
})
