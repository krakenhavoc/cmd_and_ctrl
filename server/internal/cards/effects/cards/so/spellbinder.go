package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spellbinder — Artifact — Equipment {3} (Darksteel, S82 OLD gap batch d067,
// #5605):
//
//	"Imprint — When this Equipment enters, you may exile an instant card from
//	 your hand.
//	 Whenever equipped creature deals combat damage to a player, you may copy the
//	 exiled card. If you do, you may cast the copy without paying its mana cost.
//	 Equip {4}"
//
// Elite Arcanist's imprint (an instant card from the hand, exiled linked to this
// object, CR 607.2a) with Isochron Scepter's copy-and-cast (CR 707.12), fired by
// Whispersteel Dagger's equipped-creature trigger. The copy is optional twice, as
// printed: the "you may copy" is the trigger's own prompt and the free cast is the
// copy's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "da50989e-4fd4-4353-afd5-9c1354330ec2",
		Name:         "Spellbinder",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Spellbinder — you may exile an instant card from your hand", effects.OldD067SpellbinderImprint),
			effects.Optional(effects.On(game.EventDealDamage, effects.Cmdr2S45EquippedCreatureDealtCombatDamageToAPlayer,
				"Spellbinder — you may copy the exiled card and cast the copy without paying its mana cost",
				effects.CopyExiledWithAndCast),
				"Spellbinder — copy the exiled card?"),
		},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{4}")},
	})
}
