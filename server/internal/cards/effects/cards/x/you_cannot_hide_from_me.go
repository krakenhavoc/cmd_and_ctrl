package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// You Cannot Hide from Me — Ongoing Scheme (Duskmourn Commander, GAP7 batch
// f217, seams S7-06 and S7-19, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 At the beginning of combat on your turn, up to one target creature gets
//	 +2/+2 and gains vigilance until end of turn. It can't be blocked this
//	 turn.
//	 At the beginning of each opponent's end step, if that player has less than
//	 half their starting life total, abandon this scheme."
//
// The combat trigger is Apocalypse Runner's grant with a pump: +2/+2 and
// vigilance until end of turn and can't be blocked this turn, on a target
// that is still legal as it resolves (CR 608.2b). The end-step trigger is an
// intervening "if" (CR 603.4): it triggers only at an opponent's end step
// while that player's life total is below half the table's starting total (a
// life of 19 at a 40-life table, compared as life*2 < starting), and is
// checked again as it resolves.
//
// No simplification.
func init() {
	const name = "You Cannot Hide from Me"
	const label = name + " — +2/+2 and vigilance until end of turn; can't be blocked this turn"
	begin := effects.AtBeginningOfYourCombat(label,
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				if err := (effects.BoostUntilEOT{Target: t.ID, Power: 2, Toughness: 2, Label: label}).Apply(ctx); err != nil {
					return err
				}
				if err := (effects.GrantKeywordUntilEOT{Target: t.ID, Keywords: []string{"vigilance"}, Label: label}).Apply(ctx); err != nil {
					return err
				}
				if err := (effects.RestrictUntilEOT{Target: t.ID, Restrictions: game.CantBeBlocked, Label: label}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		})
	begin.Targets = effects.TargetCreature("up to one target creature").WithCount(0, 1)
	begin.Purpose = effects.ForTargets(effects.CantBeBlockedUntilEOT(0, 2, 2, "vigilance"))
	effects.Register(effects.Spec{
		OracleID:     "25ae7899-38d7-4ec4-8686-77c9c078b219",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			begin,
			effects.On(game.EventBeginEndStep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Kind == game.EventBeginEndStep && g.IsOpponent(source.Controller, ev.Actor) &&
					effects.F217PlayerBelowHalfStartingLife(g, ev.Actor)
			}, name+" — abandon this scheme",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil || !effects.F217PlayerBelowHalfStartingLife(g, item.Trigger.Event.Actor) {
						return nil
					}
					effects.AbandonThisScheme(g, item)
					return nil
				}),
		},
	})
}
