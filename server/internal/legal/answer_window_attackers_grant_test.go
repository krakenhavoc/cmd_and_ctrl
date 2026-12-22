package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_attackers_grant_test.go is #7311: Najeela, the
// Blade-Blossom's "{W}{U}{B}{R}{G}: Untap all attacking creatures. They
// gain trample, lifelink, and haste until end of turn. After this phase,
// there is an additional combat phase. Activate only during combat."
// declares `combat_grant`, which matches in any combat that involves the
// seat, so smart auto-pass stopped Najeela's controller in every
// opponent's attack on them. Only the active player's creatures attack
// (CR 506.2), so on an opponent's turn the row untaps and grants that
// opponent's attackers and gives that opponent the extra combat: it helps
// the attack, never the seat.
//
// A row declaring AttackersOnlyGrant now matches `combat_grant` only
// while the seat itself is attacking. A plain combat_grant row is
// unchanged.

const oracleNajeelaAW = "09619943-6aec-4080-ace5-a0c6ebb23f1c"

// attackersRelic is a free row declaring Najeela's purpose.
func attackersRelic() game.Card {
	return game.Card{
		Name: "Attackers Relic", TypeLine: "Artifact",
		ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label:   "Untap all attacking creatures; another combat",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant, AttackersOnlyGrant: true},
			Effect:  func(*game.Game, *game.StackItem) error { return nil },
		}},
	}
}

func TestAnswersNowAttackersOnlyGrantMatchesOnlyYourOwnAttack(t *testing.T) {
	for _, tc := range []struct {
		name     string
		offset   int  // the seat's place after the active player
		blockers bool // go on to declare blockers, the seat's bear blocking when attacked
		want     *bool
	}{
		{"an opponent attacks you, declare attackers", 1, false, verdict(false)},
		{"an opponent attacks you, your bear blocks", 1, true, verdict(false)},
		{"you attack, declare attackers", 0, false, verdict(true)},
		{"you attack, declare blockers", 0, true, verdict(true)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, tc.offset, false)
			relic := battlefieldCard(b.g, b.seat, attackersRelic())
			var attacker uuid.UUID
			target := b.seat.ID
			if tc.offset == 0 {
				attacker, target = b.bear, b.other.ID
			} else {
				attacker = battlefieldCard(b.g, b.active, creature("Active Bear", "{1}{G}", 2, 2))
			}
			b.attack(t, attacker, target)
			if tc.blockers {
				blocks := map[uuid.UUID]uuid.UUID{}
				defenders := []*game.Player{b.other}
				if tc.offset != 0 {
					blocks[b.bear] = attacker
					defenders = []*game.Player{b.seat}
				}
				b.toBlockers(t, blocks, defenders...)
			}
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Attackers Relic", relic, legal.KindActivate, tc.want)
			// A plain combat_grant row keeps matching the combat.
			wantVerdict(t, moves, "combat_grant relic", b.rows[game.AnswerCombatGrant], legal.KindActivate, verdict(true))
		})
	}
}

// TestAnswersNowNajeelaOnlyInYourOwnCombat is the issue's shape on the
// catalog row, paid with {W}{U}{B}{R}{G}: K2 seed 400700 turn 14, an
// opponent's attack on Najeela's controller.
func TestAnswersNowNajeelaOnlyInYourOwnCombat(t *testing.T) {
	for _, tc := range []struct {
		name   string
		offset int
		want   bool
	}{
		{"an opponent attacks you", 1, false},
		{"you attack", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, tc.offset, false)
			najeela := battlefieldCard(b.g, b.seat, game.Card{Name: "Najeela, the Blade-Blossom",
				TypeLine: "Legendary Creature — Human Warrior", ManaCost: "{2}{R}", OracleID: oracleNajeelaAW,
				Power: 3, Toughness: 2})
			if tc.offset == 0 {
				b.attack(t, b.bear, b.other.ID)
			} else {
				b.attack(t, battlefieldCard(b.g, b.active, creature("Active Bear", "{1}{G}", 2, 2)), b.seat.ID)
			}
			b.g.WithWriteLock(func() {
				for _, c := range []string{"W", "U", "B", "R", "G"} {
					b.seat.ManaPool.AddMana(game.ManaToken{Color: c})
				}
			})
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Najeela", najeela, legal.KindActivate, verdict(tc.want))
		})
	}
}
