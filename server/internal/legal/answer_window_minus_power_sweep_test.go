package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_minus_power_sweep_test.go — passaudit9's cause (#7279):
// Fyndhorn Pollen's and Bone Flute's "All creatures get -1/-0 until end of
// turn" declared `remove` with a -1/-1 sweep (SweepMinus is -Amount/-Amount),
// so an opponent's activation read as a wipe of every X/1 and held every
// saving row at the table: 95 idle stops. A -1/-0 changes no toughness and
// kills nothing (CR 704.5f, 704.5g); it only lowers the combat damage every
// creature deals (CR 510.1a). Both rows now declare a combat-only `prevent`
// (Purpose.PreventsCombatDamageOnly, #7251): an opponent's activation
// matches nothing, and the seat's own row matches only in a combat that
// involves it.

const (
	oracleFyndhornPollen = "2f18967d-c2cd-449d-a288-df6343672743"
	oracleBoneFlute      = "8664a004-d786-4357-8856-2f8f5a9ae24d"
)

var (
	fyndhornPollen = game.Card{Name: "Fyndhorn Pollen", TypeLine: "Enchantment", ManaCost: "{2}{G}", OracleID: oracleFyndhornPollen}
	boneFlute      = game.Card{Name: "Bone Flute", TypeLine: "Artifact", ManaCost: "{3}", OracleID: oracleBoneFlute}
)

func TestAnswersNowOpponentsMinusPowerSweepHoldsNoSavingRow(t *testing.T) {
	for _, tc := range []struct {
		card  game.Card
		label string
	}{
		{fyndhornPollen, "All creatures get -1/-0"},
		{boneFlute, "All creatures get -1/-0"},
	} {
		t.Run(tc.card.Name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			advanceTo(t, b.g, game.StepPrecombatMain)
			src := battlefieldCard(b.g, b.active, tc.card)
			ref, label := activatedRefAW(t, tc.card, tc.label)
			pushAbilityAW(b.g, b.active, src, game.StackItemActivated, label, ref)
			givePriority(b.g, b.seat)
			b.check(t, 0)
		})
	}
}

func TestAnswersNowOwnMinusPowerSweepMatchesOnlyACombat(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	setup := func(t *testing.T) (*kindBoard, uuid.UUID, uuid.UUID) {
		b := newKindBoard(t, 1, false)
		lands(b.g, b.seat, "Forest", "Forest", 2)
		return b, battlefieldCard(b.g, b.seat, fyndhornPollen), battlefieldCard(b.g, b.seat, boneFlute)
	}
	for _, tc := range []struct {
		name  string
		build func(t *testing.T, b *kindBoard)
		want  bool
	}{
		{"an opponent's Murder on your creature", func(t *testing.T, b *kindBoard) {
			advanceTo(t, b.g, game.StepPrecombatMain)
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}, false},
		{"your creature blocking", func(t *testing.T, b *kindBoard) {
			a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
			b.attack(t, a, b.seat.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.bear: a}, b.seat)
		}, true},
		{"an attack on you, blockers declared, unblocked", func(t *testing.T, b *kindBoard) {
			b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
			b.toBlockers(t, nil, b.seat)
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, pollen, flute := setup(t)
			tc.build(t, b)
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Fyndhorn Pollen", pollen, legal.KindActivate, verdict(tc.want))
			wantVerdict(t, moves, "Bone Flute", flute, legal.KindActivate, verdict(tc.want))
		})
	}
}
