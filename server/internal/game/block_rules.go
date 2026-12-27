package game

import "github.com/google/uuid"

// block_rules.go holds the CR 509.1b block restrictions that carry a
// PARAMETER — "can't be blocked except by Walls", "can't be blocked by
// creatures with power 2 or less", "can't be blocked by more than one
// creature" (#750).
//
// Why they are not Restriction bits. restrictions.go's vocabulary is a
// set of bits with nothing attached (ADR 0045 §2). A condition on the
// OTHER creature — its power, its subtypes, its colour, a keyword it
// has — cannot be a bit, and neither can a bound on how many creatures
// are allowed to block. ADR 0045's addendum (Decision 11) puts them in
// a list of RULES instead, derived from their sources when a block is
// checked, the way ADR 0048 §1 derives cost modifiers. The bits stay
// as they are: they are the cheap, common case, and the client reads
// them (ADR 0045 §6).
//
// Everything here is read LIVE, at the moment the block is checked.
// A predicate reads the other creature's effective characteristics
// after layer 7, and a threshold reads its own source's. Restrictions
// are checked only at declaration (ADR 0045 §5, CR 509.1b), so a pump
// after the block is declared changes nothing.
//
// Two halves, two consumers:
//
//   - Pair rules are slot 4 of BlockPairRefusalLocked, so they are
//     refused by DeclareBlocker, withheld by the legal-move
//     enumerator and honoured by the #328 auto-pass signal without
//     any of the three learning a new rule (ADR 0045 §3).
//   - Count rules are bounds on a whole declaration, not pair checks,
//     so they are judged where the declaration is complete — the
//     set-based DeclareBlockers in block_declaration.go, which
//     REFUSES an illegal count instead of storing it (Decisions 12
//     and 13).
//   - Limit rules are bounds on the whole COMBAT — Silent Arbiter's
//     "no more than one creature can block each combat" — and are the
//     third set check in the same validator (#1507, ADR 0045
//     amendment of 2026-09-24, Decision 43). Every stored block
//     counts, whichever attacker it is on and whichever defender made
//     it — unless the rule is LimitPerDefender (Mirri, #1534,
//     Decision 47), which counts each defending player's blocks on
//     their own.
//
// Rules come from three places, all walked on every check: the
// battlefield and every seat's emblems (ADR 0114 §5), through
// CatalogBlockRules, and — since ADR 0041 phase 3
// tier 3b (#1497) — the ScopedEffect records whose mod is a block-rule
// kind (Gingerbrute's shape), adapted by forEachScopedBlockRuleLocked
// in scoped_block_rules.go and swept with every other duration.
//
// The attack-side twin of Limit is not a BlockRule: it is
// game.AttackLimit (attack_limits.go), because an attack has no
// blocker to hand a rule and its "you" is a defending seat.
// See docs/decisions/0045-combat-restrictions.md, addendum
// Decisions 11 and 12, and Decisions 43-45.

