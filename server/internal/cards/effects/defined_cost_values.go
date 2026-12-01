package effects

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// defined_cost_values.go — #5458 (S82): costs whose value the text defines
// from the board (CR 107.3c; game/defined_cost_values.go).
//
//	Bargaining Table  "{X}, {T}: Draw a card. X is the number of cards in
//	                   an opponent's hand."
//	Spoils of War     "X is the number of artifact and/or creature cards
//	                   in an opponent's graveyard as you cast this spell."
//	Merseine          "Pay enchanted creature's mana cost: Remove a net
//	                   counter from this Aura. Only the controller of the
//	                   enchanted creature may activate this ability."
//	Chromatic Armor   "{X}: … X is the number of sleight counters on this
//	                   Aura." — PayOnePerCounterOnThis (Skeleton
//	                   Scavengers' component) already says it.

// XIsTheNumberOfCardsInAnOpponentsHand is Bargaining Table's X: one
// opponent's hand size, the opponent the activator's to choose.
//
//	Cost: Plus(ManaCost("{X}"), TapCost(), XIsTheNumberOfCardsInAnOpponentsHand()),
func XIsTheNumberOfCardsInAnOpponentsHand() game.AbilityCost {
	return game.AbilityCost{DefinedX: &game.DefinedX{
		Kind:  game.DefinedXOpponentHandSize,
		Label: "the number of cards in an opponent's hand",
	}}
}

// XIsAnOpponentsGraveyardCount is a spell's X defined as the number of
// cards of any of `types` in one opponent's graveyard, for Spec.DefinedX:
//
//	DefinedX: XIsAnOpponentsGraveyardCount("artifact and/or creature cards", "Artifact", "Creature"),
func XIsAnOpponentsGraveyardCount(label string, types ...string) *game.DefinedX {
	return &game.DefinedX{
		Kind:      game.DefinedXOpponentGraveyardCount,
		CardTypes: append([]string(nil), types...),
		Label:     "the number of " + label + " in an opponent's graveyard",
	}
}

// PayEnchantedCreaturesManaCost is "Pay enchanted creature's mana cost" as
// an activation cost (Merseine): the mana cost of the permanent the source
// is attached to, {X} as 0 (CR 107.3h), unpayable with no such cost (CR
// 118.6).
func PayEnchantedCreaturesManaCost() game.AbilityCost {
	return game.AbilityCost{ManaFromAttachedHost: true}
}

// checkDefinedCostValues is Register's rule for the components above: a
// DefinedX rides an {X} the activation announces and nothing else that
// claims the X; a host's mana cost is the whole mana component; a spell's
// DefinedX needs {X} in its mana cost.
func checkDefinedCostValues(spec Spec) {
	for i, ab := range spec.Activated {
		c := ab.Cost
		if c.DefinedX != nil && (c.XSlots() == 0 || c.FloorX() > 0 || c.ManaValueOfExiledWith || c.ManaPerCounter != "") {
			panic(fmt.Sprintf("effects.Register: %q ability %d defines X as an opponent's count without an {X} of its own to announce (#5458)", spec.Name, i))
		}
		checkDefinedXFromBoard(spec.Name, i, ab)
		if c.ManaFromAttachedHost && (c.Mana != "" || c.ManaValueOfExiledWith || c.ManaPerCounter != "" || c.ManaFromExiledCard) {
			panic(fmt.Sprintf("effects.Register: %q ability %d pays its host's mana cost beside another mana component (#5458)", spec.Name, i))
		}
	}
	if spec.DefinedX != nil && !spec.XMatters {
		panic(fmt.Sprintf("effects.Register: %q defines X as an opponent's count but does not read X (XMatters) (#5458)", spec.Name))
	}
}
