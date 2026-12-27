package legal_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_own_counter_test.go — #7805. A second counter at a spell
// the seat's own counter already targets held smart auto-pass. The seat's
// counter resolves first, and an answer to it lands on top, where the seat
// stops; the tests that play it out check the seat has that later window.

const (
	oracleNegate      = "3407fe41-fdd3-4119-8f70-4bc4590a379f"
	oracleSpellPierce = "d64b0848-0193-4025-ba62-63ecd8fb9f50"
)

func ownCounterspell() game.Card {
	return game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspell}
}

// ownCounterBoard is the active player's precombat main phase with the
// seat `offset` after them holding Negate and four Islands. On the stack,
// from the bottom: an opponent's Divination, their Murder on the seat's
// creature, and the seat's own `mine` at the Divination.
func ownCounterBoard(t *testing.T, offset int, mine game.Card) (b *kindBoard, negate, div, murder, own uuid.UUID) {
	t.Helper()
	b = newKindBoard(t, offset, false)
	advanceTo(t, b.g, game.StepPrecombatMain)
	lands(b.g, b.seat, "Island", "Island", 4)
	negate = handCard(b.seat, game.Card{Name: "Negate", TypeLine: "Instant", ManaCost: "{1}{U}", OracleID: oracleNegate})
	div = pushSpellAW(b.g, b.active, game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}"})
	murder = pushSpellAW(b.g, b.active, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
		game.TargetRef{Kind: game.TargetCard, ID: b.bear})
	own = pushSpellAW(b.g, b.seat, mine, game.TargetRef{Kind: game.TargetCard, ID: div})
	return b, negate, div, murder, own
}

func TestAnswersNowSecondCounterAtASpellYourCounterTargets(t *testing.T) {
	b, negate, div, murder, _ := ownCounterBoard(t, 1, ownCounterspell())
	// The Murder waits under the seat's counter too (#7992), so nothing
	// here stops the seat; TestAnswersNowSecondCounterGetsALaterWindow has
	// the window it stops in.
	if got := ownStackVerdict(t, b.g, b.seat, negate, legal.KindCast, div); got != "false" {
		t.Errorf("Negate at a Divination your Counterspell targets: answers_now %s, want false", got)
	}
	if got := ownStackVerdict(t, b.g, b.seat, negate, legal.KindCast, murder); got != "false" {
		t.Errorf("Negate at the Murder under your Counterspell: answers_now %s, want false", got)
	}
}

// TestAnswersNowSecondCounterKeepsItsStop: the boards where the backup may
// matter now, or where the seat's counter isn't one.
func TestAnswersNowSecondCounterKeepsItsStop(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mine   game.Card
		change func(t *testing.T, b *kindBoard, div, murder, own uuid.UUID)
	}{
		{"an opponent counters your counter", ownCounterspell(), func(_ *testing.T, b *kindBoard, _, _, own uuid.UUID) {
			pushSpellAW(b.g, b.active, ownCounterspell(), game.TargetRef{Kind: game.TargetCard, ID: own})
		}},
		{"an opponent's spell above it with another target", ownCounterspell(), func(_ *testing.T, b *kindBoard, _, _, _ uuid.UUID) {
			pushSpellAW(b.g, b.other, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
				game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}},
		{"an opponent's spell above it with no target", ownCounterspell(), func(_ *testing.T, b *kindBoard, _, _, _ uuid.UUID) {
			pushSpellAW(b.g, b.other, game.Card{Name: "Hush", TypeLine: "Instant", ManaCost: "{W}"})
		}},
		{"your counter was redirected", ownCounterspell(), func(_ *testing.T, b *kindBoard, _, murder, own uuid.UUID) {
			b.g.WithWriteLock(func() { b.g.StackMeta[own].Targets[0].ID = murder })
		}},
		{"your spell returns its pick", game.Card{Name: "Unsubstantiate", TypeLine: "Instant", ManaCost: "{1}{U}", OracleID: oracleUnsubstantiate}, nil},
		{"the counter is another player's", ownCounterspell(), func(_ *testing.T, b *kindBoard, _, _, own uuid.UUID) {
			b.g.WithWriteLock(func() {
				b.g.StackMeta[own].Controller = b.other.ID
				for i := range b.g.Stack.Cards {
					if b.g.Stack.Cards[i].InstanceID == own {
						b.g.Stack.Cards[i].Controller = b.other.ID
					}
				}
			})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, negate, div, murder, own := ownCounterBoard(t, 1, tc.mine)
			if tc.change != nil {
				tc.change(t, b, div, murder, own)
			}
			if got := ownStackVerdict(t, b.g, b.seat, negate, legal.KindCast, div); got != "absent" {
				t.Errorf("Negate at the Divination: answers_now %s, want absent", got)
			}
		})
	}
}

