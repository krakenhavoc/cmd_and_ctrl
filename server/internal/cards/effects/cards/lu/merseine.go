package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const merseineNet = "net"

// Merseine — Enchantment — Aura {2}{U}{U} (Fallen Empires, #5637):
//
//	"Enchant creature
//	 This Aura enters with three net counters on it.
//	 Enchanted creature doesn't untap during its controller's untap step
//	 if this Aura has a net counter on it.
//	 Pay enchanted creature's mana cost: Remove a net counter from this
//	 Aura. Only the controller of the enchanted creature may activate
//	 this ability."
//
// The cost is the enchanted creature's mana cost as the ability is
// activated, {X} as 0 (CR 107.3h), and a creature with no mana cost can't
// pay it (CR 118.6) (#5458, S82, game.AbilityCost.ManaFromAttachedHost).
// The one activator is that creature's controller
// (EnchantedControllerOnly), who pays it. The untap clause is read at each
// untap step, so the creature untaps the step after the last net counter
// comes off.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b6b6e085-eef8-486d-9d66-1b7f1ee7d0dc",
		Name:         "Merseine",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Replacements: []game.ReplacementEffect{effects.OldB031SelfEntersWithCounters(merseineNet, 3)},
		UntapStepRestrictions: []game.UntapStepRestriction{{
			Label: "enchanted creature doesn't untap while Merseine has a net counter",
			Restricts: func(target *game.Card, g *game.Game, source *game.Card) bool {
				return effects.AttachedToSource(target, g, source) && source.Counters[merseineNet] > 0
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:                   "Pay enchanted creature's mana cost: Remove a net counter from this Aura. Only the controller of the enchanted creature may activate this ability.",
			Purpose:                 game.Purpose{Answers: game.AnswerValue},
			Cost:                    effects.PayEnchantedCreaturesManaCost(),
			EnchantedControllerOnly: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				return effects.AddCounter{Target: item.SourceCardID, Kind: merseineNet, N: -1}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
