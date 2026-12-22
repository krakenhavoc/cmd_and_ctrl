package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_self_counters_test.go — pass10's cause (#7227), found in
// four-player precon games: a row that grows only its own creature (adapt,
// monstrosity, "put a +1/+1 counter on this creature") declares `pump`,
// and the pump kind matches whenever ANY creature of the seat's attacks or
// blocks. Counters on a creature at home change no combat, so such a row
// now matches only while its own creature is attacking or blocking, is
// targeted by an opponent's item, or an opponent's item could sweep it
// (toughness keeps a creature alive through damage, CR 704.5g). #7194 did
// the same for firebreathing, which raises only power.

const oracleBenthicBiomancer = "b9000917-4f09-42f4-ae85-fc1ac7571d93"

// adapter is a creature with one free row that declares `pump` and puts
// a +1/+1 counter on itself.
func adapter() game.Card {
	c := creature("Adapter", "{1}{G}", 1, 1)
	c.ActivatedAbilities = []game.ActivatedAbilityShape{{
		Label:   "Adapter: +1/+1 counter on itself",
		Purpose: game.Purpose{Answers: game.AnswerPump, SourceCounters: 1},
		Effect:  func(*game.Game, *game.StackItem) error { return nil },
	}}
	return c
}

func TestAnswersNowSelfCountersMatchOnlyTheirOwnFight(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	mystery := game.Card{Name: "Mystery Sorcery", TypeLine: "Sorcery", ManaCost: "{2}{B}"}

	type rows struct{ grow, team uuid.UUID }
	setup := func(t *testing.T, offset int) (*kindBoard, rows) {
		b := newKindBoard(t, offset, false)
		return b, rows{
			grow: battlefieldCard(b.g, b.seat, adapter()),
			team: battlefieldCard(b.g, b.seat, pumpRelic("Team Relic", true, game.Pump{Power: 1, Toughness: 1})),
		}
	}
	for _, tc := range []struct {
		name       string
		build      func(t *testing.T) (*kindBoard, rows)
		grow, team bool
	}{
		{"your attack without it", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 0)
			b.attack(t, b.bear, b.other.ID)
			givePriority(b.g, b.seat)
			return b, r
		}, false, true},
		{"your attack with it", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 0)
			b.attack(t, r.grow, b.other.ID)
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
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{r.grow: attacker}, b.seat)
			givePriority(b.g, b.seat)
			return b, r
		}, true, true},
		{"an attack on you, before blockers", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
			givePriority(b.g, b.seat)
			return b, r
		}, false, true},
		{"an opponent's Murder on it", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			advanceTo(t, b.g, game.StepPrecombatMain)
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: r.grow})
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
		{"an opponent's undeclared sorcery (a possible wipe)", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			advanceTo(t, b.g, game.StepPrecombatMain)
			pushSpellAW(b.g, b.active, mystery)
			givePriority(b.g, b.seat)
			return b, r
		}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, r := tc.build(t)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Adapter (a counter on itself)", r.grow, legal.KindActivate, verdict(tc.grow))
			wantVerdict(t, moves, "Team Relic (team +1/+1)", r.team, legal.KindActivate, verdict(tc.team))
		})
	}
}

// TestAnswersNowBenthicBiomancerAdaptAtHome is the audit's shape on the
// real row (P6 seed 250610, turn 5): Benthic Biomancer's "{1}{U}: Adapt 1"
// stopped its player in their own declare attackers while only another
// creature attacked. It now waits for Benthic Biomancer's own fight.
func TestAnswersNowBenthicBiomancerAdaptAtHome(t *testing.T) {
	biomancer := game.Card{Name: "Benthic Biomancer", TypeLine: "Creature — Merfolk Wizard Mutant", ManaCost: "{U}",
		Power: 1, Toughness: 1, OracleID: oracleBenthicBiomancer}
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
			lands(b.g, b.seat, "Island", "Island", 2)
			id := battlefieldCard(b.g, b.seat, biomancer)
			tc.build(t, b, id)
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), biomancer.Name, id, legal.KindActivate, verdict(tc.want))
		})
	}
}
