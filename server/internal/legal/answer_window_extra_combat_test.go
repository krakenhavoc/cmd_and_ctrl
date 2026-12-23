package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_extra_combat_test.go is #7311: Najeela, the
// Blade-Blossom's "{W}{U}{B}{R}{G}: Untap all attacking creatures. They
// gain trample, lifelink, and haste until end of turn. After this phase,
// there is an additional combat phase. Activate only during combat."
// declared a bare `combat_grant`, which matches any combat that involves
// the seat. Only the active player's creatures attack (CR 506.2), so in an
// opponent's combat the row untaps that opponent's attackers and gives
// that opponent the extra combat: smart auto-pass held 48 idle stops in
// 96 games there.
//
// A row that also declares ExtraCombat now matches `combat_grant` only on
// the seat's own turn. A plain `combat_grant` row keeps every window.

const oracleNajeelaAW = "09619943-6aec-4080-ace5-a0c6ebb23f1c"

// extraCombatRelic is a free row declaring Najeela's purpose.
func extraCombatRelic() game.Card {
	return game.Card{
		Name: "Extra Combat Relic", TypeLine: "Artifact",
		ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label:   "Untap the attackers; an additional combat phase",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant, ExtraCombat: 1},
			Effect:  func(*game.Game, *game.StackItem) error { return nil },
		}},
	}
}

func TestAnswersNowExtraCombatGrantMatchesOnlyTheSeatsOwnCombat(t *testing.T) {
	for _, tc := range []struct {
		name   string
		offset int
		want   bool
	}{
		{"your own attack, declare attackers", 0, true},
		{"an opponent's attack on you, declare attackers", 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, tc.offset, false)
			relic := battlefieldCard(b.g, b.seat, extraCombatRelic())
			if tc.offset == 0 {
				b.attack(t, b.bear, b.other.ID)
			} else {
				b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
			}
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Extra Combat Relic", relic, legal.KindActivate, verdict(tc.want))
			// A plain combat_grant row keeps its verdict in both combats.
			wantVerdict(t, moves, "combat_grant relic", b.rows[game.AnswerCombatGrant], legal.KindActivate, verdict(true))
		})
	}
}

// TestAnswersNowNajeelaInAnOpponentsCombat is the audit's shape on the
// catalog row (K2, seed 400700, turn 14), paid with {W}{U}{B}{R}{G}.
func TestAnswersNowNajeelaInAnOpponentsCombat(t *testing.T) {
	for _, tc := range []struct {
		name   string
		offset int
		want   bool
	}{
		{"your own attack", 0, true},
		{"an opponent's attack on you", 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, tc.offset, false)
			najeela := battlefieldCard(b.g, b.seat, game.Card{Name: "Najeela, the Blade-Blossom",
				TypeLine: "Legendary Creature — Human Warrior", ManaCost: "{2}{R}", Power: 3, Toughness: 2,
				OracleID: oracleNajeelaAW})
			if tc.offset == 0 {
				b.attack(t, b.bear, b.other.ID)
			} else {
				b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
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
