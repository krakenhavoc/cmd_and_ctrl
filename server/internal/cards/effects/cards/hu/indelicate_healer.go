package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Indelicate Healer — Creature — Klingon Warrior Doctor {2}{W}, 3/3 (Star
// Trek Commander, #4974):
//
//	"Whenever this creature or another Klingon or Warrior you control
//	 enters, creatures you control gain lifelink until end of turn."
//
// One trigger per entering permanent: the Healer itself, or another
// Klingon or Warrior under your control, its creature types read through
// the layers as it enters. The two type words are read through the
// Healer's own text (CR 612.2), so a text-changing effect reaches them. The lifelink grant is a layer-6 effect whose
// set is locked as the ability resolves (CR 611.2c), so a creature that
// enters afterwards does not gain it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9d18253d-a38e-48a4-80bf-aa8fe5283584",
		Name:         "Indelicate Healer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #9829: the filter as data, for the trigger-order check.
			effects.WithEntrySubtypes(effects.On(game.EventETB, indelicateHealerEntry,
				"Indelicate Healer — creatures you control gain lifelink until end of turn",
				effects.Do(effects.GrantKeywordUntilEOT{
					Match:    effects.And(effects.Creature(), effects.YouControl()),
					Keywords: []string{"lifelink"},
					Label:    "Indelicate Healer — lifelink",
				})), true, "Klingon", "Warrior"),
		},
	})
}

// indelicateHealerEntry is "this creature or another Klingon or Warrior
// you control enters".
func indelicateHealerEntry(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
	if !ok {
		return false
	}
	return c.InstanceID == source.InstanceID || c.HasSubtype(source.TextSubtype("Klingon")) || c.HasSubtype(source.TextSubtype("Warrior"))
}
