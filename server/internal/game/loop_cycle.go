package game

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
)

// loop_cycle.go — the server notices a loop by itself (#10139, ADR 0253,
// amending ADR 0193 and ADR 0055).
//
// ADR 0055's breaker counts one ability's resolutions and speaks at 25.
// ADR 0193 shortens a loop only once a player has recorded it by hand.
// This file watches for the loop's SHAPE instead: a cycle of the same
// stack items from the same sources, with the board's net change the
// same every time round.
//
//   - A beat is taken as every stack item begins to resolve (the
//     item's kind, label and controller, a fingerprint of the board's
//     structure and the numbers a loop may change), and at every
//     player decision or standing answer (a bare marker). The last
//     loopCycleMaxBeats*3 beats of the turn are kept on TurnTally.
//   - A cycle is a period p such that the last 3p beats are three
//     copies of the same p beats, structure for structure, and every
//     beat's numbers moved by the same amount since the beat p before
//     it. Three identical iterations, the issue's number.
//   - Mandatory or optional. A cycle is MANDATORY when every beat in it
//     is a triggered ability with no "you may" and nobody decided or
//     answered anything (CR 104.4b's "loop of mandatory actions"). Any
//     decision, standing answer, activation, spell or "may" in it makes
//     it OPTIONAL ("Loops that contain an optional action don't result
//     in a draw").
//   - A mandatory cycle that moves nothing toward an end (no life total
//     of a player who can lose going down, no library, hand or other
//     count going down, no damage or -1/-1 counters piling up) repeats
//     "with no way to stop": CR 104.4b's draw. The table is told, and
//     the draw lands when the loop comes round once more with every
//     seat having passed (CR 732.5: anybody may still break it). On a
//     table using the limited range of influence option (Emperor) the
//     draw is CR 104.4f / 801.16's: only the players it reaches leave.
//   - A mandatory cycle that does move toward an end (Sanguine Bond and
//     Exquisite Blood draining a player who can lose) is no draw: it
//     RUNS. The breaker sits out and everyone passes through it,
//     automatically, until it ends or its shape breaks.
//   - An optional cycle opens ADR 0193's shortcut for the player making
//     its choices: a recording is armed for them (Auto), the next
//     iteration is captured as they play it, and the recording closes
//     by itself the moment the board comes back to where it started.
//     The proposal and every opponent's CR 732.2b answer are ADR 0193's.
//
// Pure data, all of it: TurnTally.LoopBeats and Game.LoopCycle ride the
// undo clone and the snapshot by value, additively (#522).

// loopCycleMaxBeats is the longest iteration, in beats, the detector
// looks for. A Kiki-Jiki loop is about five; sixteen leaves room for a
// loop with several choices in it.
const loopCycleMaxBeats = 16

// loopCycleIterations is how many identical iterations make a cycle.
const loopCycleIterations = 3

// loopCycleAutoStepCap bounds an automatic recording that never closes.
const loopCycleAutoStepCap = 200

// The tags of a decision beat.
const (
	// loopBeatDecision: a cast, an activation, a declaration or an
	// answered prompt. It makes the loop optional (CR 104.4b).
	loopBeatDecision = "d"
	// loopBeatTarget: a target picked for an ability as it goes on the
	// stack, for a clause that needs at least one. The ability is still
	// mandatory: every target keeps the loop going, so the pick is no way
	// to stop it. An "up to" clause's pick is a loopBeatDecision.
	loopBeatTarget = "t"
	// loopBeatAuto: a prompt answered from a standing answer (ADR 0127).
	// Somebody chose that answer, so it makes the loop optional.
	loopBeatAuto = "a"
	// loopBeatOrder: the order chosen for triggers put on the stack
	// together (CR 603.3b), by hand or from a standing answer (#10142).
	// Like a target, it is a choice inside mandatory actions: every
	// order puts the same triggers on the stack, so it is no way to
	// stop the loop.
	loopBeatOrder = "o"
)

