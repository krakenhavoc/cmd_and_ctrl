package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/mcpseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7457: Walking Ballista's "1 damage to any target" (declared
// ForTargets(DamageToTarget(0, 1)), no answer kind) took #7132's combat
// target match when it was aimed at the seat's own creature in the
// fight, so smart auto-pass stopped the seat in its own declare blockers
// and first-strike damage steps with nothing but a ping at its own
// attacker to hold the stop (pass23's audit, 12 windows in 72 games).
// Damage removes no creature from combat and prevents no combat damage,
// so a damage-only clause at the seat's own fighter answers nothing.

var ballista = game.Card{Name: "Walking Ballista", TypeLine: "Artifact Creature — Construct", ManaCost: "{X}{X}",
	Power: 2, Toughness: 2, OracleID: "4b515bb0-f275-4400-8032-3173b799ab40",
	Counters: map[string]int{game.CounterPlusOne: 2}}

func ballistaBoard(t *testing.T, blocked bool, step game.Step) (*kindBoard, uuid.UUID, uuid.UUID) {
	t.Helper()
	b, _, _, a := ownAttackBoard(t, blocked, step)
	bal := battlefieldCard(b.g, b.seat, ballista)
	givePriority(b.g, b.seat)
	return b, bal, a
}

func TestAnswersNowDamageAtYourOwnFighter(t *testing.T) {
	for _, step := range []game.Step{game.StepDeclareBlockers, game.StepFirstStrikeDamage} {
		for _, blocked := range []bool{false, true} {
			name := string(step) + ": your attacker, unblocked"
			if blocked {
				name = string(step) + ": your attacker, blocked"
			}
			t.Run(name, func(t *testing.T) {
				b, bal, a := ballistaBoard(t, blocked, step)
				got := targetVerdicts(t, legal.EnumerateFor(b.g, b.seat.ID), bal, legal.KindActivate)
				if got[a.String()] != "false" {
					t.Errorf("Ballista at your own attacker: answers_now %s, want false (all %v)", got[a.String()], got)
				}
				if blocked && got[b.otherBear.String()] != "true" {
					t.Errorf("Ballista at the blocker: answers_now %s, want true (all %v)", got[b.otherBear.String()], got)
				}
			})
		}
	}
	t.Run("an opponent's attacker at you", func(t *testing.T) {
		b, _, _ := combatTargetBoard(t)
		bal := battlefieldCard(b.g, b.seat, ballista)
		a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
		b.attack(t, a, b.seat.ID)
		b.toBlockers(t, nil, b.seat)
		givePriority(b.g, b.seat)
		if v := targetVerdicts(t, legal.EnumerateFor(b.g, b.seat.ID), bal, legal.KindActivate)[a.String()]; v != "true" {
			t.Errorf("Ballista at an attacker at you: answers_now %s, want true", v)
		}
	})
}

// ballistaMoves is Ballista's verdicts by target, players included.
func ballistaMoves(t *testing.T, b *kindBoard, bal uuid.UUID) map[string]string {
	t.Helper()
	return targetVerdicts(t, legal.EnumerateFor(b.g, b.seat.ID), bal, legal.KindActivate)
}

