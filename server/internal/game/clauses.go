package game

import "github.com/google/uuid"

// clauses.go — #764 / ADR 0065 §§1-2: the ONE walk over an
// announcement's target clauses.
//
// An announcement (a cast at CR 601.2c, a trigger at CR 603.3d, an
// activation at CR 602.2b) has an ordered list of target STEPS. Each
// step is one clause of one mode occurrence, and the player answers
// the steps in order. For the overwhelmingly common case — a
// non-modal card with one clause — the list has exactly one entry
// and everything below is the old behaviour with n == 1.
//
// The three things that read this list:
//
//   - the announce gate (validateAnnouncedTargetsLocked), which
//     checks each pick against ITS OWN clause rather than against a
//     union, which is the whole point of #764;
//   - the CR 608.2b re-check, through clauseForRefLocked, so a
//     second slot that stopped qualifying is skipped at resolution
//     without the card file re-implementing the predicate;
//   - the projection and the pickers (protocol, legal, the client),
//     which walk the same steps to ask the same questions.

// AnnouncedClause is one target step of an announcement: which mode
// occurrence it belongs to, which clause of that occurrence's clause
// list it is, and the clause itself.
type AnnouncedClause struct {
	// Mode is the index into the announced mode list (the
	// OCCURRENCE). 0 for a non-modal announcement.
	Mode int

	// Option is the ModeSpec option index chosen at that occurrence,
	// or -1 for a non-modal announcement. Two occurrences of a
	// repeated mode (CR 700.2d) share an Option and differ in Mode.
	Option int

	// Slot is the clause index within that occurrence's clause list.
	Slot int

	// Clause is the predicate and count for this step, by VALUE with
	// its own Rest cleared: a step is one clause, and holding a copy
	// is what lets the X-count resolution (CountFromX) rewrite a
	// step's Min / Max without touching the catalog's shared spec.
	Clause TargetClause
}

// AnnouncedClauses lists an announcement's target steps in the order
// they are chosen.
//
// `spec` is the card-level / ability-level clause list; when it is
// non-nil it wins outright and the announcement is a single
// occurrence (Mode 0, Option -1). Otherwise the modal path applies:
// one occurrence per entry of `modes`, in announce order, each
// contributing its option's clause list. A modal card with a
// card-level spec (nothing in the catalog declares both, and
// effects.Register refuses it) would use the card-level one.
//
// Pure: takes no lock and touches no game state, so the client's
// step list and the server's gate are demonstrably the same walk.
func AnnouncedClauses(spec *TargetSpec, ms *ModeSpec, modes []int) []AnnouncedClause {
	if spec != nil {
		n := spec.ClauseCount()
		out := make([]AnnouncedClause, 0, n)
		for i := 0; i < n; i++ {
			out = append(out, AnnouncedClause{Mode: 0, Option: -1, Slot: i, Clause: clauseValue(spec, i)})
		}
		return out
	}
	if ms == nil {
		return nil
	}
	var out []AnnouncedClause
	for occ, opt := range modes {
		if opt < 0 || opt >= len(ms.Options) {
			continue
		}
		t := ms.Options[opt].Targets
		for i := 0; i < t.ClauseCount(); i++ {
			out = append(out, AnnouncedClause{Mode: occ, Option: opt, Slot: i, Clause: clauseValue(t, i)})
		}
	}
	return out
}

// itemAnnouncedClauses is the steps an item on the stack was
// announced under. A spell's specs are looked up from the catalog by
// oracle ID (they are catalog data and a restored binary re-derives
// them); an ability's ride the item.
//
// Caller must hold g.mu.
func (g *Game) itemAnnouncedClauses(item *StackItem) []AnnouncedClause {
	if item == nil {
		return nil
	}
	spec, ms := item.targetSpec, item.modeSpec
	if spec == nil && ms == nil && item.Kind == StackItemSpell {
		oracle := g.oracleKeyOfStackItemLocked(item)
		if oracle != "" {
			spec = castTargetSpecForItem(oracle, item)
			ms = ModeSpecFor(oracle)
		}
	}
	steps := AnnouncedClauses(spec, ms, item.Modes)
	// #1559: an X-bounded clause is re-checked under the X the item
	// was announced with, which is the one it was validated under. ADR
	// 0109 §9: a clause bounded by the counters removed reads them off
	// the item's payment record (CR 608.2b), which a CR 707.10 copy
	// carries too.
	bindStepsBound(steps, AnnouncedBound{X: item.XValue, CountersRemoved: item.Paid.CountersRemoved})
	// #10009: an X-counted clause ("up to X target …", CountFromX) is
	// counted by the X the item was announced with, as the cast walk
	// counts it, not by the printed 1/1. Without this every retarget or
	// copy re-target of a spell announced with two or more targets fails
	// the count gate, since a retarget (CR 115.7) changes targets one for
	// one and keeps their number.
	resolveStepCountsFromX(steps, item.XValue)
	// #2055: "… they control" on an opponent's clause reads the opponent
	// who chose it, at the re-check and at a retarget alike.
	bindStepChoosers(steps, item.TargetChoosers)
	// S10-09: a rolled relation reads the rolls the walk stamped.
	bindStepRolls(steps, item.CastValues)
	return steps
}

