package game

import (
	"slices"

	"github.com/google/uuid"
)

// opponent_target.go — #2055, ADR 0019's 2026-10-16 amendment: "target
// … of an opponent's choice" (Nova Pentacle, Evangelize, Volcanic
// Offering, Arena, Cuombajj Witches, Mausoleum Turnkey).
//
// The rulings say the same thing for every such card: as the spell or
// ability is put on the stack, its controller chooses an opponent, and
// that opponent chooses the target (Nova Pentacle, Evangelize, Preacher;
// CR 601.2c via CR 602.2b for an activation, CR 603.3d for a trigger).
// The controller still controls the spell or ability and is still the
// player targeting it, so legality is judged for the controller: an
// opponent cannot name their own hexproof creature (Cuombajj Witches).
// With several such clauses the controller may name the same opponent
// or different ones (Volcanic Offering), and the choice of opponent is
// part of the announcement: a retarget keeps it (Magus of the Arena).
//
// # A spell or an activation is PARKED, the shape #1397 built
//
// castSpellLocked and activateCatalogAbilityLocked validate the whole
// announcement with the opponent's clauses left out (the controller's
// payload names targets for their own clauses only), and then, at the
// point where the CR 903.9 commander question parks an announcement and
// before anything is paid, park it on the first unanswered clause:
//
//  1. If more than one opponent could fill the clause, the controller is
//     asked which opponent (an ordinary choose-a-player option pick).
//     Only opponents who could fill it are offered: an opponent with no
//     creature cannot choose "target creature … they control", and an
//     announcement that names them could not be completed (CR 601.2c).
//     With exactly one such opponent the engine names them.
//  2. That opponent is asked for the clause's targets: an ordinary
//     pick_target prompt, its legal set judged for the controller.
//
// Each answer makes the announcement again from scratch with what has
// been chosen so far attached (CastSpellParams.opponentPicks), so the
// re-run re-validates everything against the game as it is now, and the
// final run pays and puts the item on the stack like any other. Nothing
// is paid or moved while the question is open. A re-run that no longer
// validates is the controller's log line, not the answering opponent's
// error.
//
// The frames are plain data: the closure ratchet (closure_fields.txt)
// gains no route, and since #4361 S13 the snapshot writes them
// (parked_announcement.go), so a table waiting on either question is a
// restore point. The choose-an-opponent prompt rides the existing
// option-pick continuation; the pick rides opponentTargetFrame.
//
// # A trigger walks it
//
// A triggered ability's targets are already a server-side walk, one
// pick_target prompt per clause (pickTargetFrame). An opponent's clause
// adds the choose-an-opponent question in front of its step and sends
// the step's prompt to that opponent (queuePickTargetStepLocked).

// TargetChooser records who chose the targets of one clause of an
// announcement: the opponent named for an "of an opponent's choice"
// clause, by the clause's (Mode, Slot) coordinates.
type TargetChooser struct {
	Mode   int       `json:"mode,omitempty"`
	Slot   int       `json:"slot,omitempty"`
	Player uuid.UUID `json:"player"`
}

// copyTargetChoosers is a fresh copy, nil for none.
func copyTargetChoosers(in []TargetChooser) []TargetChooser {
	if len(in) == 0 {
		return nil
	}
	return append([]TargetChooser(nil), in...)
}

// bindStepChoosers writes each recorded chooser onto its clause copy,
// so ControlledByChooser reads "controlled by THAT opponent". The steps
// are the per-announcement value copies AnnouncedClauses hands out.
func bindStepChoosers(steps []AnnouncedClause, choosers []TargetChooser) {
	for _, ch := range choosers {
		for i := range steps {
			if steps[i].Mode == ch.Mode && steps[i].Slot == ch.Slot && steps[i].Clause.ChosenByOpponent {
				steps[i].Clause.chooser = ch.Player
			}
		}
	}
}

// StepChosenByOpponent reports whether a step is an "of an opponent's
// choice" clause, which the controller's own announcement leaves out
// (the client's walk and the bot's enumerator ask the same question).
func StepChosenByOpponent(s AnnouncedClause) bool {
	return s.Clause.ChosenByOpponent
}

// StepsChosenByController is the announcement's steps without the
// clauses an opponent chooses, and without the clauses the engine draws
// at random (#4051): the ones the controller's payload names targets
// for. The same slice when there are none. #5771: nor a bullet an
// opponent chose (parkedStep), which the controller is asked for once
// the bullet is known.
func StepsChosenByController(steps []AnnouncedClause) []AnnouncedClause {
	notTheController := func(s AnnouncedClause) bool {
		return StepChosenByOpponent(s) || StepChosenAtRandom(s) || s.Clause.afterOpponentMode
	}
	if !slices.ContainsFunc(steps, notTheController) {
		return steps
	}
	out := make([]AnnouncedClause, 0, len(steps))
	for _, s := range steps {
		if !notTheController(s) {
			out = append(out, s)
		}
	}
	return out
}

