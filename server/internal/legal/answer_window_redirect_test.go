package legal_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_redirect_test.go is #7416: Spellskite's "{U/P}: Change a
// target of target spell or ability to this creature." declared nothing,
// and a move that targets a stack item was read as a counter
// (targets_stack), so smart auto-pass stopped the seat under every item
// on the stack: an opponent's untargeted draw trigger, another
// opponent's removal at someone else's creature, and the seat's own
// Spellskite activation already on the stack (pass19's audit: 242 idle
// stops in 72 games). Moving the target of an item with none changes
// nothing (CR 115.7, and the card's 2020-08-07 ruling).
//
// The row now declares its slot a redirect and `protect`, and a move
// whose every target is a stack item in a redirect slot answers now only
// when the item it picks is an opponent's that targets the seat, a
// permanent the seat controls, or a spell or ability the seat controls.

const oracleSpellskiteAW = "e0aa6ce0-ca31-433b-ac6c-32b8675cdb71"

// spellskiteMoves is every Spellskite activation whose target is `item`.
func spellskiteMoves(t *testing.T, moves []legal.Move, skite, item uuid.UUID) []legal.Move {
	t.Helper()
	var out []legal.Move
	for _, m := range movesFrom(moves, skite, legal.KindActivate) {
		var p struct {
			Targets []struct {
				ID string `json:"id"`
			} `json:"targets"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatalf("params: %v", err)
		}
		for _, tg := range p.Targets {
			if tg.ID == item.String() {
				out = append(out, m)
				break
			}
		}
	}
	return out
}

func wantSkiteVerdict(t *testing.T, moves []legal.Move, skite, item uuid.UUID, what string, want bool) {
	t.Helper()
	got := spellskiteMoves(t, moves, skite, item)
	if len(got) == 0 {
		t.Fatalf("Spellskite offered no move at %s: %v", what, labels(moves))
	}
	for _, m := range got {
		if verdictString(m.AnswersNow) != verdictString(verdict(want)) {
			t.Errorf("Spellskite at %s: answers_now %s, want %v (%s)", what, verdictString(m.AnswersNow), want, m.Label)
		}
	}
}

func spellskiteBoard(t *testing.T) (*kindBoard, uuid.UUID) {
	t.Helper()
	b := newKindBoard(t, 1, false)
	skite := battlefieldCard(b.g, b.seat, game.Card{Name: "Spellskite",
		TypeLine: "Artifact Creature — Phyrexian Horror", ManaCost: "{2}", Power: 0, Toughness: 4,
		OracleID: oracleSpellskiteAW})
	b.g.WithWriteLock(func() { b.seat.ManaPool.AddMana(game.ManaToken{Color: "U"}) })
	return b, skite
}

func murderAW() game.Card {
	return game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
}

func TestAnswersNowSpellskiteRedirect(t *testing.T) {
	t.Run("an opponent's Murder at your creature", func(t *testing.T) {
		b, skite := spellskiteBoard(t)
		murder := pushSpellAW(b.g, b.active, murderAW(), game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		givePriority(b.g, b.seat)
		wantSkiteVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), skite, murder, "Murder at your bear", true)
	})
	t.Run("an opponent's Murder at another opponent's creature", func(t *testing.T) {
		b, skite := spellskiteBoard(t)
		murder := pushSpellAW(b.g, b.active, murderAW(), game.TargetRef{Kind: game.TargetCard, ID: b.otherBear})
		givePriority(b.g, b.seat)
		wantSkiteVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), skite, murder, "Murder at the other bear", false)
	})
	t.Run("an opponent's untargeted draw trigger", func(t *testing.T) {
		b, skite := spellskiteBoard(t)
		draw := pushAbilityAW(b.g, b.active, b.otherBear, game.StackItemTriggered, "draw a card", nil)
		givePriority(b.g, b.seat)
		wantSkiteVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), skite, draw, "the draw trigger", false)
	})
	t.Run("an opponent's untargeted trigger above their Murder at your creature", func(t *testing.T) {
		b, skite := spellskiteBoard(t)
		murder := pushSpellAW(b.g, b.active, murderAW(), game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		draw := pushAbilityAW(b.g, b.active, b.otherBear, game.StackItemTriggered, "draw a card", nil)
		givePriority(b.g, b.seat)
		moves := legal.EnumerateFor(b.g, b.seat.ID)
		wantSkiteVerdict(t, moves, skite, draw, "the draw trigger", false)
		wantSkiteVerdict(t, moves, skite, murder, "Murder at your bear", true)
	})
	t.Run("your own Spellskite activation on top of an opponent's Murder", func(t *testing.T) {
		b, skite := spellskiteBoard(t)
		murder := pushSpellAW(b.g, b.active, murderAW(), game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		own := pushAbilityAW(b.g, b.seat, skite, game.StackItemActivated, "Spellskite", nil,
			game.TargetRef{Kind: game.TargetCard, ID: murder})
		givePriority(b.g, b.seat)
		moves := legal.EnumerateFor(b.g, b.seat.ID)
		wantSkiteVerdict(t, moves, skite, own, "your own activation", false)
		wantSkiteVerdict(t, moves, skite, murder, "Murder at your bear", true)
	})
	t.Run("your own triggered ability on top", func(t *testing.T) {
		b, skite := spellskiteBoard(t)
		own := pushAbilityAW(b.g, b.seat, b.bear, game.StackItemTriggered, "gain 1 life", nil)
		givePriority(b.g, b.seat)
		wantSkiteVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), skite, own, "your own trigger", false)
	})
	t.Run("your own triggered ability with a target on top (#7373 keeps it)", func(t *testing.T) {
		b, skite := spellskiteBoard(t)
		own := pushAbilityAW(b.g, b.seat, b.bear, game.StackItemTriggered, "deals 2 damage to any target", nil,
			game.TargetRef{Kind: game.TargetCard, ID: b.otherBear})
		givePriority(b.g, b.seat)
		wantSkiteVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), skite, own, "your own targeted trigger", true)
	})
	t.Run("an opponent's ability at your own spell", func(t *testing.T) {
		b, skite := spellskiteBoard(t)
		mine := pushSpellAW(b.g, b.seat, game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}"})
		stifle := pushAbilityAW(b.g, b.active, b.otherBear, game.StackItemActivated, "counter target spell", nil,
			game.TargetRef{Kind: game.TargetCard, ID: mine})
		givePriority(b.g, b.seat)
		wantSkiteVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), skite, stifle, "the ability at your spell", true)
	})
}

// TestAnswersNowRedirectKeepsCountersAndRemove is the other half of the
// done-when: a counter keeps targets_stack's match, and a redirect that
// declares `remove` (Deflecting Swat, the owner's Q1) keeps no verdict.
func TestAnswersNowRedirectKeepsCountersAndRemove(t *testing.T) {
	for _, tc := range []struct {
		name    string
		purpose game.Purpose
		want    *bool
	}{
		{"a protect counter (no redirect declared)", game.Purpose{Answers: game.AnswerProtect}, verdict(true)},
		{"a redirect that also declares remove", game.Purpose{Answers: game.AnswerProtect | game.AnswerRemove,
			Targets: game.ForTargets(game.TargetPurpose{Slot: 0, Redirects: true})}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			relic := battlefieldCard(b.g, b.seat, game.Card{
				Name: "Stack Relic", TypeLine: "Artifact",
				ActivatedAbilities: []game.ActivatedAbilityShape{{
					Label:   "Target spell or ability",
					Purpose: tc.purpose,
					Targets: &game.TargetSpec{
						Mode: "spell or ability", Label: "target spell or ability",
						Zones: []game.ZoneKind{game.ZoneStack}, Abilities: true,
						CardOK: func(*game.Game, uuid.UUID, game.Card, game.ZoneKind) bool { return true },
						Min:    1, Max: 1,
					},
					Effect: func(*game.Game, *game.StackItem) error { return nil },
				}},
			})
			pushAbilityAW(b.g, b.active, b.otherBear, game.StackItemTriggered, "draw a card", nil)
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), tc.name, relic, legal.KindActivate, tc.want)
		})
	}
}

// TestAnswersNowBoltBendRedirect is the cast half: Bolt Bend ("Change the
// target of target spell or ability with a single target") already
// declared its redirect, and was read as a counter all the same.
func TestAnswersNowBoltBendRedirect(t *testing.T) {
	const oracleBoltBendAW = "c20a96f7-aa5a-4c15-b8b1-806685c99b27"
	for _, tc := range []struct {
		name string
		mine bool
		want bool
	}{
		{"an opponent's Murder at your creature", true, true},
		{"an opponent's Murder at another opponent's creature", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			bend := handCard(b.seat, game.Card{Name: "Bolt Bend", TypeLine: "Instant", ManaCost: "{3}{R}",
				OracleID: oracleBoltBendAW})
			b.g.WithWriteLock(func() {
				for _, c := range []string{"R", "R", "R", "R"} {
					b.seat.ManaPool.AddMana(game.ManaToken{Color: c})
				}
			})
			at := b.otherBear
			if tc.mine {
				at = b.bear
			}
			pushSpellAW(b.g, b.active, murderAW(), game.TargetRef{Kind: game.TargetCard, ID: at})
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Bolt Bend", bend, legal.KindCast, verdict(tc.want))
		})
	}
}