// oracleKeyOfStackItemLocked is the catalog key of the card behind a
// stack item, or "". Caller must hold g.mu.
func (g *Game) oracleKeyOfStackItemLocked(item *StackItem) string {
	if item == nil || item.SourceCardID == uuid.Nil {
		return ""
	}
	if c := g.findCardByIDLocked(item.SourceCardID); c != nil {
		return catalogKeyOf(c)
	}
	return ""
}

// clauseForRefLocked finds the clause a ref was announced under, or
// nil when the item carries no structured clause list (a free-form
// S13.1 announcement, where the re-check is existence only).
//
// Caller must hold g.mu.
func (g *Game) clauseForRefLocked(item *StackItem, ref TargetRef) *TargetClause {
	steps := g.itemAnnouncedClauses(item)
	for i := range steps {
		if steps[i].Mode == ref.Mode && steps[i].Slot == ref.Slot {
			return &steps[i].Clause
		}
	}
	return nil
}

// clauseValue is clause i of a statement as a standalone value: the
// predicate and count, with the statement's tail dropped so nothing
// downstream can mistake it for the clause's own.
func clauseValue(spec *TargetSpec, i int) TargetClause {
	c := *spec.Clause(i)
	c.Rest = nil
	return c
}

// assignAnnouncedSlots stamps (Mode, Slot) onto refs that carry
// none, by filling the steps in printed order, and returns the
// annotated copy.
//
// This is the compatibility half of #764 (ADR 0065 §2). Every ref
// that predates the change — in a snapshot, from an older client,
// from a test fixture, from the bot enumerator — carries the zero
// value for both, and for the overwhelmingly common one-step
// announcement the zero value is already right. The cases it has to
// answer are the two where it is not: a modal card whose TARGETING
// mode is not the first chosen one (Scour for Scrap's "choose one or
// both", where the target belongs to occurrence 1), and a
// multi-clause card whose caller listed the picks in printed order
// without saying so.
//
// A ref that already names a step is left alone, and one ref naming
// a step turns the whole announcement strict — a caller that
// annotates one must annotate all, because a half-annotated list is
// not something the greedy fill can read.
//
// This fill only counts, so it cannot pass over an optional clause the
// caller left empty. An announcement made against the board uses
// fitAnnouncedSlotsLocked, which can (#4497).
func assignAnnouncedSlots(steps []AnnouncedClause, targets []TargetRef) []TargetRef {
	if len(steps) == 0 || len(targets) == 0 || !refsUnannotated(targets) {
		return targets
	}
	out := append([]TargetRef(nil), targets...)
	cursor, filled := 0, 0
	for i := range out {
		if out[i].Kind == TargetSelf || out[i].Kind == TargetNone {
			continue
		}
		// Advance past every step already full. Max 0 is unbounded,
		// so such a step never fills and swallows the rest.
		for cursor < len(steps)-1 {
			max := steps[cursor].Clause.Max
			if max > 0 && filled >= max {
				cursor++
				filled = 0
				continue
			}
			break
		}
		out[i].Mode, out[i].Slot = steps[cursor].Mode, steps[cursor].Slot
		filled++
	}
	return out
}

// refsUnannotated reports whether no ref names a step: every one is
// at (Mode 0, Slot 0), which is also how a list reads whose picks all
// answer the first step, since the wire omits a zero.
func refsUnannotated(targets []TargetRef) bool {
	for _, t := range targets {
		if t.Mode != 0 || t.Slot != 0 {
			return false
		}
	}
	return true
}

// fitSearchBudget caps the calls fitAnnouncedSlotsLocked's search
// makes. Real announcements need a few dozen at most; past the cap
// the plain fill's answer stands.
const fitSearchBudget = 4096