// parkedStep reports whether a step's targets are asked of somebody
// while the announcement is parked, rather than named in the
// controller's payload: an "of an opponent's choice" clause, asked of
// the opponent (#2055), or a clause of a bullet an opponent chose,
// asked of the controller once the bullet is known (#5771).
func parkedStep(s AnnouncedClause) bool {
	return s.Clause.ChosenByOpponent || s.Clause.afterOpponentMode
}

// opponentPick is one "of an opponent's choice" clause of a parked
// announcement: the opponent named for it, and, once they have answered,
// their picks. answered is false between the controller naming the
// opponent and the opponent choosing.
type opponentPick struct {
	mode, slot int
	chooser    uuid.UUID
	answered   bool
	refs       []TargetRef
}

// withOpponentPick is `picks` with the entry for (mode, slot) replaced
// by `p`, in a fresh slice: a parked frame's params are never written.
func withOpponentPick(picks []opponentPick, p opponentPick) []opponentPick {
	out := make([]opponentPick, 0, len(picks))
	for _, q := range picks {
		if q.mode == p.mode && q.slot == p.slot {
			continue
		}
		out = append(out, q)
	}
	p.refs = append([]TargetRef(nil), p.refs...)
	return append(out, p)
}

func opponentPickFor(picks []opponentPick, mode, slot int) (opponentPick, bool) {
	for _, p := range picks {
		if p.mode == mode && p.slot == slot {
			return p, true
		}
	}
	return opponentPick{}, false
}

func stepIndexOf(steps []AnnouncedClause, mode, slot int) int {
	for i := range steps {
		if steps[i].Mode == mode && steps[i].Slot == slot {
			return i
		}
	}
	return -1
}

// opponentAnnouncement is an announcement's targets with its opponents'
// clauses accounted for.
type opponentAnnouncement struct {
	// bound is every step, each answered opponent clause's chooser
	// bound onto its copy.
	bound []AnnouncedClause
	// check is the steps the announce gate validates now: every step but
	// the opponents' clauses still unanswered.
	check []AnnouncedClause
	// targets is the controller's picks and the answered opponents'
	// picks, in step order: the announcement's Targets.
	targets []TargetRef
	// pending indexes (into bound) the opponents' clauses still to ask.
	pending []int
	// choosers records who chose each answered opponent clause, for the
	// item (StackItem.TargetChoosers).
	choosers []TargetChooser
}

// splitOpponentTargets merges the controller's own picks with the
// opponents' answers. `own` has been slotted against
// StepsChosenByController. A ref of the controller's that names an
// opponent's clause, or an answer for a clause that is not one, is
// refused: the controller never chooses an opponent's target, and
// nothing but a resume carries answers. An announcement with no such
// clause comes back exactly as it went in.
func splitOpponentTargets(steps []AnnouncedClause, own []TargetRef, picks []opponentPick) (opponentAnnouncement, error) {
	if !slices.ContainsFunc(steps, parkedStep) {
		if len(picks) > 0 {
			return opponentAnnouncement{}, ErrInvalidParam
		}
		return opponentAnnouncement{bound: steps, check: steps, targets: own}, nil
	}
	var out opponentAnnouncement
	for _, p := range picks {
		i := stepIndexOf(steps, p.mode, p.slot)
		if i < 0 || !parkedStep(steps[i]) || p.chooser == uuid.Nil {
			return opponentAnnouncement{}, ErrInvalidParam
		}
		// #5771: the caster's own picks for a bullet an opponent chose
		// name nobody else; only an opponent's clause records its chooser.
		if p.answered && steps[i].Clause.ChosenByOpponent {
			out.choosers = append(out.choosers, TargetChooser{Mode: p.mode, Slot: p.slot, Player: p.chooser})
		}
	}
	out.bound = append([]AnnouncedClause(nil), steps...)
	bindStepChoosers(out.bound, out.choosers)
	var unslotted []TargetRef
	for _, t := range own {
		if t.Kind != TargetPlayer && t.Kind != TargetCard {
			unslotted = append(unslotted, t)
			continue
		}
		i := stepIndexOf(steps, t.Mode, t.Slot)
		if i < 0 || parkedStep(steps[i]) {
			return opponentAnnouncement{}, ErrInvalidParam
		}
	}
	for i, s := range out.bound {
		if parkedStep(s) {
			p, ok := opponentPickFor(picks, s.Mode, s.Slot)
			if !ok || !p.answered {
				out.pending = append(out.pending, i)
				continue
			}
			out.check = append(out.check, s)
			for _, r := range p.refs {
				r.Mode, r.Slot = s.Mode, s.Slot
				out.targets = append(out.targets, r)
			}
			continue
		}
		out.check = append(out.check, s)
		for _, t := range own {
			if (t.Kind == TargetPlayer || t.Kind == TargetCard) && t.Mode == s.Mode && t.Slot == s.Slot {
				out.targets = append(out.targets, t)
			}
		}
	}
	out.targets = append(out.targets, unslotted...)
	return out, nil
}

