package legal_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #7132: a targeted move with no verdict of its own (Labyrinth of
// Skophos declares nothing; Whisk Away declares remove) matches in the
// declare blockers and first-strike damage steps when it targets a
// creature in a fight that involves the seat. Before, it carried no
// verdict there, and smart auto-pass passed the first-strike damage step
// away (pass6, seed 131207 turn 9).

const (
	oracleLabyrinthOfSkophos = "9ec5a487-d8ed-459a-8f58-56f6e9a2dfe8"
	oracleWhiskAway          = "ac141fe0-328a-4d9b-8048-b0c47f399587"
)

var (
	labyrinthOfSkophos = game.Card{Name: "Labyrinth of Skophos", TypeLine: "Land", OracleID: oracleLabyrinthOfSkophos}
	whiskAway          = game.Card{Name: "Whisk Away", TypeLine: "Instant", ManaCost: "{2}{U}", OracleID: oracleWhiskAway}
	firstStriker       = game.Card{Name: "First Striker", TypeLine: "Creature — Knight", ManaCost: "{W}",
		Power: 1, Toughness: 1, Keywords: []string{"first strike"}}
)

// combatTargetBoard is a kindBoard whose seat, an opponent of the active
// player, holds Labyrinth of Skophos, four Islands and Whisk Away.
func combatTargetBoard(t *testing.T) (*kindBoard, uuid.UUID, uuid.UUID) {
	t.Helper()
	b := newKindBoard(t, 1, false)
	lab := battlefieldCard(b.g, b.seat, labyrinthOfSkophos)
	for i := 0; i < 4; i++ {
		battlefieldCard(b.g, b.seat, basic("Island", "Island"))
	}
	whisk := whiskAway
	whisk.InstanceID = uuid.New()
	whisk.Owner, whisk.Controller = b.seat.ID, b.seat.ID
	b.seat.Hand.PushTop(whisk)
	return b, lab, whisk.InstanceID
}

// targetVerdicts is every move of `kind` from `source`, keyed by the card
// it targets.
func targetVerdicts(t *testing.T, moves []legal.Move, source uuid.UUID, kind legal.Kind) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, m := range movesFrom(moves, source, kind) {
		for _, id := range moveTargetIDs(t, m) {
			out[id] = verdictString(m.AnswersNow)
		}
	}
	if len(out) == 0 {
		t.Fatalf("no targeted %s move from %s: %v", kind, source, labels(moves))
	}
	return out
}

func TestAnswersNowCombatTargetFirstStrikeStep(t *testing.T) {
	t.Run("an attacker at the seat, unblocked", func(t *testing.T) {
		b, lab, whisk := combatTargetBoard(t)
		a := battlefieldCard(b.g, b.active, firstStriker)
		b.attack(t, a, b.seat.ID)
		b.toBlockers(t, nil, b.seat)
		advanceTo(t, b.g, game.StepFirstStrikeDamage)
		givePriority(b.g, b.seat)
		moves := legal.EnumerateFor(b.g, b.seat.ID)
		wantVerdict(t, moves, labyrinthOfSkophos.Name, lab, legal.KindActivate, verdict(true))
		wantVerdict(t, moves, whiskAway.Name, whisk, legal.KindCast, verdict(true))
	})
	t.Run("the seat's blocker and what it blocks", func(t *testing.T) {
		b, lab, _ := combatTargetBoard(t)
		a := battlefieldCard(b.g, b.active, firstStriker)
		b.attack(t, a, b.seat.ID)
		b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.bear: a}, b.seat)
		advanceTo(t, b.g, game.StepFirstStrikeDamage)
		givePriority(b.g, b.seat)
		got := targetVerdicts(t, legal.EnumerateFor(b.g, b.seat.ID), lab, legal.KindActivate)
		if got[a.String()] != "true" || got[b.bear.String()] != "true" {
			t.Fatalf("verdicts by target %v, want true on the attacker and the seat's blocker", got)
		}
	})
	t.Run("another player's fight", func(t *testing.T) {
		b, lab, whisk := combatTargetBoard(t)
		a := battlefieldCard(b.g, b.active, firstStriker)
		b.attack(t, a, b.other.ID)
		b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: a}, b.other)
		advanceTo(t, b.g, game.StepFirstStrikeDamage)
		givePriority(b.g, b.seat)
		moves := legal.EnumerateFor(b.g, b.seat.ID)
		wantVerdict(t, moves, labyrinthOfSkophos.Name, lab, legal.KindActivate, nil)
		wantVerdict(t, moves, whiskAway.Name, whisk, legal.KindCast, nil)
	})
	t.Run("mixed: only the seat's fight matches", func(t *testing.T) {
		b, lab, _ := combatTargetBoard(t)
		atSeat := battlefieldCard(b.g, b.active, firstStriker)
		atOther := battlefieldCard(b.g, b.active, creature("Other Attacker", "{2}{G}", 3, 3))
		b.attack(t, atSeat, b.seat.ID)
		if err := b.g.DeclareAttacker(atOther, b.other.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
		b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: atOther}, b.seat, b.other)
		advanceTo(t, b.g, game.StepFirstStrikeDamage)
		givePriority(b.g, b.seat)
		got := targetVerdicts(t, legal.EnumerateFor(b.g, b.seat.ID), lab, legal.KindActivate)
		want := map[string]string{atSeat.String(): "true", atOther.String(): "absent", b.otherBear.String(): "absent"}
		for id, v := range want {
			if got[id] != v {
				t.Errorf("target %s: answers_now %s, want %s (all %v)", id, got[id], v, got)
			}
		}
	})
}