// fitAnnouncedSlotsLocked is assignAnnouncedSlots for an announcement
// checked against the board (#4497). When no ref names its step, each
// ref is filed under the first step, in printed order, whose clause it
// is a legal target for, such that every step's count can still be
// met.
//
// The plain fill fills each step to its maximum before it moves on,
// so a ref meant for a later clause lands in an earlier optional one.
// Meager Meal with its "up to one target creature" left empty and its
// "target player" answered filed the player under the creature clause,
// and the gate refused the cast. Under CR 601.2c a player announces
// how many targets a variable count gets before choosing them, and
// "up to one" allows none; each target chosen answers one instance of
// the word "target". So the player belongs to the clause that asked
// for a player.
//
// The search tries the plain fill's order first: stay on the current
// step while it has room, else move to the next. It backs up only when
// that order breaks a clause's predicate or count, so a list the plain
// fill filed legally is filed the same way. When no filing fits, the
// plain fill's answer is returned and the gate refuses it as before.
//
// A stamped list (CastSpellParams.TargetsStamped: the caller sent a
// `slot` or `mode`, as the browser client always does) is read exactly
// as given, zeros included. Each pick is filed under the clause it was
// chosen for, and a pick that clause refuses is refused by the gate
// rather than moved to another one. So is a list with any nonzero Slot
// or Mode, as the plain fill leaves it.
//
// An unstamped list can't say "every pick answers the first step"
// apart from "I didn't say", since the wire omits a zero (the bot
// enumerator and the MCP seat send none). That reading is tried first,
// so it wins whenever it is legal; only a list it would refuse is
// filed further on. A pick legal under two clauses goes under the
// earlier one, so a caller that means the later one must say so with
// `slot` (docs/protocol.md).
//
// Caller must hold g.mu.
func (g *Game) fitAnnouncedSlotsLocked(src TargetSource, steps []AnnouncedClause, targets []TargetRef, stamped bool) []TargetRef {
	if stamped {
		return targets
	}
	plain := assignAnnouncedSlots(steps, targets)
	if len(steps) < 2 || !refsUnannotated(targets) {
		return plain
	}
	var picks []int // indexes into targets of the refs that answer a step
	for i, t := range targets {
		if t.Kind == TargetPlayer || t.Kind == TargetCard {
			picks = append(picks, i)
		}
	}
	if len(picks) == 0 {
		return plain
	}
	mins := make([]int, len(steps))
	for i := range steps {
		mins[i] = g.clauseMinLocked(src.Controller, &steps[i].Clause)
	}
	// restOptional[i]: every step after i may be left empty.
	restOptional := make([]bool, len(steps))
	restOptional[len(steps)-1] = true
	for i := len(steps) - 2; i >= 0; i-- {
		restOptional[i] = restOptional[i+1] && mins[i+1] == 0
	}
	at := make([]int, len(picks)) // the step each pick is filed under
	budget := fitSearchBudget
	var fit func(r, step, filled int) bool
	fit = func(r, step, filled int) bool {
		if budget == 0 {
			return false
		}
		budget--
		if r == len(picks) {
			return filled >= mins[step] && restOptional[step]
		}
		t := targets[picks[r]]
		if c := &steps[step].Clause; (c.Max == 0 || filled < c.Max) && g.targetLegalLocked(src, c, t) {
			at[r] = step
			if fit(r+1, step, filled+1) {
				return true
			}
		}
		if filled < mins[step] {
			return false
		}
		for next := step + 1; next < len(steps); next++ {
			if g.targetLegalLocked(src, &steps[next].Clause, t) {
				at[r] = next
				if fit(r+1, next, 1) {
					return true
				}
			}
			// A required step can't be passed over.
			if mins[next] > 0 {
				break
			}
		}
		return false
	}
	if !fit(0, 0, 0) {
		return plain
	}
	out := append([]TargetRef(nil), targets...)
	for r, i := range picks {
		out[i].Mode, out[i].Slot = steps[at[r]].Mode, steps[at[r]].Slot
	}
	return out
}

