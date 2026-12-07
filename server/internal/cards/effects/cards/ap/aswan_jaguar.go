package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aswan Jaguar — Summon Jaguar {1}{G}{G}, 2/2 (Astral, #6479):
//
//	"When Aswan Jaguar comes into play, choose a random creature type from
//	 those in target opponent's deck.
//	 {G}{G}, {T}: Bury target creature of the chosen type."
//
// "Comes into play" is entering the battlefield and "bury" is destroy, it
// can't be regenerated (the Oracle wording of the era). The opponent's deck is
// every card they own that began the game in their starting deck
// (game.FromStartingDeckOf, CR 103.2a), wherever it is now; its creature types
// are the creature types among those cards' subtypes, and a changeling card
// brings every creature type (CR 702.73a, in every zone). One of them is
// picked at random from the keyed pick stream (ADR 0054), so an undo replays
// the same type, and stored as the Jaguar's chosen type (NamedTribe). A deck
// with no creature type chooses nothing, and then no creature is of the
// chosen type. The bury reads the chosen type off the Jaguar, alive or as it
// last existed (OfTheChosenType).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9ab97610-76ad-4631-825e-8596dc9cfd4c",
		Name:         "Aswan Jaguar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Aswan Jaguar — choose a random creature type from those in target opponent's deck", aswanJaguarChoose),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}{G}, {T}: Bury target creature of the chosen type.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{G}{G}"), effects.TapCost()),
			Targets: effects.OfTheChosenType(effects.TargetCreature("target creature of the chosen type")),
			Effect:  effects.S82OldB842DestroyTargetCantRegenerate,
		}},
	})
}

func aswanJaguarChoose(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	opp, ok := effects.FirstLegalPlayerTarget(ctx)
	if !ok {
		return nil
	}
	types := effects.DeckCreatureTypesOf(g, opp)
	if len(types) == 0 {
		return nil
	}
	i := g.ChooseIndexAtRandomForEffect(game.RandomDraw{Player: item.Controller, Source: item.SourceCardID}, len(types))
	if i < 0 {
		return nil
	}
	g.SetNamedTribeForEffect(item.SourceCardID, types[i])
	return nil
}
