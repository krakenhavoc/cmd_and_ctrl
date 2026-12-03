package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jukai Liberator — Creature — Snake Ninja {2}{G}, 3/3 (Alchemy: Neon
// Dynasty, S82 GAP7 batch f110, #6479):
//
//	"Ninjutsu {1}{G}
//	 Whenever Jukai Liberator deals combat damage to a player, choose land
//	 or nonland. Seek a permanent card of the chosen kind."
//
// The choice is open (not secret) and made as the trigger resolves; the
// seek (seek.go, seam S7-03) then takes one permanent card of that kind at
// random: a land card, or a nonland permanent card.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "59168b9e-0e33-48ce-bb97-f89242e19b67",
		Name:         "Jukai Liberator",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Activated:    []effects.ActivatedAbility{effects.Ninjutsu("{1}{G}")},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Jukai Liberator — choose land or nonland, then seek a permanent card of that kind",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.PickOption{
						Question: "Jukai Liberator — choose land or nonland",
						Options:  []game.ChoiceOption{{Label: "Land"}, {Label: "Nonland"}},
						ThenKey:  jukaiLiberatorChosen,
					}.Apply(ctx)
				}))),
		},
	})
}

var jukaiLiberatorChosen = effects.OptionPickThen("option-pick/jukai-liberator-kind", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil {
		return nil
	}
	wantLand := r.Index == 0
	return effects.Seek{N: 1, Match: func(c game.Card) bool {
		return c.IsPermanent() && c.IsLand() == wantLand
	}}.Apply(ctx)
})
