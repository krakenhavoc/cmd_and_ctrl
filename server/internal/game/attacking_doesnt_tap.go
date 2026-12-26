package game

import "github.com/google/uuid"

// attacking_doesnt_tap.go — S82 seam "attack-without-tapping" (#5458):
// "attacking doesn't cause creatures you control to tap this combat if
// Johan is untapped" (Johan, Legends).
//
// THE RULES.
//
//   - CR 508.1f: "The active player taps the chosen creatures. Tapping a
//     creature when it's declared as an attacker isn't a cost; attacking
//     simply causes creatures to become tapped."
//   - CR 702.20b: "Attacking doesn't cause creatures with vigilance to
//     tap." Johan's effect does what vigilance does, for every creature its
//     controller declares, without granting the keyword: an effect that
//     reads vigilance ("creatures with vigilance get +1/+1") does not see
//     it.
//
// THE SHAPE. ModAttackingDoesntTap, a rules gate (readerRule) on a
// ScopeGame record that lasts this combat (CR 511.3,
// UntilEndOfCombatDuration): the record's Player is whose creatures it
// covers, and Objects, when set, is the one permanent that must be
// untapped as the attackers are declared (Johan himself, pinned by epoch,
// CR 400.7). attackTapsLocked is the one predicate every attack-tap
// decision reads: declaring an attacker taps it, and undoing a declaration
// untaps it, unless it has vigilance or a live record covers it.

// ModAttackingDoesntTap is "attacking doesn't cause creatures <Player>
// controls to tap this combat [if <Objects[0]> is untapped]" (Johan).
// Scope ScopeGame.
const ModAttackingDoesntTap ModKind = "attackingDoesntTap"

// AttackingDoesntTapThisCombatForEffect registers ModAttackingDoesntTap
// for `player` until the combat phase in progress ends. With a non-nil
// `whileUntapped`, the record covers attackers only while that permanent,
// the same object it is now, is untapped. Registers nothing outside a
// combat phase (there is no combat to last through, CR 611.2b), for no
// player, or for a `whileUntapped` that is not on the battlefield. Reports
// whether a record was written.
//
// Caller must hold g.mu (write).
func (g *Game) AttackingDoesntTapThisCombatForEffect(sourceID, player, whileUntapped uuid.UUID, label string) bool {
	d, ok := g.UntilEndOfCombatDuration()
	if !ok || player == uuid.Nil {
		return false
	}
	m := Mod{Kind: ModAttackingDoesntTap, Player: player}
	if whileUntapped != uuid.Nil {
		c := findBattlefieldCard(g, whileUntapped)
		if c == nil {
			return false
		}
		m.Objects = []ObjectRef{{ID: c.InstanceID, Epoch: c.ObjectEpoch}}
	}
	return g.RegisterScopedRuleEffectForEffect(sourceID, ScopeGame, player, []Mod{m}, d, label)
}

// attackingDoesntTapModProblem is registration's and restore's check: a
// player, and at most one named permanent.
func attackingDoesntTapModProblem(m Mod) string {
	switch {
	case m.Player == uuid.Nil:
		return "an attackingDoesntTap record names no player"
	case len(m.Objects) > 1 || (len(m.Objects) == 1 && m.Objects[0].ID == uuid.Nil):
		return "an attackingDoesntTap record names more than one permanent, or a nil one"
	}
	return ""
}

// attackingDoesntTapLocked reports whether a live ModAttackingDoesntTap
// record covers `c`: one naming c's controller whose untapped permanent,
// if it names one, is still that object and untapped.
//
// Caller must hold g.mu.
func (g *Game) attackingDoesntTapLocked(c *Card) bool {
	if c == nil {
		return false
	}
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if !scopedEffectHasMod(e, ModAttackingDoesntTap) || g.durationExpiredLocked(e.Duration, false) {
			continue
		}
		for _, m := range e.Mods {
			if m.Kind != ModAttackingDoesntTap || m.Player != c.Controller {
				continue
			}
			if len(m.Objects) == 1 {
				src := findBattlefieldCard(g, m.Objects[0].ID)
				if src == nil || src.ObjectEpoch != m.Objects[0].Epoch || src.Tapped {
					continue
				}
			}
			return true
		}
	}
	return false
}

// attackTapsLocked is CR 508.1f's tap as `c` is declared as an attacker:
// true unless it has vigilance (CR 702.20b) or a live
// ModAttackingDoesntTap record covers it. An undone declaration untaps
// exactly the creatures this says were tapped.
//
// Caller must hold g.mu.
func (g *Game) attackTapsLocked(c *Card) bool {
	return !HasKeyword(c, "vigilance") && !g.attackingDoesntTapLocked(c)
}

// AttackingDoesntTapForEffect is the exported reader of
// attackingDoesntTapLocked, for card files, the view and tests.
//
// Caller must hold g.mu.
func (g *Game) AttackingDoesntTapForEffect(c *Card) bool {
	return g.attackingDoesntTapLocked(c)
}

// setAttackTapLocked is the tap CR 508.1f's declaration makes, or the
// untap that undoes it. Neither emits EventTapCard (attacking is not a
// "becomes tapped" a tap watcher here counts), so the layer listener's
// tap bump never sees them. Tap state is an AppliesTo input all the
// same: Dragonlord Ojutai's "hexproof as long as it's untapped" must
// end the moment it attacks, not at the next unrelated invalidation
// (#8504), so the bump is made here.
//
// The bump is gated the way layer_listener.go's conditional bumps are:
// only while some static ability is live (staticOnBattlefieldLocked),
// since with none on the battlefield or in a command zone nothing can
// read the tap. That also keeps a recompute away from a board of bare
// test creatures whose characteristics a test set by hand.
//
// Caller must hold g.mu.
func (g *Game) setAttackTapLocked(c *Card, tapped bool) {
	if c.Tapped == tapped {
		return
	}
	c.Tapped = tapped
	if staticOnBattlefieldLocked(g, func(StaticAbility) bool { return true }) {
		g.layerVersion.Add(1)
	}
}