// BlockRule is one printed block restriction with a parameter, as the
// engine reads it. Exactly one of Pair, Count, Limit, NotAlone, the
// landwalk waiver (IgnoreLandwalk / IgnoreAllLandwalk / HostIgnoresLandwalk), the reach
// waiver (ReachAgainst), the shadow waiver (ShadowAgainstShadow, ShadowForHost) and the
// tapped-blocker permissions (TappedCanBlock, AllTappedCanBlock) is set; a rule with none of them is inert.
//
// The `source` argument is the permanent the rule was read from, so a
// threshold that compares against its own source (Champion of
// Lambholt's power) reads it live rather than closing over a value
// captured at catalog-build time.
type BlockRule struct {
	// Pair reports whether this rule REFUSES the pair — true means
	// "these two may not be paired". Reads attacker and blocker after
	// layer 7. Never mutates anything: it is called from inside
	// BlockPairRefusalLocked, whose read-only contract the enumerator
	// and the view both depend on.
	Pair func(g *Game, attacker, blocker, source *Card) bool

	// Bar is the barred set of a "can't be blocked by" Pair rule as data,
	// and Binds the attackers the rule applies to, for the view (#7550,
	// blocker_bars.go). BlockRuleBarring sets both and builds Pair from
	// them; a Pair rule written any other way declares neither.
	Bar   BlockerBar
	Binds func(g *Game, attacker, source *Card) bool

	// AttackerBar is the barred set of a blocker-side Pair rule ("<the
	// blockers BindsBlocker accepts> can't block creatures with power 2 or
	// less") as data, and BindsBlocker the blockers it applies to, for the
	// view (#8392, blocker_bars.go). BlockRuleBarringAttackers sets both
	// and builds Pair from them.
	AttackerBar  AttackerBar
	BindsBlocker func(g *Game, blocker, source *Card) bool

	// Count bounds how many creatures may block this attacker. Zero
	// means "no bound" on either end, so a rule that only sets a
	// maximum returns (0, n). The effective minimum over all rules is
	// the largest minimum and the effective maximum is the smallest
	// maximum (Decision 12).
	Count func(g *Game, attacker, source *Card) (min, max int)

	// Limit bounds how many creatures may block in the WHOLE combat
	// (CR 509.1b): Silent Arbiter's and Dueling Grounds' "no more than
	// one creature can block each combat", Caverns of Despair's two.
	// It is asked of each blocker in a declaration and returns the
	// bound that blocker counts toward, or 0 when this rule does not
	// count it. Every blocker a rule counts shares ONE bound, the
	// smallest any of them reported; two rules are judged separately,
	// so the tightest wins (Decision 43).
	//
	// Judged by checkBlockDeclarationLocked on the declaration as it
	// would stand after the action, against every block already
	// stored in the combat, and refused as declaration_limit. A
	// declaration that does not RAISE the rule's count is never
	// refused by it, so a limit that arrives mid-declaration (a
	// flashed-in Arbiter) does not unmake blocks already standing
	// (CR 509.1b: restrictions are checked as blockers are declared).
	Limit func(g *Game, blocker, source *Card) int

	// LimitPerDefender splits a Limit rule's count by DEFENDING PLAYER:
	// each player's blockers are counted and bounded on their own
	// rather than all together — Mirri, Weatherlight Duelist's "each
	// opponent can't block with more than one creature this combat"
	// (#1534, ADR 0045 amendment of 2026-09-24, Decision 47). The
	// group is the blocker's controller, which the declaration's
	// not_defending check has already made the defending player whose
	// block it is. False, the zero value, is Silent Arbiter's one
	// count for the whole table. Ignored without Limit.
	LimitPerDefender bool

	// NotAlone is "this creature can't block alone" (#5396: the Beast
	// token Toby, Beastie Befriender makes; CR 506.5, 509.1b). The
	// rule is about its own SOURCE: a declaration in which the source
	// is the only creature its controller blocks with is illegal (their
	// team, under shared team turns: CR 805.10d).
	// Judged on the whole declaration by blockAloneRefusalLocked and,
	// as the declaration completes, by takeOutLoneNotAloneBlockerLocked
	// (block_not_alone.go). Plain data, so it adds no route to the
	// closure census. Read only from the catalog rules a permanent
	// prints, never from a scoped rule, which has no creature of its
	// own to be about.
	NotAlone bool

	// NotAloneMinOthers and NotAloneOthersPowerGreater widen NotAlone
	// to the companion family (#6197, CR 509.1b): Orcish Conscripts'
	// "can't block unless at least two other creatures block" is
	// NotAloneMinOthers 2, and Okk's "can't block unless a creature with
	// greater power also blocks" is NotAloneOthersPowerGreater. The other
	// blockers counted are the same defending player's (CR 802.4b), and
	// their teammate's under shared team turns (CR 805.10d).
	// Below 1 is 1; ignored without NotAlone. Plain data.
	NotAloneMinOthers          int
	NotAloneOthersPowerGreater bool

	// IgnoreLandwalk is "creatures with swampwalk can be blocked as
	// though they didn't have swampwalk" (Quagmire, Ur-Drago, Lord
	// Magnus; #6195): the landwalk tokens this rule switches off for
	// every attacking creature at the table, read by
	// landwalkIgnoredLocked before CR 702.14c's evasion check.
	// IgnoreAllLandwalk is Staff of the Ages' "creatures with landwalk
	// abilities can be blocked as though they didn't have those
	// abilities": every landwalk token, the parameterised snow family
	// included. Plain data, so it adds no route to the closure census.
	// Only the landwalk evasion is waived: the creature still has the
	// keyword (a card that counts or copies landwalk still sees it),
	// and every other evasion is untouched.
	IgnoreLandwalk    []string
	IgnoreAllLandwalk bool

	// HostIgnoresLandwalk is "Enchanted creature can block creatures with
	// landwalk abilities as though they didn't have those abilities"
	// (Street Savvy, S82 gap batch d075; CR 702.14c): the waiver binds only
	// the creature the rule's SOURCE is attached to, and only when it
	// blocks, unlike IgnoreAllLandwalk, which binds every attacker for every
	// blocker. Read by blockerIgnoresLandwalkLocked on the pair check, off
	// the Aura's own catalog rules and its current host. Plain data.
	HostIgnoresLandwalk bool `json:",omitempty"`

	// ReachAgainst waives the CR 702.9b flying restriction for this
	// rule's OWN SOURCE when it blocks an attacker matching any of these
	// queries: "This creature can block Dragons as though it had reach"
	// (Dragon Hunter, #6250).
	//
	// Read only off the BLOCKER's own rules (blockerReachAgainstLocked),
	// never off the battlefield walk the Pair rules take: the printed
	// clause is a creature's own ability about its own blocks, and a
	// waiver read off every permanent would hand the whole table reach.
	// Keyed by CatalogAbilityKey like every other rule, so a creature
	// that has lost its abilities loses the waiver too (CR 613.1f).
	//
	// It waives the flying restriction and nothing else: the creature
	// does not gain reach (a card that counts creatures with reach does
	// not see it), and every other evasion still refuses the block.
	// CR 702.17b is the rule being bent — "A creature with flying can't
	// be blocked except by creatures with flying and/or reach."
	ReachAgainst []PermanentQuery `json:",omitempty"`

	// ShadowAgainstShadow waives the CR 702.28b shadow restriction for this
	// rule's OWN SOURCE when it blocks an attacker that has shadow: "This
	// creature can block creatures with shadow as though it had shadow"
	// (Heartwood Dryad). Read, like ReachAgainst, only off the BLOCKER's own
	// rules (blockerShadowAgainstLocked) and keyed by CatalogAbilityKey, so a
	// creature that has lost its abilities loses the waiver. It waives that
	// one restriction: the creature does not gain shadow, a creature that
	// counts creatures with shadow does not see it, and every other evasion
	// still refuses the block. Plain data.
	ShadowAgainstShadow bool `json:",omitempty"`

	// ShadowForHost is ShadowAgainstShadow printed on an Aura: "Enchanted
	// creature can block creatures with shadow as though they didn't have
	// shadow" (Aether Web). It is read off the Aura's own catalog entry and
	// applies to the creature the Aura is attached to when that creature
	// blocks an attacker that has shadow. The host does not gain shadow, and
	// every other evasion still refuses the block. Plain data.
	ShadowForHost bool `json:",omitempty"`

	// TappedCanBlock is "Tapped creatures you control can block as though
	// they were untapped" (Masako the Humorless): a tapped creature whose
	// controller also controls this rule's source is eligible to block
	// (CR 509.1a names untapped creatures), read by blockerEligibleLocked
	// wherever the engine asks which creatures may block. Read off the
	// battlefield walk like the Pair rules, keyed by CatalogAbilityKey, so
	// a source that has lost its abilities grants nothing. It waives the
	// untapped requirement and nothing else; the creature stays tapped.
	// Plain data.
	TappedCanBlock bool `json:",omitempty"`

	// AllTappedCanBlock is "Tapped creatures can block" (Siege Elemental,
	// S82 gap7 batch f042, #6479): TappedCanBlock for EVERY player's tapped
	// creatures, not only the source controller's. Read by
	// blockerEligibleLocked. Plain data.
	AllTappedCanBlock bool `json:",omitempty"`

	// Reason is the BlockReason a refused pair reports. Empty defaults
	// to BlockReasonCantBeBlockedBy, which is the commonest shape.
	// Ignored for a Count or Limit rule: a bound is judged on the
	// declaration, not on a pair, and reports its own count reason.
	Reason BlockReason

	// Label is the rule's parameter as the card prints it — "Walls",
	// "creatures with power 2 or less" — and it is what the player
	// reads in the illegal_block sentence. Empty falls back to a
	// generic phrase rather than to a rule the client would have to
	// re-derive (ADR 0045 §6). A Limit rule's sentence is built from
	// its bound ("No more than one creature can block each combat"),
	// and a Label there replaces that whole clause.
	Label string
}

