package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_answered.go is Config.CrackBackAnswered (#6791): one blocker
// between the bot and a lethal swing is no defence when the swinging
// opponent's own board can take that blocker away first.
//
// The crack-back matches each opponent's attackers against the creatures
// the bot keeps home. In judged36's `judged-88a151a3-1431-s2` the bot was
// at 16 commander damage from Atraxa, Praetors' Voice, an 8/8 flier: the
// next hit kills it (CR 903.10a). CrackBackCommanderDamage counted that,
// and still let Drana, Liberator of Malakir swing for 3, because
// Marshland Bloodcaster stayed home and could block Atraxa. Atraxa's
// controller also had Teferi, Master of Time on 2 loyalty, whose loyalty
// abilities it may activate on any player's turn: two +1s before its own
// turn, then "−3: Target creature you don't control phases out" on the
// Bloodcaster.
//
// With the switch on, an opponent whose swing the home blockers stop is
// asked again with any one of them gone, when it has an activated ability
// on the battlefield it can pay for on its next turn that removes a
// creature the bot controls or phases it out. If some single loss makes
// the swing lethal, by life or by commander damage:
//
//   - keepValue and the wide swing count that opponent as one who could
//     kill the bot (Config.CrackBackDeath), so an attacker that is the
//     second blocker is charged for leaving;
//   - the race and the attrition exchanges read their crack-back as
//     lethal, but only when the swing is what opened it: a defence that
//     is already that thin with everyone home vetoes nothing.
//
// Only what is on the battlefield counts. A removal spell in a hand is a
// guess, and the bot does not price guesses as deaths.

// answeredKillers is how many opponents could kill the bot through home
// only by first answering one of its blockers: with an ability on their
// board, or, where the swing holds several lethal attackers, with anything
// (Config.CrackBackSpare, crack_spare.go, #8700).
func (p *Policy) answeredKillers(st *state, home []*protocol.CardView) int {
	if !p.cfg.CrackBackAnswered && !p.cfg.CrackBackSpare {
		return 0
	}
	n := 0
	for _, o := range st.opps {
		theirs := st.crackAttackers(o.ID)
		if (p.cfg.CrackBackSpare && p.needsSpareKept(st, o.ID, theirs, home)) ||
			(p.cfg.CrackBackAnswered && !st.crackKills(theirs, home) && st.answeredCrackKills(o.ID, theirs, home)) {
			n++
		}
	}
	return n
}

// swingOpensAnswer reports whether seat can answer a blocker out of home
// and kill the bot with theirs, or leaves no spare against several lethal
// attackers (#8700), when it could not with every creature the
// bot has untapped now still home.
func (st *state) swingOpensAnswer(seat string, theirs, home []*protocol.CardView) bool {
	opens := func(home []*protocol.CardView) bool {
		return (st.crackAnswered && st.answeredCrackKills(seat, theirs, home)) ||
			(st.crackSpare && st.needsSpare(theirs, home)) // #8700
	}
	if !opens(home) {
		return false
	}
	var all []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) && !c.Tapped && !st.leavesHome(c) {
			all = append(all, c)
		}
	}
	return !st.crackKills(theirs, all) && !opens(all)
}

// crackAttackers is the creatures the crack-back has seat swing.
func (st *state) crackAttackers(seat string) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == seat && isCreature(c) && !hasKeyword(c, "defender") && combatPower(c) > 0 && !st.goadedAway(c) {
			out = append(out, c)
		}
	}
	return out
}

// crackKills reports whether attackers kill the bot through home, by life
// or by commander damage.
func (st *state) crackKills(attackers, home []*protocol.CardView) bool {
	if st.myEval == nil {
		return false
	}
	return (!st.myEval.CantLoseLife && crackBackPower(st, attackers, home) >= st.myEval.Life) ||
		(st.crackCmdr && st.cmdrCrackLethal(attackers, home))
}

// answeredCrackKills reports whether attackers kill the bot once an
// activated ability on seat's battlefield, one it can pay for on its next
// turn, takes one creature out of home. A source that taps or sacrifices
// itself for the ability does not attack as well.
func (st *state) answeredCrackKills(seat string, attackers, home []*protocol.CardView) bool {
	if len(attackers) == 0 || len(home) == 0 {
		return false
	}
	m := st.crackMemo()
	if m == nil {
		return st.answeredCrackKillsNow(seat, attackers, home)
	}
	key := crackMemoKey(seat, attackers, home)
	for _, e := range m.seen[key] {
		if slices.Equal(e.attackers, attackers) && slices.Equal(e.home, home) {
			return e.kills
		}
	}
	kills := st.answeredCrackKillsNow(seat, attackers, home)
	m.seen[key] = append(m.seen[key], crackMemoEntry{
		attackers: slices.Clone(attackers), home: slices.Clone(home), kills: kills,
	})
	return kills
}

