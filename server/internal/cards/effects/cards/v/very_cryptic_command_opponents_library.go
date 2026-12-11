package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Very Cryptic Command — Instant {1}{U}{U}{U} (Unstable, the
// "draw from an opponent's library" printing, S82 seam S8-10, #6479):
//
//	"Choose two —
//	 • Draw a card from an opponent's library.
//	 • Copy target instant or sorcery spell. You may choose new targets for
//	   the copy.
//	 • Until end of turn, target creature loses all abilities and becomes a
//	   blue Frog with base power and toughness 1/1.
//	 • Create a 1/1 colorless Gnome artifact creature token."
//
// Exactly two bullets (CR 700.2). The opponent of the first is not targeted:
// the caster chooses one as it resolves (ChoosePlayer among opponents), and
// draws a card from that opponent's library (seam S8-10: the caster's own
// draw in every respect, CR 121.1, whose card is the top card of the
// opponent's library). The later bullets wait for that answer (CR 608.2c,
// the mode walk). The copy is Twincast's (CR 707.10), the Frog is Turn to
// Frog's set of layer effects, and the Gnome is the printed token.
//
// No simplification.
const veryCrypticCommandName = "Very Cryptic Command"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "5063f840-0aed-4e2d-98d8-65b39e95e3c9",
		Name:         veryCrypticCommandName,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove | game.AnswerRestrict | game.AnswerMakesBlocker},
		Modes: effects.ChooseN("Choose two", 2, 2,
			effects.ModeDoing("Draw a card from an opponent's library.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.ChoosePlayer{
						Among:    effects.Opponents,
						Question: veryCrypticCommandName + " — choose an opponent whose library you draw a card from",
						ThenKey:  veryCrypticCommandDraw,
					}.Apply(ctx)
				}),
			effects.ModeDoing("Copy target instant or sorcery spell. You may choose new targets for the copy.",
				effects.TargetInstantOrSorcerySpell("target instant or sorcery spell"),
				effects.CopyTheModesSpellOrAbility),
			effects.ModeDoing("Until end of turn, target creature loses all abilities and becomes a blue Frog with base power and toughness 1/1.",
				effects.TargetCreature("target creature"),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok || !effects.OnBattlefield(ctx.Game, t.ID) {
						return nil
					}
					return effects.UntilEndOfTurn(ctx, t.ID, nil, veryCrypticCommandName+" — loses all abilities and becomes a blue Frog with base power and toughness 1/1",
						game.SetTypesMod([]string{"Creature"}, ctx.TextSubtypes("Frog")),
						game.SetColorsMod(ctx.TextColor("U")),
						game.LoseAllAbilitiesMod(),
						game.SetBasePowerMod(1),
						game.SetBaseToughnessMod(1),
					)
				}),
			effects.ModeDoing("Create a 1/1 colorless Gnome artifact creature token.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.CreateToken{Template: effects.TokenCard("1/1 colorless Gnome artifact"), N: 1}.Apply(ctx)
				}),
		),
	})
}

// veryCrypticCommandDraw is the chosen opponent's answer: the caster draws a
// card from their library. An on-disk key.
var veryCrypticCommandDraw = effects.ChoosePlayerThen("option-pick/very-cryptic-command-draw-from-opponent", func(ctx *effects.Context, chosen uuid.UUID, _ []uuid.UUID) error {
	if chosen == uuid.Nil {
		return nil
	}
	return effects.DrawACardFromLibrary(ctx, ctx.Controller(), chosen, game.DrawThen{})
})