// resolveStepCountsFromX rewrites every X-counted step's Min / Max to
// the announced X (S22's CountFromX, which lives on a clause and so
// may live on a MODE's clause — Heliod's Intervention) and returns
// the indices of the steps it rewrote. The steps hold clause copies,
// so this never touches the catalog.
//
// The returned indices matter because Max 0 means UNBOUNDED
// everywhere else in a clause, so an X of zero cannot be enforced by
// the ordinary count check — announcing X=0 would buy an unbounded
// clause for free, which is the exact shape of the bug CountFromX
// exists to close (#259). The caller checks those steps for an exact
// count of X ("at most X" for a clause marked UpToX, see
// xCountMismatch).
func resolveStepCountsFromX(steps []AnnouncedClause, x int) []int {
	var out []int
	for i := range steps {
		if !steps[i].Clause.CountFromX {
			continue
		}
		n := x * steps[i].Clause.xFactor()
		steps[i].Clause.Min, steps[i].Clause.Max = n, n
		if steps[i].Clause.UpToX {
			// "Up to X": the ceiling is X and zero is allowed. UpToX
			// stays set for the caller, which checks the count against
			// it (Max 0 reads as unbounded when X is 0).
			steps[i].Clause.Min = 0
		}
		steps[i].Clause.CountFromX = false
		out = append(out, i)
	}
	return out
}

// xCountMismatch reports whether an X-counted step (an index
// resolveStepCountsFromX returned) was answered with the wrong number of
// targets: exactly X, or at most X for an "up to X" clause.
func xCountMismatch(step AnnouncedClause, targets []TargetRef, x int) (n int, bad bool) {
	n = stepTargetCount(step, targets)
	want := x * step.Clause.xFactor()
	if step.Clause.UpToX {
		return n, n > want
	}
	return n, n != want
}

// xFactor is the multiplier a CountFromX clause applies to X: XFactor,
// or 1 when it is unset ("twice X", Erebos's Intervention, #5514).
// Nil-safe.
func (s *TargetSpec) xFactor() int {
	if s == nil || s.XFactor < 1 {
		return 1
	}
	return s.XFactor
}

// XFactorOf is xFactor for the bot's enumerator and the view.
func XFactorOf(s *TargetSpec) int { return s.xFactor() }

// resolveStepCountsFromCounters rewrites every step counted by the
// counters an activation's cost removes (CountFromCountersRemoved,
// #5602) to exactly that many targets, and returns their indices for
// the exact-count check (CR 601.2c, 602.2b). The steps hold clause
// copies, so nothing mutates the catalog's clause.
func resolveStepCountsFromCounters(steps []AnnouncedClause, removed int) []int {
	var out []int
	for i := range steps {
		if !steps[i].Clause.CountFromCountersRemoved {
			continue
		}
		steps[i].Clause.Min, steps[i].Clause.Max = removed, removed
		steps[i].Clause.CountFromCountersRemoved = false
		out = append(out, i)
	}
	return out
}

// stepTargetCount counts the refs that answer one step.
func stepTargetCount(step AnnouncedClause, targets []TargetRef) int {
	n := 0
	for _, t := range targets {
		if t.Kind == TargetSelf || t.Kind == TargetNone {
			continue
		}
		if t.Mode == step.Mode && t.Slot == step.Slot {
			n++
		}
	}
	return n
}

// validateAnnouncedTargetsLocked is the announce-time gate
// (CR 601.2c / 602.2b / 603.3d) over a clause list.
//
// Every ref names a step by (Mode, Slot); a ref naming a step that
// does not exist is ErrInvalidParam. Within a step the count must
// fall within the clause's Min..Max, each pick must be legal under
// THAT clause, and (unless AllowSame) no two picks may name the same
// object. A clause marked Distinct may not repeat any object picked
// for an EARLIER step.
//
// Refs must arrive in step order — the order the picker asks in and
// the order a positional card file reads item.Targets in. Out-of-
// order refs are ErrInvalidParam rather than silently re-sorted: a
// client that sends them is confused about which slot it is filling,
// and quietly fixing it would put the biter in the victim's slot.
//
// Self / None placeholders are skipped, as they always were.
//
// Caller must hold g.mu.
func (g *Game) validateAnnouncedTargetsLocked(src TargetSource, steps []AnnouncedClause, targets []TargetRef) error {
	return g.validateAnnouncedTargetsWithLocked(src, steps, targets, nil)
}