func TestAnswersNowCombatTargetDeclareBlockersStep(t *testing.T) {
	b, lab, _ := combatTargetBoard(t)
	a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
	b.attack(t, a, b.seat.ID)
	b.toBlockers(t, nil, b.seat)
	givePriority(b.g, b.seat)
	wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), labyrinthOfSkophos.Name, lab, legal.KindActivate, verdict(true))
}

// The declare attackers step keeps today's class: no verdict, and the
// old flags hold the move as a combat response there.
func TestAnswersNowCombatTargetNotBeforeBlocks(t *testing.T) {
	b, lab, _ := combatTargetBoard(t)
	a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
	b.attack(t, a, b.seat.ID)
	givePriority(b.g, b.seat)
	wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), labyrinthOfSkophos.Name, lab, legal.KindActivate, nil)
}

// moveTargetIDs is the IDs a move's announcement targets.
func moveTargetIDs(t *testing.T, m legal.Move) []string {
	t.Helper()
	var p struct {
		Targets []struct {
			ID string `json:"id"`
		} `json:"targets"`
	}
	if err := json.Unmarshal(m.Params, &p); err != nil {
		t.Fatalf("params of %s: %v", m.Label, err)
	}
	out := make([]string, 0, len(p.Targets))
	for _, r := range p.Targets {
		out = append(out, r.ID)
	}
	return out
}

// #7299: an unblocked attacker is dealt no combat damage (CR 510.1a),
// so a removal aimed at the seat's own unblocked attacker saves nothing
// and only takes its damage away. A move that declares remove (Whisk
// Away) and targets only such an attacker answers nothing in the
// declare blockers and first-strike damage steps; aimed at the seat's
// blocked attacker or what blocks it, it still matches. A move that
// declares nothing (Labyrinth of Skophos) keeps #7132's match, since an
// undeclared row could be a pump (passaudit10, seed 340100 turn 4: Path
// to Exile on the seat's own unblocked Aurelia).
func TestAnswersNowCombatTargetOwnUnblockedAttacker(t *testing.T) {
	// ownAttackBoard is combatTargetBoard with the seat as the active
	// player, attacking the other seat with `n` creatures.
	ownAttackBoard := func(t *testing.T, n int) (*kindBoard, uuid.UUID, uuid.UUID, []uuid.UUID) {
		t.Helper()
		b := newKindBoard(t, 0, false)
		lab := battlefieldCard(b.g, b.seat, labyrinthOfSkophos)
		for i := 0; i < 4; i++ {
			battlefieldCard(b.g, b.seat, basic("Island", "Island"))
		}
		whisk := whiskAway
		whisk.InstanceID = uuid.New()
		whisk.Owner, whisk.Controller = b.seat.ID, b.seat.ID
		b.seat.Hand.PushTop(whisk)
		// A first striker, so the first-strike damage step happens.
		attackers := []uuid.UUID{battlefieldCard(b.g, b.seat, firstStriker)}
		for len(attackers) < n {
			attackers = append(attackers, battlefieldCard(b.g, b.seat, creature("Seat Attacker", "{2}{G}", 3, 3)))
		}
		advanceTo(t, b.g, game.StepDeclareAttackers)
		for _, a := range attackers {
			if err := b.g.DeclareAttacker(a, b.other.ID); err != nil {
				t.Fatalf("DeclareAttacker: %v", err)
			}
		}
		return b, lab, whisk.InstanceID, attackers
	}
	for _, step := range []game.Step{game.StepDeclareBlockers, game.StepFirstStrikeDamage} {
		t.Run("unblocked, "+string(step), func(t *testing.T) {
			b, lab, whisk, attackers := ownAttackBoard(t, 1)
			b.toBlockers(t, nil, b.other)
			advanceTo(t, b.g, step)
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			got := targetVerdicts(t, moves, whisk, legal.KindCast)
			if got[attackers[0].String()] != "false" {
				t.Errorf("Whisk Away on the seat's unblocked attacker: answers_now %s, want false (all %v)", got[attackers[0].String()], got)
			}
			lg := targetVerdicts(t, moves, lab, legal.KindActivate)
			if lg[attackers[0].String()] != "true" {
				t.Errorf("Labyrinth of Skophos (undeclared) on it: answers_now %s, want true (all %v)", lg[attackers[0].String()], lg)
			}
		})
	}
	t.Run("one blocked, one unblocked", func(t *testing.T) {
		b, _, whisk, attackers := ownAttackBoard(t, 2)
		blocked, unblocked := attackers[0], attackers[1]
		b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: blocked}, b.other)
		givePriority(b.g, b.seat)
		got := targetVerdicts(t, legal.EnumerateFor(b.g, b.seat.ID), whisk, legal.KindCast)
		want := map[string]string{blocked.String(): "true", b.otherBear.String(): "true", unblocked.String(): "false"}
		for id, v := range want {
			if got[id] != v {
				t.Errorf("target %s: answers_now %s, want %s (all %v)", id, got[id], v, got)
			}
		}
	})
}