// loopBeatOfChoice is the beat an answered prompt takes. A target
// picked for a clause that needs one (Sanguine Bond's "target
// opponent") is loopBeatTarget: every answer keeps the loop going. An
// "up to" clause (Apex Altisaur's "up to one target creature", #10213)
// may be answered with no target at all, which stops the loop, so its
// pick is an optional action like any other decision (CR 104.4b).
func loopBeatOfChoice(c *PendingChoice) string {
	if c != nil && c.Kind == PendingChoicePickTarget && c.PickTargetMin > 0 {
		return loopBeatTarget
	}
	return loopBeatDecision
}

// LoopCycleKind says whether a detected cycle holds a choice.
type LoopCycleKind string

const (
	// LoopCycleMandatory: every beat is a mandatory triggered ability.
	LoopCycleMandatory LoopCycleKind = "mandatory"
	// LoopCycleOptional: some player chooses to keep it going.
	LoopCycleOptional LoopCycleKind = "optional"
)

// LoopCycleOutcome is what the server does about a detected cycle.
type LoopCycleOutcome string

const (
	// LoopCycleDraw: a mandatory loop that goes nowhere. The game is a
	// draw if it comes round once more (CR 104.4b).
	LoopCycleDraw LoopCycleOutcome = "draw"
	// LoopCycleRuns: a mandatory loop that ends the game or itself;
	// everyone passes through it.
	LoopCycleRuns LoopCycleOutcome = "runs"
	// LoopCycleProposal: an optional loop; ADR 0193's recording is armed
	// (or already standing) for its controller.
	LoopCycleProposal LoopCycleOutcome = "proposal"
	// LoopCycleNoted: an optional loop whose controller is a bot seat,
	// which never proposes a shortcut (ADR 0193 owner decision 9).
	LoopCycleNoted LoopCycleOutcome = "noted"
)

// LoopCycle is a loop the server has noticed. Nil when there is none.
type LoopCycle struct {
	Kind    LoopCycleKind    `json:"kind"`
	Outcome LoopCycleOutcome `json:"outcome"`
	// Controller is the player whose choices keep an optional loop
	// going, or who controls the first ability of a mandatory one.
	Controller uuid.UUID `json:"controller,omitempty"`
	// Source and Name are the loop's first ability's source and the
	// loop as the table reads it ("Sanguine Bond ⇄ Exquisite Blood").
	Source uuid.UUID `json:"source,omitempty"`
	Name   string    `json:"name,omitempty"`
	// Period is the beats in one iteration; Iterations how many
	// identical iterations have been seen so far.
	Period     int `json:"period"`
	Iterations int `json:"iterations"`
	// Since is how many beats have matched since detection.
	Since int `json:"since,omitempty"`
	// Net is one iteration's change.
	Net []LoopDelta `json:"net,omitempty"`
}

// cloneLoopCycle deep-copies a cycle.
func cloneLoopCycle(c *LoopCycle) *LoopCycle {
	if c == nil {
		return nil
	}
	out := *c
	out.Net = append([]LoopDelta(nil), c.Net...)
	return &out
}

// LoopBeat is one beat of the detector's history.
type LoopBeat struct {
	// Tag is "r|<kind>|<label>|<controller>" for a resolution, or one
	// of loopBeatDecision, loopBeatTarget, loopBeatAuto and
	// loopBeatOrder.
	Tag string `json:"t"`
	// Shape fingerprints the board's structure at a resolution.
	Shape string `json:"s,omitempty"`
	// Keys fingerprints the names of Vals; Vals the numbers a loop may
	// change.
	Keys string `json:"k,omitempty"`
	Vals []int  `json:"v,omitempty"`
	// Mandatory: a triggered ability with no "you may".
	Mandatory  bool      `json:"m,omitempty"`
	Activated  bool      `json:"a,omitempty"`
	Controller uuid.UUID `json:"c,omitempty"`
	Source     uuid.UUID `json:"src,omitempty"`
	Label      string    `json:"l,omitempty"`
}