// TestAnswersNowSecondCounterAtASpellAboveYourCounter: a counter redirected
// at a spell above it resolves after that spell, so it answers nothing for
// it and the backup keeps its class.
func TestAnswersNowSecondCounterAtASpellAboveYourCounter(t *testing.T) {
	b, negate, _, _, own := ownCounterBoard(t, 1, ownCounterspell())
	above := pushSpellAW(b.g, b.active, game.Card{Name: "Opportunity", TypeLine: "Instant", ManaCost: "{4}{U}{U}"})
	b.g.WithWriteLock(func() { b.g.StackMeta[own].Targets[0].ID = above })
	if got := ownStackVerdict(t, b.g, b.seat, negate, legal.KindCast, above); got != "absent" {
		t.Errorf("Negate at a spell above your redirected Counterspell: answers_now %s, want absent", got)
	}
}

// TestAnswersNowSecondCounterGetsALaterWindow plays the pass out through
// the engine from every seat: whatever becomes of the seat's counter, the
// seat has priority again before the Divination resolves, and Negate at it
// keeps its class there.
func TestAnswersNowSecondCounterGetsALaterWindow(t *testing.T) {
	passed := func(t *testing.T, b *kindBoard, negate, div uuid.UUID) {
		t.Helper()
		if got := ownStackVerdict(t, b.g, b.seat, negate, legal.KindCast, div); got != "false" {
			t.Fatalf("Negate under your counter: answers_now %s, want false", got)
		}
		givePriority(b.g, b.active)
	}
	later := func(t *testing.T, b *kindBoard, negate, div uuid.UUID) {
		t.Helper()
		if got := verdictString(moveNaming(t, b.g, b.seat.ID, negate, legal.KindCast, div).AnswersNow); got != "absent" {
			t.Errorf("Negate once your counter is gone: answers_now %s, want absent", got)
		}
	}
	for offset := 1; offset < 4; offset++ {
		t.Run("the opponent pays", func(t *testing.T) {
			b, negate, div, _, _ := ownCounterBoard(t, offset, game.Card{Name: "Spell Pierce", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleSpellPierce})
			lands(b.g, b.active, "Island", "Island", 2)
			passed(t, b, negate, div)
			for range 8 {
				if len(b.g.PendingChoices) > 0 {
					break
				}
				if err := b.g.PassPriority(); err != nil {
					t.Fatalf("PassPriority: %v", err)
				}
			}
			if len(b.g.PendingChoices) == 0 {
				t.Fatal("Spell Pierce never asked for {2}")
			}
			if err := b.g.ResolvePayUnless(b.g.PendingChoices[0].ID, b.active.ID, true); err != nil {
				t.Fatalf("pay {2}: %v", err)
			}
			passUntilOnStack(t, b.g, b.seat, 2)
			later(t, b, negate, div)
		})
		t.Run("the counter does nothing", func(t *testing.T) {
			b, negate, div, _, own := ownCounterBoard(t, offset, ownCounterspell())
			passed(t, b, negate, div)
			// The counter leaves the stack with no effect, as one whose
			// target became illegal does.
			b.g.WithWriteLock(func() { b.g.StackMeta[own].Targets[0].ID = uuid.New() })
			passUntilOnStack(t, b.g, b.seat, 2)
			later(t, b, negate, div)
		})
		t.Run("an opponent counters it", func(t *testing.T) {
			b, negate, div, _, own := ownCounterBoard(t, offset, ownCounterspell())
			passed(t, b, negate, div)
			pushSpellAW(b.g, b.active, ownCounterspell(), game.TargetRef{Kind: game.TargetCard, ID: own})
			passUntilOnStack(t, b.g, b.seat, 4)
			later(t, b, negate, div)
			passUntilOnStack(t, b.g, b.seat, 2)
			later(t, b, negate, div)
		})
	}
}

