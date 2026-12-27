package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Marchesa's Surprise Party — Conspiracy (Mystery Booster 2 playtest, #6479):
//
//	"(Start the game with this conspiracy face up in the command zone.
//	 Before the game, secretly choose one of the following. During your end
//	 step, if you meet the condition, you may reveal your choice and turn
//	 this card face down. When you do, collect the reward.)
//	 • You've cast three or more spells this turn.
//	 • An opponent lost 6 or more life this turn.
//	 • There are nine or more cards in your graveyard.
//	 Reward — Draw a card."
//
// The secret choice is the engine's Secret Mission pregame prompt
// (game.ConspiracyPregame.SecretMission): asked as the conspiracy goes into
// the command zone face up, before the hands are dealt, and kept where no
// view or event shows it. Its end-step window is a trigger at the beginning
// of its owner's end step, which every player can respond to; the condition
// is read as it resolves, so a spell cast in response counts. When the
// condition holds, its owner may reveal the choice and turn the card face
// down (game.CompleteSecretMissionForEffect), where it has no
// characteristics (CR 315.5b) and does nothing more; when they do, a
// CR 603.12 reflexive trigger draws them a card. The tallies are the
// engine's own: spells cast this turn, each opponent's life lost this turn
// (one opponent must have lost six), and the cards in your graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d6541327-14ad-4617-ae75-7dfac12a9939",
		Name:         "Marchesa's Surprise Party",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		Pregame:      &game.ConspiracyPregame{SecretMission: marchesaMissions},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginEndStep, marchesaYourEndStep,
				"Marchesa's Surprise Party — if you meet your secret mission's condition, you may reveal it and turn this card face down to draw a card",
				effects.Do(effects.Instruction(marchesaEndStep))),
		},
	})
}

// The three conditions, as printed. They are the secret choice's options
// and the word stored for the one chosen.
const (
	marchesaThreeSpells   = "You've cast three or more spells this turn."
	marchesaOpponentLost6 = "An opponent lost 6 or more life this turn."
	marchesaNineInYard    = "There are nine or more cards in your graveyard."
)

var marchesaMissions = []string{marchesaThreeSpells, marchesaOpponentLost6, marchesaNineInYard}

// marchesaYourEndStep is "during your end step" for a conspiracy whose
// secret mission is still to be completed.
func marchesaYourEndStep(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventBeginEndStep || ev.Actor != source.Controller {
		return false
	}
	_, ok := g.SecretMissionOf(source.Controller, source.InstanceID)
	return ok
}

// marchesaMissionMet reports whether `player` meets the secret mission
// condition `word` now.
func marchesaMissionMet(g *game.Game, player uuid.UUID, word string) bool {
	switch word {
	case marchesaThreeSpells:
		return g.SpellsCastThisTurn[player].Total >= 3
	case marchesaOpponentLost6:
		for _, seat := range g.Seats {
			if seat == nil || !effects.PlayerIsAnOpponent(g, player, seat.ID) || seat.Eliminated {
				continue
			}
			if g.TurnTallyFor(seat.ID).LifeLost >= 6 {
				return true
			}
		}
		return false
	case marchesaNineInYard:
		p := g.PlayerByIDForEffect(player)
		return p != nil && p.Graveyard != nil && p.Graveyard.Size() >= 9
	}
	return false
}

func marchesaEndStep(ctx *effects.Context) error {
	you, id := ctx.Controller(), ctx.Item.SourceCardID
	word, ok := ctx.Game.SecretMissionOf(you, id)
	if !ok || !marchesaMissionMet(ctx.Game, you, word) {
		return nil
	}
	return effects.MayChoice{
		Question: "Marchesa's Surprise Party — you meet your secret mission's condition. Reveal it and turn this card face down to draw a card?",
		YesLabel: "Reveal and draw",
		NoLabel:  "Keep it secret",
		Then:     marchesaReveal,
		Carry:    []uuid.UUID{id},
	}.Apply(ctx)
}

// marchesaReveal is the "yes": reveal the choice, turn the card face down,
// and, when that was done, the reward. An on-disk key: never renamed, never
// reused.
var marchesaReveal = effects.MayYes("confirm/marchesas-surprise-party-reveal", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	if len(r.Carry) == 0 || !ctx.Game.CompleteSecretMissionForEffect(ctx.Controller(), r.Carry[0]) {
		return nil
	}
	return effects.WhenYouDo("Marchesa's Surprise Party — draw a card", marchesaRewardBody).Apply(ctx)
})

// marchesaRewardBody is "Reward — Draw a card." An on-disk key: never
// renamed, never reused.
var marchesaRewardBody = game.ReflexiveBody("marchesas-surprise-party/reward-draw", effects.SimpleBody(effects.Do(effects.DrawCards{N: 1})), nil)