func (b LoopBeat) resolution() bool { return strings.HasPrefix(b.Tag, "r|") }

// cloneLoopBeats deep-copies a history.
func cloneLoopBeats(in []LoopBeat) []LoopBeat {
	if in == nil {
		return nil
	}
	out := make([]LoopBeat, len(in))
	for i, b := range in {
		b.Vals = append([]int(nil), b.Vals...)
		out[i] = b
	}
	return out
}

// CurrentLoopCycle returns a copy of the detected loop, or nil.
func (g *Game) CurrentLoopCycle() *LoopCycle {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return cloneLoopCycle(g.LoopCycle)
}

// LoopCycleLocked is CurrentLoopCycle for a caller holding the read
// lock (the view). Read only.
func (g *Game) LoopCycleLocked() *LoopCycle { return g.LoopCycle }

// LoopCycleRunning reports whether a mandatory loop that ends is
// running, so every seat passes through it (bots and clients alike).
func (g *Game) LoopCycleRunning() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.loopCycleRunningLocked()
}

func (g *Game) loopCycleRunningLocked() bool {
	return g.LoopCycle != nil && g.LoopCycle.Outcome == LoopCycleRuns
}

// noteLoopDecisionBeatLocked records a decision beat in the history.
// Caller must hold g.mu.
func (g *Game) noteLoopDecisionBeatLocked(tag string) {
	if g.loopReplaying {
		return
	}
	g.appendLoopBeatLocked(LoopBeat{Tag: tag})
}

func (g *Game) appendLoopBeatLocked(b LoopBeat) {
	t := &g.TurnTally
	t.LoopBeats = append(t.LoopBeats, b)
	if over := len(t.LoopBeats) - loopCycleMaxBeats*loopCycleIterations; over > 0 {
		t.LoopBeats = append([]LoopBeat(nil), t.LoopBeats[over:]...)
	}
}

// noteLoopCycleLocked takes a resolution beat as the stack item of `ev`
// begins to resolve and acts on any cycle it completes. Called from
// noteResolutionForLoopLocked. Caller must hold g.mu.
func (g *Game) noteLoopCycleLocked(ev Event) {
	if g.loopReplaying || g.noLoopCycle || g.State != StateActive || g.resolving == nil {
		return
	}
	item := g.resolving.item
	if item == nil || item.ID != ev.ResolvedStackItemID {
		return
	}
	names, owners, vals := g.loopVecLocked()
	// A trigger is keyed by its label alone, so the same ability of a
	// fresh token copy each time round (Kiki-Jiki) is one beat. An
	// activation is keyed by its source too: three tokens each tapping
	// for the same ability are three objects, not a loop.
	tag := fmt.Sprintf("r|%s|%s|%s", item.Kind, item.Label, item.Controller)
	if item.Kind == StackItemActivated {
		tag += "|" + item.SourceCardID.String()
	}
	b := LoopBeat{
		Tag:        tag,
		Shape:      g.loopShapeLocked(),
		Keys:       fingerprint(names, owners),
		Vals:       vals,
		Mandatory:  item.Kind == StackItemTriggered && item.Optional == nil,
		Activated:  item.Kind == StackItemActivated,
		Controller: item.Controller,
		Source:     item.SourceCardID,
		Label:      item.Label,
	}
	g.appendLoopBeatLocked(b)
	p := loopPeriod(g.TurnTally.LoopBeats)
	if p == 0 {
		g.LoopCycle = nil
		return
	}
	beats := g.TurnTally.LoopBeats
	period := beats[len(beats)-p:]
	if c := g.LoopCycle; c != nil && c.Period == p {
		c.Since++
		c.Iterations = loopCycleIterations + c.Since/p
		if c.Outcome == LoopCycleDraw && c.Since >= p {
			// The loop came round once more after the table was told,
			// every seat having passed: CR 104.4b.
			g.declareLoopCycleDrawLocked(period)
		}
		return
	}
	g.raiseLoopCycleLocked(period, names, owners)
}

