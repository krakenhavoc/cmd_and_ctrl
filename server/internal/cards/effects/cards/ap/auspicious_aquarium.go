package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Auspicious Aquarium — {5} Artifact (Pro Tour / Fall 2026 promo, #6479):
//
//	"Each creature you control that's a Clamfolk, Crab, Crocodile, Fish,
//	 Homarid, Jellyfish, Kraken, Leviathan, Lobster, Merfolk, Nautilus, Octopus,
//	 Otter, Oyster, Seal, Serpent, Shark, Shrimp, Sponge, Squid, Starfish,
//	 Trilobite, Turtle, Walrus, or Whale gets +2/+2.
//	 At the beginning of your upkeep, if you control twelve different creatures
//	 from the above list and don't control a Brushwagg, you win the game."
//
// "Twelve different creatures from the above list" counts the different
// creature types of the list among the creatures you control (a creature with
// two listed types adds both; two Crabs add one), read through the layered view
// so a changeling counts for every type. The upkeep ability has an intervening
// "if" (CR 603.4): it is checked as the step begins and again as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dc1c7a16-be3c-43eb-afea-dbcafbbd56e1",
		Name:         "Auspicious Aquarium",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{effects.B16Anthem(func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target.Controller == source.Controller && target.IsCreature() && AquariumListed(target, source)
		}, 2, 2)},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Actor == source.Controller && AquariumWins(g, source.Controller, source)
			}, "Auspicious Aquarium — if you control twelve different listed creatures and no Brushwagg, you win the game",
				func(g *game.Game, item *game.StackItem) error {
					src, ok := g.LookupCardForEffect(item.SourceCardID)
					if !ok || !AquariumWins(g, item.Controller, &src) {
						return nil
					}
					return effects.WinTheGame{Player: item.Controller}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// AquariumTypes is the creature types Auspicious Aquarium lists.
var AquariumTypes = []string{
	"Clamfolk", "Crab", "Crocodile", "Fish", "Homarid", "Jellyfish", "Kraken", "Leviathan", "Lobster",
	"Merfolk", "Nautilus", "Octopus", "Otter", "Oyster", "Seal", "Serpent", "Shark", "Shrimp", "Sponge",
	"Squid", "Starfish", "Trilobite", "Turtle", "Walrus", "Whale",
}

// AquariumListed reports whether the card has any listed creature type, each
// word read through the Aquarium's own text (CR 612.2).
func AquariumListed(c, source *game.Card) bool {
	for _, t := range AquariumTypes {
		if c.HasSubtype(source.TextSubtype(t)) {
			return true
		}
	}
	return false
}

// AquariumWins is the intervening "if": twelve different listed types among
// the creatures `you` control and no Brushwagg.
func AquariumWins(g *game.Game, you uuid.UUID, source *game.Card) bool {
	g.RecomputeLayersIfStaleLocked()
	seen := map[string]bool{}
	brushwagg := source.TextSubtype("Brushwagg")
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller != you || !c.IsCreature() {
			continue
		}
		if c.HasSubtype(brushwagg) {
			return false
		}
		for _, t := range AquariumTypes {
			if c.HasSubtype(source.TextSubtype(t)) {
				seen[t] = true
			}
		}
	}
	return len(seen) >= 12
}
