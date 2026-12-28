package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// scavenge.go — #1221: scavenge (CR 702.97).
//
// "Scavenge {5}{G}" is an ACTIVATED ABILITY that functions only from
// its owner's GRAVEYARD, and whose cost exiles the card that has it
// (CR 702.97a):
//
//	"{5}{G}, Exile this card from your graveyard: Put a number of
//	 +1/+1 counters equal to this card's power on target creature.
//	 Activate only as a sorcery."
//
// It is the first card in the catalog to pay AbilityCost.ExileSelf,
// and the reason that component exists (exile_cost.go). The order it
// forces is worth stating once: the COST moves the card to exile
// before the ability is even on the stack, and "this card's power" is
// the power it last had in the graveyard (Varolz, the Scar-Striped's
// 2013-04-15 ruling), which the payment recorded (#9535). A `*` that
// counts graveyards is another number by the time the ability resolves.

// Scavenge is "Scavenge <cost>" — CR 702.97a. `cost` is the printed
// mana component, "{5}{G}"; the exile, the graveyard zone, the target
// clause and the sorcery-speed restriction come with the keyword.
//
//	Activated: []ActivatedAbility{Scavenge("{5}{G}")},
func Scavenge(cost string) ActivatedAbility {
	return ActivatedAbility{
		Label: "Scavenge " + cost + " (" + cost + ", Exile this card from your graveyard: " +
			"Put a number of +1/+1 counters equal to this card's power on target creature. " +
			"Activate only as a sorcery.)",
		Cost:         Plus(ManaCost(cost), ExileThis()),
		Zones:        []game.ZoneKind{game.ZoneGraveyard},
		SorcerySpeed: true,
		Targets:      Beneficial(TargetCreature("target creature")),
		Effect:       scavengeCounters,
	}
}

// scavengeCounters is the ability body: read the exiled card's power,
// put that many +1/+1 counters on the target.
//
// Package-level and capture-free, like every other ability body that
// has to survive an undo's clone.
func scavengeCounters(g *game.Game, item *game.StackItem) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	// CR 107.1b: a power of 0 or less puts no counters on. Not an
	// error: "a number of counters equal to 0" is a legal instruction
	// that does nothing.
	ctx := NewContext(g, item)
	n := ctx.ExiledSourcePower()
	if n <= 0 {
		return nil
	}
	return AddCounter{
		Target: item.Targets[0].ID,
		Kind:   game.CounterPlusOne,
		N:      n,
	}.Apply(ctx)
}