// opponentChoosersForStepLocked lists the opponents of the controller
// who could fill step `idx` given the picks made so far: every opponent
// still in the game for whom the clause, bound to them, has enough legal
// targets. In the order a choose-a-player prompt offers them.
//
// Caller must hold g.mu.
func (g *Game) opponentChoosersForStepLocked(src TargetSource, steps []AnnouncedClause, idx int, picked []TargetRef) []uuid.UUID {
	if idx < 0 || idx >= len(steps) {
		return nil
	}
	only := uuid.Nil
	if steps[idx].Clause.ChosenByFirstTargetsController {
		// #6171: "that opponent" is whoever controls the first clause's
		// pick, and nobody else may choose.
		if only = g.firstTargetsControllerLocked(steps[idx].Mode, picked); only == uuid.Nil {
			return nil
		}
	}
	var out []uuid.UUID
	// CR 801.5a and 801.5c: an opponent in range, or the closest one to
	// the left when none is.
	for _, opp := range g.decidingOpponentsLocked(src.Controller) {
		if only != uuid.Nil && opp != only {
			continue
		}
		if _, ok := g.opponentStepLegalLocked(src, steps, idx, picked, opp); ok {
			out = append(out, opp)
		}
	}
	return g.eligibleChosenPlayersLocked(out)
}

// firstTargetsControllerLocked is the controller of the permanent picked
// for clause 0 of `mode` among `picked`, or uuid.Nil when no permanent on
// the battlefield was picked there (#6171).
//
// Caller must hold g.mu.
func (g *Game) firstTargetsControllerLocked(mode int, picked []TargetRef) uuid.UUID {
	for _, t := range picked {
		if t.Kind != TargetCard || t.Mode != mode || t.Slot != 0 {
			continue
		}
		if c := findBattlefieldCard(g, t.ID); c != nil {
			return c.Controller
		}
	}
	return uuid.Nil
}

// opponentStepLegalLocked is step `idx`'s legal set with `opp` as its
// chooser, and whether it can be filled.
//
// Caller must hold g.mu.
func (g *Game) opponentStepLegalLocked(src TargetSource, steps []AnnouncedClause, idx int, picked []TargetRef, opp uuid.UUID) (LegalTargets, bool) {
	bound := append([]AnnouncedClause(nil), steps...)
	bound[idx].Clause.chooser = opp
	clause := &bound[idx].Clause
	lt := g.LegalTargetsForAnnouncedClauseForEffect(src, bound, idx, append([]TargetRef(nil), picked...))
	lt = withoutPicked(lt, picked, clause.Distinct)
	lt = g.chooserReachesTargetsLocked(opp, lt)
	need := max(clause.Min, 1)
	return lt, g.fillableCountLocked(clause, lt) >= need
}

// opponentTargetFrame is a parked announcement waiting on an
// opponent's target: what to make again, and which clause is being
// asked. Plain data and immutable once queued; the answer builds new
// params rather than writing these. Written into the snapshot since
// #4361 S13 (parked_announcement.go).
type opponentTargetFrame struct {
	parkedAnnouncement
	// mode / slot are the clause this prompt asks.
	mode, slot int
}

// picks is what the parked announcement already carries.
func (f *opponentTargetFrame) picks() []opponentPick {
	return f.opponentPicks()
}

// rerun makes the announcement again with `picks` attached.
//
// Caller must hold g.mu.
func (f *opponentTargetFrame) rerun(g *Game, picks []opponentPick) error {
	return f.withOpponentPicks(picks).run(g)
}

// sameAnnouncement reports whether two frames park the same
// announcement: one source, one ability (or the spell itself).
func (f *opponentTargetFrame) sameAnnouncement(o *opponentTargetFrame) bool {
	return f != nil && o != nil && f.sameAs(o.parkedAnnouncement)
}