// answeredCrackKillsNow is answeredCrackKills, asked afresh.
func (st *state) answeredCrackKillsNow(seat string, attackers, home []*protocol.CardView) bool {
	if st.myEval == nil {
		return false
	}
	// #7962: every crackKills below is the same swing and home less a
	// card or two, so their blocks are read once (crack_grid.go).
	var g *crackGrid
	for i := range st.view.Battlefield.Cards {
		src := &st.view.Battlefield.Cards[i]
		if src.Controller != seat {
			continue
		}
		for j := range src.ActivatedAbilities {
			row := &src.ActivatedAbilities[j]
			if row.Purpose == nil || row.LegalTargets == nil || !st.payableNextTurn(src, row) {
				continue
			}
			gone := ""
			if row.TapCost || row.SacrificeSelf {
				gone = src.InstanceID
			}
			for _, b := range home {
				if !contains(row.LegalTargets.Cards, b.InstanceID) || !takesBlocker(src, row, b) {
					continue
				}
				if g == nil {
					g = newCrackGrid(st, attackers, home)
				}
				if g.kills(gone, b.InstanceID) {
					return true
				}
			}
		}
	}
	return false
}

// crackMemoState is answeredCrackKills' memory for one state (#7962).
//
// The attack planner asks the same question many times over one board:
// the dry run's attrition prefixes, the race's two answers and the
// haste moves each rebuild the same home and the same opposing swing,
// and each ask matched every answerable blocker out of home again. In
// #7962's repro two thirds of the asks repeated one already answered on
// the same state.
//
// An entry holds the very card pointers it was asked with, so a card a
// later ask copies and changes (a grown team, a pumped attacker) is a
// different question, and no pointer it holds is freed and reused. The
// memory belongs to one state: it is dropped when the state it was made
// for is not the one asking (a struct copy with another view or another
// life), or when any field the answer reads has moved. A state whose
// noBlock is set (cant_block.go sets and clears it in place) is never
// remembered.
type crackMemoState struct {
	in   crackMemoInputs
	seen map[string][]crackMemoEntry
	// races, nexts and spareless are the race's (race_memo.go).
	races     map[string][]*raceMemoEntry
	nexts     map[string][]exchangeMemoEntry
	spareless *state
	// needed is neededBlockCost by policy and creature, and homeKillers
	// the opponents who kill the bot with every blocker home, by policy
	// (clamp_host.go).
	needed      map[neededKey]float64
	homeKillers map[*Policy]int
	// doomed is doomedAtHome's answers (doomed_memo.go).
	doomed map[doomedKey]bool
	// openedBases and opened are the attack a pick opens
	// (opened_attack_memo.go).
	openedBases []*openedBaseEntry
	opened      []openedEntry
	// tapKeeps is the crack-backs tapKeepExtra compares (tap_keep_memo.go).
	tapKeeps *tapKeepMemo
	// focus is the crack-backs keepValue compares (crack_focus_memo.go).
	focus map[crackFocusKey][]crackFocusEntry
	// walkerGuards is the planeswalker guards homeJobs compares
	// (walker_guard_memo.go).
	walkerGuards map[tapKeepKey][]float64
	// unblocked is unblockedPower's answers (unblocked_memo.go).
	unblocked *unblockedMemo
	// work, when not nil, counts the estimates made afresh under this
	// memory: a dry run's meter (equip_dry_run_cap.go, #10267). A memory
	// made in place of this one keeps counting on it.
	work *int
}

// crackMemoInputs is what an answer reads besides its cards.
type crackMemoInputs struct {
	owner                                 *state
	view                                  *protocol.GameView
	board                                 *protocol.CardView // &view.Battlefield.Cards[0]
	cards                                 int
	seat                                  *protocol.PlayerView
	myEval                                *SeatEval
	life                                  int
	cantLose                              bool
	me                                    string
	cmdr, menace, protection, blockerBars bool
	attackerBars                          bool
}

// crackMemoEntry is one remembered answer.
type crackMemoEntry struct {
	attackers, home []*protocol.CardView
	kills           bool
}

