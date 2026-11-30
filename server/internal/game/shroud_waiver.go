package game

import "github.com/google/uuid"

// shroud_waiver.go — "Until end of turn, Autumn Willow can be the target
// of spells and abilities controlled by target player as though it didn't
// have shroud" (#5635). CR 702.18a: "Shroud means 'This permanent or
// player can't be the target of spells or abilities.'"
//
// It is hexproof_bypass.go's timed waiver turned on shroud and narrowed to
// one player: an ADR 0041 data record (ModWaiveShroud) whose Affected set
// is the permanent and whose Mod.Player is the one player whose spells and
// abilities may ignore the shroud. Like the hexproof waiver it is not a
// layer effect: the permanent still has shroud, so every other player's
// spells and abilities are still refused, and nothing about its
// characteristics changes. canBeTargetedBy asks it only once shroud is
// what would refuse, so both halves of targeting legality (the CR 601.2c
// announce gate and the CR 608.2b resolution re-check) read it, and a
// spell aimed under the waiver becomes illegal if the waiver has ended
// before it resolves. It waives only shroud: hexproof, protection and the
// targeting bars are judged after it as before.

// WaiveShroudForPlayerMod is the record's mod: the affected permanent can
// be the target of spells and abilities `player` controls as though it
// didn't have shroud. Register it over the permanent with
// RegisterScopedEffectForEffect.
func WaiveShroudForPlayerMod(player uuid.UUID) Mod {
	return Mod{Kind: ModWaiveShroud, Player: player}
}

// shroudWaivedLocked reports whether a record lets a spell or ability
// `by` controls target `card`, a battlefield permanent with shroud, as
// though it didn't have shroud. Nil-receiver safe: the exported
// CanBeTargetedBy asks through a nil game, which waives nothing.
//
// Caller must hold g.mu. Reads only.
func (g *Game) shroudWaivedLocked(card *Card, by uuid.UUID) bool {
	if g == nil || card == nil || by == uuid.Nil {
		return false
	}
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		for _, m := range e.Mods {
			if m.Kind != ModWaiveShroud || m.Player != by {
				continue
			}
			if affectedPredicate(e.Affected)(card, g, nil) {
				return true
			}
		}
	}
	return false
}
