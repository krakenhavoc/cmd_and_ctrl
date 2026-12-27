package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_targeted_evasion_test.go — passaudit14's #7391: a move
// whose only purpose is "target creature can't be blocked this turn"
// (Thassa, God of the Sea's {1}{U} row declares no kind; Infiltrate
// declares `combat_grant` on the same target body) stopped smart
// auto-pass under every opponent's item, at an opponent's end step, in
// an attack on the seat, and (#7132) on the seat's own attacker after
// blocks. Evasion is checked as blockers are declared (CR 509.1b) and a
// blocked creature stays blocked (CR 509.1h), so such a move matches only
// in the declare attackers step when it targets one of the seat's
// attackers. At the seat's own beginning of combat it keeps no verdict
// (the owner's decision of 2026-10-31, #4734).

var (
	thassaGodOfTheSea = game.Card{Name: "Thassa, God of the Sea", TypeLine: "Legendary Enchantment Creature — God",
		ManaCost: "{2}{U}", Power: 5, Toughness: 5, OracleID: "69e5df2f-be1f-4608-a90f-3e2f51e2fea4"}
	infiltrate = game.Card{Name: "Infiltrate", TypeLine: "Instant", ManaCost: "{U}",
		OracleID: "081764b4-ef96-44aa-836c-05353efd215c"}
)

// evasionBoard is a kindBoard whose seat holds Thassa, two Islands and
// Infiltrate in hand.
func evasionBoard(t *testing.T, offset int) (b *kindBoard, thassa, infil uuid.UUID) {
	t.Helper()
	b = newKindBoard(t, offset, false)
	lands(b.g, b.seat, "Island", "Island", 2)
	thassa = battlefieldCard(b.g, b.seat, thassaGodOfTheSea)
	infil = handCard(b.seat, infiltrate)
	return b, thassa, infil
}

