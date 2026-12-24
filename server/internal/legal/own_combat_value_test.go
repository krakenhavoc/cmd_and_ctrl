package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const (
	oracleKeepWatchOC      = "847b5be5-cb0c-4857-bcd9-c5cfe55fdaeb"
	oracleHuntersInsightOC = "cf8a0782-f545-445e-abac-d9063dad696b"
)

var brainstormOC = game.Card{Name: "Brainstorm", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleBrainstormVO}

// combatStepsOC is every step of the combat phase.
var combatStepsOC = []game.Step{
	game.StepBeginCombat, game.StepDeclareAttackers, game.StepDeclareBlockers,
	game.StepFirstStrikeDamage, game.StepCombatDamage, game.StepEndCombat,
}

// setStepOC puts the cursor on a step of the turn in progress, as the
// template turn reaches it, so the steps a combat with no attackers skips
// can be read too.
func setStepOC(g *game.Game, step game.Step) {
	g.WithWriteLock(func() {
		g.Turn.Step, g.Turn.Phase = step, game.PhaseOf(step)
	})
}

// TestAnswersNowAValueCastWaitsForTheSeatsPostcombatMain is #7816 (the
// owner's decision of 2026-12-24): with an empty stack, Brainstorm answers
// nothing in every step of the seat's own combat. An opponent's combat, any
// end step and an item on the stack keep #2877's class.
func TestAnswersNowAValueCastWaitsForTheSeatsPostcombatMain(t *testing.T) {
	read := func(t *testing.T, offset int, step game.Step, oppSpell bool, want *bool) {
		t.Helper()
		b := newKindBoard(t, offset, false)
		lands(b.g, b.seat, "Island", "Island", 1)
		bs := handCard(b.seat, brainstormOC)
		advanceTo(t, b.g, game.StepPrecombatMain)
		setStepOC(b.g, step)
		if oppSpell {
			pushSpellAW(b.g, b.other, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO})
		}
		givePriority(b.g, b.seat)
		moves := legal.EnumerateFor(b.g, b.seat.ID)
		wantVerdict(t, moves, "Brainstorm", bs, legal.KindCast, want)
		for _, m := range movesFrom(moves, bs, legal.KindCast) {
			if !m.ValueOnly {
				t.Errorf("Brainstorm lost value_only (%s)", m.Label)
			}
		}
	}
	for _, step := range combatStepsOC {
		t.Run("own "+string(step), func(t *testing.T) { read(t, 0, step, false, verdict(false)) })
		t.Run("own "+string(step)+" under an opponent's spell", func(t *testing.T) { read(t, 0, step, true, nil) })
		t.Run("opponent's "+string(step), func(t *testing.T) { read(t, 2, step, false, nil) })
	}
	t.Run("own precombat main", func(t *testing.T) { read(t, 0, game.StepPrecombatMain, false, nil) })
	t.Run("own end step", func(t *testing.T) { read(t, 0, game.StepEnd, false, nil) })
	t.Run("opponent's end step", func(t *testing.T) { read(t, 2, game.StepEnd, false, nil) })
}

// Where the main phase is not coming, or the mana won't last until it, the
// cast can't wait.
func TestAnswersNowAValueCastThatCantWaitKeepsItsClass(t *testing.T) {
	for _, tc := range []struct {
		name string
		do   func(*game.Game, *game.Player)
		want *bool
	}{
		{"an added combat and main phase", func(g *game.Game, p *game.Player) {
			g.AddPhasesForEffect(uuid.New(), game.PhaseAnchor{Kind: game.AnchorThisPhase}, game.PhaseKindCombat, game.PhaseKindMain)
		}, verdict(false)},
		{"the seat skips its main phases this turn", func(g *game.Game, p *game.Player) {
			g.SkipThisTurnForEffect(p.ID, uuid.New(), game.SkipThisTurnMain, "Fatespinner")
		}, nil},
		{"the seat skips its draw step this turn", func(g *game.Game, p *game.Player) {
			g.SkipThisTurnForEffect(p.ID, uuid.New(), game.SkipThisTurnDraw, "Fatespinner")
		}, verdict(false)},
		{"floating mana", func(g *game.Game, p *game.Player) {
			p.ManaPool.AddMana(game.ManaToken{Color: "U"})
		}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, 0, false)
			lands(b.g, b.seat, "Island", "Island", 1)
			bs := handCard(b.seat, brainstormOC)
			advanceTo(t, b.g, game.StepDeclareAttackers)
			b.g.WithWriteLock(func() { tc.do(b.g, b.seat) })
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Brainstorm", bs, legal.KindCast, tc.want)
		})
	}
}

