package legal_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_edict_sacrifice_test.go is #7915's edict half: an
// opponent's untargeted triggered edict matched every saving kind, so an
// indestructible row (Flawless Maneuver, Boros Charm's mode) stopped you
// under Grave Pact's trigger. A sacrifice is not destruction (CR 701.21a),
// and indestructible stops only destruction (CR 702.12b), so an edict
// whose row only makes players sacrifice (Purpose.EdictSacrifices) leaves
// `survive` out, as #7704 does for a sacrifice sweep. Every other saving
// kind still matches: a sacrifice outlet still trades the creature away.

const oracleGravePactES = "6f4ac4a4-53ec-4bc9-8f5c-d4b801d867b2"

// pushKindTrigger puts the triggered row of `source` whose key contains
// `label` on the stack under `by`, as the harvest does.
func (b *kindBoard) pushKindTrigger(t *testing.T, by *game.Player, source uuid.UUID, card game.Card, label string) {
	t.Helper()
	for _, row := range game.CatalogTriggers(game.CatalogKey(card)) {
		if !strings.Contains(row.Key, label) {
			continue
		}
		ref := game.TriggeredAbilityRef(row)
		if ref == nil {
			t.Fatalf("%s: trigger %q cannot be named by a ref", card.Name, row.Key)
		}
		id := uuid.New()
		b.g.WithWriteLock(func() {
			if b.g.StackMeta == nil {
				b.g.StackMeta = make(map[uuid.UUID]*game.StackItem)
			}
			b.g.StackMeta[id] = &game.StackItem{
				ID: id, Kind: game.StackItemTriggered, Controller: by.ID, Owner: by.ID,
				SourceCardID: source, Label: row.Key, Params: game.EffectParams{Ability: ref},
			}
		})
		return
	}
	t.Fatalf("%s has no triggered row containing %q", card.Name, label)
}

func TestAnswersNowSurviveSkipsASacrificeEdict(t *testing.T) {
	cases := []struct {
		name  string
		card  game.Card
		label string
	}{
		{"Grave Pact", game.Card{Name: "Grave Pact", TypeLine: "Enchantment", OracleID: oracleGravePactES, ManaCost: "{1}{B}{B}{B}"}, "sacrifices"},
		{"Fleshbag Marauder", game.Card{Name: "Fleshbag Marauder", TypeLine: "Creature — Zombie Warrior", OracleID: oracleFleshbagMarauder, ManaCost: "{2}{B}", Power: 3, Toughness: 1}, "each player sacrifices"},
		{"Butcher of Malakir", game.Card{Name: "Butcher of Malakir", TypeLine: "Creature — Vampire Warrior", OracleID: oracleButcherOfMalakir, ManaCost: "{5}{B}{B}", Power: 5, Toughness: 4}, "each opponent sacrifices"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			advanceTo(t, b.g, game.StepPrecombatMain)
			src := battlefieldCard(b.g, b.active, tc.card)
			b.pushKindTrigger(t, b.active, src, tc.card, tc.label)
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "survive", b.rows[game.AnswerSurvive], legal.KindActivate, verdict(false))
			for _, k := range []game.Answers{game.AnswerProtect, game.AnswerSacOutlet} {
				wantVerdict(t, moves, k.String(), b.rows[k], legal.KindActivate, verdict(true))
			}
		})
	}
}

// A triggered sweep that destroys keeps `survive`: Phyrexian Scriptures'
// chapter II.
func TestAnswersNowSurviveKeepsADestroyingTrigger(t *testing.T) {
	b := newKindBoard(t, 1, false)
	advanceTo(t, b.g, game.StepPrecombatMain)
	card := game.Card{Name: "Phyrexian Scriptures", TypeLine: "Enchantment — Saga", OracleID: oraclePhyrexianScripture, ManaCost: "{2}{B}"}
	src := battlefieldCard(b.g, b.active, card)
	b.pushKindTrigger(t, b.active, src, card, "II: destroy all")
	givePriority(b.g, b.seat)
	moves := legal.EnumerateFor(b.g, b.seat.ID)
	wantVerdict(t, moves, "survive", b.rows[game.AnswerSurvive], legal.KindActivate, verdict(true))
}
