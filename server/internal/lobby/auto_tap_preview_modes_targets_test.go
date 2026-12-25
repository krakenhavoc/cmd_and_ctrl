package lobby

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// auto_tap_preview_modes_targets_test.go — tap50 (#8213). The
// "Auto-tap & cast" retry replays a cast whose modes and targets are
// already chosen, but the preview read neither for a cast: escalate's
// and Spree's per-mode mana and strive's per-target mana were left out,
// so the sheet planned (and said "ok" for) a cheaper cast than the one
// its button sends.

const (
	tap50EscalateOracle = "test-lobby-tap50-escalate"
	tap50SpreeOracle    = "test-lobby-tap50-spree"
	tap50StriveOracle   = "test-lobby-tap50-strive"
)

func init() {
	noop := effects.Instruction(func(*effects.Context) error { return nil })
	effects.Register(effects.Spec{
		OracleID: tap50EscalateOracle,
		Name:     "Test Escalate",
		Modes: effects.Escalating(effects.ChooseOneOrMore(
			effects.ModeSteps("Draw.", nil, noop),
			effects.ModeSteps("Scry.", nil, noop),
			effects.ModeSteps("Gain.", nil, noop),
		), effects.EscalateMana("{1}")),
	})
	effects.Register(effects.Spec{
		OracleID: tap50SpreeOracle,
		Name:     "Test Spree",
		Modes: effects.Spree(
			effects.SpreeModeSteps("+ {1} — Draw.", "{1}", nil, noop),
			effects.SpreeModeSteps("+ {2} — Scry.", "{2}", nil, noop),
		),
	})
	effects.Register(effects.Spec{
		OracleID: tap50StriveOracle,
		Name:     "Test Strive",
		Targets:  effects.TargetCreature("any number of target creatures").WithCount(0, 0),
		SelfCostModifiers: []game.CostModifier{
			effects.CostsMorePerTargetBeyondFirst("{1}", "Strive — This spell costs {1} more to cast for each target beyond the first."),
		},
		OnResolve: func(*game.StackItem, *effects.Context) error { return nil },
	})
}

// Escalate {1} with all three modes is {R} + {2}: two Mountains are short,
// and the preview of that announcement says so.
func TestAutoTapPreviewPricesEscalateForTheAnnouncedModes(t *testing.T) {
	f := newPreviewFixture(t)
	f.mainPhase()
	f.mountains(2)
	card := f.spawn(f.alice, game.ZoneHand, game.Card{Name: "Test Escalate", TypeLine: "Sorcery", ManaCost: "{R}", OracleID: tap50EscalateOracle}, 1)[0]
	if got := f.previewWith(card, ""); !got.OK || len(got.Plan) != 1 {
		t.Fatalf("no modes announced: ok=%v plan=%v, want ok with one Mountain", got.OK, got.Plan)
	}
	got := f.previewWith(card, "&modes=0,1,2")
	if got.OK {
		t.Errorf("three modes from two Mountains: preview ok with plan %v; the cast costs {2}{R}", got.Plan)
	}
	if f.castsWithAutoTap(card, game.CastSpellParams{Modes: []int{0, 1, 2}}) {
		t.Errorf("CastSpell took three modes from two Mountains")
	}
}

// Spree: the {2} mode joins the {R}, so three Mountains are planned.
func TestAutoTapPreviewPricesSpreeForTheAnnouncedModes(t *testing.T) {
	f := newPreviewFixture(t)
	f.mainPhase()
	f.mountains(4)
	card := f.spawn(f.alice, game.ZoneHand, game.Card{Name: "Test Spree", TypeLine: "Sorcery", ManaCost: "{R}", OracleID: tap50SpreeOracle}, 1)[0]
	got := f.previewWith(card, "&modes=1")
	if !got.OK || len(got.Plan) != 3 {
		t.Errorf("Spree {2} mode: ok=%v plan=%v, want three Mountains", got.OK, got.Plan)
	}
}

// Strive {1}: three targets cost {R} + {2}.
func TestAutoTapPreviewPricesStriveForTheAnnouncedTargets(t *testing.T) {
	f := newPreviewFixture(t)
	f.mainPhase()
	f.mountains(4)
	bears := f.spawn(f.bob, game.ZoneBattlefield, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}, 3)
	card := f.spawn(f.alice, game.ZoneHand, game.Card{Name: "Test Strive", TypeLine: "Instant", ManaCost: "{R}", OracleID: tap50StriveOracle}, 1)[0]
	q := "&targets="
	var refs []game.TargetRef
	for i, id := range bears {
		if i > 0 {
			q += ","
		}
		q += "card:" + id.String()
		refs = append(refs, game.TargetRef{Kind: game.TargetCard, ID: id})
	}
	got := f.previewWith(card, q)
	if !got.OK || len(got.Plan) != 3 {
		t.Errorf("strive, three targets: ok=%v plan=%v, want three Mountains", got.OK, got.Plan)
	}
	if !f.castsWithAutoTap(card, game.CastSpellParams{Targets: refs}) {
		t.Fatalf("CastSpell refused three targets from four Mountains")
	}
}
