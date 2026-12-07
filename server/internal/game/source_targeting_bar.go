package game

import "github.com/google/uuid"

// source_targeting_bar.go — #6196: "can't be the target of" a SPELL OR
// ABILITY WITH A QUALITY, as a static on the permanent.
//
//	Bartel Runeaxe, Tetsuo Umezawa  "can't be the target of Aura spells"
//	Raiding Party                   "can't be the target of white spells
//	                                 or abilities from white sources"
//	Artifact Ward                   "Enchanted creature can't be the
//	                                 target of abilities from artifact
//	                                 sources"
//	Anti-Magic Aura                 "Enchanted creature can't be the
//	                                 target of spells"
//	Lurker                          "can't be the target of spells unless
//	                                 it attacked or blocked this turn"
//
// # Why none of these is hexproof, shroud or protection
//
// Hexproof and shroud are keywords and say nothing about the source's
// characteristics; the by-opponents bar (targeting_bar.go) reads who
// controls the source; the table-wide bar (targeting_bar_table.go) reads
// nothing at all. Protection comes closest — CR 702.16b is exactly
// "can't be targeted by spells with the stated quality and can't be
// targeted by abilities from a source with the stated quality" — but
// protection also prevents damage, forbids blocking and stops enchanting
// (CR 702.16b's other three clauses), and none of these cards says any
// of that. Raiding Party is not protection from white: a white creature
// may still block it, white damage still kills it.
//
// So the quality MATCHER is protection's (ProtectionQuality, read off
// the source's characteristics the way CR 702.16b reads it) and the
// EFFECT is one line in the targeting gate. The reuse is the point: a
// white source, an artifact source, an Aura spell and "everything" are
// all one data value, and nothing here parses a quality of its own.
//
// # Where it sits in canBeTargetedBy
//
// Beside the two existing bars and AHEAD of hexproof, for
// targeting_bar.go's reason: a "may be targeted as though it didn't have
// hexproof" waiver (Nowhere to Run, Detection Tower) waives hexproof and
// nothing else, and must not lift a bar that is not hexproof.
//
// Both halves of targeting legality go through the gate — the CR 601.2c
// announce check and the CR 608.2b resolution re-check — so a spell
// already aimed at Lurker fizzles if the creature's combat record no
// longer lifts the bar.
//
// # A bar that reads the clause, not the source
//
// Wall of Shadows' "can't be the target of spells that can target only
// Walls or of abilities that can target only Walls" reads the SPELL'S
// TARGET CLAUSE rather than any characteristic of its source (#5639). A
// clause's predicate is a closure, which can't answer "could this only
// ever have targeted a Wall", so the clause DECLARES it as data
// (TargetSpec.OnlySubtype, set by every catalog "target Wall" clause
// whose spell or ability targets nothing else) and the targeting walk
// hands it to this gate on the source (TargetSource.CanTargetOnlySubtype).
// OnlySubtypeClause is the bar that reads it. An undeclared clause is not
// "only Walls": "Destroy target creature" may be aimed at Wall of Shadows.

// SourceTargetingBar is one "can't be the target of <spells or abilities
// with a quality>" static, as the permanent's characteristic carries it.
//
// Plain data, so the Characteristic stays copyable and a last-known
// record round-trips it (AttackTargetRestriction's rule).
type SourceTargetingBar struct {
	// Label is the clause as printed, for the refusal and the card's
	// chip.
	Label string

	// Quality is the source quality the bar reads, CR 702.16b's matcher
	// (ProtectionQuality): "white", "artifact", the subtype "Aura", or
	// ProtectionQualityEverything for a bar on every source (Anti-Magic
	// Aura's "can't be the target of spells").
	Quality ProtectionQuality

	// Spells and Abilities say which halves the clause bars. "Aura
	// spells" and Anti-Magic Aura's "spells" are Spells alone;
	// "abilities from artifact sources" is Abilities alone; "white
	// spells or abilities from white sources" is both. A bar with
	// neither is inert rather than total: a clause that names no half
	// is a card-file bug and must not bar everything.
	Spells    bool `json:",omitempty"`
	Abilities bool `json:",omitempty"`

	// UnlessAttackedOrBlockedThisTurn lifts the bar once the permanent
	// has attacked or blocked this turn (Lurker). Read live off the
	// turn's records, so it lifts the moment the creature is declared
	// and stays lifted for the rest of the turn — including after combat,
	// when the creature is no longer attacking anything.
	UnlessAttackedOrBlockedThisTurn bool `json:",omitempty"`

	// ControllersOwn bars the spells and abilities the barred permanent's
	// own controller controls (A Good Thing's "Spells and abilities you
	// control can't ... target", S82 S9-20), read off TargetSource.
	// Controller rather than the source's characteristics; Quality is
	// not read.
	ControllersOwn bool `json:",omitempty"`

	// OnlySubtypeClause, when set, narrows the bar to a spell or ability
	// whose target clause can target only this subtype (Wall of Shadows'
	// "spells that can target only Walls or ... abilities that can target
	// only Walls", #5639): the clause's declared TargetSpec.OnlySubtype,
	// read through TargetSource.CanTargetOnlySubtype. Quality still
	// applies on top (ProtectionQualityEverything for Wall of Shadows).
	OnlySubtypeClause string `json:",omitempty"`
}