// validateAnnouncedTargetsWithLocked is the same walk with the
// per-ref PREDICATE check waivable — the one thing #1196's CR 115.7
// retarget needed that the announce gate could not say.
//
// CR 115.7c lets a player who is choosing new targets leave any
// number of them unchanged "even if those targets would be illegal",
// so a retarget runs the predicate on the slots that CHANGED and
// waives it on the ones that did not. Everything else — step
// membership and order, counts, AllowSame, Distinct — is checked over
// the whole list exactly as it is at announce, which is CR 115.7c's
// "must not cause any unchanged targets to become illegal".
//
// `waive` is called with the ref's index in `targets` and the ref;
// nil waives nothing, which is every announce caller.
//
// Caller must hold g.mu.
func (g *Game) validateAnnouncedTargetsWithLocked(src TargetSource, steps []AnnouncedClause, targets []TargetRef, waive func(i int, t TargetRef) bool, prior ...[]TargetRef) error {
	if len(steps) == 0 {
		// No structured clause list: the S13.1 free-form path, which
		// accepts whatever the client sent.
		return nil
	}
	counts := make([]int, len(steps))
	earlier := make(map[uuid.UUID]bool, len(targets))
	perStep := make([]map[uuid.UUID]bool, len(steps))
	// #1559: per step, the set-rule key each pick holds and whether
	// that pick's predicate was waived (an unchanged retarget slot).
	keys := make([]map[string]bool, len(steps))
	// #1807: the same, for the sameness rule, as a list — a pick must
	// agree with every earlier one, not just be unseen.
	type heldKey struct {
		key    string
		waived bool
	}
	sameKeys := make([][]heldKey, len(steps))
	// #4616: per step, the total of its picks' values under a total
	// rule, and whether any pick of the step was not waived — only a
	// set this announcement (or retarget) changed is judged.
	totals := make([]int, len(steps))
	totalChanged := make([]bool, len(steps))
	cursor := 0
	for i, t := range targets {
		if t.Kind == TargetSelf || t.Kind == TargetNone {
			continue
		}
		if t.Kind != TargetPlayer && t.Kind != TargetCard {
			return ErrInvalidParam
		}
		idx := -1
		for i := cursor; i < len(steps); i++ {
			if steps[i].Mode == t.Mode && steps[i].Slot == t.Slot {
				idx = i
				break
			}
		}
		if idx < 0 {
			return ErrInvalidParam
		}
		// Moving the cursor forward is what enforces step order: a
		// ref for a step already passed can no longer be matched.
		// Every step the cursor leaves behind is finished, so its
		// picks become "earlier" for a later Distinct clause.
		if idx > cursor {
			for i := cursor; i < idx; i++ {
				for id := range perStep[i] {
					earlier[id] = true
				}
			}
			cursor = idx
		}
		clause := &steps[idx].Clause
		if perStep[idx] == nil {
			perStep[idx] = make(map[uuid.UUID]bool, 2)
		}
		if !clause.AllowSame && perStep[idx][t.ID] {
			return ErrInvalidParam
		}
		if clause.Distinct && earlier[t.ID] {
			return ErrInvalidParam
		}
		perStep[idx][t.ID] = true
		counts[idx]++
		waived := waive != nil && waive(i, t)
		if !waived && !g.targetLegalLocked(src, clause, t) {
			return ErrIllegalTarget
		}
		if clause.Relation != nil {
			anchorChanged := false
			for j, a := range targets {
				if a.Mode == t.Mode && a.Slot == clause.Relation.Slot && (waive == nil || !waive(j, a)) {
					anchorChanged = true
				}
			}
			checkRelation := !waived || anchorChanged
			// CR 115.7c permits an unchanged target that was already
			// illegal before this retarget. A new anchor must not make
			// a previously legal dependent illegal.
			if waived && anchorChanged && len(prior) > 0 &&
				(!g.targetLegalLocked(src, clause, t) || !g.TargetRelationMatchesForEffect(clause, t, prior[0])) {
				checkRelation = false
			}
			if checkRelation && !g.TargetRelationMatchesForEffect(clause, t, targets) {
				return ErrIllegalTarget
			}
		}
		// #1559, CR 601.2c: the clause's rule about the SET. Checked
		// over the whole list — a retarget may not move a slot onto a
		// key an unchanged slot holds (CR 115.7c's "must not cause
		// any unchanged targets to become illegal") — but two
		// UNCHANGED slots that already collide are left alone: CR
		// 115.7c lets them stay even if illegal, and it is not the
		// retarget's doing.
		if k, ok := g.targetDifferenceKeyLocked(clause, t); ok {
			if keys[idx] == nil {
				keys[idx] = make(map[string]bool, 2)
			}
			if prevWaived, seen := keys[idx][k]; seen && !(prevWaived && waived) {
				return targetSetError(clause.Different)
			}
			keys[idx][k] = waived
		}
		// #1807, CR 601.2c: the sameness rule — every pick of the
		// clause shares one key ("from a single graveyard"). Judged
		// pairwise over the final list, so a retarget that moves
		// EVERY slot to another graveyard is legal (CR 115.7e), while
		// one that moves some of them away from the unchanged ones is
		// not (CR 115.7d). Two unchanged slots that disagree are left
		// alone, as above.
		if k, ok := g.targetSamenessKeyLocked(clause, t); ok {
			for _, prev := range sameKeys[idx] {
				if prev.key != k && !(prev.waived && waived) {
					return targetSameError(clause.Same)
				}
			}
			sameKeys[idx] = append(sameKeys[idx], heldKey{key: k, waived: waived})
		}
		// #4616, CR 601.2c: the total rule — the picks' values summed
		// may not exceed the printed ceiling ("total mana value 6 or
		// less"). A card whose value cannot be read fits no total. An
		// unchanged retarget slot is counted as it is now but not
		// refused on its own (CR 115.7d), and the sum is judged over
		// the final list (CR 115.7e).
		if clause.Total != nil && t.Kind == TargetCard {
			v, ok := g.targetTotalValueLocked(clause, t)
			if !ok && !waived {
				return targetTotalError(clause.Total)
			}
			totals[idx] += v
			if !waived {
				totalChanged[idx] = true
			}
		}
	}
	for i := range steps {
		c := &steps[i].Clause
		if counts[i] < g.clauseMinLocked(src.Controller, c) || (c.Max > 0 && counts[i] > c.Max) {
			return ErrInvalidParam
		}
		if c.Total != nil && totalChanged[i] && totals[i] > c.Total.Max {
			return targetTotalError(c.Total)
		}
	}
	return nil
}

