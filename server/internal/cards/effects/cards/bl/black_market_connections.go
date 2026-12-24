package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Black Market Connections — Enchantment {2}{B}:
//
//	"At the beginning of your first main phase, choose one or more —
//	 • Sell Contraband — Create a Treasure token. You lose 1 life.
//	 • Buy Information — Draw a card. You lose 2 life.
//	 • Hire a Mercenary — Create a 3/2 colorless Shapeshifter
//	   creature token with changeling. You lose 3 life."
//
// The batch-01 first pass declared this one skipped, and named the
// two reasons exactly: "a beginning-of-main-phase trigger event (only
// upkeep and end step exist)" and "a resolution-time 'choose one or
// more' prompt for a trigger (the modal machinery is cast-time
// only)". Both are gone. `AtYourPrecombatMain` watches
// EventBeginPrecombatMain, and #764 made `TriggeredAbility.Modes` the
// same game.ModeSpec a modal spell declares — the choice is a
// mode_pick prompt to the controller as the ability goes on the
// stack (CR 603.3c), a full priority round before it resolves.
//
// "Choose one or more" is `ChooseOneOrMore`: min one, max all three,
// each chosen bullet running its own body in announce order. Taking
// all three is three life and is meant to be.
//
// "Your FIRST main phase" is the precombat main, so the trigger is
// once per turn and never fires in the postcombat main — the reason
// the constructor is AtYourPrecombatMain rather than a main-phase
// watch that would fire twice.
//
// The life is LOST, not damage: no prevention, no replacement, and
// nothing that watches for damage sees it. That matters for the card
// it is usually played beside.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d2664f28-49e1-46f8-a863-b217e961a57c",
		Name:         "Black Market Connections",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			blackMarketConnectionsTrigger(),
		},
	})
}

// blackMarketConnectionsTrigger is the first-main trigger with its
// three bullets. Each declares its own body (ModeDoing), so the
// engine dispatches the chosen ones at resolution in announce order
// and the card file writes no switch.
func blackMarketConnectionsTrigger() game.TriggeredAbility {
	t := effects.AtYourPrecombatMain("Black Market Connections — choose one or more",
		func(_ *game.Game, _ *game.StackItem) error { return nil })
	t.Modes = effects.ChooseOneOrMore(
		// Each bullet is two instructions, so the life loss waits for a
		// prompt the first one asks (CR 608.2c, #4155).
		effects.ModeSteps("Sell Contraband — Create a Treasure token. You lose 1 life.", nil,
			effects.CreateToken{Template: effects.TreasureToken(), N: 1},
			effects.GainLife{Amount: -1}),
		effects.ModeSteps("Buy Information — Draw a card. You lose 2 life.", nil,
			effects.DrawCards{N: 1},
			effects.GainLife{Amount: -2}),
		effects.ModeSteps("Hire a Mercenary — Create a 3/2 colorless Shapeshifter creature token with changeling. You lose 3 life.", nil,
			effects.CreateToken{Template: effects.TokenCard("3/2 colorless Shapeshifter with changeling"), N: 1},
			effects.GainLife{Amount: -3}),
	)
	// #7654: what choosing all three bullets does, for the bot. Its
	// controller may choose fewer and lose less.
	return effects.TriggerWithPurpose(t, game.Purpose{Fires: game.FiresYourFirstMain, Draws: 1, Tokens: 2, CreatureTokens: 1,
		CreatureTokenPower: 3, CreatureTokenToughness: 2, ControllerLosesLife: 6})
}
