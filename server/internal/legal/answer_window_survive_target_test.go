package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_survive_target_test.go — #7396. An indestructible or
// regeneration row (`survive`) answers an opponent's item aimed at a
// permanent of yours only when the item could destroy it (CR 702.12b,
// 701.19a), and a row that declares Purpose.Saves only when the target
// is in its class. passaudit14 saw Selfless Spirit, Flawless Maneuver,
// Ainok Strike Leader and Mortivore stop the seat under Swords to
// Plowshares, Chaos Warp, Tear Asunder, Coercive Recruiter and an Abrade
// aimed at an artifact.

const (
	oidSwordsST    = "7396a000-0000-4000-8000-000000000001"
	oidMurderST    = "7396a000-0000-4000-8000-000000000002"
	oidChaosWarpST = "7396a000-0000-4000-8000-000000000003"
	oidAbradeST    = "7396a000-0000-4000-8000-000000000004"
	oidRecruiterST = "7396a000-0000-4000-8000-000000000005"
	oidUnknownST   = "7396a000-0000-4000-8000-000000000006"
	oidShrinkST    = "7396a000-0000-4000-8000-000000000007"

	oracleFlawlessManeuverST = "4e183439-17d2-47ff-9d99-5e22821d91e3"
)

func withSurviveTexts(t *testing.T) {
	withOracleTexts(t, map[string]string{
		oidSwordsST:    "Exile target creature. Its controller gains life equal to its power.",
		oidMurderST:    "Destroy target creature.",
		oidChaosWarpST: "The owner of target permanent shuffles it into their library, then reveals the top card of their library. If it's a permanent card, they put it onto the battlefield.",
		oidAbradeST:    "Choose one —\n• Abrade deals 3 damage to target creature.\n• Destroy target artifact.",
		oidRecruiterST: "Whenever Coercive Recruiter or another Pirate you control enters, gain control of target creature until end of turn. Untap that creature. It gets +2/+0 and gains haste until end of turn.",
		oidShrinkST:    "Target creature gets -3/-3 until end of turn.",
	})
}

// surviveBoard is an opponent's precombat main phase with the seat
// holding priority: Selfless Spirit, a Bear and a Sol Ring of the
// seat's, three Plains, and Flawless Maneuver in hand.
func surviveBoard(t *testing.T) (g *game.Game, me, opp *game.Player, spirit, bear, rock, maneuver uuid.UUID) {
	t.Helper()
	withSurviveTexts(t)
	g = newTable(t)
	for _, p := range g.Seats {
		clearHand(p)
	}
	opp = g.Seats[g.Turn.ActiveSeat]
	me = g.Seats[(g.Turn.ActiveSeat+1)%4]
	advanceTo(t, g, game.StepPrecombatMain)
	spirit = battlefieldCard(g, me, game.Card{Name: "Selfless Spirit", TypeLine: "Creature — Spirit", OracleID: oracleSelflessSpiritT, ManaCost: "{1}{W}", Power: 2, Toughness: 1})
	bear = battlefieldCard(g, me, creature("Your Bear", "{1}{G}", 2, 2))
	rock = battlefieldCard(g, me, game.Card{Name: "Your Rock", TypeLine: "Artifact", ManaCost: "{2}"})
	lands(g, me, "Plains", "Plains", 3)
	maneuver = handCard(me, game.Card{Name: "Flawless Maneuver", TypeLine: "Instant", ManaCost: "{2}{W}", OracleID: oracleFlawlessManeuverST})
	return g, me, opp, spirit, bear, rock, maneuver
}

func onlyVerdict(t *testing.T, g *game.Game, me *game.Player, source uuid.UUID, kind legal.Kind) string {
	t.Helper()
	givePriority(g, me)
	moves := legal.EnumerateFor(g, me.ID)
	got := movesFrom(moves, source, kind)
	if len(got) == 0 {
		t.Fatalf("no %s move from %s: %v", kind, source, labels(moves))
	}
	return verdictString(got[0].AnswersNow)
}