// TestAnswersNowSecondCounterInATeamGame: in a Two-Headed Giant game a
// teammate is another player to the rule. A teammate's Counterspell at the
// spell, or a teammate's item above the seat's own, keeps the backup's
// class, and a passed backup gets its later window for both teammates.
func TestAnswersNowSecondCounterInATeamGame(t *testing.T) {
	for _, seat := range []int{2, 3} {
		board := func(t *testing.T) (*kindBoard, *game.Player, uuid.UUID, uuid.UUID) {
			t.Helper()
			g := game.NewGame()
			for i := range 4 {
				deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
				for j := range 20 {
					deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
				}
				if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
					t.Fatal(err)
				}
			}
			on := true
			if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
				t.Fatal(err)
			}
			if err := g.Start(rand.New(rand.NewPCG(7, 9))); err != nil {
				t.Fatal(err)
			}
			for _, p := range g.Seats {
				if err := g.KeepHand(p.ID); err != nil {
					t.Fatal(err)
				}
			}
			for _, p := range g.Seats {
				clearHand(p)
			}
			b := &kindBoard{g: g, active: g.Seats[0], seat: g.Seats[seat]}
			mate := g.Seats[5-seat]
			advanceTo(t, g, game.StepPrecombatMain)
			lands(g, b.seat, "Island", "Island", 4)
			b.bear = battlefieldCard(g, b.seat, creature("Seat Bear", "{1}{G}", 2, 2))
			negate := handCard(b.seat, game.Card{Name: "Negate", TypeLine: "Instant", ManaCost: "{1}{U}", OracleID: oracleNegate})
			div := pushSpellAW(g, b.active, game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}"})
			pushSpellAW(g, b.active, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
				game.TargetRef{Kind: game.TargetCard, ID: b.bear})
			return b, mate, negate, div
		}
		b, mate, negate, div := board(t)
		pushSpellAW(b.g, mate, ownCounterspell(), game.TargetRef{Kind: game.TargetCard, ID: div})
		if got := ownStackVerdict(t, b.g, b.seat, negate, legal.KindCast, div); got != "absent" {
			t.Errorf("seat %d: Negate beside a teammate's Counterspell: answers_now %s, want absent", seat, got)
		}

		b, _, negate, div = board(t)
		own := pushSpellAW(b.g, b.seat, ownCounterspell(), game.TargetRef{Kind: game.TargetCard, ID: div})
		if got := ownStackVerdict(t, b.g, b.seat, negate, legal.KindCast, div); got != "false" {
			t.Errorf("seat %d: Negate under your own Counterspell: answers_now %s, want false", seat, got)
		}
		b.g.WithWriteLock(func() { b.g.StackMeta[own].Targets[0].ID = uuid.New() })
		givePriority(b.g, b.active)
		passUntilOnStack(t, b.g, b.seat, 2)
		if got := verdictString(moveNaming(t, b.g, b.seat.ID, negate, legal.KindCast, div).AnswersNow); got != "absent" {
			t.Errorf("seat %d: Negate once your counter is gone: answers_now %s, want absent", seat, got)
		}

		b, mate, negate, div = board(t)
		pushSpellAW(b.g, b.seat, ownCounterspell(), game.TargetRef{Kind: game.TargetCard, ID: div})
		pushSpellAW(b.g, mate, game.Card{Name: "Hush", TypeLine: "Instant", ManaCost: "{W}"})
		if got := ownStackVerdict(t, b.g, b.seat, negate, legal.KindCast, div); got != "absent" {
			t.Errorf("seat %d: Negate under a teammate's spell above your counter: answers_now %s, want absent", seat, got)
		}
	}
}
