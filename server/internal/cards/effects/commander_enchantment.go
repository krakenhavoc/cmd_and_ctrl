package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// commander_enchantment.go is S9-04 (S82 GAP9, #6479): the Commander
// enchantment of the Taught by cycle (Un-known Event playtest cards):
//
//	"Commander enchantment (This aura enchants a commander creature, and
//	 remains attached to the creature as it moves between any face-up
//	 zones. You can cast it on a Commander in your command zone.)
//	 When you cast <this>, draw a card."
//
// The enchant clause is EnchantCommanderCreature: a commander creature on
// the battlefield (any player's, as "enchant creature" is), or a commander
// creature card in your own command zone (the reminder text's "your
// command zone"). The clause is marked TargetSpec.FollowsCommander, so the
// Aura stays attached to the commander as it moves between the face-up
// zones (game/attach_commander.go), and its "enchanted creature" statics
// apply whenever the commander is on the battlefield.

// EnchantCommanderCreature is a Commander enchantment's enchant clause.
func EnchantCommanderCreature() *game.TargetSpec {
	return &game.TargetSpec{
		Mode:  "commander_creature",
		Label: "enchant commander creature (on the battlefield, or a commander in your command zone)",
		Zones: []game.ZoneKind{game.ZoneBattlefield, game.ZoneCommand},
		CardOK: func(_ *game.Game, caster uuid.UUID, c game.Card, zone game.ZoneKind) bool {
			if !c.CommanderForEffect() || !c.IsCreature() {
				return false
			}
			if zone == game.ZoneCommand {
				return c.Owner == caster && !c.FaceDown
			}
			return zone == game.ZoneBattlefield
		},
		FollowsCommander: true,
		Min:              1, Max: 1,
	}
}

// CommanderEnchantmentSpec is one card of the Taught by cycle: the
// Commander enchantment clause, "When you cast <name>, draw a card.", and
// the card's own statics on the enchanted creature.
func CommanderEnchantmentSpec(oracleID, name string, statics ...game.StaticAbility) Spec {
	return Spec{
		OracleID:     oracleID,
		Name:         name,
		Completeness: CompletenessFull,
		Targets:      EnchantCommanderCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       statics,
		Triggered: []game.TriggeredAbility{
			WhenYouCastThisSpell(name+" — draw a card", Do(DrawCards{N: 1})),
		},
	}
}
