package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fluros of Myra's Marvels — Legendary Creature — Merfolk Performer
// {2}{U}{U}, 3/4 (Unfinity, S82 gap batch f049, #6479):
//
//	"As Fluros of Myra's Marvels enters, choose a number greater than 0.
//	 Whenever you cast a spell with power, toughness, or loyalty equal to the
//	 chosen number, target artifact or creature becomes an artifact creature
//	 with base power and toughness X/X until end of turn, where X is the
//	 chosen number.
//	 Partner"
//
// The number is asked as it enters and stored on the permanent
// (Game.SetChosenNumberForEffect), the way Minion of the Wastes stores the
// life it paid. The cast trigger is one trigger: its condition asks whether
// the spell on the stack has the chosen power, toughness or printed loyalty
// (a spell with no power has none to match, and the number is at least 1),
// and its target is any artifact or creature, anyone's. It animates through
// the Vehicle animation with a base X/X (layer 7b), keeping the permanent's
// types and adding artifact and creature (CR 205.1b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1862716c-02b9-4f0f-8d47-5ac8c86c32d4",
		Name:            "Fluros of Myra's Marvels",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordPartner},
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			return ctx.Game.QueueChooseNumberForEffect(game.ChooseNumber{
				Chooser:  card.Controller,
				Source:   card.InstanceID,
				Resource: game.PayResourceNone,
				Min:      1,
				NoMax:    true,
				Goal:     1,
				Unit:     game.PayAmountOther,
				Question: "Fluros of Myra's Marvels — choose a number greater than 0",
				Branch:   game.NumberBranch{Then: effects.StoreChosenNumber, Carry: []uuid.UUID{card.Controller}},
			})
		},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.On(game.EventCast, flurosCastMatchesChosenNumber,
					"Fluros of Myra's Marvels — target artifact or creature becomes an artifact creature with base power and toughness X/X until end of turn",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						x := effects.LifePaidAsEntered(ctx)
						t, ok := ctx.ClauseTarget(0)
						if !ok || t.Kind != game.TargetCard || x <= 0 || !effects.OnBattlefield(g, t.ID) {
							return nil
						}
						return effects.BecomeCreatureUntilEOT{
							Target:       t.ID,
							SetPower:     x,
							SetToughness: x,
							Label:        "Fluros of Myra's Marvels — an artifact creature with base power and toughness X/X",
						}.Apply(ctx)
					}),
				effects.TargetPermanent("target artifact or creature", effects.Or(effects.Artifact(), effects.Creature())),
			),
		},
	})
}

// flurosCastMatchesChosenNumber is "whenever you cast a spell with power,
// toughness, or loyalty equal to the chosen number": the caster is the
// source's controller and the spell on the stack has that power, toughness or
// printed loyalty.
func flurosCastMatchesChosenNumber(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventCast || ev.Actor != source.Controller || source.ChosenNumber <= 0 {
		return false
	}
	spell, ok := g.LookupCardForEffect(ev.CardID)
	if !ok {
		return false
	}
	n := source.ChosenNumber
	if spell.IsCreature() || spell.HasSubtype("Vehicle") {
		if spell.CurrentPower() == n || spell.CurrentToughness() == n {
			return true
		}
	}
	return spell.IsPlaneswalker() && game.StartingLoyaltyForEffect(spell) == n
}