// anyClauseUnfillableLocked reports whether some REQUIRED clause of
// the list has no legal target at all right now — CR 603.3d's
// "removed from the stack" test for a triggered ability, and the
// gate the cast / activation offer uses.
//
// A clause with Min 0 ("up to one target") is never unfillable: the
// announcement is legal with nothing chosen for it.
//
// Caller must hold g.mu.
func (g *Game) anyClauseUnfillableLocked(src TargetSource, steps []AnnouncedClause) bool {
	for i := range steps {
		c := &steps[i].Clause
		min := g.clauseMinLocked(src.Controller, c)
		if min <= 0 {
			continue
		}
		lt := g.LegalTargetsForAnnouncedClauseForEffect(src, steps, i, nil)
		if g.fillableCountLocked(c, lt) < min {
			return true
		}
	}
	return false
}

// TargetClauseBeneficial reports whether the target `ref` of this item
// was picked under a clause declared Beneficial (TargetSpec.Beneficial,
// #6572): its effect helps what it picks, or leaves it as it was (Satya,
// Aetherflux Genius's token copy of target creature you control). The
// clause is the one the item was announced under; an item that carries
// none (a hand-built one) reads its triggered row's. #7822: smart
// auto-pass reads it so a trigger of the seat's own aimed at the seat's
// creature to help it is no threat to that creature.
//
// Pure: takes no lock.
func (s *StackItem) TargetClauseBeneficial(ref TargetRef) bool {
	if s == nil {
		return false
	}
	spec, ms := s.targetSpec, s.modeSpec
	if spec == nil && ms == nil && s.Kind == StackItemTriggered && s.Params.Ability != nil {
		if row, _, outcome := resolveTriggeredAbilityRef(*s.Params.Ability); outcome != abilityRefLost && row.TargetsFrom == nil {
			spec, ms = row.Targets, row.Modes
		}
	}
	return AnnouncedTargetBeneficial(spec, ms, s.Modes, ref)
}

// AnnouncedTargetBeneficial is TargetClauseBeneficial for an announcement
// that is not an item yet: whether `ref` is picked under a clause of it
// declared Beneficial (#7752, a move the enumerator is still building).
//
// Pure: takes no lock.
func AnnouncedTargetBeneficial(spec *TargetSpec, ms *ModeSpec, modes []int, ref TargetRef) bool {
	for _, step := range AnnouncedClauses(spec, ms, modes) {
		if step.Mode == ref.Mode && step.Slot == ref.Slot {
			return step.Clause.Beneficial
		}
	}
	return false
}
