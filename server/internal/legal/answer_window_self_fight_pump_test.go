package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_self_fight_pump_test.go — passaudit9's cause (#7280): #7194
// narrowed a pump of a row's own creature to that creature's fight only when
// it raised only power. Fault Riders' "Sacrifice a land: This creature gets
// +2/+0 and gains first strike" adds a keyword too, so it matched every
// combat of the seat's, every attack on it before blockers, and every sweep:
// 85 idle stops with Fault Riders neither attacking, blocking nor targeted.
// First strike, double strike, trample, menace, deathtouch and lifelink on a
// creature at home change no combat and save it from no sweep or edict, as
// +N/+0 doesn't (CR 702.7b, 702.4b,
// 702.19b, 702.111b, 702.2b, 702.15b, 704.5g).
// Such a self pump now matches `pump` only while its creature attacks,
// blocks, or is targeted by an opponent's item. Slaughter-Priest of Mogis'
// first-strike row keeps its `sac_outlet` matches; under a targeted
// removal only the payment that gives up the target answers (#7925).

const (
	oracleFaultRiders     = "df516046-7f83-4d64-aa0d-d687631d919a"
	oracleSlaughterPriest = "0a8c1002-e237-42d8-b152-aefecab283d0"
)

// selfGrantCreature is a creature with one free row that declares `pump`
// with `p` as its own pump.
func selfGrantCreature(name string, p game.Pump) game.Card {
	c := creature(name, "{2}{R}", 2, 2)
	c.ActivatedAbilities = []game.ActivatedAbilityShape{{
		Label:   name + ": pump",
		Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &p},
		Effect:  func(*game.Game, *game.StackItem) error { return nil },
	}}
	return c
}

func TestAnswersNowSelfFightPumpMatchesOnlyItsOwnFight(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	// #8281: a damage sweep, which toughness answers.
	pyroclasm := game.Card{Name: "Pyroclasm", TypeLine: "Sorcery", ManaCost: "{1}{R}", OracleID: oraclePyroclasmPS}

	faultRiders := game.Card{Name: "Fault Riders", TypeLine: "Creature — Human Soldier", ManaCost: "{2}{R}",
		Power: 2, Toughness: 2, OracleID: oracleFaultRiders}
	priest := game.Card{Name: "Slaughter-Priest of Mogis", TypeLine: "Creature — Minotaur Shaman", ManaCost: "{B}{R}",
		Power: 2, Toughness: 2, OracleID: oracleSlaughterPriest}

	type rows struct{ riders, priest, strike, flier uuid.UUID }
	setup := func(t *testing.T, offset int) (*kindBoard, rows) {
		b := newKindBoard(t, offset, false)
		lands(b.g, b.seat, "Mountain", "Mountain", 2)
		return b, rows{
			riders: battlefieldCard(b.g, b.seat, faultRiders),
			priest: battlefieldCard(b.g, b.seat, priest),
			strike: battlefieldCard(b.g, b.seat, selfGrantCreature("Double Striker",
				game.Pump{Power: 1, Keywords: []string{"double strike", "trample"}})),
			flier: battlefieldCard(b.g, b.seat, selfGrantCreature("Flier",
				game.Pump{Power: 1, Keywords: []string{"flying"}})),
		}
	}
	attacker := func(b *kindBoard) uuid.UUID {
		return battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
	}
	type want struct{ riders, priest, strike, flier bool }
	for _, tc := range []struct {
		name  string
		build func(t *testing.T) (*kindBoard, rows)
		want  want
		// priestGivesUp, when set, is the permanent whose sacrifice is
		// the priest's only answer (#7925): a move that gives it up
		// matches, every other payment doesn't.
		priestGivesUp func(b *kindBoard, r rows) uuid.UUID
	}{
		{"your attack without it", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 0)
			b.attack(t, b.bear, b.other.ID)
			givePriority(b.g, b.seat)
			return b, r
		}, want{false, false, false, true}, nil},
		{"your attack with it", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 0)
			for _, id := range []uuid.UUID{r.riders, r.priest, r.strike} {
				b.attack(t, id, b.other.ID)
			}
			givePriority(b.g, b.seat)
			return b, r
		}, want{true, true, true, true}, nil},
		{"an attack on you, before blockers", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			b.attack(t, attacker(b), b.seat.ID)
			givePriority(b.g, b.seat)
			return b, r
		}, want{false, false, false, true}, nil},
		{"another creature of yours blocking", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			a := attacker(b)
			b.attack(t, a, b.seat.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.bear: a}, b.seat)
			givePriority(b.g, b.seat)
			return b, r
		}, want{false, true, false, true}, nil},
		{"it blocking", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			a := attacker(b)
			b.attack(t, a, b.seat.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{r.riders: a, r.priest: a, r.strike: a}, b.seat)
			givePriority(b.g, b.seat)
			return b, r
		}, want{true, true, true, true}, nil},
		{"an opponent's Pyroclasm", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			advanceTo(t, b.g, game.StepPrecombatMain)
			pushSpellAW(b.g, b.active, pyroclasm)
			givePriority(b.g, b.seat)
			return b, r
		}, want{false, true, false, true}, nil},
		{"an opponent's Murder on your other creature", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			advanceTo(t, b.g, game.StepPrecombatMain)
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
			givePriority(b.g, b.seat)
			return b, r
		}, want{false, true, false, true}, func(b *kindBoard, _ rows) uuid.UUID { return b.bear }},
		{"an opponent's Murder on it", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			advanceTo(t, b.g, game.StepPrecombatMain)
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: r.riders})
			givePriority(b.g, b.seat)
			return b, r
		}, want{true, true, false, true}, func(_ *kindBoard, r rows) uuid.UUID { return r.riders }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, r := tc.build(t)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Fault Riders (+2/+0, first strike)", r.riders, legal.KindActivate, verdict(tc.want.riders))
			if tc.priestGivesUp != nil {
				wantVerdictByPayment(t, moves, "Slaughter-Priest of Mogis (first strike)", r.priest, "", tc.priestGivesUp(b, r))
			} else {
				wantVerdict(t, moves, "Slaughter-Priest of Mogis (first strike)", r.priest, legal.KindActivate, verdict(tc.want.priest))
			}
			wantVerdict(t, moves, "Double Striker (+1/+0, double strike, trample)", r.strike, legal.KindActivate, verdict(tc.want.strike))
			wantVerdict(t, moves, "Flier (+1/+0, flying)", r.flier, legal.KindActivate, verdict(tc.want.flier))
		})
	}
}
