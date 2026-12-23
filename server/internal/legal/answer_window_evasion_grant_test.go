package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_evasion_grant_test.go — passaudit5's cause (#7109): a row
// whose only grant is "this creature can't be blocked" (Ghostly
// Pilferer's "Discard a card: This creature can't be blocked this turn")
// declares `combat_grant`, which matched every combat that involves the
// seat. It held 92 idle stops in 216 games, 50 of them after blockers
// were declared or on an opponent's turn, where the grant changes
// nothing: evasion is checked as blockers are declared (CR 509.1b), and a
// blocked creature stays blocked (CR 509.1h).
//
// Such a row now matches only in the declare attackers step while its own
// creature is attacking. A grant of first strike to its own creature
// matches while that creature attacks or blocks (#7278, selfFightGrant):
// not in an attack it isn't in, nor at home before blocks, where it can
// take the grant once it blocks.

// grantCreature is a 2/1 with one free, untargeted row that declares
// `combat_grant` and grants its own creature `p`.
func grantCreature(name string, p game.Pump) game.Card {
	c := creature(name, "{1}{U}", 2, 1)
	c.ActivatedAbilities = []game.ActivatedAbilityShape{{
		Label:   name + ": grant",
		Purpose: game.Purpose{Answers: game.AnswerCombatGrant, Pump: &p},
		Effect:  func(*game.Game, *game.StackItem) error { return nil },
	}}
	return c
}

func TestAnswersNowEvasionOnlyGrantMatchesOnlyBeforeBlocksOnItsAttacker(t *testing.T) {
	type rows struct{ evasion, keyword uuid.UUID }
	setup := func(t *testing.T, offset int) (*kindBoard, rows) {
		b := newKindBoard(t, offset, false)
		return b, rows{
			evasion: battlefieldCard(b.g, b.seat, grantCreature("Sneak", game.Pump{CantBeBlocked: true})),
			keyword: battlefieldCard(b.g, b.seat, grantCreature("Striker", game.Pump{Keywords: []string{"first strike"}})),
		}
	}

	for _, tc := range []struct {
		name             string
		build            func(t *testing.T) (*kindBoard, rows)
		evasion, keyword bool
	}{
		{"your own attack, the row's creature attacking, before blocks", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 0)
			b.attack(t, r.evasion, b.other.ID)
			if err := b.g.DeclareAttacker(r.keyword, b.other.ID); err != nil {
				t.Fatalf("DeclareAttacker: %v", err)
			}
			givePriority(b.g, b.seat)
			return b, r
		}, true, true},
		{"your own attack, the row's creature not attacking", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 0)
			b.attack(t, b.bear, b.other.ID)
			givePriority(b.g, b.seat)
			return b, r
		}, false, false},
		{"your own attack, after blocks, the row's creature unblocked", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 0)
			b.attack(t, r.evasion, b.other.ID)
			if err := b.g.DeclareAttacker(r.keyword, b.other.ID); err != nil {
				t.Fatalf("DeclareAttacker: %v", err)
			}
			b.toBlockers(t, nil, b.other)
			givePriority(b.g, b.seat)
			return b, r
		}, false, true},
		{"your own attack, after blocks, the row's creature blocked", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 0)
			b.attack(t, r.evasion, b.other.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: r.evasion}, b.other)
			givePriority(b.g, b.seat)
			return b, r
		}, false, false},
		{"an attack on you, before blocks", func(t *testing.T) (*kindBoard, rows) {
			b, r := setup(t, 1)
			b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
			givePriority(b.g, b.seat)
			return b, r
		}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, r := tc.build(t)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Sneak (can't be blocked)", r.evasion, legal.KindActivate, verdict(tc.evasion))
			wantVerdict(t, moves, "Striker (first strike)", r.keyword, legal.KindActivate, verdict(tc.keyword))
		})
	}
}

// TestAnswersNowGhostlyPilfererAfterBlocks is the audit's shape on the
// real catalog row: Ghostly Pilferer's "Discard a card: This creature
// can't be blocked this turn" stops the seat while Pilferer attacks
// before blocks, and no longer once blockers are declared or on an
// opponent's attack.
func TestAnswersNowGhostlyPilfererAfterBlocks(t *testing.T) {
	pilferer := game.Card{Name: "Ghostly Pilferer", TypeLine: "Creature — Spirit Rogue",
		ManaCost: "{1}{U}", Power: 2, Toughness: 1, OracleID: "fe168bf1-f626-460c-890b-1ce758af01fc"}
	withHand := func(b *kindBoard) {
		b.seat.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Spare Card", TypeLine: "Sorcery",
			ManaCost: "{9}", Owner: b.seat.ID, Controller: b.seat.ID})
	}

	t.Run("attacking, before blocks", func(t *testing.T) {
		b := newKindBoard(t, 0, false)
		withHand(b)
		id := battlefieldCard(b.g, b.seat, pilferer)
		b.attack(t, id, b.other.ID)
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), pilferer.Name, id, legal.KindActivate, verdict(true))
	})
	t.Run("attacking, after blocks", func(t *testing.T) {
		b := newKindBoard(t, 0, false)
		withHand(b)
		id := battlefieldCard(b.g, b.seat, pilferer)
		b.attack(t, id, b.other.ID)
		b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: id}, b.other)
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), pilferer.Name, id, legal.KindActivate, verdict(false))
	})
	t.Run("an opponent's attack", func(t *testing.T) {
		b := newKindBoard(t, 1, false)
		withHand(b)
		id := battlefieldCard(b.g, b.seat, pilferer)
		b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), pilferer.Name, id, legal.KindActivate, verdict(false))
	})
}