// parkForOpponentTargetLocked parks a validated announcement on its
// first unanswered opponent's clause (opp.pending[0]): it asks the
// controller which opponent, or, once one is named (or only one could
// fill it), asks that opponent for the targets. Nothing has been paid.
// An announcement no opponent could complete is refused with
// ErrIllegalTarget (CR 601.2c: there is no legal choice), and a second
// park of the same announcement while one is open with ErrChoicePending.
//
// Caller must hold g.mu.
func (g *Game) parkForOpponentTargetLocked(f *opponentTargetFrame, src TargetSource, opp opponentAnnouncement) error {
	for _, c := range g.PendingChoices {
		if c != nil && f.sameAnnouncement(c.opponentTargetResume) {
			return ErrChoicePending
		}
	}
	idx := opp.pending[0]
	step := opp.bound[idx]
	f.mode, f.slot = step.Mode, step.Slot
	if step.Clause.afterOpponentMode {
		// #5771: a bullet an opponent chose; its targets are the
		// controller's to pick (opponent_mode.go).
		return g.parkForModeTargetsLocked(f, src, opp, idx)
	}
	eligible := g.opponentChoosersForStepLocked(src, opp.bound, idx, opp.targets)
	if named, ok := opponentPickFor(f.picks(), step.Mode, step.Slot); ok && named.chooser != uuid.Nil {
		if !slices.Contains(eligible, named.chooser) {
			return ErrIllegalTarget
		}
		return g.queueOpponentTargetPickLocked(f, src, opp, idx, named.chooser)
	}
	switch len(eligible) {
	case 0:
		return ErrIllegalTarget
	case 1:
		return g.queueOpponentTargetPickLocked(f, src, opp, idx, eligible[0])
	}
	id := g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  f.controller,
		Source:   f.cardID,
		Question: f.name + ": choose an opponent to choose " + clauseLabel(&step.Clause),
		Options:  g.seatChoiceOptionsLocked(eligible),
		// The parked announcement: a second announcement of the same
		// thing is refused while this is open, and the keyed answer
		// reads it back (OptionPicked.parked).
		parked:  f,
		ThenKey: opponentTargetChooserThen,
	})
	if id == uuid.Nil {
		return ErrIllegalTarget
	}
	return nil
}

// opponentTargetChooserThen is the controller's answer to "which
// opponent chooses" (#4361 slice 6): the announcement is made again
// with that opponent named for the clause. The parked announcement is
// the prompt's own opponentTargetResume, so the key captures nothing.
// A dropped prompt (the controller has left, and the announcement they
// were making with them, CR 800.4a) does nothing. An on-disk key: never
// renamed, never reused.
var opponentTargetChooserThen OptionPickThen

// Registered from init: the continuation can reach code that names the
// key, which a package-level initializer cannot.
func init() {
	opponentTargetChooserThen = RegisterOptionPickThen("option-pick/opponent-target-chooser", opponentTargetChooserAnswered)
}

func opponentTargetChooserAnswered(g *Game, r OptionPicked) error {
	chosen, frame := chosenSeat(r), r.parked
	if chosen == uuid.Nil || frame == nil {
		return nil
	}
	picks := withOpponentPick(frame.picks(), opponentPick{mode: frame.mode, slot: frame.slot, chooser: chosen})
	g.rerunOpponentTargetLocked(frame, picks)
	return nil
}

// queueOpponentTargetPickLocked asks `chooser` for step `idx`'s targets.
//
// Caller must hold g.mu.
func (g *Game) queueOpponentTargetPickLocked(f *opponentTargetFrame, src TargetSource, opp opponentAnnouncement, idx int, chooser uuid.UUID) error {
	lt, ok := g.opponentStepLegalLocked(src, opp.bound, idx, opp.targets, chooser)
	if !ok {
		return ErrIllegalTarget
	}
	clause := opp.bound[idx].Clause
	reason := g.seatLabelLocked(f.controller) + "'s " + f.name + ": choose " + clauseLabel(&clause)
	pickFor := f.controller
	if chooser == f.controller {
		// #5771: the controller's own pick, for a bullet an opponent
		// chose. It is for nobody else.
		reason, pickFor = f.name+": choose "+clauseLabel(&clause), uuid.Nil
	}
	id := g.QueueChoiceForEffect(PendingChoice{
		Kind:                 PendingChoicePickTarget,
		Chooser:              chooser,
		Count:                1,
		Source:               f.cardID,
		Reason:               reason,
		PickTargetPlayers:    lt.Players,
		PickTargetCards:      lt.Cards,
		PickTargetMin:        clause.Min,
		PickTargetMax:        clause.Max,
		PickTargetFor:        pickFor,
		opponentTargetResume: f,
	})
	if id == uuid.Nil {
		return ErrIllegalTarget
	}
	return nil
}