// loopPeriod is the shortest p whose last 3p beats are three identical
// iterations, or 0.
func loopPeriod(beats []LoopBeat) int {
	n := len(beats)
	for p := 1; p <= loopCycleMaxBeats && loopCycleIterations*p <= n; p++ {
		if loopPeriodHolds(beats, p) {
			return p
		}
	}
	return 0
}

func loopPeriodHolds(beats []LoopBeat, p int) bool {
	n := len(beats)
	// One iteration's net change, per layout of the numbers: beats of
	// one layout must all have moved by the same amount. Beats inside an
	// iteration may differ in layout, since the stack's counts are among
	// the numbers (#10142).
	nets := map[string][]int{}
	for i := n - (loopCycleIterations-1)*p; i < n; i++ {
		a, b := beats[i-p], beats[i]
		if a.Tag != b.Tag || a.Shape != b.Shape || a.Keys != b.Keys || len(a.Vals) != len(b.Vals) {
			return false
		}
		if !b.resolution() {
			continue
		}
		d := make([]int, len(b.Vals))
		for k := range d {
			d[k] = b.Vals[k] - a.Vals[k]
		}
		net, ok := nets[b.Keys]
		if !ok {
			nets[b.Keys] = d
			continue
		}
		for k := range d {
			if d[k] != net[k] {
				return false
			}
		}
	}
	return true
}

// raiseLoopCycleLocked classifies a newly detected cycle and acts on it.
// Caller must hold g.mu.
func (g *Game) raiseLoopCycleLocked(period []LoopBeat, names []string, owners []uuid.UUID) {
	beats := g.TurnTally.LoopBeats
	last, prev := beats[len(beats)-1], beats[len(beats)-1-len(period)]
	c := &LoopCycle{
		Kind:       LoopCycleMandatory,
		Period:     len(period),
		Iterations: loopCycleIterations,
		Name:       loopCycleName(period),
	}
	bounded, onlyLife, spends := false, true, false
	for k := range last.Vals {
		d := last.Vals[k] - prev.Vals[k]
		if d == 0 {
			continue
		}
		if strings.HasPrefix(names[k], loopStackPrefix) {
			if d < 0 {
				// The stack shrinks each time round: a batch of the
				// same trigger draining, which ends. No loop.
				return
			}
			if loopStackGrowthNeutral(names[k]) {
				// #10142: abilities piling up under the loop never
				// resolve while it runs and nothing counts them, so
				// they are not progress toward an end. Not a net change
				// the table is shown, either.
				continue
			}
		}
		c.Net = append(c.Net, LoopDelta{Player: owners[k], What: names[k], Amount: d})
		if g.loopDeltaBoundsLocked(owners[k], names[k], d) {
			bounded = true
		}
		if names[k] != "life" {
			onlyLife = false
		}
		if loopDeltaSpends(names[k], d) {
			spends = true
		}
	}
	var first, chooser *LoopBeat
	for i := range period {
		b := &period[i]
		if !b.resolution() {
			if b.Tag != loopBeatTarget && b.Tag != loopBeatOrder {
				c.Kind = LoopCycleOptional
			}
			continue
		}
		if first == nil {
			first = &last
		}
		if !b.Mandatory {
			c.Kind = LoopCycleOptional
			if chooser == nil || (b.Activated && !chooser.Activated) {
				chooser = b
			}
		}
	}
	if first == nil {
		return
	}
	c.Controller, c.Source = first.Controller, first.Source
	if chooser != nil {
		c.Controller = chooser.Controller
	}
	if c.Kind == LoopCycleOptional && spends {
		// The same activation paid for again and again out of a stock
		// that runs out (counters removed, tokens sacrificed, cards
		// taken from exile, mana, energy): a finite repetition, not a
		// set of actions that "could be repeated indefinitely" (CR
		// 732.1b). Not announced.
		return
	}
	if c.Kind == LoopCycleMandatory && !bounded && !onlyLife {
		// A mandatory loop that piles up counters, tokens or cards may
		// be heading for a threshold no total here can see. That is
		// not certainly "no way to stop", so ADR 0055's breaker keeps
		// it: a notice and the CR 732 shortcut at its count.
		return
	}
	g.LoopCycle = c
	net := g.loopNetTextLocked(c.Net, 1)
	switch {
	case c.Kind == LoopCycleOptional:
		c.Outcome = LoopCycleProposal
		if p := g.playerByIDLocked(c.Controller); p == nil || p.IsBot {
			c.Outcome = LoopCycleNoted
		}
		g.emitLoopLineLocked(c.Controller, LoopPhaseDetected,
			fmt.Sprintf("looks to be repeating a loop: %s, %d times (each time: %s) (CR 732.1b)", c.Name, c.Iterations, net), c.Iterations)
		if c.Outcome == LoopCycleProposal {
			g.armAutoLoopRecordingLocked(c.Controller)
		}
	case bounded:
		c.Outcome = LoopCycleRuns
		// The breaker sits out while it runs (loopSuspectedLocked); a
		// notice it already raised for this loop is withdrawn.
		g.LoopNotice = nil
		g.dropLoopShortcutPromptsLocked()
		g.emitLoopLineLocked(c.Controller, LoopPhaseDetected,
			fmt.Sprintf("controls a loop of mandatory actions: %s (each time: %s); it runs on until it ends", c.Name, net), c.Iterations)
	default:
		c.Outcome = LoopCycleDraw
		// ADR 0055's notice, marked mandatory, is what holds a person's
		// automatic passing and lets a bot pass (MandatoryLoopStanding).
		if g.LoopNotice == nil {
			g.LoopNotice = &LoopNotice{Source: c.Source, Label: first.Label, Controller: first.Controller, Count: c.Iterations}
			g.dropLoopShortcutPromptsLocked()
		}
		g.LoopNotice.Mandatory = true
		g.emitLoopLineLocked(c.Controller, LoopPhaseDetected,
			fmt.Sprintf("controls a loop of mandatory actions with no way to stop: %s; if it comes round once more, the game is a draw (CR 104.4b)", c.Name), c.Iterations)
	}
}

