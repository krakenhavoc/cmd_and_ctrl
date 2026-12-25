package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_combat_fog_test.go — #7251: a fog prevents only combat
// damage (CR 510.1, 615), so its `prevent` answer matches only where
// combat makes `prevent` match, never an item on the stack. Fog,
// Arachnogenesis and Spore Frog held 241 idle stops in passaudit8's 164
// games under wipes, removal, edicts and burn that no fog can answer.
// A row whose prevention reaches non-combat damage (the kind board's
// declared `prevent` relic) still matches them.

const (
	oracleFogCF            = "27e9db49-7af7-4bef-ad4c-bf5dfb92030d"
	oracleArachnogenesisCF = "b655bee5-52d3-467e-b16c-cfc2edf2b1a1"
)

// fogBoard is the kind board with the seat holding Fog and
// Arachnogenesis in hand, the Forests to cast either, and Spore Frog on
// the battlefield.
type fogBoard struct {
	*kindBoard
	fog, arach, frog uuid.UUID
}

func newFogBoard(t *testing.T, offset int) *fogBoard {
	t.Helper()
	b := &fogBoard{kindBoard: newKindBoard(t, offset, false)}
	for range 4 {
		battlefieldCard(b.g, b.seat, basic("Forest", "Forest"))
	}
	b.fog = handCard(b.seat, game.Card{Name: "Fog", TypeLine: "Instant", ManaCost: "{G}", OracleID: oracleFogCF})
	b.arach = handCard(b.seat, game.Card{Name: "Arachnogenesis", TypeLine: "Instant", ManaCost: "{2}{G}", OracleID: oracleArachnogenesisCF})
	b.frog = battlefieldCard(b.g, b.seat, game.Card{
		Name: "Spore Frog", TypeLine: "Creature — Frog", OracleID: oracleSporeFrogTG,
		ManaCost: "{G}", Power: 1, Toughness: 1,
	})
	return b
}

// want asserts the three fogs' verdicts and the non-combat prevent
// row's.
func (b *fogBoard) want(t *testing.T, fog, arach, frog, relic bool) {
	t.Helper()
	moves := legal.EnumerateFor(b.g, b.seat.ID)
	wantVerdict(t, moves, "Fog", b.fog, legal.KindCast, verdict(fog))
	wantVerdict(t, moves, "Arachnogenesis", b.arach, legal.KindCast, verdict(arach))
	wantVerdict(t, moves, "Spore Frog", b.frog, legal.KindActivate, verdict(frog))
	wantVerdict(t, moves, "a non-combat prevent row", b.rows[game.AnswerPrevent], legal.KindActivate, verdict(relic))
}

func TestCombatFogMatchesNoStackThreat(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	bolt := game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt}
	pyroclasm := game.Card{Name: "Pyroclasm", TypeLine: "Sorcery", ManaCost: "{1}{R}", OracleID: oraclePyroclasmPS}
	marauder := game.Card{Name: "Fleshbag Marauder", TypeLine: "Creature — Zombie Warrior", OracleID: oracleFleshbagMarauder, ManaCost: "{2}{B}", Power: 3, Toughness: 1}

	onTheirMain := func(t *testing.T, push func(b *fogBoard)) *fogBoard {
		b := newFogBoard(t, 1)
		advanceTo(t, b.g, game.StepPrecombatMain)
		push(b)
		givePriority(b.g, b.seat)
		return b
	}
	for _, tc := range []struct {
		name string
		push func(b *fogBoard)
	}{
		// #8281: a damage sweep; a destroy sweep is nothing a prevention answers.
		{"an opponent's Pyroclasm", func(b *fogBoard) { pushSpellAW(b.g, b.active, pyroclasm) }},
		{"an opponent's Murder on your creature", func(b *fogBoard) {
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}},
		{"an opponent's Lightning Bolt at you", func(b *fogBoard) {
			pushSpellAW(b.g, b.active, bolt, game.TargetRef{Kind: game.TargetPlayer, ID: b.seat.ID})
		}},
		{"Fleshbag Marauder's edict", func(b *fogBoard) {
			src := battlefieldCard(b.g, b.active, marauder)
			ref, label := triggerRefAW(t, marauder, "each player sacrifices")
			pushAbilityAW(b.g, b.active, src, game.StackItemTriggered, label, ref)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			onTheirMain(t, tc.push).want(t, false, false, false, true)
		})
	}
	// Owner answer 4 is unchanged: Spore Frog targeted saves itself.
	t.Run("an opponent's Murder on Spore Frog", func(t *testing.T) {
		b := onTheirMain(t, func(b *fogBoard) {
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: b.frog})
		})
		b.want(t, false, false, true, true)
	})
}

func TestCombatFogStillMatchesCombat(t *testing.T) {
	t.Run("declare blockers, an unblocked attacker at you", func(t *testing.T) {
		b := newFogBoard(t, 1)
		a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
		b.attack(t, a, b.seat.ID)
		b.toBlockers(t, nil, b.seat)
		givePriority(b.g, b.seat)
		b.want(t, true, true, true, true)
	})
	// #7111: before blocks with nothing on the stack prevent waits; the
	// makes_blocker half of Arachnogenesis still matches.
	t.Run("declare attackers, an attacker at you, empty stack", func(t *testing.T) {
		b := newFogBoard(t, 1)
		a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
		b.attack(t, a, b.seat.ID)
		givePriority(b.g, b.seat)
		b.want(t, false, true, false, false)
	})
	// #7229 (the owner's decision of 2026-12-22): before blocks the combat
	// matches no prevent, whatever is on the stack. The Murder threatens
	// your creature, so it still matches the relic through the stack
	// reading; a fog answers no Murder (#7251), so it waits for declare
	// blockers as it does with the stack empty.
	t.Run("declare attackers, an attacker at you, an opponent's Murder on your creature", func(t *testing.T) {
		b := newFogBoard(t, 1)
		a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
		b.attack(t, a, b.seat.ID)
		pushSpellAW(b.g, b.active, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
			game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		givePriority(b.g, b.seat)
		b.want(t, false, true, false, true)

		// Nothing is lost: the same fogs match once blockers are declared.
		b.toBlockers(t, nil, b.seat)
		givePriority(b.g, b.seat)
		b.want(t, true, true, true, true)
	})
}
