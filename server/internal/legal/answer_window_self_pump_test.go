package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_self_pump_test.go — passaudit7's cause (#7194), found in
// Standard 1v1: firebreathing, a pump that raises only its own creature's
// power, matched wherever #7077's power-only pump does, which is whenever
// ANY creature of the seat's attacks or blocks. A +1/+0 on a creature at
// home changes no combat, so it now matches only while its own creature is
// attacking, blocking, or targeted by an opponent's item (a fight, or
// "target creature with power N or less", CR 608.2b). A team pump
// (Purphoros) keeps #7077's windows.

const oracleShivanDragon = "711eea87-0fa3-46e0-a42b-fa5a86455f04"

// firebreather is a creature with one free row that declares `pump` and
// pumps its own power by one.
func firebreather() game.Card {
	c := creature("Firebreather", "{2}{R}", 2, 2)
	c.ActivatedAbilities = []game.ActivatedAbilityShape{{
		Label:   "Firebreather: +1/+0",
		Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1}},
		Effect:  func(*game.Game, *game.StackItem) error { return nil },
	}}
	return c
}

func TestAnswersNowSelfPowerPumpMatchesOnlyItsOwnFight(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}

	type rows struct{ fire, team uuid.UUID }
	setup := func(t *testing.T, offset int) (*kindBoard, rows) {
		b := newKindBoard(t, offset, false)
		return b, rows{
			fire: battlefieldCard(b.g, b.seat, firebreather()),
			team: battlefieldCard(b.g, b.seat, pumpRelic("Team Power Relic", true, game.Pump{Power: 1})),
		}
	}
	for _, tc := range []struct {
		name       string
		build      func(t *testing.T) (*kindBoard, rows)
		fire, team bool
	}{
		{"your attack without it", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 0)
			b.attack(t, b.bear, b.other.ID)
			givePriority(b.g, b.seat)
			return b, r
		}, false, true},
		{"your attack with it", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 0)
			b.attack(t, r.fire, b.other.ID)
			givePriority(b.g, b.seat)
			return b, r
		}, true, true},
		{"your attack with it, after blocks", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 0)
			b.attack(t, r.fire, b.other.ID)
			b.toBlockers(t, nil, b.other)
			givePriority(b.g, b.seat)
			return b, r
		}, true, true},
		{"your attack without it, after blocks", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 0)
			b.attack(t, b.bear, b.other.ID)
			b.toBlockers(t, nil, b.other)
			givePriority(b.g, b.seat)
			return b, r
		}, false, true},
		{"another creature of yours blocking", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			attacker := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
			b.attack(t, attacker, b.seat.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.bear: attacker}, b.seat)
			givePriority(b.g, b.seat)
			return b, r
		}, false, true},
		{"it blocking", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			attacker := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
			b.attack(t, attacker, b.seat.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{r.fire: attacker}, b.seat)
			givePriority(b.g, b.seat)
			return b, r
		}, true, true},
		{"an opponent's Murder on it", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			advanceTo(t, b.g, game.StepPrecombatMain)
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: r.fire})
			givePriority(b.g, b.seat)
			return b, r
		}, true, true},
		{"an opponent's Murder on your other creature", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			advanceTo(t, b.g, game.StepPrecombatMain)
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
			givePriority(b.g, b.seat)
			return b, r
		}, false, true},
		{"an attack on you, before blockers", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
			givePriority(b.g, b.seat)
			return b, r
		}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, r := tc.build(t)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Firebreather (its own +1/+0)", r.fire, legal.KindActivate, verdict(tc.fire))
			wantVerdict(t, moves, "Team Power Relic (team +1/+0)", r.team, legal.KindActivate, verdict(tc.team))
		})
	}
}

// TestAnswersNowShivanDragonPumpAtHome is the audit's own shape on the real
// row (GG seed 230001, an opponent's declare attackers): Shivan Dragon's
// "{R}: This creature gets +1/+0" no longer stops the seat on an attack
// before blockers or in its own attack without it, and still does while
// Shivan Dragon attacks.
func TestAnswersNowShivanDragonPumpAtHome(t *testing.T) {
	shivan := game.Card{Name: "Shivan Dragon", TypeLine: "Creature — Dragon", ManaCost: "{4}{R}{R}",
		Power: 5, Toughness: 5, OracleID: oracleShivanDragon}
	for _, tc := range []struct {
		name   string
		offset int
		build  func(t *testing.T, b *kindBoard, id uuid.UUID)
		want   bool
	}{
		{"an attack on you, before blockers", 1, func(t *testing.T, b *kindBoard, _ uuid.UUID) {
			b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
		}, false},
		{"your attack without it", 0, func(t *testing.T, b *kindBoard, _ uuid.UUID) {
			b.attack(t, b.bear, b.other.ID)
		}, false},
		{"your attack with it", 0, func(t *testing.T, b *kindBoard, id uuid.UUID) {
			b.attack(t, id, b.other.ID)
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, tc.offset, false)
			lands(b.g, b.seat, "Mountain", "Mountain", 1)
			id := battlefieldCard(b.g, b.seat, shivan)
			tc.build(t, b, id)
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), shivan.Name, id, legal.KindActivate, verdict(tc.want))
		})
	}
}