// declareLoopCycleDrawLocked ends the game in CR 104.4b's draw or, at a
// table using the limited range of influence option, makes it a draw
// for the players CR 104.4f and 801.16 name. Caller must hold g.mu.
func (g *Game) declareLoopCycleDrawLocked(period []LoopBeat) {
	c := g.LoopCycle
	g.LoopCycle = nil
	g.LoopNotice = nil
	g.TurnTally.LoopAllowance = nil
	g.TurnTally.LoopBeats = nil
	if g.emperorInPlayLocked() {
		in := map[uuid.UUID]bool{}
		for _, b := range period {
			if b.resolution() && b.Controller != uuid.Nil && g.planarCardLocked(b.Source) == nil {
				in[b.Controller] = true
			}
		}
		var ctrls []uuid.UUID
		for _, p := range g.Seats {
			if p != nil && in[p.ID] {
				ctrls = append(ctrls, p.ID)
			}
		}
		if len(ctrls) > 0 {
			g.rangedDrawForLocked(ctrls, c.Source)
			return
		}
	}
	g.endGameLocked(GameOutcome{Kind: OutcomeDraw, Cause: OutcomeCauseMandatoryLoop, Source: c.Source})
}

// armAutoLoopRecordingLocked opens ADR 0193's shortcut for player: an
// automatic recording, armed, that closes by itself when the loop comes
// back to where it started (TendLoopRecording). Nothing happens when a
// recording already stands or the player may not record. Caller must
// hold g.mu.
func (g *Game) armAutoLoopRecordingLocked(player uuid.UUID) {
	if g.LoopRecording != nil || g.requireLoopSeatLocked(player) != nil {
		return
	}
	g.LoopRecording = &LoopRecording{Recorder: player, Status: LoopStatusArmed, Auto: true}
}

