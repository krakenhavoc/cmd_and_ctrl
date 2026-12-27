package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Icy Prison — Enchantment {U}{U}:
//
//	"When this enchantment enters, exile target creature.
//	 At the beginning of your upkeep, sacrifice this enchantment unless
//	 any player pays {3}.
//	 When this enchantment leaves the battlefield, return the exiled
//	 card to the battlefield under its owner's control."
//
// Fiend Hunter's two linked triggers, not Banishing Light's "until" (CR
// 607.2a): the return is a trigger of its own that uses the stack, and one
// that leaves before its entry trigger resolves finds nothing to return, so
// the target is then exiled for good (the printed ruling).
//
// ADR 0150 (#1903): the upkeep's {3} is offered to every player in
// APNAP order from the active player, so the Prison's controller,
// whose upkeep it is, is asked first (AnyPlayerPays). If nobody pays
// the Prison is sacrificed, which returns the card. The offer holds
// the upkeep until it is answered. Unlike the rest of the family the
// payment keeps the controller's permanent, so the offer says so
// (HelpsController) and a bot controller pays it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d4e2cc1a-4212-4284-9ebe-d3c40931de50",
		Name:         "Icy Prison",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			{
				Watches:   []game.EventKind{game.EventETB},
				AppliesTo: effects.Self,
				Targets:   effects.TargetCreature("target creature"),
				Key:       icyPrisonExileLabel,
				Effect:    effects.ExileLinkedTargetsEffect,
			},
			effects.On(game.EventLTB, effects.Self, "Icy Prison — return the exiled card", effects.B41ReturnCardsExiledWithToTheBattlefield(icyPrisonExileLabel)),
			effects.AtYourUpkeep("Icy Prison — sacrifice it unless any player pays {3}",
				func(g *game.Game, item *game.StackItem) error {
					return effects.AnyPlayerPays{
						Cost:            "{3}",
						Question:        "Icy Prison — pay {3} to keep it on the battlefield?",
						HelpsController: true,
						Then:            icyPrisonSacrificed,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// icyPrisonExileLabel is the entry trigger's key, which is what the leave
// trigger reads the linked exile by.
const icyPrisonExileLabel = "Icy Prison — exile target creature"

// icyPrisonSacrificed is "if no one does", keyed (#4264).
var icyPrisonSacrificed = effects.AnyPlayerConsequences("any-player/icy-prison-sacrifice",
	nil,
	func(ctx *effects.Context, _ game.AnyPlayerAnswer) error { return effects.SacrificeThisIfStillHere(ctx) },
	nil)
