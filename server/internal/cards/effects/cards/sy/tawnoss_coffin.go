package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tawnos's Coffin — Artifact {4} (Antiquities, S82 OLD b886, #5640):
//
//	"You may choose not to untap this artifact during your untap step.
//	 {3}, {T}: Exile target creature and all Auras attached to it. Note the number and kind of counters
//	 that were on that creature. When this artifact leaves the battlefield or becomes untapped, return
//	 that exiled card to the battlefield under its owner's control tapped with the noted number and
//	 kind of counters on it. If you do, return the other exiled cards to the battlefield under their
//	 owners' control attached to that permanent."
//
// The creature and its Auras leave as one event, linked to the Coffin (CR 607.2a), and the creature's
// counters are noted on the Coffin. One trigger on the Coffin's own leaving or untapping returns the
// creature tapped with those counters; only if it entered do the other cards come back, attached to it
// (Flickerform's return; an Aura that can't enchant it stays in exile, CR 303.4i). A token creature
// ceases to exist in exile, so nothing returns.
//
// No simplification.
func init() {
	const label = "Tawnos's Coffin — return the exiled card tapped with the noted counters, then its Auras"
	effects.Register(effects.Spec{
		OracleID:     "05f20087-416f-4928-a0ab-6d0d2ca2ad05",
		Name:         "Tawnos's Coffin",
		Completeness: effects.CompletenessFull,
		UntapOptOuts: []game.UntapOptOut{
			effects.MayChooseNotToUntapSelf("Tawnos's Coffin — you may choose not to untap this artifact"),
		},
		Activated: []effects.ActivatedAbility{{
			Label: "{3}, {T}: Exile target creature and all Auras attached to it. Note the number and kind of counters that were on that creature. " +
				"When this artifact leaves the battlefield or becomes untapped, return that exiled card to the battlefield under its owner's control tapped " +
				"with the noted number and kind of counters on it. If you do, return the other exiled cards to the battlefield under their owners' control attached to that permanent.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.OldB886TawnossCoffinExile,
		}},
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventLTB, game.EventUntapCard}, effects.Self, label, effects.OldB886TawnossCoffinReturn),
		},
	})
}
