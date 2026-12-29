package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// waitmain.go is the owner's gate on #2457, recorded in ADR 0126's
// amendment of 2026-10-12: the bot's own upkeep and draw step are not a
// spend window.
//
// ADR 0126 §5 lets a mana-and-taps move clear a lower bar in two windows
// because the mana it spends "costs nothing the bot would otherwise
// keep": mana empties between steps (CR 106.4), and a permanent tapped
// there untaps before the bot needs it again (CR 502.3). Before the
// bot's first main phase the premise is the other way round. A land
// tapped in its upkeep or draw step stays tapped through both of its
// main phases, so the mana is exactly the mana the turn's sorcery-speed
// plays would have used. Review game 2 (06e98afa, seq 248) shows the
// cost: Prismari Command cast in the draw step with all three lands left
// nothing for the main phase, where Mary Read and Anne Bonny was
// castable.
//
// The owner's rule: an instant cast before the bot's first main phase,
// with an empty stack, has to beat the best main-phase use of the same
// mana, or it waits for the main phase. The same cast is still on offer
// in the main phase (the card stays where it is, and nothing the bot can
// see changes between the draw step and the main phase), so the best
// main-phase use of that mana is never worth less than the cast is now.
// The cast waits. In the main phase it competes with the land drop, the
// turn plan (ADR 0136) and every sorcery-speed cast for the same mana.
//
// A move with something on the stack to answer is not held: the window
// is the empty stack only. Nor is an activated ability: the gate is the
// owner's, for casts.

// waitsForMain reports whether m is a cast held for the bot's main phase
// (Config.WaitForMain).
func (p *Policy) waitsForMain(st *state, m legal.Move) bool {
	if p.closesBeforeMain(st, m) || p.deckingMillNow(st, m) {
		return false
	}
	if p.activationWaitsForMain(st, m) || p.handPlayWaitsForMain(st, m) || p.graveyardPlayWaitsForMain(st, m) || p.countWaitsForMain(st, m) || p.faceUpWaitsForMain(st, m) ||
		p.faceUpStrandsPlan(st, m) { // #10088 (face_up_plan.go)
		return true
	}
	return p.cfg.WaitForMain && p.beforeMain(st) && m.Kind == legal.KindCast && p.instantSpeed(st, m) &&
		!(p.cfg.KeepAnswers && p.removesDrawPunisher(st, m))
}

// beforeMain is the window the gate holds in: st.beforeMyMain, or, with
// Config.WaitPastTriggers, the same step with only untargeted triggered
// abilities on the stack (pastTriggers).
func (p *Policy) beforeMain(st *state) bool {
	return st.beforeMyMain || (p.cfg.WaitPastTriggers && st.pastTriggers)
}

// pastTriggers reports whether view v is the bot's own upkeep or draw
// step, with a main phase still to come, and a stack that holds only
// triggered abilities that target nothing (#6719,
// Config.WaitPastTriggers).
//
// The gate above is for the empty stack: a move with something on the
// stack to answer is not held. In #3615's round 11
// (`judged-aa4f5409-1047-s2`) the stack in the bot's own draw step held
// two opponents' triggers that made the bot draw (Dictate of Kruphix's
// and Kami of the Crescent Moon's), and the bot cast Assassin's Trophy
// at Kaito in response; the judge kept the removal and the mana for the
// main phase. A triggered ability that targets nothing gives a response
// nothing to answer: removing its source does not counter it (CR
// 113.7a), and once it resolves priority comes back with the stack
// empty (CR 117.3b), where the gate holds the cast as before. A spell,
// an activated ability, or a trigger that targets is still answered.
//
// With goadEnds (Config.WaitPastGoadEnds, #8147) the legacy "goad — the
// goad ends" trigger counts as targeting nothing: the creatures it lists
// ride as its Targets without being targets (CR 115.1), and it ends only
// goads that already ended (goad_ends.go). judged75
// (`judged-6071f30e-1552-s0`, seed 7575306, round 8): two of them sat on
// the stack in the bot's own upkeep, and Laser Screwdriver paid {3} to
// goad there, which left the main phase short of Gisela.
func pastTriggers(v *protocol.GameView, myTurn bool, step string, goadEnds bool) bool {
	if !myTurn || (step != "upkeep" && step != "draw") || len(v.Stack.Cards) > 0 || len(v.StackItems) == 0 {
		return false
	}
	for i := range v.StackItems {
		if it := &v.StackItems[i]; it.Kind != "triggered" || len(it.Targets) > 0 && !(goadEnds && endsOnlyExpiredGoads(it)) {
			return false
		}
	}
	return len(v.Turn.Upcoming) == 0 || mainPhaseUpcoming(v)
}

// activationWaitsForMain is #6700's Config.ActivationsWaitForMain: the
// owner's gate above, for an activated ability that costs mana.
//
// Round 9's judged windows had the bot spend its own upkeep's mana on
// activations: Treasure Vault for X=3 (six mana and the land for three
// Treasures, with Karn and Liquimetal Torque's Statuary in hand), and
// Academy Ruins putting an Ornithopter on top of its library in place of
// its draw; four #6714 windows had Folio of Fancies draw for the whole
// table there. The premise is the casts': a land tapped before the first
// main phase stays tapped through both, and the same activation is on
// offer in the main phase beside every sorcery-speed use of that mana.
// A mana sink already waits there (#4559); this is every other
// activation with a mana cost. One that costs no mana (a sacrifice
// outlet, a free loyalty-less row) spends nothing the main phase wants
// and is priced as before.
func (p *Policy) activationWaitsForMain(st *state, m legal.Move) bool {
	if !p.cfg.ActivationsWaitForMain || !p.beforeMain(st) || m.Kind != legal.KindActivate {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	if src == nil {
		return false
	}
	row := activatedRow(src, ap.AbilityIndex)
	return row != nil && !row.SorcerySpeed && row.ManaCost != "" && row.ManaCost != "{0}"
}

// removesDrawPunisher reports whether m, cast in the bot's own upkeep,
// removes an opposing permanent with a row that fires when the bot draws
// (#6626): Sheoldred, the Apocalypse, Smothering Tithe. Something the bot
// can see does change before the main phase then: the draw step fires
// the row. Killed in the upkeep it does not, and the mana is the main
// phase's either way.
func (p *Policy) removesDrawPunisher(st *state, m legal.Move) bool {
	if !st.myTurn || st.step != "upkeep" {
		return false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil {
		return false
	}
	targets := spellTargets(card, cp)
	if len(targets) == 0 {
		return false
	}
	for _, t := range targets {
		bc := st.bf[t.ID]
		if t.Kind != "card" || bc == nil || bc.Controller == st.me || !removalPick(card, cp, t) || !firesOnOpponentDraw(bc) {
			return false
		}
	}
	return true
}

// firesOnOpponentDraw reports whether c has a triggered row declared to
// fire on each card an opponent of its controller draws.
func firesOnOpponentDraw(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "opponent_draw" {
			return true
		}
	}
	return false
}
