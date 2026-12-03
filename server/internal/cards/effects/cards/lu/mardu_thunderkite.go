package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mardu Thunderkite — Creature — Dragon {R}{W}{B}, 2/4 (Alchemy: Tarkir
// Dragonstorm, S82 GAP7 f131, #6479):
//
//	"Flying
//	 Mobilize 1
//	 When this creature enters, creatures you control perpetually gain your
//	 choice of menace, lifelink, or haste."
//
// The controller chooses one of the three keywords as the ability
// resolves, then each creature they control then (a group, so the
// Thunderkite itself is included) perpetually gains it (S7-04's
// PerpetualKeywords): the card's own, in every zone from then on.
//
// No simplification.
func init() {
	const label = "Mardu Thunderkite — creatures you control perpetually gain your choice of menace, lifelink, or haste"
	effects.Register(effects.Spec{
		OracleID:        "6dab4d5d-2a86-439c-9b2b-b27fa23144ea",
		Name:            "Mardu Thunderkite",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Mobilize("Mardu Thunderkite", 1),
			effects.WhenThisEnters(label, effects.Do(effects.Instruction(func(ctx *effects.Context) error {
				return effects.PickOption{
					Question: "Mardu Thunderkite — creatures you control perpetually gain which?",
					Options:  []game.ChoiceOption{{Label: "Menace"}, {Label: "Lifelink"}, {Label: "Haste"}},
					ThenKey:  marduThunderkiteKeyword,
				}.Apply(ctx)
			}))),
		},
	})
}

// marduThunderkiteKeyword is the keyword chosen, keyed. An on-disk key:
// never renamed, never reused.
var marduThunderkiteKeyword = effects.OptionPickThen("option-pick/gap7-f131-mardu-thunderkite-keyword", func(ctx *effects.Context, r game.OptionPicked) error {
	keywords := []string{"menace", "lifelink", "haste"}
	if r.Index < 0 || r.Index >= len(keywords) {
		return nil
	}
	for _, id := range effects.CreaturesControlledByPlayer(ctx.Game, ctx.Controller()) {
		if err := ctx.Game.GainKeywordPerpetuallyForEffect(id, keywords[r.Index]); err != nil {
			return err
		}
	}
	return nil
})
