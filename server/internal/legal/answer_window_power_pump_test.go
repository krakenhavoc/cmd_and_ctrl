package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_power_pump_test.go — passaudit4's cause (#7077): a row that
// declares `pump` but raises only power (Purphoros's "+1/+0 until end of
// turn", firebreathing) matched every threat to the seat's permanents, a
// wipe, an edict or an attack on the seat before blockers, though power
// saves nothing from any of them: lethal damage and a toughness of 0 read
// toughness (CR 704.5f, 704.5g), and destroy, exile and sacrifice read
// neither. It held 372 of 1,823 idle stops in 216 games.
//
// Such a row now matches only where more power can change the outcome: a
// creature of the seat's attacking or blocking in a step where combat
// counts, or an opponent's item that targets a creature the seat
// controls (a fight deals damage by power, and "target creature with
// power N or less" loses a pumped target, CR 608.2b). A pump that raises
// toughness keeps every window it had.

// pumpRelic is an artifact with one free, untargeted row that declares
// `pump` and pumps `p`.
func pumpRelic(name string, team bool, p game.Pump) game.Card {
	purpose := game.Purpose{Answers: game.AnswerPump}
	if team {
		purpose.TeamPump = &p
	} else {
		purpose.Pump = &p
	}
	return game.Card{
		Name: name, TypeLine: "Artifact",
		ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label:   name + ": pump",
			Purpose: purpose,
			Effect:  func(*game.Game, *game.StackItem) error { return nil },
		}},
	}
}

func TestAnswersNowPowerOnlyPumpMatchesOnlyWherePowerCounts(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	// #8281: a damage sweep, which toughness answers.
	pyroclasm := game.Card{Name: "Pyroclasm", TypeLine: "Sorcery", ManaCost: "{1}{R}", OracleID: oraclePyroclasmPS}
	mystery := game.Card{Name: "Mystery Sorcery", TypeLine: "Sorcery", ManaCost: "{2}{B}"}

	type rows struct{ power, team, full, keyword uuid.UUID }
	setup := func(t *testing.T, offset int) (*kindBoard, rows) {
		b := newKindBoard(t, offset, false)
		return b, rows{
			power:   battlefieldCard(b.g, b.seat, pumpRelic("Power Relic", false, game.Pump{Power: 1})),
			team:    battlefieldCard(b.g, b.seat, pumpRelic("Team Power Relic", true, game.Pump{Power: 1})),
			full:    battlefieldCard(b.g, b.seat, pumpRelic("Full Relic", true, game.Pump{Power: 1, Toughness: 1})),
			keyword: battlefieldCard(b.g, b.seat, pumpRelic("Keyword Relic", false, game.Pump{Power: 1, Keywords: []string{"first strike"}})),
		}
	}
	onTheirMain := func(push func(t *testing.T, b *kindBoard)) func(t *testing.T) (*kindBoard, rows) {
		return func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			advanceTo(t, b.g, game.StepPrecombatMain)
			push(t, b)
			givePriority(b.g, b.seat)
			return b, r
		}
	}

	for _, tc := range []struct {
		name        string
		build       func(t *testing.T) (*kindBoard, rows)
		power, full bool
	}{
		{"an opponent's undeclared untargeted sorcery", onTheirMain(func(t *testing.T, b *kindBoard) {
			pushSpellAW(b.g, b.active, mystery)
		}), false, true},
		{"an opponent's declared creature sweep", onTheirMain(func(t *testing.T, b *kindBoard) {
			pushSpellAW(b.g, b.active, pyroclasm)
		}), false, true},
		{"an opponent's Murder on your creature", onTheirMain(func(t *testing.T, b *kindBoard) {
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}), true, true},
		{"an opponent's Murder on another player's creature", onTheirMain(func(t *testing.T, b *kindBoard) {
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: b.otherBear})
		}), false, false},
		{"an attack on you, before blockers", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
			givePriority(b.g, b.seat)
			return b, r
		}, false, true},
		{"your own attack", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 0)
			b.attack(t, b.bear, b.other.ID)
			givePriority(b.g, b.seat)
			return b, r
		}, true, true},
		{"your creature blocking", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			attacker := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
			b.attack(t, attacker, b.seat.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.bear: attacker}, b.seat)
			givePriority(b.g, b.seat)
			return b, r
		}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, r := tc.build(t)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Power Relic (+1/+0)", r.power, legal.KindActivate, verdict(tc.power))
			wantVerdict(t, moves, "Team Power Relic (team +1/+0)", r.team, legal.KindActivate, verdict(tc.power))
			wantVerdict(t, moves, "Full Relic (team +1/+1)", r.full, legal.KindActivate, verdict(tc.full))
			wantVerdict(t, moves, "Keyword Relic (+1/+0 and first strike)", r.keyword, legal.KindActivate, verdict(tc.full))
		})
	}
}

// TestAnswersNowPurphorosPumpOverAnOpponentsSorcery is the audit's own
// shape on the real catalog row: Purphoros, God of the Forge's "{2}{R}:
// Creatures you control get +1/+0" no longer stops the seat on an
// opponent's untargeted sorcery (M4 seed 53417), and still does in the
// seat's own attack.
func TestAnswersNowPurphorosPumpOverAnOpponentsSorcery(t *testing.T) {
	purphoros := game.Card{Name: "Purphoros, God of the Forge", TypeLine: "Legendary Enchantment Creature — God",
		ManaCost: "{3}{R}", Power: 6, Toughness: 5, OracleID: "4fdbbec2-e921-4b63-958d-f9ba1e417197"}
	mystery := game.Card{Name: "Mystery Sorcery", TypeLine: "Sorcery", ManaCost: "{2}{B}"}

	t.Run("an opponent's sorcery", func(t *testing.T) {
		b := newKindBoard(t, 1, false)
		lands(b.g, b.seat, "Mountain", "Mountain", 3)
		id := battlefieldCard(b.g, b.seat, purphoros)
		advanceTo(t, b.g, game.StepPrecombatMain)
		pushSpellAW(b.g, b.active, mystery)
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), purphoros.Name, id, legal.KindActivate, verdict(false))
	})
	t.Run("your own attack", func(t *testing.T) {
		b := newKindBoard(t, 0, false)
		lands(b.g, b.seat, "Mountain", "Mountain", 3)
		id := battlefieldCard(b.g, b.seat, purphoros)
		b.attack(t, b.bear, b.other.ID)
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), purphoros.Name, id, legal.KindActivate, verdict(true))
	})
}
