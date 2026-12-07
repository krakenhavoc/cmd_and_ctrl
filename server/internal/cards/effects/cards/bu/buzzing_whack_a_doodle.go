package cardsbu

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Buzzing Whack-a-Doodle — Artifact {4} (Unfinity, S82 gap7 batch f263, #6479):
//
//	"As this artifact enters, you and an opponent each secretly choose Whack or Doodle. Then those
//	 choices are revealed. If the choices match, this artifact has that ability. Otherwise, it has
//	 Buzz.
//	 • Whack — {T}: Target player loses 2 life.
//	 • Doodle — {T}: You gain 3 life.
//	 • Buzz — {2}, {T}: Draw a card."
//
// The plan filed it under "speech or sound by a player" for the word "Buzz"; it is only an ability
// name. As it enters, its controller picks the opponent (asked only when there are several), then the
// two answers are a secret choice round: neither is shown until both are in, then they are revealed
// together and the artifact is stamped with Whack or Doodle when they match, else Buzz (CR 614.12:
// the queue runs from the as-enters hook, so nothing can act in the window, and a permanent that
// left before the reveal keeps nothing). With no opponent left the choices cannot match, so it has
// Buzz. Each ability is switched on by its stored word, so only the one it has can be activated.
//
// No simplification.
func init() {
	has := func(word string) func(g *game.Game, _, source uuid.UUID) bool {
		return func(g *game.Game, _, source uuid.UUID) bool { return g.ChosenOptionOf(source) == word }
	}
	effects.Register(effects.Spec{
		OracleID:     "de13c8ab-295c-4561-830e-b5235a164c92",
		Name:         "Buzzing Whack-a-Doodle",
		Completeness: effects.CompletenessFull,
		AsEnters:     whackADoodleAsEnters,
		Activated: []effects.ActivatedAbility{
			{
				Label:     "{T}: Target player loses 2 life.",
				Cost:      effects.TapCost(),
				Condition: has("Whack"),
				Targets:   effects.TargetPlayer("target player"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind == game.TargetPlayer {
							return effects.GainLife{Player: t.ID, Amount: -2}.Apply(ctx)
						}
					}
					return nil
				},
			},
			{
				Label:     "{T}: You gain 3 life.",
				Purpose:   game.Purpose{Answers: game.AnswerValue},
				Cost:      effects.TapCost(),
				Condition: has("Doodle"),
				Effect:    effects.Do(effects.GainLife{Amount: 3}),
			},
			{
				Label:     "{2}, {T}: Draw a card.",
				Purpose:   game.Purpose{Answers: game.AnswerValue, Draws: 1},
				Cost:      effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
				Condition: has("Buzz"),
				Effect:    effects.Do(effects.DrawCards{N: 1}),
			},
		},
	})
}

var whackADoodleWords = []string{"Whack", "Doodle"}

func whackADoodleAsEnters(card *game.Card, ctx *effects.Context) error {
	opps := effects.Opponents.Seats(ctx, card.Controller)
	switch len(opps) {
	case 0:
		ctx.Game.SetChosenOptionForEffect(card.InstanceID, card.Controller, "Buzz")
	case 1:
		return whackADoodleStartRound(ctx.Game, card.InstanceID, card.Controller, opps[0])
	default:
		options := make([]game.ChoiceOption, len(opps))
		for i, id := range opps {
			label := "Seat ?"
			if p := ctx.Game.PlayerByIDForEffect(id); p != nil {
				label = p.Name
				if label == "" {
					label = "Seat " + strconv.Itoa(p.Seat+1)
				}
			}
			options[i] = game.ChoiceOption{Label: label, Player: id}
		}
		ctx.Game.QueueOptionPickForEffect(game.OptionPickPrompt{
			Chooser:  card.Controller,
			Source:   card.InstanceID,
			Question: "Buzzing Whack-a-Doodle — choose an opponent to choose with you",
			Options:  options,
			ThenKey:  whackADoodleOpponentChosen,
			Carry:    []uuid.UUID{card.InstanceID},
		})
	}
	return nil
}

// whackADoodleOpponentChosen starts the round once the controller has picked the opponent. An
// on-disk key.
var whackADoodleOpponentChosen = game.RegisterOptionPickThen("option-pick/buzzing-whack-a-doodle-opponent",
	func(g *game.Game, r game.OptionPicked) error {
		if len(r.Carry) < 1 || r.Option == nil || !effects.OnBattlefield(g, r.Carry[0]) {
			return nil
		}
		return whackADoodleStartRound(g, r.Carry[0], r.Chooser, r.Option.Player)
	})

func whackADoodleStartRound(g *game.Game, source, controller, opponent uuid.UUID) error {
	options := make([]game.ChoiceOption, len(whackADoodleWords))
	for i, w := range whackADoodleWords {
		options[i] = game.ChoiceOption{Label: w}
	}
	const q = "Buzzing Whack-a-Doodle — secretly choose Whack or Doodle (it has the ability you both chose, else Buzz)"
	return g.StartSecretChoicesForEffect(game.SecretChoicePrompt{
		Controller: controller,
		Source:     source,
		Question:   q,
		Options:    options,
		Asks:       []game.VoteAsk{{Voter: controller}, {Voter: opponent}},
		Then:       whackADoodleRevealed,
		Carry:      []uuid.UUID{source},
	})
}

// whackADoodleRevealed stamps the artifact once both choices are revealed: the matching word, else
// Buzz. An answer missing (a voter who left) cannot match. An on-disk key.
var whackADoodleRevealed = effects.VoteResultThen("secret/buzzing-whack-a-doodle", func(ctx *effects.Context, r game.VoteResult) error {
	if len(r.Carry) < 1 {
		return nil
	}
	word := "Buzz"
	mine, ok1 := r.AnswerTo(0)
	theirs, ok2 := r.AnswerTo(1)
	if ok1 && ok2 && mine.Option == theirs.Option && mine.Option >= 0 && mine.Option < len(whackADoodleWords) {
		word = whackADoodleWords[mine.Option]
	}
	ctx.Game.SetChosenOptionForEffect(r.Carry[0], r.Controller, word)
	return nil
})