// clauseLabel is a clause's printed words for a prompt.
func clauseLabel(c *TargetClause) string {
	if c == nil || c.Label == "" {
		return "a target"
	}
	return c.Label
}

// resolveOpponentTargetsLocked answers a parked announcement's
// opponent's pick: the refs are checked against the prompt's frozen
// legal set and count (a bad answer leaves the prompt open), then the
// announcement is made again with them attached. The answering player is
// the prompt's chooser now, which a departure may have changed (CR
// 800.4g).
//
// Caller must hold g.mu.
func (g *Game) resolveOpponentTargetsLocked(idx int, choice *PendingChoice, f *opponentTargetFrame, chooserID uuid.UUID, targets []TargetRef) error {
	legal := make(map[uuid.UUID]TargetRefKind, len(choice.PickTargetPlayers))
	for _, id := range choice.PickTargetPlayers {
		legal[id] = TargetPlayer
	}
	for _, id := range choice.PickTargetCards {
		legal[id] = TargetCard
	}
	seen := make(map[uuid.UUID]bool, len(targets))
	refs := make([]TargetRef, 0, len(targets))
	for _, t := range targets {
		if t.Kind != TargetPlayer && t.Kind != TargetCard {
			return ErrInvalidParam
		}
		if kind, ok := legal[t.ID]; !ok || kind != t.Kind {
			return ErrIllegalTarget
		}
		if seen[t.ID] {
			return ErrInvalidParam
		}
		seen[t.ID] = true
		refs = append(refs, TargetRef{Kind: t.Kind, ID: t.ID, Mode: f.mode, Slot: f.slot})
	}
	if len(refs) < choice.PickTargetMin || (choice.PickTargetMax > 0 && len(refs) > choice.PickTargetMax) {
		return ErrInvalidParam
	}
	g.dequeueChoiceLocked(idx)
	picks := withOpponentPick(f.picks(), opponentPick{mode: f.mode, slot: f.slot, chooser: chooserID, answered: true, refs: refs})
	g.rerunOpponentTargetLocked(f, picks)
	return nil
}

// rerunOpponentTargetLocked makes a parked announcement again with
// `picks` and reports a refusal to its controller. A controller who has
// left has no announcement to make (CR 800.4a).
//
// Caller must hold g.mu.
func (g *Game) rerunOpponentTargetLocked(f *opponentTargetFrame, picks []opponentPick) {
	g.rerunParkedAnnouncementLocked(f.withOpponentPicks(picks))
}

// rerunParkedAnnouncementLocked makes a parked announcement again and
// reports a refusal to its controller, and reports whether it went
// through. A controller who has left has no announcement to make (CR
// 800.4a). Shared by the opponent's target (#2055) and the opponent's
// mode (#5771).
//
// Caller must hold g.mu.
func (g *Game) rerunParkedAnnouncementLocked(a parkedAnnouncement) bool {
	if !g.playerInGameLocked(a.controller) {
		return false
	}
	if err := a.run(g); err != nil {
		what := "cast"
		if a.activation {
			what = "activated"
		}
		g.EmitEvent(Event{
			Kind:     EventEffectError,
			Actor:    a.controller,
			Source:   a.cardID,
			ErrorMsg: a.name + " couldn't be " + what + ": " + err.Error(),
		})
		return false
	}
	g.noteActionTakenLocked(a.controller)
	return true
}

// withStepChooser is `choosers` with step s's chooser set to `who`, in
// a fresh slice.
func withStepChooser(choosers []TargetChooser, s AnnouncedClause, who uuid.UUID) []TargetChooser {
	out := make([]TargetChooser, 0, len(choosers))
	for _, ch := range choosers {
		if ch.Mode == s.Mode && ch.Slot == s.Slot {
			continue
		}
		out = append(out, ch)
	}
	return append(out, TargetChooser{Mode: s.Mode, Slot: s.Slot, Player: who})
}

// OpponentStepFillableForEffect reports whether some opponent of the
// walk's controller could choose step idx's targets, given the picks
// made so far: the question the bot's enumerator asks of a clause the
// controller does not pick (#2055), the same gate the announcement
// parks on.
//
// Caller must hold g.mu.
func (g *Game) OpponentStepFillableForEffect(src TargetSource, steps []AnnouncedClause, idx int, picked []TargetRef) bool {
	return len(g.opponentChoosersForStepLocked(src, steps, idx, picked)) > 0
}
