package game

import (
	"strings"

	"github.com/google/uuid"
)

// attack_limits.go is CR 508.1c's COUNT restrictions on an attack
// declaration: "no more than one creature can attack each combat"
// (Silent Arbiter, Dueling Grounds), "no more than two creatures can
// attack you each combat" (Crawlspace). #1507, ADR 0045 amendment of
// 2026-09-24, Decisions 43-45. #1534 (Decision 47) added the
// per-permanent scope — "no more than one creature can attack The
// Eternal Wanderer each combat" — and the While gate for Mirri,
// Weatherlight Duelist's "as long as Mirri is tapped".
//
// # Why this is not a Restriction bit, an AttackTax or a BlockRule
//
//   - A Restriction bit is about ONE permanent ("this creature can't
//     attack"). A count is about the whole declaration: no creature is
//     forbidden, some SET of them is.
//   - An AttackTax (ADR 0080) is a price; a limit is a prohibition. A
//     tax can always be paid by attacking with fewer creatures, and so
//     can a limit, but the tax charges and the limit refuses.
//   - A BlockRule is handed a blocker and an attacker. An attack has
//     neither a blocker nor, for the "you" family, a creature to scope
//     by — the scope is the DEFENDING SEAT, the axis AttackTax already
//     keys on. So the attack side is its own small struct, and the
//     "you" in it is structural for AttackTax's reason: a limit
//     protects its source's controller and nobody else, and no card
//     file can typo its way into limiting attacks on the whole table.
//
// # Where it is judged
//
// On the declaration, by both declaration verbs, before anything is
// staged and before the CR 508.1h tax is priced — a declaration the
// limit refuses owes nothing:
//
//   - DeclareAttackerWith, the per-creature verb the client clicks and
//     the legal-move enumerator emits. It is deliberately lax about
//     eligibility for the sandbox's hand-forcing, and a limit is not
//     eligibility, for the reason "can't attack" is not: an effect
//     that says only one creature can attack is the card doing its
//     whole job, and a verb that shrugged it off would make Silent
//     Arbiter a blank.
//   - DeclareAttackersWith, the bulk verb. It skips INELIGIBLE entries
//     silently, but a limit is not an ineligible entry — every
//     creature in an over-full swing is individually fine, and which
//     of them to drop is the attacking player's choice. So the limit
//     is ALL OR NOTHING there, exactly as ADR 0080 made the tax: the
//     eligible set is judged whole, and a refusal stages nothing.
//
// The legal-move enumerator asks the same function of every candidate
// (attacker, target) move and withholds the ones it refuses, so a bot
// is never offered an attack the engine refuses (#544) — and, because
// the enumerator's attacks are one creature at a time, a seat under
// Silent Arbiter is offered attacks until one creature is attacking,
// and then none.

// AttackLimitScope is WHICH attacks a limit counts. Every printed card
// in the family says one of two things, and the difference is the line
// an implementation gets wrong in the direction of playing stronger
// than printed.
type AttackLimitScope uint8