// The other half of #7457: in the seat's own declare blockers and
// first-strike damage steps, the same ping at a player or at a creature
// outside the fight is as good in the second main phase, so it is no
// response there. It keeps no verdict, which is a response, wherever
// waiting could cost something.
func TestAnswersNowDamageOutsideYourOwnFight(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	for _, step := range []game.Step{game.StepDeclareBlockers, game.StepFirstStrikeDamage} {
		for _, tc := range []struct {
			name string
			// build returns the board and Ballista.
			build func(t *testing.T) (*kindBoard, uuid.UUID)
			want  string
		}{
			{"your attacker unblocked, Ballista at home", func(t *testing.T) (*kindBoard, uuid.UUID) {
				b, bal, _ := ballistaBoard(t, false, step)
				return b, bal
			}, "false"},
			{"Ballista attacking, unblocked", func(t *testing.T) (*kindBoard, uuid.UUID) {
				return ballistaAttacks(t, false, step)
			}, "false"},
			{"Ballista attacking, blocked", func(t *testing.T) (*kindBoard, uuid.UUID) {
				return ballistaAttacks(t, true, step)
			}, "absent"},
			{"Ballista attacking, blocked by a creature that has left", func(t *testing.T) (*kindBoard, uuid.UUID) {
				b, bal := ballistaAttacks(t, true, step)
				b.g.WithWriteLock(func() { b.g.Battlefield.Remove(b.otherBear) })
				return b, bal
			}, "absent"},
			{"your attacker blocked, Ballista at home", func(t *testing.T) (*kindBoard, uuid.UUID) {
				b, bal, _ := ballistaBoard(t, true, step)
				return b, bal
			}, "absent"},
			{"Ballista attacking, unblocked, under an opponent's Murder", func(t *testing.T) (*kindBoard, uuid.UUID) {
				b, bal := ballistaAttacks(t, false, step)
				pushSpellAW(b.g, b.other, murder, targetCard(bal))
				return b, bal
			}, "absent"},
		} {
			t.Run(string(step)+": "+tc.name, func(t *testing.T) {
				b, bal := tc.build(t)
				outside := battlefieldCard(b.g, b.other, creature("Bystander", "{1}{G}", 2, 2))
				givePriority(b.g, b.seat)
				got := ballistaMoves(t, b, bal)
				for name, id := range map[string]uuid.UUID{"a player": b.other.ID, "a creature outside the fight": outside} {
					if got[id.String()] != tc.want {
						t.Errorf("Ballista at %s: answers_now %q, want %q (all %v)", name, got[id.String()], tc.want, got)
					}
				}
			})
		}
	}
	t.Run("an opponent's turn", func(t *testing.T) {
		b, _, _ := combatTargetBoard(t)
		bal := battlefieldCard(b.g, b.seat, ballista)
		a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
		b.attack(t, a, b.seat.ID)
		b.toBlockers(t, nil, b.seat)
		givePriority(b.g, b.seat)
		if v := ballistaMoves(t, b, bal)[b.other.ID.String()]; v != "absent" {
			t.Errorf("Ballista at a player, an attacker at you: answers_now %q, want absent", v)
		}
	})
	t.Run("an opponent's turn, your own blocker", func(t *testing.T) {
		b, _, _ := combatTargetBoard(t)
		bal := battlefieldCard(b.g, b.seat, ballista)
		a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
		b.attack(t, a, b.seat.ID)
		b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.bear: a}, b.seat)
		givePriority(b.g, b.seat)
		if v := ballistaMoves(t, b, bal)[b.bear.String()]; v != "true" {
			t.Errorf("Ballista at your own blocker on an opponent's turn: answers_now %q, want true, as before", v)
		}
	})
	t.Run("your declare attackers", func(t *testing.T) {
		b, _, _ := combatTargetBoardAt(t, 0)
		bal := battlefieldCard(b.g, b.seat, ballista)
		b.attack(t, b.bear, b.other.ID)
		givePriority(b.g, b.seat)
		if v := ballistaMoves(t, b, bal)[b.other.ID.String()]; v != "absent" {
			t.Errorf("Ballista at a player before blocks: answers_now %q, want absent", v)
		}
	})
}

// ballistaAttacks is the seat's Ballista attacking another player, with
// first strike so the first-strike damage step exists.
func ballistaAttacks(t *testing.T, blocked bool, step game.Step) (*kindBoard, uuid.UUID) {
	t.Helper()
	b := newKindBoard(t, 0, false)
	c := ballista
	c.Keywords = []string{"first strike"}
	if step == game.StepFirstStrikeDamage {
		// Both survive the first-strike damage.
		c.Power = 0
	}
	bal := battlefieldCard(b.g, b.seat, c)
	b.attack(t, bal, b.other.ID)
	blocks := map[uuid.UUID]uuid.UUID{}
	if blocked {
		blocks[b.otherBear] = bal
	}
	b.toBlockers(t, blocks, b.other)
	if step != game.StepDeclareBlockers {
		advanceTo(t, b.g, step)
	}
	givePriority(b.g, b.seat)
	return b, bal
}

// TestSmartPassBallistaInYourOwnDeclareBlockers reads the whole window as
// the MCP seat and the browser do: with Ballista the only possible
// response, smart auto-pass passes an unblocked attack, and still stops
// when Ballista itself is blocked.
func TestSmartPassBallistaInYourOwnDeclareBlockers(t *testing.T) {
	for _, blocked := range []bool{false, true} {
		g := newTable(t)
		for _, p := range g.Seats {
			clearHand(p)
		}
		me, other := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
		bal := battlefieldCard(g, me, ballista)
		blocker := battlefieldCard(g, other, creature("Blocker", "{1}{G}", 2, 2))
		b := &kindBoard{g: g, seat: me, active: me, other: other}
		b.attack(t, bal, other.ID)
		blocks := map[uuid.UUID]uuid.UUID{}
		if blocked {
			blocks[blocker] = bal
		}
		b.toBlockers(t, blocks, other)
		givePriority(g, me)
		view := protocol.ViewOfGameFor(g, me.ID.String())
		got := mcpseat.ReadSmartPass(&view, me.ID.String(), legal.EnumerateFor(g, me.ID))
		if !got.Window || got.Pass == blocked {
			t.Errorf("blocked %v: smart auto-pass reads %+v, want a window with Pass %v", blocked, got, !blocked)
		}
	}
}
