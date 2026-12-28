package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Loyal Apprentice — Creature — Human Artificer {1}{R}, 2/1:
//
//	"Haste
//	 Lieutenant — At the beginning of combat on your turn, if you
//	 control your commander, create a 1/1 colorless Thopter artifact
//	 creature token with flying. That token gains haste until end of
//	 turn."
//
// "Lieutenant" is an ability word, so the condition is an ordinary
// intervening-if (CR 603.4): b18ControlsYourCommander is the shared
// lieutenant read (a commander you OWN and control — a stolen
// opponent's commander does not count), checked when the combat step
// begins and again when the trigger resolves. The haste is scoped to
// the one token for the one turn, Legion Warboss's shape.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7f268b15-ac92-4e98-821b-78d15d9285d9",
		Name:            "Loyal Apprentice",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventStepBegan, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
				return effects.StepBegan(game.StepBeginCombat, true)(ev, source, lki, g) &&
					effects.B18ControlsYourCommander(g, source.Controller)
			}, "Loyal Apprentice — create a 1/1 Thopter with flying that gains haste",
				loyalApprenticeThopter),
		},
	})
}

// loyalApprenticeThopter re-checks the lieutenant condition, creates
// the Thopter and gives it haste until end of turn. A doubler makes "that
// token" each token created.
func loyalApprenticeThopter(g *game.Game, item *game.StackItem) error {
	if !effects.B18ControlsYourCommander(g, item.Controller) {
		return nil
	}
	ctx := effects.NewContext(g, item)
	cursor := effects.B25LastEventSeq(g)
	if err := (effects.CreateToken{Template: effects.TokenCard("1/1 colorless Thopter artifact with flying"), N: 1}).Apply(ctx); err != nil {
		return err
	}
	for _, id := range effects.B27TokensCreatedByAfter(g, item.Controller, cursor) {
		if err := (effects.GrantKeywordUntilEOT{
			Target:   id,
			Keywords: []string{"haste"},
			Label:    "Loyal Apprentice — the Thopter gains haste",
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}