// CatalogBlockRules returns the block rules a battlefield permanent
// with the given catalog key imposes, or nil. carddef.go sets it from
// `CardDef.BlockRules`, which `effects.Spec.BlockRules` and a token
// template's BlockRules slot fill (ADR 0045 addendum, amendment of
// 2026-09-24). Build a rule with the constructors in
// cards/effects/block_rules.go rather than by hand.
//
// Tests stub this directly, as keywords_test.go stubs
// CatalogPrintedKeywords.
//
// Keyed by CatalogAbilityKey, not CatalogKey: a block rule is a static
// ability of the permanent that prints it, so a Legolas Greenleaf that
// has lost all its abilities imposes nothing (CR 613.1f), while an
// Equipment's rule is unaffected by the equipped creature losing ITS
// abilities — the rule belongs to the Equipment.
var CatalogBlockRules func(key string) []BlockRule

// forEachBlockRuleLocked walks every block rule on the battlefield in
// battlefield order, calling fn until it returns false. Allocation-free
// beyond what the hook itself returns, because it sits on the block
// check that runs once per (attacker, blocker) pair the enumerator
// considers.
//
// Caller must hold g.mu (read or write) with fresh layers. Reads only.
func (g *Game) forEachBlockRuleLocked(fn func(rule BlockRule, source *Card) bool) {
	if CatalogBlockRules == nil {
		return
	}
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			src := &g.Battlefield.Cards[i]
			// The empty KEY is the skip, not an empty oracle ID: a
			// token has a catalog key of its own since #521, and
			// Avatar Kuruk's Spirit token ("can't block or be blocked
			// by non-Spirit creatures") is a token that prints a pair
			// rule. ADR 0083 decision 3.
			key := catalogAbilityKeyOf(src)
			if key == "" {
				continue
			}
			for _, r := range CatalogBlockRules(key) {
				if !fn(r, src) {
					return
				}
			}
		}
	}
	// ADR 0114 §5: an emblem's block rules, after the battlefield (CR
	// 114.4 — an emblem's abilities function in the command zone). The
	// emblem is the rule's source, so a scope reads "your" off its
	// controller, which is its owner and never changes (CR 114.2): the
	// Ring's "your Ring-bearer can't be blocked by creatures with
	// greater power". CatalogKey, not CatalogAbilityKey: nothing can
	// name an emblem to remove its abilities.
	g.forEachCommandSourceLocked(func(src *Card) bool {
		key := CatalogKey(*src)
		if key == "" {
			return true
		}
		for _, r := range CatalogBlockRules(key) {
			if !fn(r, src) {
				return false
			}
		}
		return true
	})
}