// barsSource reports whether this bar refuses `src`: the source is the
// half the clause names, and its characteristics carry the quality.
//
// A spell is read as a spell (TargetSource.IsSpell) and everything else
// as an ability, which is what CR 702.16b's two clauses divide the world
// into: the engine's third kind, a triggered ability (#5718), is an
// ability here.
func (b SourceTargetingBar) barsSource(src TargetSource) bool {
	if !b.barsHalf(src) {
		return false
	}
	if b.OnlySubtypeClause != "" && !src.CanTargetOnlySubtype(b.OnlySubtypeClause) {
		return false
	}
	return b.Quality.Matches(src.Characteristics())
}

// barsHalf reports whether the bar names the half `src` is: a spell, or
// an ability (anything that is not a spell).
func (b SourceTargetingBar) barsHalf(src TargetSource) bool {
	if src.IsSpell() {
		return b.Spells
	}
	return b.Abilities
}

// sourceTargetingBarLocked reports whether a static on `c` bars a spell
// or ability with `src`'s characteristics from targeting it (#6196), and
// the clause that did.
//
// Nil-receiver safe, as scopedTargetingBarLocked is: the exported
// CanBeTargetedBy has no game and asks through a nil one, where Lurker's
// condition cannot be read and the bar therefore applies — the stricter
// reading, and the one a caller with no game has to take.
//
// Caller must hold g.mu (read or write) with fresh layers. Reads only.
func (g *Game) sourceTargetingBarLocked(c *Card, src TargetSource) (string, bool) {
	if c == nil || c.effective == nil {
		return "", false
	}
	for _, b := range c.effective.TargetingBars {
		if b.ControllersOwn {
			// A Good Thing (S82 S9-20): the spell's or ability's
			// controller, not its source's characteristics, is "you".
			if b.barsHalf(src) && src.Controller != uuid.Nil && src.Controller == c.Controller {
				return b.Label, true
			}
			continue
		}
		if !b.barsSource(src) {
			continue
		}
		if b.UnlessAttackedOrBlockedThisTurn && g != nil && g.attackedOrBlockedThisTurnLocked(c) {
			continue
		}
		return b.Label, true
	}
	return "", false
}

// SourceTargetingBarForEffect is sourceTargetingBarLocked for the view
// and for card code: the clause that bars a source with these
// characteristics, or "" when nothing does.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) SourceTargetingBarForEffect(c *Card, src TargetSource) string {
	label, _ := g.sourceTargetingBarLocked(c, src)
	return label
}

// attackedOrBlockedThisTurnLocked reports whether the OBJECT `c` is now
// was declared as an attacker or as a blocker this turn (Lurker's
// condition, #6196). The declaration is history, so a creature removed
// from combat still counts, and a creature that left and came back is a
// new object with no combat of its own (CR 400.7).
//
// Caller must hold g.mu.
func (g *Game) attackedOrBlockedThisTurnLocked(c *Card) bool {
	if g == nil || c == nil {
		return false
	}
	if g.AttackedThisTurn(c.InstanceID) {
		return true
	}
	// The BLOCK half is the turn's per-pair block record (#6193,
	// TurnTally.CombatBlocks): every block this object made this turn,
	// however it was made — the declaration, a creature put onto the
	// battlefield blocking, or an effect. Reading the creature's CURRENT
	// block instead would put the bar back up when combat ended, which
	// the card does not say.
	for _, b := range g.TurnTally.CombatBlocks {
		if b.Blocker.ID == c.InstanceID && b.Blocker.Epoch == c.ObjectEpoch {
			return true
		}
	}
	return false
}
