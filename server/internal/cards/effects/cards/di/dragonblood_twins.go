package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dragonblood Twins — Creature — Human Monk {1}{R}, 2/2 (Alchemy: Tarkir:
// Dragonstorm; S82 GAP7 batch f192, #6479):
//
//	"Double team
//	 Flurry — Whenever you cast your second spell each turn, until end of
//	 turn, this creature has base power and toughness 4/4 and gains
//	 flying."
//
// Double team is the engine keyword (S7-15, game/double_team.go). Flurry
// is an ability word (CR 207.2c) over YouCastYourSecondSpellEachTurn. The
// pump is a layer-7b base 4/4 and a layer-6 flying until end of turn on
// this creature, Eidolon of Astral Winds' pair, so a +1/+1 counter still
// counts on top (CR 613.4).
//
// No simplification.
func init() {
	const label = "Dragonblood Twins — flurry: base power and toughness 4/4 and flying until end of turn"
	effects.Register(effects.Spec{
		OracleID:        "6eefc7fe-3f9d-45d6-8538-cf2ac1cb7094",
		Name:            "Dragonblood Twins",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDoubleTeam},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.YouCastYourSecondSpellEachTurn, label, effects.Do(effects.Instruction(func(ctx *effects.Context) error {
				self := ctx.Source()
				if !effects.OnBattlefield(ctx.Game, self) {
					return nil
				}
				if err := effects.UntilEndOfTurn(ctx, self, nil, label, game.SetBasePTMods(4, 4)...); err != nil {
					return err
				}
				return effects.GrantKeywordUntilEOT{Target: self, Keywords: []string{"flying"}, Label: label}.Apply(ctx)
			}))),
		},
	})
}
