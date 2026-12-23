package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_own_target_rows_test.go is #7418: four activated rows
// that target only a permanent their controller controls declared no
// answers, and a targeted row that declares nothing keeps the old
// targeted class, so smart auto-pass stopped the seat under every
// opponent's item, a draw or life-gain trigger included (pass19's audit:
// 217 idle stops in 72 games). They now declare what they do: Destiny
// Spinner `animate`, The Earth Crystal `pump` (+1/+1 counters on your
// creatures), Herd Heirloom `combat_grant`, and Patriar's Seal
// `combat_grant`, as High Alert's "Untap target creature" declares.

const (
	oracleDestinySpinnerAW = "7dd189f8-a23f-4b43-b0ef-fb174a9664ba"
	oracleEarthCrystalAW   = "5e7ef7fe-968b-4ada-9fe4-6fda0541aafc"
	oracleHerdHeirloomAW   = "78b6dd40-c182-4037-a4d3-9fd012b2c584"
	oraclePatriarsSealAW   = "ad95eac2-5b48-4102-9988-a6d7b1ec30e0"
)

// ownTargetRowsBoard is a kindBoard whose seat, not the active player,
// holds the four rows, a Forest, a 4/4 legend and six green mana.
func ownTargetRowsBoard(t *testing.T) (b *kindBoard, spinner, crystal, heirloom, seal uuid.UUID) {
	t.Helper()
	b = newKindBoard(t, 1, false)
	spinner = battlefieldCard(b.g, b.seat, game.Card{Name: "Destiny Spinner",
		TypeLine: "Enchantment Creature — Human", ManaCost: "{1}{G}", Power: 2, Toughness: 3,
		OracleID: oracleDestinySpinnerAW})
	crystal = battlefieldCard(b.g, b.seat, game.Card{Name: "The Earth Crystal",
		TypeLine: "Legendary Artifact", ManaCost: "{3}{G}{G}", OracleID: oracleEarthCrystalAW})
	heirloom = battlefieldCard(b.g, b.seat, game.Card{Name: "Herd Heirloom",
		TypeLine: "Artifact", ManaCost: "{1}{G}", OracleID: oracleHerdHeirloomAW})
	seal = battlefieldCard(b.g, b.seat, game.Card{Name: "Patriar's Seal",
		TypeLine: "Artifact", ManaCost: "{3}", OracleID: oraclePatriarsSealAW})
	battlefieldCard(b.g, b.seat, basic("Forest", "Forest"))
	battlefieldCard(b.g, b.seat, game.Card{Name: "Legend", TypeLine: "Legendary Creature — Beast",
		ManaCost: "{3}{G}", Power: 4, Toughness: 4})
	b.g.WithWriteLock(func() {
		for i := 0; i < 6; i++ {
			b.seat.ManaPool.AddMana(game.ManaToken{Color: "G"})
		}
	})
	return b, spinner, crystal, heirloom, seal
}

func TestAnswersNowOwnTargetRows(t *testing.T) {
	t.Run("an opponent's untargeted draw trigger", func(t *testing.T) {
		b, spinner, crystal, heirloom, seal := ownTargetRowsBoard(t)
		pushAbilityAW(b.g, b.active, b.otherBear, game.StackItemTriggered, "draw a card", nil)
		givePriority(b.g, b.seat)
		moves := legal.EnumerateFor(b.g, b.seat.ID)
		wantVerdict(t, moves, "Destiny Spinner", spinner, legal.KindActivate, verdict(false))
		wantVerdict(t, moves, "The Earth Crystal", crystal, legal.KindActivate, verdict(false))
		wantVerdict(t, moves, "Herd Heirloom", heirloom, legal.KindActivate, verdict(false))
		wantVerdict(t, moves, "Patriar's Seal", seal, legal.KindActivate, verdict(false))
	})
	t.Run("an opponent's Lightning Bolt at your creature", func(t *testing.T) {
		b, spinner, crystal, _, _ := ownTargetRowsBoard(t)
		pushSpellAW(b.g, b.active, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}",
			OracleID: oracleLightningBolt}, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		givePriority(b.g, b.seat)
		moves := legal.EnumerateFor(b.g, b.seat.ID)
		// Animating a land saves nothing from 3 damage.
		wantVerdict(t, moves, "Destiny Spinner", spinner, legal.KindActivate, verdict(false))
		// Two +1/+1 counters keep the bear alive (CR 704.5g).
		wantVerdict(t, moves, "The Earth Crystal", crystal, legal.KindActivate, verdict(true))
	})
}
