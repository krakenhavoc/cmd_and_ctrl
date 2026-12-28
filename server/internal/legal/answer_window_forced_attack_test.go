package legal_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_forced_attack_test.go is #7164: Bident of Thassa's
// "{1}{U}, {T}: Creatures your opponents control attack this turn if
// able" declares `combat_grant` and ForcesOpponentsAttack. It does
// something only on an opponent's turn before attackers are declared
// (only the active player attacks, CR 508.1), but `combat_grant` matched
// only a combat already involving the seat, so smart auto-pass never
// stopped the seat in the one window the row is for.
//
// The row now matches only at an opponent's beginning of combat while
// that player controls a creature that could attack: one stop per
// opponent's turn, and none on the seat's own turn or after attacks.

const oracleBidentAW = "e1afaef7-9fa3-4662-a95f-adfb0da9fd11"

// forcingRelic is a free row declaring Bident's purpose.
func forcingRelic() game.Card {
	return game.Card{
		Name: "Forcing Relic", TypeLine: "Artifact",
		ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label:   "Force: opponents' creatures attack",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant, ForcesOpponentsAttack: true},
			Effect:  func(*game.Game, *game.StackItem) error { return nil },
		}},
	}
}

func cardByID(g *game.Game, id uuid.UUID) *game.Card {
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == id {
			return &g.Battlefield.Cards[i]
		}
	}
	return nil
}

func TestAnswersNowForcedAttackMatchesAnOpponentsBeginningOfCombat(t *testing.T) {
	for _, tc := range []struct {
		name   string
		offset int // the seat's place after the active player
		step   game.Step
		// attacker sets up the active player's creature; nil leaves none.
		attacker func(c *game.Card)
		attack   bool // the active player attacks the seat first
		want     *bool
	}{
		{"an opponent's beginning of combat, a ready attacker", 1, game.StepBeginCombat, func(*game.Card) {}, false, verdict(true)},
		{"an opponent's beginning of combat, no creature", 1, game.StepBeginCombat, nil, false, verdict(false)},
		{"an opponent's beginning of combat, its creature tapped", 1, game.StepBeginCombat, func(c *game.Card) { c.Tapped = true }, false, verdict(false)},
		{"an opponent's beginning of combat, its creature summoning sick", 1, game.StepBeginCombat, func(c *game.Card) { c.SummonedThisTurn = true }, false, verdict(false)},
		{"an opponent's beginning of combat, its creature has haste", 1, game.StepBeginCombat, func(c *game.Card) {
			c.SummonedThisTurn = true
			c.Keywords = append(c.Keywords, "haste")
		}, false, verdict(true)},
		{"an opponent's beginning of combat, its creature has defender", 1, game.StepBeginCombat, func(c *game.Card) { c.Keywords = append(c.Keywords, "defender") }, false, verdict(false)},
		{"an opponent's upkeep", 1, game.StepUpkeep, func(*game.Card) {}, false, verdict(false)},
		{"an opponent's precombat main", 1, game.StepPrecombatMain, func(*game.Card) {}, false, verdict(false)},
		{"an opponent's attack on you, after attackers", 1, game.StepDeclareAttackers, func(*game.Card) {}, true, verdict(false)},
		// The seat's own beginning of combat keeps the owner's
		// 2026-10-31 carve-out: no verdict, not false.
		{"your own beginning of combat", 0, game.StepBeginCombat, func(*game.Card) {}, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, tc.offset, false)
			relic := battlefieldCard(b.g, b.seat, forcingRelic())
			var attacker uuid.UUID
			if tc.attacker != nil {
				attacker = battlefieldCard(b.g, b.active, creature("Active Bear", "{1}{G}", 2, 2))
				b.g.WithWriteLock(func() { tc.attacker(cardByID(b.g, attacker)) })
			}
			if tc.attack {
				b.attack(t, attacker, b.seat.ID)
			} else {
				advanceTo(t, b.g, tc.step)
			}
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Forcing Relic", relic, legal.KindActivate, tc.want)
			// Every other row keeps its verdict: a plain combat_grant
			// row does not match before attacks (#7164's done-when).
			if !tc.attack {
				wantVerdict(t, moves, "combat_grant relic", b.rows[game.AnswerCombatGrant], legal.KindActivate,
					map[bool]*bool{true: nil, false: verdict(false)}[tc.offset == 0])
			}
		})
	}
}

// TestAnswersNowBidentOfThassaAtAnOpponentsBeginningOfCombat is the
// issue's shape on the catalog row, paid with {1}{U}.
func TestAnswersNowBidentOfThassaAtAnOpponentsBeginningOfCombat(t *testing.T) {
	for _, tc := range []struct {
		step game.Step
		want bool
	}{
		{game.StepBeginCombat, true},
		{game.StepUpkeep, false},
	} {
		t.Run(string(tc.step), func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			bident := battlefieldCard(b.g, b.seat, game.Card{Name: "Bident of Thassa",
				TypeLine: "Legendary Enchantment Artifact", ManaCost: "{2}{U}{U}", OracleID: oracleBidentAW})
			battlefieldCard(b.g, b.active, creature("Active Bear", "{1}{G}", 2, 2))
			advanceTo(t, b.g, tc.step)
			b.g.WithWriteLock(func() {
				b.seat.ManaPool.AddMana(game.ManaToken{Color: "U"})
				b.seat.ManaPool.AddMana(game.ManaToken{Color: "U"})
			})
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Bident of Thassa", bident, legal.KindActivate, verdict(tc.want))
		})
	}
}

// At a Two-Headed Giant table both teammates attack on their team's turn
// (CR 805.10a), so the second one's creature is a reason to force attacks
// as much as the first one's.
func TestAnswersNowForcedAttackSeesEitherActiveTeammatesCreature(t *testing.T) {
	for _, tc := range []struct {
		name  string
		owner int
		want  bool
	}{{"the first teammate's", 0, true}, {"the second teammate's", 1, true}, {"the seat's own teammate's", 3, false}} {
		t.Run(tc.name, func(t *testing.T) {
			g := teamTable(t)
			relic := battlefieldCard(g, g.Seats[2], forcingRelic())
			battlefieldCard(g, g.Seats[tc.owner], creature("Bear", "{1}{G}", 2, 2))
			advanceTo(t, g, game.StepBeginCombat)
			givePriority(g, g.Seats[2])
			wantVerdict(t, legal.EnumerateFor(g, g.Seats[2].ID), "Forcing Relic", relic, legal.KindActivate, verdict(tc.want))
		})
	}
}

// teamTable is a started Two-Headed Giant table with empty hands, on the
// first team's turn (seats 0 and 1).
func teamTable(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := range 4 {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
		for j := range 20 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
			t.Fatal(err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatal(err)
	}
	if err := g.Start(rand.New(rand.NewPCG(7, 9))); err != nil {
		t.Fatal(err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
		clearHand(p)
	}
	if g.Turn.ActiveSeat != 0 {
		t.Fatalf("seat %d has the first turn, want 0", g.Turn.ActiveSeat)
	}
	return g
}
