package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Log Flume — Artifact — Attraction (Unfinity):
//
//	"Visit — Choose up to four creatures you control. Those creatures jump
//	in a log until end of turn. (Creatures in a log together can't be
//	blocked unless they're all blocked. If a spell or ability you control
//	targets one of them, it targets all of them.)"
//
// A visit ability (CR 702.159a) on the printing's own lights (ADR 0207
// §3). The creatures are chosen as it resolves, not targeted (CR 608.2d:
// "choose" without "target"), and go in one log for the visit's
// controller (game.JumpInALogForEffect, ADR 0240). The block rule and the
// target rule are the engine's (game/creatures_in_a_log.go). Owner answer
// Q37 (docs/rulings/un-readings.md) is how a spell or ability treats the
// rest of the log: an effect that can apply to many objects hits every
// creature in it, and one that can affect only one object (an Aura spell,
// attaching, gaining control, fighting) only the creature that was picked.
//
// Caveats: the rest of the log becomes a target of every spell and ability,
// but only the card bodies moved onto ADR 0240's read
// (Context.TargetAndLogMates) apply their effect to it yet; the others
// still act on the creature that was picked alone (weaker than printed,
// never stronger).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "24981a69-c5a2-4e79-877c-eccc179efa03",
		Name:         "Log Flume",
		Completeness: effects.CompletenessCaveats,
		Caveats: []string{
			"Many spells and abilities still affect only the creature you chose, not every creature in its log, although each of them becomes a target.",
		},
		Triggered: []game.TriggeredAbility{
			effects.Visit("Log Flume", logFlumeVisit),
		},
	})
}

// logFlumeVisit asks the controller for up to four of their creatures.
func logFlumeVisit(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	var cands []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == ctx.Controller() && c.IsCreature() {
			cands = append(cands, c.InstanceID)
		}
	}
	if len(cands) < 2 {
		// A log of one creature changes nothing.
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  ctx.Controller(),
		Source:   ctx.Source(),
		Question: "Choose up to four creatures you control to jump in a log until end of turn",
		Cards:    cands,
		Min:      0,
		Max:      min(4, len(cands)),
		ThenKey:  logFlumeJump,
		LiveZone: game.ZoneBattlefield,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

// logFlumeJump puts the chosen creatures in one log.
var logFlumeJump = effects.AskedPick("choose-cards/log-flume-jump-in-a-log", func(ctx *effects.Context, r game.CardsChosen) error {
	var picked []uuid.UUID
	for _, id := range r.Picked {
		if c, ok := ctx.Game.LookupCardForEffect(id); ok && c.Controller == ctx.Controller() && c.IsCreature() {
			picked = append(picked, id)
		}
	}
	ctx.Game.JumpInALogForEffect(ctx.Controller(), picked)
	return nil
})
