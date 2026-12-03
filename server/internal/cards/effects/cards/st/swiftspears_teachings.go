package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Swiftspear's Teachings — Sorcery {R} (Alchemy: Tarkir, S82 GAP7
// f100, #6479):
//
//	"You get a one-time boon with "When you cast a creature spell, it gains
//	 your choice of prowess or haste."
//	 Draw a card."
//
// The boon (EmblemSpec{Boon: true}) triggers once on your next creature spell.
// As it resolves, its controller chooses prowess or haste (a keyed option
// pick that carries the spell) and the spell gains it as a spell and as the
// permanent it becomes (ThatSpellGains' grant, CR 400.7a); a spell that has
// left the stack by then gains nothing. The card draw is the sorcery's own.
//
// No simplification.
func init() {
	const label = "Swiftspear's Teachings boon — that creature spell gains your choice of prowess or haste"
	trigger := effects.On(game.EventCast, effects.YouCast(effects.Creature()), label, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		spell := ctx.Trigger().Event.CardID
		if spell == uuid.Nil {
			return nil
		}
		return effects.PickOption{
			Question: label,
			Options: []game.ChoiceOption{
				{Label: "Prowess"},
				{Label: "Haste"},
			},
			ThenKey: swiftspearsTeachingsPicked,
			Carry:   []uuid.UUID{spell},
		}.Apply(ctx)
	})
	effects.Register(effects.Spec{
		OracleID:     "c3f27547-d1bf-4fdd-bafa-66abab071d92",
		Name:         "Swiftspear's Teachings",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		OnResolve:    effects.ResolveSteps(effects.CreateEmblem{}, effects.DrawCards{N: 1}),
		Emblem: &effects.EmblemSpec{
			Label:     "Swiftspear's Teachings boon",
			Text:      "When you cast a creature spell, it gains your choice of prowess or haste.",
			Boon:      true,
			Triggered: []game.TriggeredAbility{trigger},
		},
	})
}

// swiftspearsTeachingsPicked is the choice's answer, keyed (an on-disk
// identity: never renamed, never reused).
var swiftspearsTeachingsPicked = effects.OptionPickThen("option-pick/swiftspears-teachings-keyword", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil || len(r.Carry) == 0 {
		return nil
	}
	kw := game.KeywordProwess
	if r.Index == 1 {
		kw = "haste"
	}
	ctx.Game.GrantKeywordsToSpellForEffect(ctx.Source(), r.Carry[0], []string{kw}, game.IndefiniteDuration(),
		"Swiftspear's Teachings boon — that spell gains "+kw)
	return nil
})
