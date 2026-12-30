package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// face_up_self_damage.go is #10078's Config.PriceFaceUpSelfDamage
// (judged135).
//
// Ashcloud Phoenix's "When this creature is turned face up, it deals 2
// damage to each player" reaches its controller too, and Panoptic
// Projektor makes it trigger twice. Its turn-up declared no purpose, so
// valueOfTurnFaceUp priced the flip by the 4/1 flier alone (+4.05): at
// seed 13510102 the bot flipped one Phoenix at 7 life (to 3) and a
// second at 3, and lost to its own triggers.
//
// The card now declares DamageEachPlayer inside Purpose.FaceUp, and
// Projektor DoublesTurnedFaceUpTriggers. With the switch on, the rider
// (riders.go) is what the damage does to the table: DamageToOpponent a
// point to each opponent who can lose life, LethalBonus for one it
// kills, less LifeCostValue of the bot's own share. A flip whose
// damage takes the bot's own life to 0 or less is charged LethalBonus
// whatever else it does. The trigger counts once, and once more for
// each permanent the bot controls that declares the doubler.

// faceUpSelfDamageValue is what n damage to each player, dealt by a
// turned-face-up trigger of the bot's, is worth to it. Zero with the
// switch off or no damage.
func (p *Policy) faceUpSelfDamageValue(st *state, n int) float64 {
	if !p.cfg.PriceFaceUpSelfDamage || n <= 0 {
		return 0
	}
	dmg := n * st.turnedFaceUpTriggers()
	var v float64
	for _, o := range st.opps {
		if o.Eliminated || o.CantLoseLife {
			continue
		}
		v += p.cfg.DamageToOpponent * float64(min(dmg, max(o.Life, 0)))
		if o.Life > 0 && o.Life <= dmg {
			v += p.cfg.LethalBonus
		}
	}
	if me := st.evals[st.me]; me != nil && !me.CantLoseLife {
		if me.Life <= dmg {
			return v - p.cfg.LethalBonus - st.w.LifeCostValue(me.Life, me.Life)
		}
		v -= st.w.LifeCostValue(me.Life, dmg)
	}
	return v
}

// turnedFaceUpTriggers is how many times a turned-face-up trigger of the
// bot's permanent triggers: once, and once more for each permanent it
// controls that declares DoublesTurnedFaceUpTriggers (Panoptic
// Projektor, CR 603.2d).
func (st *state) turnedFaceUpTriggers() int {
	n := 1
	for _, c := range st.bfCards() {
		if c.Controller == st.me && doublesTurnedFaceUp(c) {
			n++
		}
	}
	return n
}

func doublesTurnedFaceUp(c *protocol.CardView) bool {
	return c != nil && c.Purpose != nil && c.Purpose.DoublesTurnedFaceUpTriggers
}
