package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mountain Mover — Artifact — Vehicle {2}{R}, 5/3 (Heroes of the Realm
// 2020, S82 GAP10 j013, seam S10-12, ADR 0235, #6479):
//
//	"Flying, haste
//	 Whenever Mountain Mover enters or attacks, put a Mountain card from
//	 outside the game underneath it.
//	 When Mountain Mover leaves the battlefield, put all cards underneath it
//	 onto the battlefield.
//	 Crew 3"
//
// The Mountain card comes from its controller's pool outside the game: the
// deck's sideboard, or the card database for a deck that seated none (ADR
// 0198), as every "from outside the game" does. It goes underneath Mountain
// Mover (Card.Underneath, in no zone); a Mover that has left the battlefield
// before the trigger resolves is a new object (CR 400.7) and gets nothing.
// The leave trigger puts every card underneath it, wherever the card now is,
// onto the battlefield under its controller (CR 110.2a).
//
// No simplification.
func init() {
	const name = "Mountain Mover"
	effects.Register(effects.Spec{
		OracleID:        "5801dc62-dfc7-47bb-b824-7ca33021869e",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrAttacks(name+" — put a Mountain card from outside the game underneath it",
				func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					// The land type is a word of its text (CR 612.2): it rides
					// on the prompt, so the filter reads the changed word.
					g.QueueOutsidePickForEffect(game.OutsidePickPrompt{
						Player:   item.Controller,
						Source:   item.SourceCardID,
						Question: name + " — put a Mountain card from outside the game underneath it",
						Min:      1,
						Max:      1,
						Keyed:    mountainMoverTake,
						MatchArg: effects.NewContext(g, item).TextSubtype("Mountain"),
					})
					return nil
				}),
			effects.WhenThisLeaves(name+" — put all cards underneath it onto the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					return g.PutUnderneathOntoBattlefieldForEffect(item.SourceCardID, item.Controller)
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Crew 3",
			Cost:    effects.CrewCost(3),
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect:  effects.CrewEffect(name),
		}},
	})
}

// mountainMoverTake is the keyed pick of the Mountain card. An on-disk key:
// never renamed, never reused.
var mountainMoverTake = game.RegisterOutsidePick("choose-cards/mountain-mover-underneath",
	func(c game.Card, landType string) bool { return landType != "" && c.HasSubtype(landType) },
	func(g *game.Game, r game.CardsChosen) error {
		if !r.Answered || len(r.Picked) == 0 {
			return nil
		}
		if z := g.FindCardZoneForEffect(r.Source); z == nil || z.Kind != game.ZoneBattlefield {
			return nil
		}
		g.PutUnderneathFromOutsideForEffect(r.Chooser, r.Source, g.StillOutsideForEffect(r.Chooser, r.Picked))
		return nil
	})
