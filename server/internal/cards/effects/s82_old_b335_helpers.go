package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CantAttackUnlessYouPayMana is "This creature can't attack unless you pay
// <mana>" (Qal Sisma Behemoth, CR 508.1h): paid by the attacking creature's
// controller whatever they attack, and bound to the permanent that prints it.
func CantAttackUnlessYouPayMana(mana, label string) game.AttackTax {
	return game.AttackTax{
		Label:      label,
		OnAttacker: true,
		AppliesTo:  SelfAttacker,
		ManaCost:   func(game.AttackTaxQuery) string { return mana },
	}
}

// CantBlockUnlessYouPayMana is "This creature can't block unless you pay
// <mana>" (CR 509.1d), the block half of the same clause.
func CantBlockUnlessYouPayMana(mana, label string) game.BlockTax {
	t := BlockTax(mana, label)
	t.AppliesTo = game.BlockedBySelf
	return t
}

// AttachThisToTheEnteringCreature is Stormrider Rig's "Whenever a creature you
// control enters, you may attach this Equipment to it": the optional trigger
// the entering creature's controller answers, then the attach (CR 301.5c,
// 701.3b) if both are still on the battlefield.
func AttachThisToTheEnteringCreature(name string) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches: []game.EventKind{game.EventETB},
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			c, ok := EnteredUnderYourControl(ev, source, g, false)
			return ok && c.IsCreature() && ev.CardID != source.InstanceID
		},
		Key:    name + " — you may attach this Equipment to the creature that entered",
		Effect: AttachThisToTheTriggeringCreature,
		OptionalPrompt: &game.TriggerOptionalPrompt{
			Question: name + " — attach this Equipment to the creature that entered?",
		},
	}
}
