package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_protect_own_stack_test.go — #8126, pass48. An opponent's
// item aimed at the seat's own spell on the stack (a Counterspell at it)
// matched `protect` for every row. pass48 saw Teferi's Protection hold the
// only stop under An Offer You Can't Refuse at the seat's Lost Jitte
// (seed 4800001, turn 10). Hexproof, shroud, protection and phasing reach
// permanents and players, never a spell on the stack: only a row whose
// text makes spells uncounterable (Veil of Summer) answers there.

const oracleVeilOfSummerPO = "002965be-a36f-4a09-9ce0-c6535bca1703"

var protectOwnStackTexts = map[string]string{
	oracleTeferisProtectionPP: "Until your next turn, your life total can't change and you gain protection from everything. All permanents you control phase out. (While they're phased out, they're treated as though they don't exist. They phase in before you untap during your untap step.)\nExile Teferi's Protection.",
	oracleHeroicIntervPP:      "Permanents you control gain hexproof and indestructible until end of turn.",
	oracleVeilOfSummerPO:      "Draw a card if an opponent has cast a blue or black spell this turn. Spells you control can't be countered this turn. You and permanents you control gain hexproof from blue and from black until end of turn. (You and they can't be the targets of blue or black spells or abilities your opponents control.)",
	oracleCounterspell:        "Counter target spell.",
	oracleMurder:              "Destroy target creature.",
}

// protectOwnStackBoard is an opponent's precombat main phase: the seat has
// a bear, the mana for any of its three protect spells in hand, and its
// own Opt on the stack.
func protectOwnStackBoard(t *testing.T) (g *game.Game, me, opp *game.Player, bear, opt uuid.UUID, hand map[string]uuid.UUID) {
	t.Helper()
	g = newTable(t)
	for _, p := range g.Seats {
		clearHand(p)
	}
	opp = g.Seats[g.Turn.ActiveSeat]
	me = g.Seats[(g.Turn.ActiveSeat+1)%4]
	advanceTo(t, g, game.StepPrecombatMain)
	bear = battlefieldCard(g, me, creature("Your Bear", "{1}{G}", 2, 2))
	lands(g, me, "Plains", "Plains", 2)
	lands(g, me, "Forest", "Forest", 2)
	lands(g, me, "Island", "Island", 1)
	hand = map[string]uuid.UUID{
		"Teferi's Protection": handCard(me, game.Card{Name: "Teferi's Protection", TypeLine: "Instant", ManaCost: "{2}{W}", OracleID: oracleTeferisProtectionPP}),
		"Heroic Intervention": handCard(me, game.Card{Name: "Heroic Intervention", TypeLine: "Instant", ManaCost: "{1}{G}", OracleID: oracleHeroicIntervPP}),
		"Veil of Summer":      handCard(me, game.Card{Name: "Veil of Summer", TypeLine: "Instant", ManaCost: "{G}", OracleID: oracleVeilOfSummerPO}),
	}
	opt = pushSpellAW(g, me, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO})
	return g, me, opp, bear, opt, hand
}

func ownStackCastVerdicts(t *testing.T, g *game.Game, me *game.Player, hand map[string]uuid.UUID) map[string]string {
	t.Helper()
	givePriority(g, me)
	moves := legal.EnumerateFor(g, me.ID)
	out := map[string]string{}
	for name, id := range hand {
		ms := movesFrom(moves, id, legal.KindCast)
		if len(ms) == 0 {
			t.Fatalf("%s: no cast offered: %v", name, labels(moves))
		}
		out[name] = verdictString(ms[0].AnswersNow)
	}
	return out
}

func wantOwnStackCastVerdicts(t *testing.T, what string, got, want map[string]string) {
	t.Helper()
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s: %s answers_now %s, want %s", what, name, got[name], w)
		}
	}
}

func TestAnswersNowProtectUnderACounterAtYourSpell(t *testing.T) {
	t.Run("a Counterspell at your Opt", func(t *testing.T) {
		withOracleTexts(t, protectOwnStackTexts)
		g, me, opp, _, opt, hand := protectOwnStackBoard(t)
		pushSpellAW(g, opp, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspell},
			game.TargetRef{Kind: game.TargetCard, ID: opt})
		wantOwnStackCastVerdicts(t, "under a Counterspell at your Opt", ownStackCastVerdicts(t, g, me, hand), map[string]string{
			"Teferi's Protection": "false", "Heroic Intervention": "false", "Veil of Summer": "true",
		})
	})
	t.Run("no Oracle text keeps the match", func(t *testing.T) {
		withOracleTexts(t, map[string]string{})
		g, me, opp, _, opt, hand := protectOwnStackBoard(t)
		pushSpellAW(g, opp, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspell},
			game.TargetRef{Kind: game.TargetCard, ID: opt})
		wantOwnStackCastVerdicts(t, "under a Counterspell, no text", ownStackCastVerdicts(t, g, me, hand), map[string]string{
			"Teferi's Protection": "true", "Heroic Intervention": "true", "Veil of Summer": "true",
		})
	})
	t.Run("a Murder at your bear", func(t *testing.T) {
		withOracleTexts(t, protectOwnStackTexts)
		g, me, opp, bear, _, hand := protectOwnStackBoard(t)
		pushSpellAW(g, opp, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
			game.TargetRef{Kind: game.TargetCard, ID: bear})
		wantOwnStackCastVerdicts(t, "under a Murder at your bear", ownStackCastVerdicts(t, g, me, hand), map[string]string{
			"Teferi's Protection": "true", "Heroic Intervention": "true",
		})
	})
	t.Run("a Counterspell at your Opt over a Murder at your bear", func(t *testing.T) {
		withOracleTexts(t, protectOwnStackTexts)
		g, me, opp, bear, opt, hand := protectOwnStackBoard(t)
		pushSpellAW(g, opp, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
			game.TargetRef{Kind: game.TargetCard, ID: bear})
		pushSpellAW(g, opp, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspell},
			game.TargetRef{Kind: game.TargetCard, ID: opt})
		wantOwnStackCastVerdicts(t, "under a Counterspell over a Murder", ownStackCastVerdicts(t, g, me, hand), map[string]string{
			"Teferi's Protection": "true", "Heroic Intervention": "true", "Veil of Summer": "true",
		})
	})
}
