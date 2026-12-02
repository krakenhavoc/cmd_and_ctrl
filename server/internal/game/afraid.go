package game

import "github.com/google/uuid"

// afraid.go — "a player who is afraid of you" (Creepy Crawler, S82 GAP6,
// #5465):
//
//	"(An opponent is afraid of you if a Horror, Nightmare, enchantment, or
//	 face-down creature you control entered the battlefield or attacked them
//	 this turn.)"
//
// Both halves are read off the turn's tallies, which freeze each object as
// it entered or attacked, so one that has since died, changed or changed
// hands still counts:
//
//   - entered: a permanent that entered under your control with the
//     Horror or Nightmare subtype (a changeling counts), an enchantment, or
//     a face-down permanent (a face-down permanent is a creature, CR
//     708.2a). An entry frightens every opponent.
//   - attacked them: an attacker you controlled, declared against that
//     player (not a planeswalker or battle of theirs), that was a Horror, a
//     Nightmare, an enchantment or face down as it was declared.

// AfraidOf reports whether `player` is afraid of `you`. A player is never
// afraid of themself: the reminder text speaks of an opponent.
//
// Caller must hold g.mu.
func (g *Game) AfraidOf(player, you uuid.UUID) bool {
	if player == uuid.Nil || you == uuid.Nil || player == you {
		return false
	}
	if g.EnteredWithSubtypeThisTurn(you, "Horror") > 0 ||
		g.EnteredWithSubtypeThisTurn(you, "Nightmare") > 0 ||
		g.EnteredWithCardTypeThisTurn(you, "enchantment") > 0 ||
		g.PermanentEnteredFaceDownThisTurn(you) {
		return true
	}
	for _, a := range g.TurnTally.Attacks {
		if a.Defender != player || a.Controller != you || a.Battle {
			continue
		}
		if a.Enchantment || a.FaceDown || a.AllTypes {
			return true
		}
		for _, s := range a.Subtypes {
			if s == "Horror" || s == "Nightmare" {
				return true
			}
		}
	}
	return false
}
