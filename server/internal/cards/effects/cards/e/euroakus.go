package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Euroakus — Legendary Creature — Treefolk Wizard {4}{G}{G}, 6/6 (Unknown
// Event playtest, gap7 f045, #6479):
//
//	"When Euroakus enters, create a number of 1/1 blue Human Wizard
//	 creature tokens equal to the number of differently named lands you
//	 control.
//	 {4}{G}{U}: Draw a card for each Wizard you control. They each get
//	 +1/+1 until end of turn for each card in your hand."
//
// The tokens are counted as the trigger resolves (CR 608.2h), by name on the
// battlefield (Ancient Greenwarden's S82OldB220DifferentlyNamedLands). The
// ability counts Wizards once, draws that many, then gives each of those
// Wizards (the set locks as it resolves, CR 611.2c) +H/+H where H is the
// hand size after the draw.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e11a022c-140d-4b7f-84b0-17885f76faa6",
		Name:         "Euroakus",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Euroakus — create a number of 1/1 blue Human Wizard creature tokens equal to the number of differently named lands you control",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.CreateToken{Template: effects.TokenCard("1/1 blue Human Wizard"), N: effects.S82OldB220DifferentlyNamedLands(g, ctx.Controller())}.Apply(ctx)
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{4}{G}{U}: Draw a card for each Wizard you control. They each get +1/+1 until end of turn for each card in your hand.",
			Cost:    effects.ManaCost("{4}{G}{U}"),
			Purpose: game.Purpose{Draws: 2, Answers: game.AnswerPump}, // the Wizards get +1/+1 per card in hand
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				wizards := effects.And(effects.Creature(), effects.YouControl(), effects.HasSubtype("Wizard"))
				n := effects.CountYouControl(ctx, wizards)
				if err := (effects.DrawCards{N: n}).Apply(ctx); err != nil {
					return err
				}
				p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
				if p == nil || p.Hand.Size() == 0 || n == 0 {
					return nil
				}
				h := p.Hand.Size()
				return effects.BoostUntilEOT{Match: wizards, Power: h, Toughness: h, Label: "Euroakus — +1/+1 for each card in your hand"}.Apply(ctx)
			},
		}},
	})
}