func TestAnswersNowSurviveReadsWhatTheRemovalDoes(t *testing.T) {
	cases := []struct {
		name, oid string
		at        string // "bear" or "rock"
		want      string
	}{
		{"Swords to Plowshares exiles: indestructible saves nothing", oidSwordsST, "bear", "false"},
		{"Murder destroys", oidMurderST, "bear", "true"},
		{"Chaos Warp shuffles", oidChaosWarpST, "bear", "false"},
		{"a -3/-3 kills through toughness, not destruction, and stays a stop", oidShrinkST, "bear", "true"},
		{"Abrade at your creature deals damage", oidAbradeST, "bear", "true"},
		{"a spell the card database does not know keeps the stop", oidUnknownST, "bear", "true"},
		{"a spell with no oracle ID keeps the stop", "", "bear", "true"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, me, opp, spirit, bear, rock, maneuver := surviveBoard(t)
			target := bear
			if tc.at == "rock" {
				target = rock
			}
			pushSpellAW(g, opp, game.Card{Name: "Removal", TypeLine: "Instant", ManaCost: "{W}", OracleID: tc.oid},
				game.TargetRef{Kind: game.TargetCard, ID: target})
			if got := onlyVerdict(t, g, me, spirit, legal.KindActivate); got != tc.want {
				t.Errorf("Selfless Spirit: answers_now %s, want %s", got, tc.want)
			}
			if got := onlyVerdict(t, g, me, maneuver, legal.KindCast); got != tc.want {
				t.Errorf("Flawless Maneuver: answers_now %s, want %s", got, tc.want)
			}
		})
	}
}

// TestAnswersNowSurviveReadsTheRowsSavesClass: Selfless Spirit saves
// creatures, so Abrade's "destroy target artifact" at your rock is
// nothing it answers. Flawless Maneuver declares no class and keeps the
// stop.
func TestAnswersNowSurviveReadsTheRowsSavesClass(t *testing.T) {
	g, me, opp, spirit, _, rock, maneuver := surviveBoard(t)
	pushSpellAW(g, opp, game.Card{Name: "Abrade", TypeLine: "Instant", ManaCost: "{1}{R}", OracleID: oidAbradeST},
		game.TargetRef{Kind: game.TargetCard, ID: rock})
	if got := onlyVerdict(t, g, me, spirit, legal.KindActivate); got != "false" {
		t.Errorf("Selfless Spirit under Abrade at an artifact: answers_now %s, want false", got)
	}
	if got := onlyVerdict(t, g, me, maneuver, legal.KindCast); got != "true" {
		t.Errorf("Flawless Maneuver under Abrade at an artifact: answers_now %s, want true (no class declared)", got)
	}
}

// TestAnswersNowSurviveUnderAStealTrigger: Coercive Recruiter's trigger,
// read from its card's text by its label, takes your creature; no
// indestructible stops it.
func TestAnswersNowSurviveUnderAStealTrigger(t *testing.T) {
	g, me, opp, spirit, bear, _, _ := surviveBoard(t)
	src := battlefieldCard(g, opp, game.Card{Name: "Coercive Recruiter", TypeLine: "Creature — Human Pirate", OracleID: oidRecruiterST, Power: 3, Toughness: 4})
	pushAbilityAW(g, opp, src, game.StackItemTriggered, "Coercive Recruiter — gain control of target creature", nil,
		game.TargetRef{Kind: game.TargetCard, ID: bear})
	if got := onlyVerdict(t, g, me, spirit, legal.KindActivate); got != "false" {
		t.Errorf("Selfless Spirit under Coercive Recruiter's steal: answers_now %s, want false", got)
	}
}

// TestAnswersNowSurviveKeepsAWideThreat: with an exile at your creature
// and an untargeted sorcery-speed wipe beside it, the wipe could destroy
// everything, so the stop stays; and a Murder beside the Swords keeps it.
func TestAnswersNowSurviveKeepsAWideThreat(t *testing.T) {
	g, me, opp, spirit, bear, _, _ := surviveBoard(t)
	pushSpellAW(g, opp, game.Card{Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}", OracleID: oidSwordsST},
		game.TargetRef{Kind: game.TargetCard, ID: bear})
	pushSpellAW(g, opp, game.Card{Name: "Wrath", TypeLine: "Sorcery", ManaCost: "{2}{W}{W}"})
	if got := onlyVerdict(t, g, me, spirit, legal.KindActivate); got != "true" {
		t.Errorf("Selfless Spirit under an exile and an untargeted sorcery: answers_now %s, want true", got)
	}

	g, me, opp, spirit, bear, rock, _ := surviveBoard(t)
	pushSpellAW(g, opp, game.Card{Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}", OracleID: oidSwordsST},
		game.TargetRef{Kind: game.TargetCard, ID: bear})
	pushSpellAW(g, opp, game.Card{Name: "Abrade", TypeLine: "Instant", ManaCost: "{1}{R}", OracleID: oidAbradeST},
		game.TargetRef{Kind: game.TargetCard, ID: rock})
	if got := onlyVerdict(t, g, me, spirit, legal.KindActivate); got != "false" {
		t.Errorf("Selfless Spirit under an exile at a creature and a destroy at an artifact: answers_now %s, want false", got)
	}
}