// crackMemo is st's crackMemoState, made afresh when the one it holds
// was made for another state or other inputs; nil when st must not
// remember.
func (st *state) crackMemo() *crackMemoState {
	if st.noBlock != nil || st.myEval == nil || st.view == nil {
		return nil
	}
	want := crackMemoInputs{
		owner: st, view: st.view, cards: len(st.view.Battlefield.Cards), seat: st.seat, myEval: st.myEval,
		life: st.myEval.Life, cantLose: st.myEval.CantLoseLife, me: st.me,
		cmdr: st.crackCmdr, menace: st.menaceBlocks, protection: st.protectionEvades, blockerBars: st.blockerBars,
		attackerBars: st.attackerBars,
	}
	if want.cards > 0 {
		want.board = &st.view.Battlefield.Cards[0]
	}
	m := st.crackMemory
	if m != nil && m.in == want {
		return m
	}
	st.crackMemory = &crackMemoState{in: want, seen: map[string][]crackMemoEntry{}}
	if m != nil {
		st.crackMemory.work = m.work
	}
	return st.crackMemory
}

// crackMemoKey is the instance ids an ask names, which entries share
// when one is a copy of the other's card.
func crackMemoKey(seat string, attackers, home []*protocol.CardView) string {
	var b strings.Builder
	b.WriteString(seat)
	for _, c := range attackers {
		b.WriteByte(',')
		b.WriteString(c.InstanceID)
	}
	b.WriteByte('|')
	for _, c := range home {
		b.WriteByte(',')
		b.WriteString(c.InstanceID)
	}
	return b.String()
}

// withoutCard is cards less c.
func withoutCard(cards []*protocol.CardView, c *protocol.CardView) []*protocol.CardView {
	out := make([]*protocol.CardView, 0, len(cards))
	for _, x := range cards {
		if x.InstanceID != c.InstanceID {
			out = append(out, x)
		}
	}
	return out
}

// takesBlocker reports whether row's pick of b, a creature it may target,
// stops b from blocking this cycle: b phases out, takes enough damage, or
// is removed by a row that declares a removal and no damage amount.
func takesBlocker(src *protocol.CardView, row *protocol.ActivatedAbilityView, b *protocol.CardView) bool {
	e := entryAt(row.Purpose, 0)
	switch {
	case e == nil:
		return row.Purpose.Declares("remove") &&
			(row.Purpose.RemovesByExile || !hasKeyword(b, "indestructible"))
	case e.PhasesOut:
		return true
	case e.Damage > 0:
		return damageKills(src, b, e.Damage)
	}
	return false
}

// payableNextTurn reports whether src's controller can activate row in
// its next turn's main phase: the loyalty it will have by then, or mana
// from the lands it controls. A cost it cannot read counts as unpayable.
func (st *state) payableNextTurn(src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	if row.ConditionUnmet || row.Exhausted || row.PowerUpUsed || row.CantActivate != "" ||
		row.LoyaltyCostX || row.EnergyCost > 0 || row.EnergyCostX {
		return false
	}
	if row.LoyaltyCost != nil {
		return src.Counters["loyalty"]+st.loyaltyBefore(src) >= -*row.LoyaltyCost
	}
	lands := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == src.Controller && typeLineWord(c.TypeLine, "land") {
			lands++
		}
	}
	return manaValue(row.ManaCost, 0) <= lands
}

// loyaltyBefore is the loyalty src can add before its controller's next
// turn: its best plus ability once on each turn until then (CR 606.3),
// for a planeswalker that may activate on any player's turn, and nothing
// for any other.
func (st *state) loyaltyBefore(src *protocol.CardView) int {
	anyTurn := false
	for i := range src.AbilityRows {
		l := strings.ToLower(src.AbilityRows[i].Label)
		if src.AbilityRows[i].Kind == "static" && strings.Contains(l, "activate loyalty abilities of") && strings.Contains(l, "any player's turn") {
			anyTurn = true
		}
	}
	if !anyTurn {
		return 0
	}
	plus := 0
	for i := range src.ActivatedAbilities {
		if a := &src.ActivatedAbilities[i]; a.LoyaltyCost != nil && !a.LoyaltyCostX {
			plus = max(plus, *a.LoyaltyCost)
		}
	}
	turns := 0
	if !src.LoyaltyActivated {
		turns++ // the turn in progress
	}
	n := len(st.view.Seats)
	for k := 1; k < n; k++ {
		s := &st.view.Seats[(st.view.Turn.ActiveSeat+k)%n]
		if s.ID == src.Controller {
			return plus * turns
		}
		if !s.Eliminated {
			turns++
		}
	}
	return 0
}
