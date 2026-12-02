package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d057_helpers.go — shared rows for the Morningtide batch d057 (#5592).

// OldD057AttachToAnEnteringSubtype is "Whenever a <subtype> creature enters, you
// may attach this Equipment to it" (Diviner's Wand, Obsidian Battle-Axe): any
// creature of the type entering under any player's control, read through the
// layered view (a changeling counts). The attach happens only if the Equipment
// and the creature are both still on the battlefield as it resolves (CR 301.5c,
// 701.3b).
func OldD057AttachToAnEnteringSubtype(name, subtype string) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches: []game.EventKind{game.EventETB},
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			if ev.Kind != game.EventETB || ev.CardID == source.InstanceID {
				return false
			}
			c, ok := g.LookupCardForEffect(ev.CardID)
			return ok && c.IsCreature() && c.HasSubtype(subtype)
		},
		Key: name + " — you may attach this Equipment to the " + subtype + " that entered",
		Effect: func(g *game.Game, item *game.StackItem) error {
			return attachSourceToEntered(g, item.SourceCardID, item.Trigger.Event.CardID)
		},
		OptionalPrompt: &game.TriggerOptionalPrompt{
			Question: name + " — attach this Equipment to the " + subtype + " that entered?",
		},
	}
}

// OldD057UpToTwoSwamps is "up to two target Swamps": zero, one or two Swamps on
// the battlefield, read through the layered subtypes.
func OldD057UpToTwoSwamps() *game.TargetSpec {
	spec := BattlefieldSpec("permanent", "up to two target Swamps", Subtype("Swamp"))
	spec.Min, spec.Max = 0, 2
	return spec
}
