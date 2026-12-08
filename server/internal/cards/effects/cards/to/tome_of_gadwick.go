package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tome of Gadwick — Artifact — Book Equipment {U} (Alchemy: Eldraine,
// Arena; S82 GAP9 S9-23, batch h037, #6479):
//
//	"Equipped creature gets +1/+0 and has ward {1}.
//	 Whenever equipped creature attacks, conjure a random card from Tome of
//	 Gadwick's spellbook into your hand.
//	 Equip {1}"
//
// The pump is PumpAttached; the granted ward is the Equipment carrying the
// ward trigger for its host (WardAttached, Winged Boots' shape). The attack
// trigger fires once per declaration of the equipped creature as an
// attacker and conjures one name drawn at random from Tome of Gadwick's
// spellbook (s82/data/spellbooks_s9_23.json, Wizards' Alchemy: Eldraine
// gallery; Q3 (a)) into its controller's hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4ea06221-47aa-4e16-8630-7b8039608436",
		Name:         "Tome of Gadwick",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.PumpAttached(1, 0),
		},
		Triggered: []game.TriggeredAbility{
			effects.WardAttached(effects.WardMana("{1}"), "Tome of Gadwick — ward {1}"),
			effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.AttachedCreatureAttacked(ev, source)
			}, "Tome of Gadwick — conjure a random card from Tome of Gadwick's spellbook into your hand",
				effects.Do(effects.ConjureRandomFromSpellbook{Book: effects.CheckSpellbook("Tome of Gadwick"), Zone: game.ZoneHand})),
		},
		Activated: []effects.ActivatedAbility{
			effects.EquipAbility("{1}"),
		},
	})
}
