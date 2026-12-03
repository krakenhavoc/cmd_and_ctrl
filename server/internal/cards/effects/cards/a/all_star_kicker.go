package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// All-Star Kicker — Creature — Orc Athlete {1}{R}, 2/2 (Mystery Booster 2
// playtest card, S82 #5465):
//
//	Assist kicker {3} (You and up to one other player can spend mana to
//	pay this kicker cost.)
//	When All-Star Kicker enters the battlefield, your team may pass the
//	ball. Then if All-Star Kicker was kicked, creatures your team controls
//	get +1/+1 and gain haste until end of turn. (To pass the ball, one of
//	the players on your team gives a permanent or card in hand to another
//	player on your team.)
//
// Assist kicker is the kicker an assist helper may help pay
// (AssistKicker, game.AdditionalCost.Assist): the caster may name another
// player as the spell is cast, and that player may pay up to the {3} of
// the kicker, never the {1}{R}.
//
// CR 102.4: "In a game that isn't a multiplayer game between teams, 'your
// team' means the same thing as 'you.'" A C2 table has no teams, so "your
// team" is the controller. Passing the ball needs another player on your
// team to give to, so there is no one to pass to and it does nothing; and
// "creatures your team controls" are the creatures you control.
//
// "Was kicked" is read off the permanent as the trigger is put on the
// stack, so it answers for the creature as it entered.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9923b095-e97a-4bc1-8755-635c5064cbc8",
		Name:            "All-Star Kicker",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordAssist},
		OptionalCosts:   []game.AdditionalCost{effects.AssistKicker("{3}")},
		Triggered: []game.TriggeredAbility{
			effects.S82OldB491WhenThisEntersCapturingKicked(
				"All-Star Kicker — your team may pass the ball; then if it was kicked, creatures your team controls get +1/+1 and gain haste until end of turn",
				allStarKickerKicked),
		},
	})
}

var allStarKickerTeamPump = effects.Do(
	effects.BoostUntilEOT{Match: effects.And(effects.Creature(), effects.YouControl()), Power: 1, Toughness: 1, Label: "All-Star Kicker — +1/+1"},
	effects.GrantKeywordUntilEOT{Match: effects.And(effects.Creature(), effects.YouControl()), Keywords: []string{"haste"}, Label: "All-Star Kicker — haste"},
)

func allStarKickerKicked(g *game.Game, item *game.StackItem) error {
	if item.Params.Amount <= 0 {
		return nil
	}
	return allStarKickerTeamPump(g, item)
}
