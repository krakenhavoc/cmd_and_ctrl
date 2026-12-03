package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Elusen, the Giving — Legendary Creature — Angel Advisor {R}{G}{W}{U},
// 4/4 (Unknown Event playtest, gap7 f045, #6479):
//
//	"Flying, vigilance, lifelink, haste
//	 At the beginning of your second main phase, the player to your left
//	 gains control of Elusen, the Giving.
//	 Whenever a player donates a permanent to another player, the
//	 donating player draws a card, gains 1 life, and creates three
//	 Treasure tokens."
//
// "The player to your left" is the next player still in the game in the
// table's turn order (PlayerToTheLeftOf); the gift has no stated duration,
// so it lasts for good (CR 611.2a). "Your second main phase" is the
// postcombat main of your own turn, so a gift passes on at its new
// controller's own turn.
//
// "Donates" is not a rules term; it is read as the card's own rules text
// reads it: a player gives a permanent they control to another player with
// their own spell or ability. The control change's event says who controlled
// the effect that did it (Event.EffectController); it is a donation when
// that is the player who lost control, and the donating player is that one,
// whatever turn it is and whoever controls Elusen. A permanent taken by an
// opponent's effect (Mind Control), one that returns because an effect ended
// and an exchange's other half (not a gift by its own controller) do not
// count. Elusen's own second-main trigger is a donation by the player who
// controlled Elusen, as printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9c47d2ab-a7df-4c3c-81d4-462d2637cbae",
		Name:            "Elusen, the Giving",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "vigilance", "lifelink", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourStep(game.StepPostcombatMain, "Elusen, the Giving — the player to your left gains control of Elusen",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					left := effects.PlayerToTheLeftOf(g, ctx.Controller())
					if left == uuid.Nil || left == ctx.Controller() || !effects.OnBattlefield(g, item.SourceCardID) {
						return nil
					}
					if ctx.IsNewSourceObject(item.SourceCardID) {
						return nil
					}
					return effects.GainControl{
						Target:     item.SourceCardID,
						Controller: left,
						Duration:   game.IndefiniteDuration(),
						Label:      "Elusen, the Giving — the player to your left gains control of it",
					}.Apply(ctx)
				}),
			effects.On(game.EventControlChanged, elusenADonationWasMade,
				"Elusen, the Giving — the donating player draws a card, gains 1 life, and creates three Treasure tokens",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					donor := item.Trigger.Event.Target
					ctx := effects.NewContext(g, item)
					if err := (effects.DrawCards{Player: donor, N: 1}).Apply(ctx); err != nil {
						return err
					}
					if err := (effects.GainLife{Player: donor, Amount: 1}).Apply(ctx); err != nil {
						return err
					}
					return effects.CreateTokenAdvanced{Spec: effects.Token(effects.TreasureToken()), Controller: donor, N: 3}.Apply(ctx)
				}),
		},
	})
}

// elusenADonationWasMade is "a player donates a permanent to another
// player": a control change in which the loser controlled the effect that
// gave the permanent away.
func elusenADonationWasMade(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Kind == game.EventControlChanged && ev.Target != uuid.Nil && ev.Actor != uuid.Nil &&
		ev.Actor != ev.Target && ev.EffectController == ev.Target
}
