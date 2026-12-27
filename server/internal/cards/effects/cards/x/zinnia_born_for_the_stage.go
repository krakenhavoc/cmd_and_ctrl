package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Zinnia, Born for the Stage — Legendary Creature — Bird Bard {2}{U}{W}{R},
// 2/4 (Unknown Event playtest, gap7 f046, #6479):
//
//	"Flying, haste
//	 Whenever Zinnia attacks, exile up to one other target creature, then
//	 return it to the battlefield under its owner's control.
//	 At the beginning of each opponent's combat, you may have them gain
//	 control of Zinnia until end of turn. If you do, untap Zinnia and goad
//	 them."
//
// The attack trigger is the plain blink with an "up to one other" target
// (CR 608.2b: one that left gets nothing). The second ability is a "may",
// asked as it resolves: the opponent whose combat it is gains control of
// Zinnia until end of turn (layer 2, CR 611.2b), then Zinnia untaps and is
// goaded by the player who gave it (CR 701.15a), so it must attack and must
// attack a player other than its giver if able. "Goad them" can only mean
// Zinnia, the one goadable object in the sentence; the goad is Zinnia's
// controller's at the time, ending as that player's next turn begins.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "12466124-4d3c-4aad-bb28-a14ad2474195",
		Name:            "Zinnia, Born for the Stage",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverThisAttacks("Zinnia, Born for the Stage — exile up to one other target creature, then return it to the battlefield under its owner's control",
				effects.FlickerFirstLegalTargetUnderOwner),
				effects.Another(effects.TargetCreature("up to one other target creature")).WithCount(0, 1)),
			effects.On(game.EventStepBegan, effects.AllOf(effects.StepBegan(game.StepBeginCombat, false),
				func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					return effects.ActorIsAnOpponent(ev, source, g)
				}),
				"Zinnia, Born for the Stage — you may have the opponent gain control of Zinnia until end of turn; if you do, untap Zinnia and goad it",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil || !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) ||
						!effects.VoterStillIn(g, item.Trigger.Event.Actor) {
						return nil
					}
					return effects.MayChoice{
						Question: "Zinnia, Born for the Stage — have the opponent gain control of Zinnia until end of turn?",
						YesLabel: "Give Zinnia",
						NoLabel:  "Keep Zinnia",
						Then:     zinniaGive,
						Carry:    []uuid.UUID{item.Trigger.Event.Actor},
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// zinniaGive is the "you may" answer. An on-disk key: never renamed, never
// reused.
var zinniaGive = effects.MayYes("confirm/zinnia-born-for-the-stage-give", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	if len(r.Carry) == 0 || !effects.OnBattlefield(ctx.Game, ctx.Source()) || !effects.VoterStillIn(ctx.Game, r.Carry[0]) {
		return nil
	}
	giver := ctx.Controller()
	if err := (effects.GainControl{Target: ctx.Source(), Controller: r.Carry[0], Duration: effects.DurationUntilEndOfTurn(ctx),
		Label: "Zinnia, Born for the Stage — the opponent gains control of it until end of turn"}).Apply(ctx); err != nil {
		return err
	}
	if err := (effects.UntapTarget{Target: ctx.Source()}).Apply(ctx); err != nil {
		return err
	}
	ctx.Game.GoadForEffect(ctx.Source(), giver)
	return nil
})
