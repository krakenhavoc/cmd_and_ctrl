package game

import "fmt"

// pt_lock.go — S8-32 (#6479): "That creature is 1/1 until end of turn and
// can't be anything other than 1/1 until end of turn" (Just a Li'l Guy).
//
// A 7b set alone is not the card: a later 7b set, a 7c pump, a +1/+1
// counter (7c) or a 7d switch would move the creature off 1/1 again. "Can't
// be anything other than" is a CR 101.2 "can't", which beats every effect
// that says otherwise whatever its timestamp, so the lock is applied after
// the whole of layer 7 and read before the counters are added.
//
// HOW. ModLockPT is a 7b record: its Apply sets the base power and
// toughness (the "is 1/1" half, an ordinary CR 613.4b set) and writes the
// lock onto the characteristic (Characteristic.PTLocked). Recording
// happens inside the ordinary layer-7 Apply, so a creature the record
// stops applying to (its duration ended, it left) is unlocked with no
// code of its own. foldPTLockLocked, run once after the pass, puts the
// locked numbers back over whatever 7b–7d did, and ptWithCounters reads a
// locked characteristic without its counters: the counters stay on the
// creature (CR 122.1a) and count again once the lock ends.

// ModLockPT is "is N/M and can't be anything other than N/M": layer 7b,
// reads Power and Toughness.
const ModLockPT ModKind = "lockPT" // layer 7b (SubLayer7B_Set), then folded after layer 7

// LockPTMod is ModLockPT at power/toughness.
func LockPTMod(power, toughness int) Mod {
	return Mod{Kind: ModLockPT, Power: power, Toughness: toughness}
}

// lockPTApply is the record's 7b Apply.
func lockPTApply(power, toughness int) func(*Characteristic, *Card, *Game, *Card) {
	return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
		ch.Power, ch.Toughness = power, toughness
		ch.PTLocked = true
		ch.PTLockPower, ch.PTLockToughness = power, toughness
	}
}

// lockPTModProblem refuses a lock below zero. "" when sound.
func lockPTModProblem(m Mod) string {
	if m.Kind == ModLockPT && (m.Power < 0 || m.Toughness < 0) {
		return fmt.Sprintf("a lockPT mod with a negative size %d/%d", m.Power, m.Toughness)
	}
	return ""
}

// foldPTLockLocked puts every locked permanent's power and toughness back
// to its lock after layer 7 (CR 101.2). Caller holds g.mu in write mode
// (the layer pass).
func (g *Game) foldPTLockLocked() {
	if g.Battlefield == nil {
		return
	}
	for i := range g.Battlefield.Cards {
		ch := g.Battlefield.Cards[i].effective
		if ch == nil || !ch.PTLocked {
			continue
		}
		ch.Power, ch.Toughness = ch.PTLockPower, ch.PTLockToughness
		ch.PTSwitched = false
	}
}