// Controlling another player's turn (CR 723.1) doesn't make it the
// controller's own: the active player's postcombat main phase is no place
// for the controller's instant, so it keeps its class.
func TestAnswersNowAValueCastOnATurnTheSeatControls(t *testing.T) {
	b := newKindBoard(t, 2, false)
	lands(b.g, b.seat, "Island", "Island", 1)
	bs := handCard(b.seat, brainstormOC)
	advanceTo(t, b.g, game.StepDeclareAttackers)
	b.g.WithWriteLock(func() {
		b.g.PlayerControls = append(b.g.PlayerControls, game.PlayerControl{
			Controller: b.seat.ID, Controlled: b.active.ID, Source: uuid.New(), SourceName: "Mindslaver",
			Stage: game.ControlTurn, Until: game.ControlUntilTurn, TurnSeq: b.g.Turn.Seq,
		})
		if got := b.g.ControllerOfPlayerLocked(b.active.ID); got != b.seat.ID {
			t.Fatalf("setup: the active player is controlled by %s, want the seat", got)
		}
	})
	givePriority(b.g, b.seat)
	wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Brainstorm", bs, legal.KindCast, nil)
}

// A cast that does more than give value is judged by what it declares, and a
// value cast the fight matters to keeps its class.
func TestAnswersNowOwnCombatKeepsCastsTheFightMattersTo(t *testing.T) {
	b := newKindBoard(t, 0, false)
	lands(b.g, b.seat, "Island", "Island", 6)
	lands(b.g, b.seat, "Swamp", "Swamp", 2)
	lands(b.g, b.seat, "Forest", "Forest", 3)
	bs := handCard(b.seat, brainstormOC)
	watch := handCard(b.seat, game.Card{Name: "Keep Watch", TypeLine: "Instant", ManaCost: "{2}{U}", OracleID: oracleKeepWatchOC})
	insight := handCard(b.seat, game.Card{Name: "Hunter's Insight", TypeLine: "Instant", ManaCost: "{2}{G}", OracleID: oracleHuntersInsightOC})
	murder := handCard(b.seat, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder})
	undeclared := handCard(b.seat, game.Card{Name: "Instance Instant", TypeLine: "Instant", ManaCost: "{G}"})
	confluence := handCard(b.seat, game.Card{Name: "Mystic Confluence", TypeLine: "Instant", ManaCost: "{3}{U}{U}{U}", OracleID: oracleMysticConfluenceVO})
	b.attack(t, b.bear, b.other.ID)
	givePriority(b.g, b.seat)
	moves := legal.EnumerateFor(b.g, b.seat.ID)
	wantVerdict(t, moves, "Brainstorm", bs, legal.KindCast, verdict(false))
	wantVerdict(t, moves, "Keep Watch", watch, legal.KindCast, nil)
	wantVerdict(t, moves, "Hunter's Insight", insight, legal.KindCast, nil)
	wantVerdict(t, moves, "Murder", murder, legal.KindCast, nil)
	wantVerdict(t, moves, "an undeclared instant", undeclared, legal.KindCast, nil)
	var draws, bounces bool
	for _, m := range movesFrom(moves, confluence, legal.KindCast) {
		if m.ValueOnly {
			draws = true
			if verdictString(m.AnswersNow) != verdictString(verdict(false)) {
				t.Errorf("Mystic Confluence drawing three: answers_now %s, want false", verdictString(m.AnswersNow))
			}
		} else {
			bounces = true
			if m.AnswersNow != nil {
				t.Errorf("Mystic Confluence with a bounce: answers_now %s, want none (%s)", verdictString(m.AnswersNow), m.Label)
			}
		}
	}
	if !draws || !bounces {
		t.Errorf("want Confluence with and without its bounce, saw draws=%v bounces=%v", draws, bounces)
	}
}
