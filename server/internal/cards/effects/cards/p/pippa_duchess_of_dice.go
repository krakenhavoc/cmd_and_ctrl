package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pippa, Duchess of Dice — {2}{G} Legendary Creature — Human Noble 2/2
// (ulst, S82 seam S10-07, #6479, Q27 (a)):
//
//	"{2}{G}, {T}: Roll a six-sided die. It becomes a green Die creature
//	 token with power and toughness each equal to its result.
//	 {2}{U}, {T}: Reroll any die. (Activate only any time it makes sense.)"
//
// The owner's reading (Q27, docs/rulings/un-readings.md): the Die token is a
// row the card's own text defines (effects.SelfDefinedTokens), whose power
// and toughness are the roll's result as it is created, and a later reroll
// does not change a Die token already made. "Reroll any die" rerolls one die
// of a roll while the dice modify window for it is open
// (game/dice_modifiers.go, CR 706.2b), as Goblin Bookie does: any player's
// die, for {2}{U} and the {T} symbol (so not while summoning-sick, CR
// 302.6), and never while its abilities can't be activated (CR 602.5).
func init() {
	const oracle = "10d52b6f-8845-4d79-a2db-11456915a177"
	effects.DefineTokenByText(pippaDieKey, oracle)
	effects.Register(effects.Spec{
		OracleID:        oracle,
		Name:            "Pippa, Duchess of Dice",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"\"Reroll any die\" rerolls one die while that roll's result can still be changed, and a Die token keeps the size it was made with."},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{G}, {T}: Roll a six-sided die. It becomes a green Die creature token with power and toughness each equal to its result.",
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{2}{G}"), effects.TapCost()),
			Effect:  effects.Do(effects.RollDice{Sides: 6, N: 1, Then: pippaRolled}),
		}},
		DiceModifiers: []game.DiceModifier{{
			Label: "Pippa, Duchess of Dice", Reroll: true, AnyPlayer: true, Mana: "{2}{U}", TapSymbol: true, Activated: true,
		}},
	})
}

// pippaDieKey is the Die token row, defined by Pippa's own text.
const pippaDieKey = "0/0 green Die"

// pippaRolled makes the Die the size of the result. An on-disk key.
var pippaRolled = effects.CardTail("dice/pippa-duchess-of-dice-die", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	x := effects.DiceResult(o)
	tok := ctx.TextToken(effects.TokenCard(pippaDieKey))
	tok.Power, tok.Toughness = x, x
	return ctx.Game.CreateTokenForEffect(ctx.Controller(), tok, 1)
})
