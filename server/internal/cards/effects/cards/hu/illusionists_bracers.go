package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Illusionist's Bracers — Artifact — Equipment {2}:
//
//	"Whenever an ability of equipped creature is activated, if it
//	 isn't a mana ability, copy that ability. You may choose new
//	 targets for the copy.
//	 Equip {3}"
//
// The ability-copy family (#1223) already has this exact shape:
// Rings of Brighthearth watches "whenever YOU activate an ability"
// and copies it for {2}; this watches "whenever an ability of
// EQUIPPED CREATURE is activated" and copies it for free. Both read
// game.EventActivateAbility, which only a CR 602 activation emits —
// a mana ability announces the different EventManaAbilityActivated
// kind and never reaches this trigger, which is what "if it isn't a
// mana ability" turns out to mean in practice (Rings' own comment).
//
// The activation's stack item id is read back at RESOLUTION off
// ctx.Trigger().Event.StackItemID, not captured in Build, mirroring
// ringsCopyActivatedAbility exactly — by the time this trigger
// resolves the copied ability is still on the stack underneath it
// (an open trigger stops priority from passing), so CopyAbility has
// something to copy.
//
// An ability whose cost took the creature or the Bracers off the battlefield
// isn't copied (2013-01-24 ruling, #7883): by the time it counts as activated
// the Bracers are no longer equipped to that creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1d1d78af-7982-419d-b9be-2bf4c149d97d",
		Name:         "Illusionist's Bracers",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventActivateAbility, effects.AnAbilityOfAttachedPermanentIsActivated,
				"Illusionist's Bracers — copy that ability", effects.CopyTheTriggeringAbility),
		},
		Activated: []effects.ActivatedAbility{
			effects.EquipAbility("{3}"),
		},
	})
}