const (
	// AttackLimitAttackingYou is "no more than N creatures can attack
	// YOU each combat" — Crawlspace, Judoon Enforcers. Only a creature
	// attacking the limit's controller — the PLAYER, not a
	// planeswalker they control or a battle they protect, which is
	// AttackTaxOnPlayer's reading of the same word — counts. THE ZERO
	// VALUE, deliberately: it is the narrower scope, so a card file
	// that forgets to choose limits less than printed, never more.
	AttackLimitAttackingYou AttackLimitScope = iota

	// AttackLimitEachCombat is "no more than N creatures can attack
	// each combat" — Silent Arbiter, Dueling Grounds, Caverns of
	// Despair. Every attacking creature counts, whoever it is
	// attacking; the limit binds its own controller's attacks as much
	// as anybody's.
	AttackLimitEachCombat

	// AttackLimitAttackingThis is "no more than N creatures can attack
	// <this permanent> each combat" — The Eternal Wanderer (#1534, ADR
	// 0045 amendment of 2026-09-24, Decision 47). Only a creature whose
	// attack NAMES THE SOURCE PERMANENT counts: an attack on its
	// controller, or on another planeswalker they control, does not.
	// Keyed to the source's InstanceID, so a Wanderer that leaves and
	// returns is a new object with a fresh count (CR 400.7), and two
	// Wanderers each protect only themselves.
	AttackLimitAttackingThis

	// AttackLimitOnlyAlone is "this creature can only attack alone" —
	// Master of Cruelties (#3531, ADR 0187 amendment 2026-10-16, CR
	// 506.5, 508.1c). A restriction on its own source: while the source
	// is attacking, every attacking creature counts, so with Max 1 no
	// other creature may attack beside it; while it is not attacking,
	// nothing counts, so other creatures attack freely and the source
	// may not join them. Max is always 1.
	AttackLimitOnlyAlone

	// AttackLimitNotAlone is "this creature can't attack alone" — Pet
	// Sehlat (#4973, CR 506.5, 508.1c). The other direction of
	// AttackLimitOnlyAlone: a restriction on its own source that a
	// declaration breaks when the source is the ONLY creature declared
	// as an attacker. It counts no attack (counts is false), so it
	// leaves every capacity and AttackLimitRoomForEffect alone; Max is
	// always 1, the one attacker it refuses.
	//
	// The engine's declaration is incremental, and a creature that
	// can't attack alone is necessarily declared before its companion
	// (or the two in one bulk verb), so it is judged in two places:
	//
	//   - by the declaration verbs (attackLimitRefusalLocked), only as a
	//     dead end: the source joining an empty declaration is refused
	//     when no other creature could be added beside it at all
	//     (companionsReachableLocked, a tax the player could pay
	//     counted), so a declaration that can never become legal is
	//     never begun and the enumerator never offers it;
	//   - at the declaration's checkpoint (attackCheckpointLocked), on
	//     the whole declaration as CR 508.1c judges it: a lone source is
	//     refused while a FREE companion could still be added, and the
	//     enumerator withholds the pass and offers those companions as
	//     the owed answer (MustAttackForEffect). Where none is left —
	//     the board changed under a half-made declaration, or the only
	//     companions cost something to attack with — the lone source is
	//     taken out of the declaration instead, so the table never
	//     wedges and the creature never attacks alone.
	//
	// Two creatures that each can't attack alone may attack together
	// (CR 508.1c's example). CR 508.1d weighs a requirement on the
	// source only where a companion can be added (attackRequirementReachLocked).
	AttackLimitNotAlone
)

// AttackLimit is one "no more than N creatures can attack …" static
// contributed by a permanent on the battlefield. Declared as a struct
// rather than hooks because every printed card in the family is
// exactly a scope and a number, plus — for Mirri, Weatherlight
// Duelist's "as long as Mirri is tapped" — a condition (#1534).
type AttackLimit struct {
	// Scope is which attacks count. The zero value is "attacking you".
	Scope AttackLimitScope

	// Max is N. A limit with Max <= 0 is inert: "no creature can
	// attack" is a Restriction bit, not a count.
	Max int

	// While, when set, gates the limit: it exists only while While
	// reports true of its source — "As long as Mirri is tapped, no
	// more than one creature can attack you each combat" (#1534,
	// Decision 47). Nil is "always", which is every card before Mirri.
	//
	// Read LIVE at every check and never cached: a limit that switches
	// on after attackers are declared is a limit arriving late, and the
	// raise-the-count rule means it unmakes nothing. Must not write —
	// it runs inside the read-only check the legal-move enumerator
	// shares.
	While func(g *Game, source *Card) bool

	// MinOthers and OthersPowerGreater widen AttackLimitNotAlone from
	// "can't attack alone" to the companion family (#6197, CR 508.1c):
	// Orcish Conscripts' "can't attack unless at least two other
	// creatures attack" is MinOthers 2, and Okk's "can't attack unless a
	// creature with greater power also attacks" is OthersPowerGreater
	// (one companion whose power, read at declaration, is greater than
	// the source's). MinOthers below 1 is 1, so the zero value is Pet
	// Sehlat's "can't attack alone". Plain data; ignored for any other
	// scope.
	MinOthers          int
	OthersPowerGreater bool

	// OthersColors narrows the companion to a creature that is one of these
	// colors (uppercase letters, "B", "G"): Scarred Puma's "can't attack
	// unless a black or green creature also attacks". Read through the
	// layers at declaration, with MinOthers and OthersPowerGreater, which it
	// combines with. Empty is any creature. Plain data; ignored for any
	// other scope.
	OthersColors []string

	// OnAttached makes the limit bind the creature the source is attached
	// to rather than the source itself: Errantry's "enchanted creature can
	// only attack alone" (#5636, CR 506.5, 508.1c). It is read as the
	// limits are collected, so a source attached to nothing on the
	// battlefield limits nobody. Plain data.
	OnAttached bool
}

// companionsNeeded is how many other attackers a NotAlone limit asks
// for: MinOthers, at least one.
func (l AttackLimit) companionsNeeded() int { return max(l.MinOthers, 1) }