// loopDeltaBoundsLocked reports whether one iteration's change of `d` to
// owner's `what` can only happen finitely often: a total that falls, a
// life total of a player who can lose by life, poison toward ten, damage
// or -1/-1 counters piling up. A loop with such a change ends, so it is
// not CR 104.4b's. Caller must hold g.mu.
func (g *Game) loopDeltaBoundsLocked(owner uuid.UUID, what string, d int) bool {
	p := g.playerByIDLocked(owner)
	switch what {
	case "life":
		return d < 0 && p != nil && g.canLoseLocked(p, LossLife)
	case "poison":
		return d > 0 && p != nil && g.canLoseLocked(p, LossPoison)
	case "damage", "permanent:" + CounterMinusOne:
		return d > 0
	}
	return d < 0
}

// loopUntappedTokens names a player's untapped tokens among the numbers
// a loop may change (#10214).
const loopUntappedTokens = "untapped tokens"

// loopTokensNamed starts the name of a player's count of tokens with
// one name among the numbers a loop may change (#10304).
const loopTokensNamed = "tokens named "

// loopDeltaSpends reports whether one iteration's change of `d` to
// `what` draws down a stock a repeated choice pays from: tokens,
// untapped tokens, tokens of one name, mana, energy, cards in exile, or
// counters. A loop's draws, damage and life changes are its effects,
// not its costs.
func loopDeltaSpends(what string, d int) bool {
	if d >= 0 {
		return false
	}
	switch {
	case what == "tokens", what == loopUntappedTokens, what == "energy", what == "exile",
		strings.HasPrefix(what, loopTokensNamed), strings.HasPrefix(what, "mana:"), strings.HasPrefix(what, "counter:"), strings.HasPrefix(what, "permanent:"):
		return true
	}
	return false
}

// loopCycleName is "<first card> ⇄ <second card>" from the stack labels
// of a period, which by catalog convention read "<card> — <what>".
func loopCycleName(period []LoopBeat) string {
	var first, second string
	for _, b := range period {
		if !b.resolution() {
			continue
		}
		name, _, _ := strings.Cut(b.Label, " — ")
		name = strings.TrimSpace(name)
		switch {
		case name == "":
		case first == "":
			first = name
		case name != first && second == "":
			second = name
		}
	}
	switch {
	case first == "":
		return "a loop"
	case second == "":
		return first
	}
	return first + " ⇄ " + second
}

