package legal_test

import (
	"strings"

	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_vehicle_rows_test.go — passaudit14's #7395: a Vehicle's
// rows that pump or grant a fight keyword to the Vehicle itself
// (Aethersphere Harvester's "Pay {E}: This Vehicle gains lifelink",
// Vibranium Mining Mech's "{2}: This Vehicle gets +1/+0", Dreadmobile's
// "+1/+1 counter on this Vehicle") were read as an artifact's rows,
// because a Vehicle is no creature until it is crewed (CR 301.7), so
// they matched every combat the seat was in. An uncrewed Vehicle can't
// attack or block: such a row now matches only while its Vehicle fights
// or is targeted, as a creature's own rows do (#7194, #7227, #7278).
// Dreadmobile's sacrifice outlet is unchanged.

var (
	aethersphereHarvester = game.Card{Name: "Aethersphere Harvester", TypeLine: "Artifact — Vehicle",
		ManaCost: "{3}", Power: 3, Toughness: 5, OracleID: "7b3e74ad-0179-480b-871c-9e3bc30a43ff"}
	vibraniumMiningMech = game.Card{Name: "Vibranium Mining Mech", TypeLine: "Artifact — Vehicle",
		ManaCost: "{4}", Power: 4, Toughness: 4, OracleID: "1bea6d02-186e-46d8-b788-d4cc37dbb480"}
	dreadmobile = game.Card{Name: "Dreadmobile", TypeLine: "Artifact — Vehicle",
		ManaCost: "{1}{B}", Power: 3, Toughness: 3, OracleID: "51cc270d-55c8-4b6b-a6d7-f98d7b8e5185"}
)

// crewed is c as it is once crewed: an artifact creature (CR 702.122b).
func crewed(c game.Card) game.Card {
	c.TypeLine = "Artifact Creature — Vehicle"
	return c
}

func TestAnswersNowVehicleOwnRowsMatchOnlyTheirOwnFight(t *testing.T) {
	type rows struct{ harvester, mech, dread uuid.UUID }
	setup := func(t *testing.T, offset int, crew bool) (*kindBoard, rows) {
		b := newKindBoard(t, offset, false)
		lands(b.g, b.seat, "Swamp", "Swamp", 4)
		if err := b.g.SetEnergy(b.seat.ID, 3); err != nil {
			t.Fatalf("SetEnergy: %v", err)
		}
		battlefieldCard(b.g, b.seat, game.Card{Name: "Fodder Relic", TypeLine: "Artifact"})
		pick := func(c game.Card) game.Card {
			if crew {
				return crewed(c)
			}
			return c
		}
		return b, rows{
			harvester: battlefieldCard(b.g, b.seat, pick(aethersphereHarvester)),
			mech:      battlefieldCard(b.g, b.seat, pick(vibraniumMiningMech)),
			dread:     battlefieldCard(b.g, b.seat, pick(dreadmobile)),
		}
	}
	for _, tc := range []struct {
		name                   string
		build                  func(t *testing.T) (*kindBoard, rows)
		harvester, mech, dread *bool
		// dreadGivesUp, when set, is the permanent whose sacrifice is
		// Dreadmobile's only answer (#7925).
		dreadGivesUp func(b *kindBoard) uuid.UUID
	}{
		{"your attack, the Vehicles uncrewed at home", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 0, false)
			b.attack(t, b.bear, b.other.ID)
			givePriority(b.g, b.seat)
			return b, r
		}, verdict(false), verdict(false), verdict(false), nil},
		{"your attack, after blocks, the Vehicles uncrewed at home", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 0, false)
			b.attack(t, b.bear, b.other.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: b.bear}, b.other)
			givePriority(b.g, b.seat)
			return b, r
		}, verdict(false), verdict(false), verdict(true), nil},
		{"your attack, the Vehicles crewed and attacking", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 0, true)
			b.attack(t, r.harvester, b.other.ID)
			for _, id := range []uuid.UUID{r.mech, r.dread} {
				if err := b.g.DeclareAttacker(id, b.other.ID); err != nil {
					t.Fatalf("DeclareAttacker: %v", err)
				}
			}
			givePriority(b.g, b.seat)
			return b, r
		}, verdict(true), verdict(true), verdict(true), nil},
		{"an opponent's Murder at your creature", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1, false)
			advanceTo(t, b.g, game.StepPrecombatMain)
			pushSpellAW(b.g, b.active, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}"},
				game.TargetRef{Kind: game.TargetCard, ID: b.bear})
			givePriority(b.g, b.seat)
			return b, r
		}, verdict(false), verdict(false), verdict(true), func(b *kindBoard) uuid.UUID { return b.bear }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, r := tc.build(t)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVehicleRowVerdict(t, moves, aethersphereHarvester.Name, r.harvester, "lifelink", tc.harvester)
			wantVehicleRowVerdict(t, moves, vibraniumMiningMech.Name, r.mech, "+1/+0", tc.mech)
			if tc.dreadGivesUp != nil {
				wantVerdictByPayment(t, moves, dreadmobile.Name, r.dread, "counter", tc.dreadGivesUp(b))
			} else {
				wantVehicleRowVerdict(t, moves, dreadmobile.Name, r.dread, "counter", tc.dread)
			}
		})
	}
}

// wantVehicleRowVerdict is wantVerdict for the activations from source whose
// label holds `row`, so a Vehicle's Crew row is left out.
func wantVehicleRowVerdict(t *testing.T, moves []legal.Move, name string, source uuid.UUID, row string, want *bool) {
	t.Helper()
	var got []legal.Move
	for _, m := range movesFrom(moves, source, legal.KindActivate) {
		if strings.Contains(m.Label, row) {
			got = append(got, m)
		}
	}
	if len(got) == 0 {
		t.Fatalf("%s offered no %q activation: %v", name, row, labels(moves))
	}
	for _, m := range got {
		if verdictString(m.AnswersNow) != verdictString(want) {
			t.Errorf("%s: answers_now %s, want %s (%s)", name, verdictString(m.AnswersNow), verdictString(want), m.Label)
		}
	}
}