// counts reports whether an attack naming `target` counts toward this
// limit, read off `source`, the permanent that prints it.
func (l AttackLimit) counts(target uuid.UUID, source *Card) bool {
	switch l.Scope {
	case AttackLimitEachCombat:
		return true
	case AttackLimitAttackingYou:
		// The seat id itself: an attack on a planeswalker or battle
		// names the permanent, so it never matches.
		return source != nil && target == source.Controller
	case AttackLimitAttackingThis:
		// The permanent itself: an attack on its controller names the
		// seat, so it never matches.
		return source != nil && target == source.InstanceID
	case AttackLimitOnlyAlone:
		// Every attack, but only while the source is among them: see
		// attackLimitSource.countIn.
		return source != nil
	case AttackLimitNotAlone:
		// No count: it is judged on the declaration's size, not on a
		// slot (attackLimitRefusalLocked, attackCheckpointLocked).
		return false
	}
	return false
}

// CatalogAttackLimits returns the attack limits a catalog entry
// declares. Wired to the card catalog in carddef.go from
// CardDef.AttackLimits; nil in a test that builds cards by hand, the
// contract every other catalog hook has. Tests stub it directly.
//
// Keyed by CatalogAbilityKey, so a Silent Arbiter that has lost all
// its abilities limits nothing (CR 613.1f).
var CatalogAttackLimits func(key string) []AttackLimit

// attackLimitSource is one limit and the permanent it was read from.
type attackLimitSource struct {
	limit  AttackLimit
	source *Card
}

// activeAttackLimitsLocked collects every attack limit on the
// battlefield whose While condition holds right now, in battlefield
// order. Nil — the answer at nearly every
// table — lets the callers skip building any assignment at all.
//
// Caller must hold g.mu. Reads only.
func (g *Game) activeAttackLimitsLocked() []attackLimitSource {
	if CatalogAttackLimits == nil || g.Battlefield == nil {
		return nil
	}
	var out []attackLimitSource
	// The battlefield, then the face-up planar cards, whose statics function
	// from the command zone (CR 901.7): Astral Arena's "No more than one
	// creature can attack each combat".
	sources := make([]*Card, 0, len(g.Battlefield.Cards))
	for i := range g.Battlefield.Cards {
		sources = append(sources, &g.Battlefield.Cards[i])
	}
	if g.Planechase != nil && g.PlanarFaceUp != nil {
		for i := range g.PlanarFaceUp.Cards {
			sources = append(sources, &g.PlanarFaceUp.Cards[i])
		}
	}
	for _, src := range sources {
		key := catalogAbilityKeyOf(src)
		if key == "" {
			continue
		}
		for _, l := range CatalogAttackLimits(key) {
			if l.Max <= 0 || (l.While != nil && !l.While(g, src)) {
				continue
			}
			bound := src
			if l.OnAttached {
				if bound = g.AttachedHostOf(src); bound == nil {
					continue
				}
			}
			out = append(out, attackLimitSource{limit: l, source: bound})
		}
	}
	return out
}

// AttackLimitError is what the declaration verbs return when a
// declaration would break an attack limit. It wraps ErrAttackLimit, so
// errors.Is callers match, and carries what the ws layer needs for the
// player-facing sentence of the `illegal_attack` frame without
// re-deriving a rule (ADR 0045 §6).
type AttackLimitError struct {
	// Scope and Max are the limit that was broken.
	Scope AttackLimitScope
	Max   int
	// Source is the permanent that prints it, and SourceName its name.
	Source     uuid.UUID
	SourceName string
	// Defender is the seat an "attacking you" limit protects, and
	// DefenderName their display name. uuid.Nil for a combat-wide
	// limit and for an "attacking this" one, whose protected object is
	// Source itself.
	Defender     uuid.UUID
	DefenderName string
	// Attacker is a creature in the refused declaration that the limit
	// counts, so the client has a card to point at.
	Attacker     uuid.UUID
	AttackerName string
	// MinOthers and OthersPowerGreater are a NotAlone limit's companion
	// rule (#6197), for its sentence; zero for "can't attack alone".
	MinOthers          int
	OthersPowerGreater bool
	// OthersColors is the companion's required colors, for its sentence.
	OthersColors []string
	// EvenNumber is the refusal of a declaration with an odd number of
	// creatures under "You can't attack with an odd number of creatures"
	// (Rule with an Even Hand, S11-07; attack_parity.go). SourceName names
	// the rule's card.
	EvenNumber bool
}

// Error is the debug form: the sentence as a third party reads it.
func (e *AttackLimitError) Error() string {
	return "game: " + e.Sentence(uuid.Nil)
}

