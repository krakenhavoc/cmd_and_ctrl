package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Eight-and-a-Half-Tails Avatar — Vanguard (MTGO Vanguard, hand +2, life
// -3):
//
//	"{1}: Until end of turn, target permanent you control gains protection
//	 from a color chosen at random from colors it doesn't have protection
//	 from."
//
// An activated ability of a vanguard, activated from its owner's command
// zone (CR 902.7, ADR 0232). The colors are the five (CR 105.1); the ones
// the permanent already has protection from, as it is when the ability
// resolves, are left out, and the choice among the rest is on the keyed
// random stream. A permanent with protection from all five gains nothing.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "108669ed-bc2e-4147-9d74-f4ae52e35091",
		Name:         "Eight-and-a-Half-Tails Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}: Until end of turn, target permanent you control gains protection from a color chosen at random from colors it doesn't have protection from.",
			Zones:   effects.VanguardZone,
			Purpose: game.Purpose{Answers: game.AnswerProtect, Targets: game.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "protection"))},
			Cost:    effects.ManaCost("{1}"),
			Targets: effects.TargetPermanent("target permanent you control", effects.YouControl()),
			Effect:  eightAndAHalfTailsAvatarProtect,
		}},
	})
}

func eightAndAHalfTailsAvatarProtect(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	target := effects.FirstLegalBattlefieldTarget(ctx)
	if target == uuid.Nil {
		return nil
	}
	c, ok := g.LookupCardForEffect(target)
	if !ok {
		return nil
	}
	var open []string
	for _, color := range []string{"W", "U", "B", "R", "G"} {
		if !game.ProtectedFrom(g, &c, &game.Characteristic{Colors: []string{color}}) {
			open = append(open, color)
		}
	}
	if len(open) == 0 {
		return nil
	}
	token := game.ProtectionFromColor(open[g.ChooseIndexAtRandomForEffect(effects.RandomDraw(ctx), len(open))])
	return effects.GrantKeywordUntilEOT{Target: target, Keywords: []string{token}, Label: "Eight-and-a-Half-Tails Avatar — " + token}.Apply(ctx)
}
