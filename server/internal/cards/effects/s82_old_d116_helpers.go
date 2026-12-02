package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d116_helpers.go — shared pieces of S82 OLD gap batch d116 (#5603).

// EnchantedCreatureDamagedLosesLife is Ragged Veins' trigger: "Whenever enchanted
// creature is dealt damage, its controller loses that much life." Binding Agony's
// trigger with life loss as the effect: the controller and the amount are recorded
// as the trigger goes on the stack, so a creature that dies to the damage still
// costs its controller.
func EnchantedCreatureDamagedLosesLife(label string) game.TriggeredAbility {
	t := S82OldB811ReflectDamageToEnchantedCreaturesController(label)
	t.Effect = func(g *game.Game, item *game.StackItem) error {
		if item.Params.Player == uuid.Nil || item.Params.Amount <= 0 {
			return nil
		}
		return GainLife{Player: item.Params.Player, Amount: -item.Params.Amount}.Apply(NewContext(g, item))
	}
	return t
}

// SacrificeACreatureUnlessYouControl is "sacrifice a creature if you don't control
// a[n] <subtype>" as an upkeep trigger's whole resolution (Painwracker Oni, after
// Gutwrencher Oni's "discard a card if you don't control an Ogre"): the subtype is
// a word of the card's text (CR 612.2), and the "if" is read as the trigger
// resolves.
func SacrificeACreatureUnlessYouControl(subtype, label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if ControlsA(g.TextReaderForEffect(item).TextSubtype(subtype))(g, item.Controller) {
			return nil
		}
		g.PlayerSacrificesForEffect(item.SourceCardID, item.Controller, SacrificeSpec("a creature", Creature()), label)
		return nil
	}
}

// AnyCreatureNamedOnBattlefield is "a creature named <name> is on the battlefield":
// any player's, read through the name a card has on the battlefield (CR 201.2).
func AnyCreatureNamedOnBattlefield(g *game.Game, name string) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.IsCreature() && game.HasName(c, name) {
			return true
		}
	}
	return false
}