// blockRuleRefusalLocked is slot 4 of BlockPairRefusalLocked: the
// first pair rule on the battlefield that refuses this pair, or
// BlockOK. The refusal names the permanent the rule was read from as
// its Source — the Equipment, the lord, the attacker itself — because
// that is the card the player has to answer, and it is the one thing
// the engine knows about a rule that the client cannot derive.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) blockRuleRefusalLocked(attacker, blocker *Card) BlockRefusal {
	out := BlockOK
	refuse := func(r BlockRule, source *Card) bool {
		if r.Pair == nil || !r.Pair(g, attacker, blocker, source) {
			return true
		}
		reason := r.Reason
		if reason == "" {
			reason = BlockReasonCantBeBlockedBy
		}
		out = BlockRefusal{Reason: reason, Label: r.Label}
		if source != nil {
			out.Source = source.InstanceID
		}
		return false
	}
	g.forEachBlockRuleLocked(refuse)
	if out.Legal() {
		g.forEachScopedBlockRuleLocked(refuse)
	}
	return out
}

// blockerBoundsLocked reports how many creatures may block `attacker`:
// `min` is the fewest a legal declaration may use and `max` the most,
// with 0 meaning "no bound" on either end. `src` is the permanent
// imposing the tighter of the two — the minimum's source when there is
// a minimum, the maximum's otherwise, and uuid.Nil when neither binds.
//
// Menace (CR 702.111b) is built in as a minimum of 2 rather than
// written as a catalog rule, because it is a keyword every card gets
// through Characteristic.Abilities and there is no source permanent to
// read it from but the attacker itself. Rules add their own bounds on
// top: Pathrazer of Ulamog's minimum of 3, Hungering Hydra's maximum
// of 1. This replaced BlockerCountValid's menace-only
// answer, which is gone (ADR 0045 addendum, Decision 12).
//
// A minimum greater than the maximum makes the attacker unblockable —
// a menace creature wearing Vorrac Battlehorns. That is not an error:
// blockerCountValidLocked refuses every non-empty set for it, and
// "no blockers" stays legal, as it always is.
//
// nil attacker has no bounds. Caller must hold g.mu with fresh
// layers — HasKeyword reads the effective characteristic.
func (g *Game) blockerBoundsLocked(attacker *Card) (min, max int) {
	if attacker == nil {
		return 0, 0
	}
	if HasKeyword(attacker, "menace") {
		min = 2
	}
	bound := func(r BlockRule, source *Card) bool {
		if r.Count == nil {
			return true
		}
		lo, hi := r.Count(g, attacker, source)
		if lo > min {
			min = lo
		}
		if hi > 0 && (max == 0 || hi < max) {
			max = hi
		}
		return true
	}
	g.forEachBlockRuleLocked(bound)
	g.forEachScopedBlockRuleLocked(bound)
	return min, max
}