// Unwrap makes errors.Is(err, ErrAttackLimit) hold.
func (e *AttackLimitError) Unwrap() error { return ErrAttackLimit }

// Sentence is the player-facing explanation addressed to `viewer`:
// "No more than two creatures can attack you each combat
// (Crawlspace)." for the seat it protects, the seat's name for anyone
// else. An "attacking this" limit names its own permanent and needs
// no parenthesis: "No more than one creature can attack The Eternal
// Wanderer each combat." Built server-side so the client never
// re-derives the limit.
func (e *AttackLimitError) Sentence(viewer uuid.UUID) string {
	if e.EvenNumber {
		s := "You can't attack with an odd number of creatures"
		if e.SourceName != "" {
			s += " (" + e.SourceName + ")"
		}
		return s + "."
	}
	s := "No more than " + blockerCountPhrase(e.Max) + " can attack"
	switch e.Scope {
	case AttackLimitAttackingYou:
		switch {
		case e.Defender != uuid.Nil && e.Defender == viewer:
			s += " you"
		default:
			s += " " + nameOr(e.DefenderName, "that player")
		}
	case AttackLimitAttackingThis:
		return s + " " + nameOr(e.SourceName, "that permanent") + " each combat."
	case AttackLimitOnlyAlone:
		return nameOr(e.SourceName, "That creature") + " can only attack alone."
	case AttackLimitNotAlone:
		return nameOr(e.SourceName, "That creature") + notAloneAttackClause(e.MinOthers, e.OthersPowerGreater, e.OthersColors...)
	}
	s += " each combat"
	if e.SourceName != "" {
		s += " (" + e.SourceName + ")"
	}
	return s + "."
}

// notAloneAttackClause is the end of a NotAlone limit's sentence:
// " can't attack alone.", " can't attack unless at least two other
// creatures attack.", " can't attack unless a creature with greater
// power also attacks." (#6197).
func notAloneAttackClause(minOthers int, greater bool, colors ...string) string {
	switch {
	case len(colors) > 0 && !greater && minOthers <= 1:
		words := make([]string, len(colors))
		for i, c := range colors {
			words[i] = ColorName(c)
		}
		return " can't attack unless a " + strings.Join(words, " or ") + " creature also attacks."
	case greater:
		return " can't attack unless a creature with greater power also attacks."
	case minOthers > 1:
		return " can't attack unless at least " + countWord(minOthers) + " other creatures attack."
	}
	return " can't attack alone."
}

// AttackLimitRefusalForEffect reports whether `decls`, applied on top
// of the attacks already declared this combat, would break an attack
// limit, and the refusal when it would. The legal-move enumerator asks
// it of every candidate move, so the moves it offers are exactly the
// ones the declaration verbs accept (#544).
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) AttackLimitRefusalForEffect(decls []AttackDeclaration) *AttackLimitError {
	return g.attackLimitRefusalLocked(decls)
}

// attackLimitRefusalLocked is the one attack-limit check (CR 508.1c,
// #1507): the first limit on the battlefield that `decls` — applied on
// top of every creature attacking now — breaks, or nil.
//
// A limit is broken when it counts MORE attacks after the action than
// its Max AND more than it counts before. The second half mirrors the
// block side's (blockLimitRefusalLocked): a Crawlspace that arrives
// after three creatures were declared does not unmake them, and
// re-pointing one of them elsewhere is never refused for a count it
// lowers. An entry naming a creature that is already attacking
// RE-POINTS it, which is how the sandbox's "re-declare attacker" works,
// so moving an attacker from one Crawlspace player to another counts
// against the second one's limit.
//
// What counts as "attacking now" is every creature with an
// AttackingTarget — including one put onto the battlefield attacking,
// which CR 506.3c says was never declared. That cannot matter to a
// declaration the rules allow: such a creature can only arrive after
// the lock-in, and by then the rules' declaration is over. It can only
// refuse a sandbox LATE declaration, which is the weaker direction.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) attackLimitRefusalLocked(decls []AttackDeclaration) *AttackLimitError {
	limits := g.activeAttackLimitsLocked()
	if len(limits) == 0 || len(decls) == 0 {
		return nil
	}
	before := g.currentAttackAssignmentLocked()
	after := make(map[uuid.UUID]uuid.UUID, len(before))
	for a, t := range before {
		after[a] = t
	}
	for _, d := range decls {
		after[d.Attacker] = d.Target
	}
	for _, l := range limits {
		if l.limit.Scope == AttackLimitNotAlone {
			if g.notAloneDeadEndLocked(l, before, after) {
				return g.attackLimitErrorLocked(l, decls)
			}
			continue
		}
		nAfter := l.countIn(after)
		if nAfter <= l.limit.Max || nAfter <= l.countIn(before) {
			continue
		}
		return g.attackLimitErrorLocked(l, decls)
	}
	return nil
}

