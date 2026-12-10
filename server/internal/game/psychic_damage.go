package game

import "github.com/google/uuid"

// psychic_damage.go — S82 seam S10-20 (#6479), The Countering Runner:
//
//	"The Countering Runner deals 2 psychic damage to that player. (Psychic
//	 damage doesn't cause loss of life, but a player who's been dealt 20
//	 psychic damage loses the game.)"
//
// Psychic damage is damage (CR 120): it goes through the CR 614 window like
// any other (prevention, redirection, doubling see it), is dealt, and fires
// every "is dealt damage" reader. What it does to a player is the card's: no
// loss of life, and a running total, Player.PsychicDamage, that loses the game
// at 20 among the state-based player losses (sbaLossCauseLocked). That loss
// is the card's own text saying the player loses, so it is LossEffect and a
// "can't lose the game" effect stops it (CR 104.3e). The instruction carries
// it as a damage mark (DamageMarks.Psychic), as "can't be prevented" rides.
// The seat's view shows the total as psychic_damage.

// PsychicDamageLethal is the psychic damage that loses the game.
const PsychicDamageLethal = 20

// DealPsychicDamageToPlayerForEffect is "<source> deals N psychic damage to
// <player>".
//
// Caller must hold g.mu in write mode (resolution frame).
func (g *Game) DealPsychicDamageToPlayerForEffect(source, player uuid.UUID, amount int) error {
	return g.dealDamageToPlayerLocked(source, nil, player, amount, DamageMarks{Psychic: true})
}

// SpellWouldCounterASpell reports whether the spell c, announced with
// `targets`, would counter a spell: its text counters something
// (OracleFacts.CountersSpells) and a target is a spell on the stack. A modal
// spell whose counter mode is not chosen targets no spell, and a counter
// aimed at an ability counters no spell. With no card database installed
// nothing is known, which errs weaker.
//
// Caller must hold g.mu.
func (g *Game) SpellWouldCounterASpell(c Card, targets []TargetRef) bool {
	f, ok := CardOracleFacts(c)
	if !ok || !f.CountersSpells {
		return false
	}
	for _, t := range targets {
		if g.isSpellOnStackLocked(t.ID) {
			return true
		}
	}
	return false
}