// blockerCountValidLocked reports whether `n` creatures blocking
// `attacker` is a legal COUNT (CR 509.1b). It is the whole-declaration
// half of block legality; the per-pair half is
// BlockPairRefusalLocked.
//
// An empty block is always legal: "no blockers" is a valid outcome for
// any attacker, and a minimum only ever says how many it takes to
// block at all.
//
// Caller must hold g.mu with fresh layers.
func (g *Game) blockerCountValidLocked(attacker *Card, n int) bool {
	if attacker == nil || n <= 0 {
		return true
	}
	min, max := g.blockerBoundsLocked(attacker)
	if min > 0 && n < min {
		return false
	}
	if max > 0 && n > max {
		return false
	}
	return true
}

// blockLimitRefusalLocked is the whole-combat half of block legality
// (CR 509.1b, #1507): the first Limit rule that `after` — the block
// assignment the action would leave behind — breaks, or nil.
//
// A rule is broken when it counts MORE blockers in `after` than its
// bound AND more than it counts in `base`, the assignment the action
// starts from. The second half is what keeps the check to what the
// action changes, as the per-attacker count bounds are kept to the
// attackers it touches: an Arbiter that arrives after two creatures
// have blocked does not unmake either block, and re-pointing one of
// them is not refused for a count it does not raise.
//
// Every stored block counts, whoever declared it. This engine stages
// each defender's declaration separately (Decision 38), so under a
// combat-wide limit the first defender to block uses it up and a
// second defender's block is refused — the rules have every defending
// player declare at once, and first-come is the one order a staged
// declaration can give.
//
// A LimitPerDefender rule (Mirri, #1534) is the same judgement made
// once per defending player: each group of blockers is counted against
// its own bound, and the raise-the-count rule is applied per group, so
// one opponent's block never uses up another's.
//
// `decls` is the declaration being judged, used only to name a blocker
// from it — the first entry the broken rule counts, in a group it
// breaks — so the client has a card to highlight.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) blockLimitRefusalLocked(base, after blockAssignment, decls []BlockDeclaration) *BlockRefusedError {
	var out *BlockRefusedError
	check := func(r BlockRule, source *Card) bool {
		if r.Limit == nil {
			return true
		}
		var broken, baseT map[uuid.UUID]blockLimitTally
		for key, t := range g.blockLimitTallyLocked(r, source, after) {
			if t.bound <= 0 || t.n <= t.bound {
				continue
			}
			if baseT == nil {
				baseT = g.blockLimitTallyLocked(r, source, base)
			}
			if t.n <= baseT[key].n {
				continue
			}
			if broken == nil {
				broken = map[uuid.UUID]blockLimitTally{}
			}
			broken[key] = t
		}
		if len(broken) == 0 {
			return true
		}
		bound := 0
		var blocker, attacker *Card
		for _, d := range decls {
			b := findBattlefieldCard(g, d.Blocker)
			if b == nil || r.Limit(g, b, source) <= 0 {
				continue
			}
			if t, ok := broken[r.limitGroup(b)]; ok {
				blocker, attacker, bound = b, findBattlefieldCard(g, d.Attacker), t.bound
				break
			}
		}
		if bound == 0 {
			// No entry in the declaration is in a broken group, which
			// a raised count should make impossible; report the
			// tightest broken bound rather than none.
			for _, t := range broken {
				if bound == 0 || t.bound < bound {
					bound = t.bound
				}
			}
		}
		refusal := BlockRefusal{Reason: BlockReasonDeclarationLimit, N: bound, Label: r.Label}
		if source != nil {
			refusal.Source = source.InstanceID
		}
		out = g.blockRefusedErrorLocked(attacker, blocker, refusal)
		return false
	}
	g.forEachBlockRuleLocked(check)
	if out == nil {
		g.forEachScopedBlockRuleLocked(check)
	}
	return out
}

