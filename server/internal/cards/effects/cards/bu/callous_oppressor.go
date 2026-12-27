package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Callous Oppressor — Creature — Octopus {1}{U}{U}, 1/2 (Onslaught, #5610):
//
//	"You may choose not to untap this creature during your untap step.
//	As this creature enters, an opponent chooses a creature type.
//	{T}: Gain control of target creature that isn't of the chosen type for as
//	long as this creature remains tapped."
//
// As it enters its controller picks the opponent who chooses (asked only
// when there is more than one), and that opponent answers the as-enters
// creature-type prompt, whose answer is the Oppressor's NamedTribe (CR
// 614.12), as Null Chamber's opponent names its card. The ability's clause
// refuses a creature of that type (NotOfSourcesChosenType), at announcement
// and again on resolution (CR 608.2b); the control lasts while the
// Oppressor remains tapped (CR 611.2b), which its untap opt-out keeps.
var callousOppressorOpponentChosen game.OptionPickThen

func init() {
	callousOppressorOpponentChosen = effects.OptionPickThen("option-pick/s82-seam5-b-callous-oppressor-opponent", callousOppressorOpponentPicked)
	effects.Register(effects.Spec{
		OracleID:     "de14f6a9-1c62-42e9-b174-3e8b1080e0dc",
		Name:         "Callous Oppressor",
		Completeness: effects.CompletenessFull,
		UntapOptOuts: []game.UntapOptOut{effects.MayChooseNotToUntapSelf("Callous Oppressor — you may choose not to untap Callous Oppressor")},
		AsEnters:     callousOppressorAsEnters,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Gain control of target creature that isn't of the chosen type for as long as this creature remains tapped.",
			Cost:    effects.TapCost(),
			Targets: effects.NotOfTheChosenType(effects.TargetCreature("target creature that isn't of the chosen type")),
			Effect:  effects.GainControlOfTargetFor("Callous Oppressor — control while it remains tapped", effects.DurationWhileThisRemainsTapped),
		}},
	})
}

const callousOppressorTypeQuestion = "Callous Oppressor — choose a creature type"

// callousOppressorAsEnters asks the controller which opponent chooses, or
// asks the one opponent directly. With no opponent left, nobody chooses and
// no type is chosen.
func callousOppressorAsEnters(card *game.Card, ctx *effects.Context) error {
	g := ctx.Game
	var opponents []uuid.UUID
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated && g.IsOpponent(card.Controller, p.ID) {
			opponents = append(opponents, p.ID)
		}
	}
	switch len(opponents) {
	case 0:
		return nil
	case 1:
		g.QueueCreatureTypeChoiceForEffect(opponents[0], card.InstanceID, callousOppressorTypeQuestion)
		return nil
	}
	g.QueueChoosePlayerForEffect(game.ChoosePlayerPrompt{
		Chooser:  card.Controller,
		Among:    opponents,
		Source:   card.InstanceID,
		Question: "Callous Oppressor — choose an opponent to choose a creature type",
		ThenKey:  callousOppressorOpponentChosen,
	})
	return nil
}

func callousOppressorOpponentPicked(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil || r.Option.Player == uuid.Nil {
		return nil
	}
	ctx.Game.QueueCreatureTypeChoiceForEffect(r.Option.Player, r.Source, callousOppressorTypeQuestion)
	return nil
}