// currentAttackAssignmentLocked maps every creature attacking now to
// what it attacks — the "before" both attackLimitRefusalLocked and
// AttackLimitRoomForEffect count against.
//
// Caller must hold g.mu. Reads only.
func (g *Game) currentAttackAssignmentLocked() map[uuid.UUID]uuid.UUID {
	out := map[uuid.UUID]uuid.UUID{}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.AttackingTarget != uuid.Nil {
			out[c.InstanceID] = c.AttackingTarget
		}
	}
	return out
}

// countIn is how many of the attacks in `assign` this limit counts.
// "Can only attack alone" counts every attack while its source is one of
// them and none otherwise (AttackLimitOnlyAlone).
func (l attackLimitSource) countIn(assign map[uuid.UUID]uuid.UUID) int {
	if l.limit.Scope == AttackLimitOnlyAlone && !l.sourceAttacksIn(assign) {
		return 0
	}
	n := 0
	for _, target := range assign {
		if l.limit.counts(target, l.source) {
			n++
		}
	}
	return n
}

// sourceAttacksIn reports whether the limit's own source is one of the
// attacks in `assign`.
func (l attackLimitSource) sourceAttacksIn(assign map[uuid.UUID]uuid.UUID) bool {
	if l.source == nil {
		return false
	}
	_, ok := assign[l.source.InstanceID]
	return ok
}

// AttackLimitRoomForEffect is how many MORE creatures may be declared
// attacking `target` this combat before an attack limit refuses the
// declaration — the smallest allowance among every limit on the
// battlefield that counts an attack on `target` — and whether any
// limit counts it at all (limited == false means no limit applies, and
// room is meaningless). #1533, ADR 0045 Decision 46.
//
// It is attackLimitRefusalLocked's arithmetic read the other way
// round, for creatures that are not attacking yet: k new attackers at
// `target` are accepted exactly when k <= room. A limit already over
// its Max (one that arrived late, Decision 44) leaves room 0, because
// every new attacker raises the count. It says nothing about
// re-pointing a creature that is already attacking, which the client's
// "attack with all" never does.
//
// The client's attack-with-all picker caps its selection at this
// number, so the cap is the engine's and never re-derived (ADR 0045
// §6).
//
// Caller must hold g's lock (read is enough) with fresh layers.
func (g *Game) AttackLimitRoomForEffect(target uuid.UUID) (room int, limited bool) {
	limits := g.activeAttackLimitsLocked()
	if len(limits) == 0 {
		return 0, false
	}
	before := g.currentAttackAssignmentLocked()
	for _, l := range limits {
		if !l.limit.counts(target, l.source) {
			continue
		}
		if l.limit.Scope == AttackLimitOnlyAlone && !l.sourceAttacksIn(before) {
			// It limits nobody until its own creature attacks; that
			// creature joining others is the declaration's refusal.
			continue
		}
		r := l.limit.Max - l.countIn(before)
		if r < 0 {
			r = 0
		}
		if !limited || r < room {
			room, limited = r, true
		}
	}
	return room, limited
}

// attackLimitErrorLocked builds the refusal for a broken limit, naming
// the first creature in `decls` the limit counts.
//
// Caller must hold g.mu. Reads only.
func (g *Game) attackLimitErrorLocked(l attackLimitSource, decls []AttackDeclaration) *AttackLimitError {
	e := &AttackLimitError{Scope: l.limit.Scope, Max: l.limit.Max}
	if l.source != nil {
		e.Source, e.SourceName = l.source.InstanceID, l.source.Effective().Name
		if l.limit.Scope == AttackLimitAttackingYou {
			e.Defender = l.source.Controller
			if p := g.playerByIDLocked(e.Defender); p != nil {
				e.DefenderName = p.Name
			}
		}
	}
	if l.limit.Scope == AttackLimitNotAlone && l.source != nil {
		// The creature that can't attack alone is the one to point at.
		e.Attacker, e.AttackerName = e.Source, e.SourceName
		e.MinOthers, e.OthersPowerGreater, e.OthersColors = l.limit.MinOthers, l.limit.OthersPowerGreater, l.limit.OthersColors
		return e
	}
	for _, d := range decls {
		if !l.limit.counts(d.Target, l.source) {
			continue
		}
		e.Attacker = d.Attacker
		if c := findBattlefieldCard(g, d.Attacker); c != nil {
			e.AttackerName = c.Effective().Name
		}
		break
	}
	return e
}
