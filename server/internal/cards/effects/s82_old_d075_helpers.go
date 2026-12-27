package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_d075_helpers.go — shared bodies for the Dissension gap batch d075.

// DestroyTheCombatDamagedCreatureAtEndOfCombat is "Whenever this creature deals
// combat damage to a creature, destroy that creature at end of combat"
// (Stone-Tongue Basilisk, and the trigger Simic Basilisk grants): the damaged
// creature is recorded as the object it was (CR 400.7) as the trigger goes on
// the stack, and a delayed trigger at the beginning of the end of combat step
// (CR 511.2) destroys that object if it is still on the battlefield.
func DestroyTheCombatDamagedCreatureAtEndOfCombat(label string) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches:     []game.EventKind{game.EventDealDamage},
		DamageWatch: game.DamageWatch{CombatOnly: true},
		AppliesTo:   ThisDealtCombatDamageToACreature,
		Key:         label,
		Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
			item := game.NewTriggeredItem(source, label)
			item.Params.Object = DamagedCreatureRef(g, ev.Target)
			return item
		},
		Effect: ScheduleDestroyRecordedObjectAtEndOfCombat(label),
	}
}
