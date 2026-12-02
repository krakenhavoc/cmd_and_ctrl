package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CantBeMadeToSacrifice is "Spells and abilities your opponents control
// can't cause you to sacrifice permanents." (Sigarda, Host of Herons,
// Tajuru Preserver).
func CantBeMadeToSacrifice() []game.OpponentEffectProtection {
	return []game.OpponentEffectProtection{{
		Label:     "Spells and abilities your opponents control can't cause you to sacrifice permanents.",
		Sacrifice: true,
	}}
}

// CantBeMadeToDiscardOrSacrifice is "Spells and abilities your opponents
// control can't cause you to discard cards or sacrifice permanents."
// (Tamiyo, Collector of Tales).
func CantBeMadeToDiscardOrSacrifice() []game.OpponentEffectProtection {
	return []game.OpponentEffectProtection{{
		Label:     "Spells and abilities your opponents control can't cause you to discard cards or sacrifice permanents.",
		Discard:   true,
		Sacrifice: true,
	}}
}

// TriggersCantSacrificeOrExileYourCreatureTokens is "Triggered abilities
// you control can't cause you to sacrifice or exile creature tokens you
// control." (The Master, Multiplied, #6099).
func TriggersCantSacrificeOrExileYourCreatureTokens() []game.TriggerTokenProtection {
	return []game.TriggerTokenProtection{{
		Label: "Triggered abilities you control can't cause you to sacrifice or exile creature tokens you control.",
	}}
}

// ExileableByTrigger drops from `ids` every permanent the triggered ability
// now resolving can't make its controller exile (#6099, The Master,
// Multiplied): a trigger's "exile a creature you control" picker offers
// only what it can exile. It returns ids itself when nothing is dropped.
func ExileableByTrigger(g *game.Game, ids []uuid.UUID) []uuid.UUID {
	for i, id := range ids {
		if !g.TriggerCantExileForEffect(id) {
			continue
		}
		out := append(make([]uuid.UUID, 0, len(ids)-1), ids[:i]...)
		for _, rest := range ids[i+1:] {
			if !g.TriggerCantExileForEffect(rest) {
				out = append(out, rest)
			}
		}
		return out
	}
	return ids
}