// loopShapeLocked fingerprints the board's structure for a beat: the
// turn and step, how many steps are still to come in the turn, the live
// seats, the stack and the waiting triggers by
// kind, label and controller, the open prompts, and every nontoken
// permanent's state. Tokens are counted in the numbers instead (how
// many, and how many untapped), so a loop that makes one each time round
// keeps its shape. Caller must hold g.mu.
func (g *Game) loopShapeLocked() string {
	type perm struct {
		ID         uuid.UUID `json:"i"`
		Controller uuid.UUID `json:"c"`
		Tapped     bool      `json:"t,omitempty"`
		FaceDown   bool      `json:"f,omitempty"`
		Phased     bool      `json:"p,omitempty"`
		Attached   string    `json:"a,omitempty"`
	}
	var shape struct {
		Turn    int              `json:"turn"`
		Step    Step             `json:"step"`
		Active  int              `json:"active"`
		Plan    int              `json:"plan,omitempty"`
		Live    int              `json:"live"`
		Waiting []LoopStackEntry `json:"waiting,omitempty"`
		Pending []string         `json:"pending,omitempty"`
		Board   []perm           `json:"board,omitempty"`
	}
	shape.Turn, shape.Step, shape.Active, shape.Live = g.Turn.Seq, g.Turn.Step, g.Turn.ActiveSeat, g.liveSeatsLocked()
	// #10182: the rest of the turn. A run of extra phases or steps
	// (Moraug's landfall combats, each with the same begin-combat
	// trigger and nobody attacking) uses up one queued phase per time
	// round, so it ends by itself, and CR 104.4b draws only a loop
	// repeating "with no way to stop". Counting the queue makes each time round
	// a different shape, so it is no cycle. A loop inside one step
	// leaves the queue alone and is still seen, and so is one that
	// adds a phase every time it uses one up.
	shape.Plan = len(g.TurnPlan)
	// #10142: the stack is counted in the numbers (loopStackCountsLocked),
	// not fingerprinted here, so a loop that leaves the same ability
	// under itself each time round (Hangarback Walker's Thopter trigger
	// under Luminous Broodmoth's return) keeps its shape.
	for _, it := range g.PendingTriggers {
		if it != nil {
			shape.Waiting = append(shape.Waiting, LoopStackEntry{Kind: it.Kind, Label: it.Label, Controller: it.Controller})
		}
	}
	for _, c := range g.PendingChoices {
		if c != nil {
			shape.Pending = append(shape.Pending, string(c.Kind)+"@"+c.Chooser.String())
		}
	}
	tokens := map[uuid.UUID]bool{}
	for _, z := range []*Zone{g.Battlefield, g.PhasedOut} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			if IsTokenPtr(&z.Cards[i]) {
				tokens[z.Cards[i].InstanceID] = true
			}
		}
	}
	for zi, z := range []*Zone{g.Battlefield, g.PhasedOut} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			if tokens[c.InstanceID] {
				continue
			}
			p := perm{ID: c.InstanceID, Controller: c.Controller, Tapped: c.Tapped, FaceDown: c.FaceDown, Phased: zi == 1}
			switch {
			case c.AttachedTo.ID == uuid.Nil:
			case tokens[c.AttachedTo.ID]:
				p.Attached = "token"
			default:
				p.Attached = c.AttachedTo.ID.String()
			}
			shape.Board = append(shape.Board, p)
		}
	}
	sort.Slice(shape.Board, func(i, j int) bool { return shape.Board[i].ID.String() < shape.Board[j].ID.String() })
	raw, err := json.Marshal(shape)
	if err != nil {
		return uuid.NewString()
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:12])
}

// loopVecLocked flattens the numbers a loop may change — ADR 0193's
// totals plus the damage marked on each player's permanents — into
// parallel slices of name, owner and value, in a fixed order. Caller
// must hold g.mu.
func (g *Game) loopVecLocked() (names []string, owners []uuid.UUID, vals []int) {
	damage, untapped := map[uuid.UUID]int{}, map[uuid.UUID]int{}
	named := map[uuid.UUID]map[string]int{}
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			damage[c.Controller] += c.DamageMarked
			// #10214: the shape leaves tokens out, so it can't see one
			// tapped. Counted here, a cost that taps a different token
			// each time round uses up a stock (loopDeltaSpends).
			if !c.Tapped && IsTokenPtr(c) {
				untapped[c.Controller]++
			}
			// #10304: nor one token traded for another. Counted by name,
			// a cost that sacrifices a different creature token each time
			// round to make a Treasure (Warren Soultrader) uses up a
			// stock, though the token total stays the same.
			if IsTokenPtr(c) {
				m := named[c.Controller]
				if m == nil {
					m = map[string]int{}
					named[c.Controller] = m
				}
				m[loopTokensNamed+c.Name]++
			}
		}
	}
	stack := g.loopStackCountsLocked()
	for _, p := range g.loopTotalsLocked().Players {
		add := func(name string, v int) {
			names = append(names, name)
			owners = append(owners, p.ID)
			vals = append(vals, v)
		}
		add("life", p.Life)
		add("poison", p.Poison)
		add("energy", p.Energy)
		add("hand", p.Hand)
		add("library", p.Library)
		add("graveyard", p.Graveyard)
		add("exile", p.Exile)
		add("tokens", p.Tokens)
		add(loopUntappedTokens, untapped[p.ID])
		for _, k := range sortedKeys(named[p.ID]) {
			add(k, named[p.ID][k])
		}
		add("damage", damage[p.ID])
		for _, k := range sortedKeys(p.Mana) {
			add("mana:"+k, p.Mana[k])
		}
		for _, k := range sortedKeys(p.Counters) {
			add("counter:"+k, p.Counters[k])
		}
		for _, k := range sortedKeys(p.OnPermanents) {
			add("permanent:"+k, p.OnPermanents[k])
		}
		counts := stack[p.ID]
		for _, k := range sortedKeys(counts) {
			add(k, counts[k])
		}
	}
	return names, owners, vals
}

