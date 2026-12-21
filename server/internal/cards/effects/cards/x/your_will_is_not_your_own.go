package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Your Will Is Not Your Own — Scheme (Archenemy: Nicol Bolas, GAP7 batch f222,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, gain control of target creature an
//	 opponent controls until end of turn. Untap that creature. It gets +3/+3 and
//	 gains trample and haste until end of turn."
//
// Mascot Interception's Threaten, one target chosen as the ability goes on the
// stack (CR 603.3d), each instruction in printed order; a target gone by
// resolution does nothing (CR 608.2b).
//
// No simplification.
func init() {
	const name = "Your Will Is Not Your Own"
	effects.Register(effects.Spec{
		OracleID:     "09a32aff-13fc-4699-90ca-3c9e0271beec",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.WhenYouSetThisSchemeInMotion(name+" — gain control of target creature an opponent controls until end of turn; untap it; +3/+3, trample and haste",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					target, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					if err := (effects.GainControl{Target: target, Duration: effects.DurationUntilEndOfTurn(ctx), Label: name + " — gain control until end of turn"}).Apply(ctx); err != nil {
						return err
					}
					if err := (effects.UntapTarget{Target: target}).Apply(ctx); err != nil {
						return err
					}
					if err := (effects.BoostUntilEOT{Target: target, Power: 3, Toughness: 3, Label: name + " — +3/+3"}).Apply(ctx); err != nil {
						return err
					}
					return effects.GrantKeywordUntilEOT{Target: target, Keywords: []string{"trample", "haste"},
						Label: name + " — trample and haste until end of turn"}.Apply(ctx)
				}),
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls())), effects.ForTargets(effects.ThreatensTarget(0))),
		},
	})
}