// blockLimitTally is one group's count under a Limit rule: how many
// blockers the rule counts, and the bound they share — the smallest
// any of them reported.
type blockLimitTally struct{ bound, n int }

// limitGroup is the group a counted blocker falls in: its controller
// for a LimitPerDefender rule, one shared group (uuid.Nil) otherwise.
func (r BlockRule) limitGroup(blocker *Card) uuid.UUID {
	if r.LimitPerDefender && blocker != nil {
		return blocker.Controller
	}
	return uuid.Nil
}

// blockLimitTallyLocked counts the blockers in `assign` that the Limit
// rule `r` counts, per group (limitGroup). A group no blocker counts
// in is absent; nil when none counts at all.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) blockLimitTallyLocked(r BlockRule, source *Card, assign blockAssignment) map[uuid.UUID]blockLimitTally {
	var out map[uuid.UUID]blockLimitTally
	for blockerID := range assign {
		b := findBattlefieldCard(g, blockerID)
		if b == nil {
			continue
		}
		lim := r.Limit(g, b, source)
		if lim <= 0 {
			continue
		}
		if out == nil {
			out = map[uuid.UUID]blockLimitTally{}
		}
		key := r.limitGroup(b)
		t := out[key]
		t.n++
		if t.bound == 0 || lim < t.bound {
			t.bound = lim
		}
		out[key] = t
	}
	return out
}

// blockerShadowAgainstLocked reports whether `blocker`'s own rules let it block
// a creature with shadow "as though it had shadow" (BlockRule.
// ShadowAgainstShadow): Heartwood Dryad. Read off the blocker's catalog entry
// alone, and by CatalogAbilityKey, so a creature that has lost all its
// abilities has lost the waiver (CR 613.1f).
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) blockerShadowAgainstLocked(blocker *Card) bool {
	if blocker == nil || CatalogBlockRules == nil {
		return false
	}
	if key := catalogAbilityKeyOf(blocker); key != "" {
		for _, r := range CatalogBlockRules(key) {
			if r.ShadowAgainstShadow {
				return true
			}
		}
	}
	// An Aura attached to the blocker may print the same waiver for its host
	// (BlockRule.ShadowForHost, Aether Web).
	for _, id := range g.AttachmentsOf(blocker.InstanceID) {
		aura := findBattlefieldCard(g, id)
		if aura == nil {
			continue
		}
		akey := catalogAbilityKeyOf(aura)
		if akey == "" {
			continue
		}
		for _, r := range CatalogBlockRules(akey) {
			if r.ShadowForHost {
				return true
			}
		}
	}
	return false
}

// blockerReachAgainstLocked reports whether `blocker`'s own rules let it
// block `attacker` "as though it had reach" (BlockRule.ReachAgainst,
// #6250): Dragon Hunter's Dragons. Read off the blocker's catalog entry
// alone, so no other permanent's rule can grant it, and by
// CatalogAbilityKey, so a creature that has lost all its abilities has
// lost the waiver (CR 613.1f).
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) blockerReachAgainstLocked(blocker, attacker *Card) bool {
	if blocker == nil || attacker == nil || CatalogBlockRules == nil {
		return false
	}
	key := catalogAbilityKeyOf(blocker)
	if key == "" {
		return false
	}
	for _, r := range CatalogBlockRules(key) {
		for _, q := range r.ReachAgainst {
			if q.matchesLocked(g, attacker) {
				return true
			}
		}
	}
	return false
}