// loopStackPrefix starts the name of a count of stack objects among the
// numbers a loop may change (#10142).
const loopStackPrefix = "stack:"

// loopStackCountsLocked counts the stack's objects per controller, by
// kind and label: "stack:triggered:Hangarback Walker — …". Caller must
// hold g.mu.
func (g *Game) loopStackCountsLocked() map[uuid.UUID]map[string]int {
	out := map[uuid.UUID]map[string]int{}
	for _, item := range g.stackItemsBySeqLocked() {
		if item == nil {
			continue
		}
		m := out[item.Controller]
		if m == nil {
			m = map[string]int{}
			out[item.Controller] = m
		}
		m[loopStackPrefix+string(item.Kind)+":"+item.Label]++
	}
	return out
}

// loopStackGrowthNeutral reports whether more of the stack objects named
// `what` each time round is no change toward an end: a triggered or
// activated ability left under the loop. A spell copy piling up is
// treated like a card count, since a total may yet count spells.
func loopStackGrowthNeutral(what string) bool {
	rest := strings.TrimPrefix(what, loopStackPrefix)
	return strings.HasPrefix(rest, string(StackItemTriggered)+":") || strings.HasPrefix(rest, string(StackItemActivated)+":")
}

// answerTriggerOrderChoiceLocked takes an answered trigger-order prompt
// out of the queue (#10142). The order is a choice inside mandatory
// actions, as a target is (loopBeatOrder), so a loop of mandatory
// triggers that asks for an order each time round stays mandatory and
// CR 104.4b's draw can still find it. A standing answer leaves ADR
// 0055's run alone, as any standing answer does. Caller must hold g.mu.
func (g *Game) answerTriggerOrderChoiceLocked(idx int, auto bool) {
	if idx < 0 || idx >= len(g.PendingChoices) {
		return
	}
	g.removeChoiceAtLocked(idx)
	if auto {
		g.noteLoopDecisionBeatLocked(loopBeatOrder)
		g.TurnTally.LoopRepeat = nil
		return
	}
	g.notePlayerDecisionAsLocked(loopBeatOrder)
}

func sortedKeys(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func fingerprint(names []string, owners []uuid.UUID) string {
	h := sha256.New()
	for i, n := range names {
		h.Write([]byte(owners[i].String()))
		h.Write([]byte(n))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil)[:8])
}

// LoopCycleNetTextLocked renders one iteration of the detected loop's
// change for the table ("Ann: life -1; Luke: life +1"). Caller holds
// the read lock.
func (g *Game) LoopCycleNetTextLocked(c *LoopCycle) string {
	if c == nil {
		return ""
	}
	return g.loopNetTextLocked(c.Net, 1)
}

// loopCycleOwnsLocked reports whether the detector has a mandatory loop
// in hand (a draw announced, or a loop running to its end), so ADR
// 0055's breaker leaves it alone. Caller must hold g.mu.
func (g *Game) loopCycleOwnsLocked() bool {
	return g.LoopCycle != nil && g.LoopCycle.Kind == LoopCycleMandatory
}