func TestAnswersNowTargetedEvasionOnlyInYourDeclareAttackers(t *testing.T) {
	type want struct{ attacker, home string }
	for _, tc := range []struct {
		name  string
		build func(t *testing.T) (*kindBoard, uuid.UUID, uuid.UUID, uuid.UUID)
		// thassa and infiltrate are the verdicts by target: the seat's
		// attacker (or the opponent's, in an attack on the seat) and a
		// creature of the seat's at home.
		thassa, infiltrate want
	}{
		{"your attack, before blocks", func(t *testing.T) (*kindBoard, uuid.UUID, uuid.UUID, uuid.UUID) {
			b, th, in := evasionBoard(t, 0)
			a := battlefieldCard(b.g, b.seat, creature("Seat Attacker", "{2}{U}", 3, 3))
			b.attack(t, a, b.other.ID)
			givePriority(b.g, b.seat)
			return b, th, in, a
		}, want{"true", "false"}, want{"true", "false"}},
		{"your attack, before blocks, only your own trigger on the stack", func(t *testing.T) (*kindBoard, uuid.UUID, uuid.UUID, uuid.UUID) {
			b, th, in := evasionBoard(t, 0)
			a := battlefieldCard(b.g, b.seat, creature("Seat Attacker", "{2}{U}", 3, 3))
			b.attack(t, a, b.other.ID)
			pushAbilityAW(b.g, b.seat, a, game.StackItemTriggered, "Seat Attacker — attack trigger", nil)
			givePriority(b.g, b.seat)
			return b, th, in, a
		}, want{"false", "false"}, want{"false", "false"}},
		{"your attack, before blocks, an opponent's ability on the stack", func(t *testing.T) (*kindBoard, uuid.UUID, uuid.UUID, uuid.UUID) {
			b, th, in := evasionBoard(t, 0)
			a := battlefieldCard(b.g, b.seat, creature("Seat Attacker", "{2}{U}", 3, 3))
			b.attack(t, a, b.other.ID)
			pushAbilityAW(b.g, b.other, b.otherBear, game.StackItemTriggered, "Other Bear — trigger", nil)
			givePriority(b.g, b.seat)
			return b, th, in, a
			// #7924: the combat waits for the opponent's harmless item.
		}, want{"false", "false"}, want{"false", "false"}},
		{"your attack, after blocks, unblocked", func(t *testing.T) (*kindBoard, uuid.UUID, uuid.UUID, uuid.UUID) {
			b, th, in := evasionBoard(t, 0)
			a := battlefieldCard(b.g, b.seat, creature("Seat Attacker", "{2}{U}", 3, 3))
			b.attack(t, a, b.other.ID)
			b.toBlockers(t, nil, b.other)
			givePriority(b.g, b.seat)
			return b, th, in, a
		}, want{"false", "false"}, want{"false", "false"}},
		{"your attack, after blocks, blocked", func(t *testing.T) (*kindBoard, uuid.UUID, uuid.UUID, uuid.UUID) {
			b, th, in := evasionBoard(t, 0)
			a := battlefieldCard(b.g, b.seat, creature("Seat Attacker", "{2}{U}", 3, 3))
			b.attack(t, a, b.other.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: a}, b.other)
			givePriority(b.g, b.seat)
			return b, th, in, a
		}, want{"false", "false"}, want{"false", "false"}},
		{"an attack on you, before blocks", func(t *testing.T) (*kindBoard, uuid.UUID, uuid.UUID, uuid.UUID) {
			b, th, in := evasionBoard(t, 1)
			a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
			b.attack(t, a, b.seat.ID)
			givePriority(b.g, b.seat)
			return b, th, in, a
		}, want{"", "false"}, want{"false", "false"}},
		{"an opponent's Murder at your creature", func(t *testing.T) (*kindBoard, uuid.UUID, uuid.UUID, uuid.UUID) {
			b, th, in := evasionBoard(t, 1)
			advanceTo(t, b.g, game.StepPrecombatMain)
			pushSpellAW(b.g, b.active, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}"},
				game.TargetRef{Kind: game.TargetCard, ID: b.bear})
			givePriority(b.g, b.seat)
			return b, th, in, uuid.Nil
		}, want{"", "false"}, want{"", "false"}},
		{"an opponent's empty end step", func(t *testing.T) (*kindBoard, uuid.UUID, uuid.UUID, uuid.UUID) {
			b, th, in := evasionBoard(t, 1)
			advanceTo(t, b.g, game.StepEnd)
			givePriority(b.g, b.seat)
			return b, th, in, uuid.Nil
		}, want{"", "false"}, want{"", "false"}},
		{"your own beginning of combat", func(t *testing.T) (*kindBoard, uuid.UUID, uuid.UUID, uuid.UUID) {
			b, th, in := evasionBoard(t, 0)
			advanceTo(t, b.g, game.StepBeginCombat)
			givePriority(b.g, b.seat)
			return b, th, in, uuid.Nil
		}, want{"", "absent"}, want{"", "absent"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, th, in, attacker := tc.build(t)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			check := func(name string, src uuid.UUID, kind legal.Kind, w want) {
				got := targetVerdicts(t, moves, src, kind)
				if got[b.bear.String()] != w.home {
					t.Errorf("%s at the seat's creature at home: answers_now %q, want %q (all %v)", name, got[b.bear.String()], w.home, got)
				}
				if w.attacker != "" && got[attacker.String()] != w.attacker {
					t.Errorf("%s at the attacker: answers_now %q, want %q (all %v)", name, got[attacker.String()], w.attacker, got)
				}
			}
			check(thassaGodOfTheSea.Name, th, legal.KindActivate, tc.thassa)
			check(infiltrate.Name, in, legal.KindCast, tc.infiltrate)
		})
	}
}

// TestAnswersNowTargetedEvasionWithMoreKeepsItsVerdict pins what the
// narrowing leaves alone: Taigam's Strike-shaped "+2/+0 and can't be
// blocked" is a pump as well, so it keeps the pump's match after blocks.
func TestAnswersNowTargetedEvasionWithMoreKeepsItsVerdict(t *testing.T) {
	b := newKindBoard(t, 0, false)
	src := battlefieldCard(b.g, b.seat, game.Card{Name: "Strike Relic", TypeLine: "Artifact",
		ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label: "Strike Relic: +2/+0 and can't be blocked",
			Purpose: game.Purpose{Answers: game.AnswerPump, Targets: game.ForTargets(game.TargetPurpose{
				Slot: 0, UntilEndOfTurn: game.TargetBenefit, Pump: &game.Pump{Power: 2, CantBeBlocked: true}})},
			Targets: &game.TargetSpec{Mode: "creature", Label: "target creature", Zones: []game.ZoneKind{game.ZoneBattlefield},
				CardOK: func(_ *game.Game, _ uuid.UUID, c game.Card, _ game.ZoneKind) bool { return c.IsCreature() },
				Min:    1, Max: 1},
			Effect: func(*game.Game, *game.StackItem) error { return nil },
		}}})
	a := battlefieldCard(b.g, b.seat, creature("Seat Attacker", "{2}{U}", 3, 3))
	b.attack(t, a, b.other.ID)
	b.toBlockers(t, nil, b.other)
	givePriority(b.g, b.seat)
	got := targetVerdicts(t, legal.EnumerateFor(b.g, b.seat.ID), src, legal.KindActivate)
	if got[a.String()] != "true" {
		t.Fatalf("pump and evasion at the seat's unblocked attacker: answers_now %q, want true (all %v)", got[a.String()], got)
	}
}
