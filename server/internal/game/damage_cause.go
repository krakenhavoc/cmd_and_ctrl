package game

import "github.com/google/uuid"

// damage_cause.go — S82 seam S10-20 (#6479): what made a creature deal
// noncombat damage to another creature, carried on the damage event as
// Event.DamageCause, and whether that damage was lethal (Event.Lethal,
// permanent_damage.go).
//
// The Zonian Brawler: "Whenever a fighting or biting creature you control
// deals lethal damage to a creature, create a Food token and draw a card.
// (Biting is when a creature deals damage equal to its power to another
// creature.)" Owner answer Q27 (a) (s82/GAP10PLAN.md) reads a "fighting or
// biting creature" as one dealing damage because a fight or bite effect told
// it to, and combat damage does not count.
//
// The cause is the instruction being carried out: the spell or ability
// resolving while the damage is dealt (CR 608.2). It is a fight when that
// text tells creatures to fight (CR 701.14a) and a bite when it tells a
// creature to deal damage equal to its power to something, read off the
// Oracle text through OracleFacts (oracle_facts.go), the same package hook
// every printed-text fact uses. So every fight and bite card in the catalog
// is tagged without touching its file, and nothing new is reachable from
// Game: the hook is a package variable and the slot is the existing
// resolving item. With no card database installed nothing is a fight or a
// bite, which errs weaker.

// DamageCause names the instruction that made a creature deal damage.
// Persisted on Event: never renamed, never reused.
type DamageCause string

const (
	// DamageCauseFight is damage dealt because the creature fought
	// (CR 701.14a).
	DamageCauseFight DamageCause = "fight"
	// DamageCauseBite is damage a creature dealt equal to its power
	// because an effect told it to ("bite").
	DamageCauseBite DamageCause = "bite"
)

// damageCauseLocked is the cause of the damage event ev about to be
// emitted: fight or bite when it is noncombat damage a creature on the
// battlefield deals to another creature while a spell or ability whose text
// fights or bites resolves, and "" otherwise. A fight's text that also
// bites is a fight.
//
// Caller must hold g.mu.
func (g *Game) damageCauseLocked(ev *ReplacementEvent, t *damageTail) DamageCause {
	if t.combat || ev.DamageSource == ev.DamageTarget || g.resolving == nil {
		return ""
	}
	src := g.findBattlefieldCardLocked(ev.DamageSource)
	if src == nil || !src.IsCreature() {
		return ""
	}
	if dst := g.findBattlefieldCardLocked(ev.DamageTarget); dst == nil || !dst.IsCreature() {
		return ""
	}
	text, ok := g.resolvingTextCardLocked()
	if !ok {
		return ""
	}
	f, ok := CardOracleFacts(text)
	switch {
	case !ok:
		return ""
	case f.Fights:
		return DamageCauseFight
	case f.Bites:
		return DamageCauseBite
	}
	return ""
}

// resolvingTextCardLocked is the object whose text the resolving item
// carries out: the spell as the stack held it, or an ability's source.
//
// Caller must hold g.mu.
func (g *Game) resolvingTextCardLocked() (Card, bool) {
	r := g.resolving
	if r == nil {
		return Card{}, false
	}
	if r.hasCard {
		return r.card, true
	}
	if r.item == nil || r.item.SourceCardID == uuid.Nil {
		return Card{}, false
	}
	if c := g.findCardByIDLocked(r.item.SourceCardID); c != nil {
		return *c, true
	}
	return Card{}, false
}

// creatureDamageIsLethal reports whether `amount` damage about to be marked
// on the creature c is lethal damage (CR 120.6): at least its toughness less
// the damage already marked, or any nonzero amount from a source with
// deathtouch (the threshold creatureExcessDamage uses, CR 120.4a). A
// creature whose toughness is not known has no threshold and is never dealt
// lethal damage, which errs weaker.
func creatureDamageIsLethal(c *Card, amount int, deathtouch bool) bool {
	if amount <= 0 || !c.ToughnessIsKnown() {
		return false
	}
	need := max(c.LethalDamageThreshold()-c.DamageMarked, 0)
	if deathtouch && need > 1 {
		need = 1
	}
	return amount >= need
}
