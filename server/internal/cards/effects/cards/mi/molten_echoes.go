package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Molten Echoes — Enchantment {2}{R}{R}:
//
//	"As this enchantment enters, choose a creature type.
//	 Whenever a nontoken creature you control of the chosen type enters,
//	 create a token that's a copy of that creature. That token gains haste.
//	 Exile it at the beginning of the next end step."
//
// The type is chosen as the enchantment enters (CR 614.12) and kept on the
// permanent. The trigger fires for each nontoken creature of that type that
// enters under your control, judged on the entering card's layered types; the
// token is a copy of it, gains haste with no duration, and is exiled by a
// delayed trigger at the beginning of the next end step (WithTheTokens).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "26486a42-4dc6-472b-9a9b-3c3ca78cc3b5",
		Name:         "Molten Echoes",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseCreatureTypeAsEnters("Molten Echoes"),
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && source.NamedTribe != "" && !c.IsToken() && c.IsCreature() && c.HasSubtype(source.NamedTribe)
			}, "Molten Echoes — create a token that's a copy of that creature; it gains haste; exile it at the beginning of the next end step",
				moltenEchoesCopy),
		},
	})
}

func moltenEchoesCopy(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	return effects.CreateTokenCopy{
		Controller: ctx.Controller(),
		Copy:       item.Trigger.Event.CardID,
		N:          1,
		Then:       effects.WithTheTokens{Card: "Molten Echoes", Gain: []string{"haste"}, Exile: true}.Then(ctx, ctx.Controller()),
	}.Apply(ctx)
}
