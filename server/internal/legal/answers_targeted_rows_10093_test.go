package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answers_targeted_rows_10093_test.go is #10093, the owner's option (b):
// catalog rows that must name a target now declare their answer kind, so
// smart auto-pass matches them to the window like any declared row
// instead of stopping under every opponent's item, end step and combat.
// Heliod, Sun-Crowned's lifelink grant is combat_grant, Lion Sash's
// graveyard exile graveyard | pump, and Strip Mine remove, which keeps Q1's
// windows (ADR 0009's amendment of
// 2026-10-30) but for #10010's narrowing: false under an opponent's
// ability that does nothing to the seat.

const (
	oracleHeliodSunCrowned10093 = "63e596a2-9126-4af6-8782-c38687d664ad"
	oracleLionSash10093         = "50330e48-db74-4c5f-a0bc-f9a8607e8f31"
	oracleStripMine10093        = "d21a89eb-7c5b-459a-acc7-12b20b13bf79"
)

// targetedRows10093 puts the three cards on the seat's battlefield, with
// two Plains to pay for them and a card in an opponent's graveyard for
// Lion Sash to exile.
type targetedRows10093 struct {
	heliod, sash, strip uuid.UUID
}

func newTargetedRows10093(b *kindBoard) targetedRows10093 {
	lands(b.g, b.seat, "Plains", "Plains", 2)
	graveyardCard(b.other, creature("Buried Bear", "{1}{G}", 2, 2))
	return targetedRows10093{
		heliod: battlefieldCard(b.g, b.seat, game.Card{Name: "Heliod, Sun-Crowned", TypeLine: "Legendary Enchantment Creature — God",
			ManaCost: "{2}{W}", OracleID: oracleHeliodSunCrowned10093, Power: 5, Toughness: 5}),
		sash: battlefieldCard(b.g, b.seat, game.Card{Name: "Lion Sash", TypeLine: "Artifact Creature — Equipment Cat",
			ManaCost: "{1}{W}", OracleID: oracleLionSash10093, Power: 1, Toughness: 1}),
		strip: battlefieldCard(b.g, b.seat, game.Card{Name: "Strip Mine", TypeLine: "Land", OracleID: oracleStripMine10093}),
	}
}

func TestTargetedRowsMatchTheirKind10093(t *testing.T) {
	bears := game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2}
	for _, c := range []struct {
		name           string
		offset         int
		step           game.Step
		spell, trigger bool
		heliod, sash   *bool
		mine           *bool
	}{
		// combat_grant and graveyard match nothing at an empty end step;
		// before #10093 every one of these rows stopped there.
		{"an opponent's end step, the stack empty", 1, game.StepEnd, false, false, verdict(false), verdict(false), nil},
		{"an opponent's upkeep, the stack empty", 3, game.StepUpkeep, false, false, verdict(false), verdict(false), nil},
		// graveyard matches an opponent's spell (Q5); combat_grant does not.
		{"an opponent's creature spell on the stack", 1, game.StepPrecombatMain, true, false, verdict(false), verdict(true), nil},
		// #10010: a remove-only row is false under an opponent's trigger
		// that does nothing to the seat, and so is every other kind here.
		{"an opponent's idle landfall trigger", 1, game.StepPrecombatMain, false, true, verdict(false), verdict(false), verdict(false)},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := newKindBoard(t, c.offset, false)
			r := newTargetedRows10093(b)
			advanceTo(t, b.g, c.step)
			if c.spell {
				pushSpellAW(b.g, b.active, bears)
			}
			if c.trigger {
				pushTriggerQ1(t, b.g, b.active, trackerQ1(), "investigate")
			}
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Heliod, Sun-Crowned", r.heliod, legal.KindActivate, c.heliod)
			wantVerdict(t, moves, "Lion Sash", r.sash, legal.KindActivate, c.sash)
			wantVerdict(t, moves, "Strip Mine", r.strip, legal.KindActivate, c.mine)
		})
	}
}
