package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_survives_source_only_test.go — #8243. Mondrak, Glory
// Dominus's "Put an indestructible counter on Mondrak." saves Mondrak
// alone (Purpose.SurvivesSourceOnly), so an opponent's destroy aimed at
// another permanent of yours is nothing its `survive` answers. pass52
// saw it stop the seat under Reclamation Sage's destroy at Felidar
// Retreat (seed 5201003, turn 5). Selfless Spirit (a class) and Keldon
// Mantle's "Regenerate enchanted creature" (nil Saves, covers its host)
// keep their verdicts.

const (
	oracleMondrakSO      = "fe83087d-c6c1-40be-9295-baaa1c6b2db1"
	oracleKeldonMantleSO = "170cc0c4-0fba-4751-8613-e934b0438364"
	oidSageSO            = "8243a000-0000-4000-8000-000000000001"
	oracleBlightMambaSO  = "e11a856c-31d3-4f4b-a517-8a5134b88517"
)

// mondrakBoard is surviveBoard plus Mondrak, an enchantment of the
// seat's, a second Bear for Mondrak's sacrifice and Keldon Mantle on the
// first Bear, with Plains and Swamps to pay for either row.
func mondrakBoard(t *testing.T) (g *game.Game, me, opp *game.Player, ids map[string]game.Card) {
	t.Helper()
	g, me, opp, spirit, bear, rock, _ := surviveBoard(t)
	withOracleTexts(t, map[string]string{
		oidSageSO:   "Destroy target artifact or enchantment.",
		oidMurderST: "Destroy target creature.",
		oidSwordsST: "Exile target creature. Its controller gains life equal to its power.",
	})
	mondrak := battlefieldCard(g, me, game.Card{Name: "Mondrak, Glory Dominus", TypeLine: "Legendary Creature — Phyrexian Horror", ManaCost: "{2}{W}{W}", OracleID: oracleMondrakSO, Power: 4, Toughness: 4})
	retreat := battlefieldCard(g, me, game.Card{Name: "Your Retreat", TypeLine: "Enchantment", ManaCost: "{3}{W}"})
	battlefieldCard(g, me, creature("Your Other Bear", "{1}{G}", 2, 2))
	mantle := battlefieldCard(g, me, game.Card{Name: "Keldon Mantle", TypeLine: "Enchantment — Aura", ManaCost: "{1}{R}", OracleID: oracleKeldonMantleSO, AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: bear}})
	lands(g, me, "Swamp", "Swamp", 2)
	ids = map[string]game.Card{}
	for name, id := range map[string]uuid.UUID{"mondrak": mondrak, "retreat": retreat, "spirit": spirit, "bear": bear, "rock": rock, "mantle": mantle} {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				ids[name] = g.Battlefield.Cards[i]
			}
		}
	}
	return g, me, opp, ids
}

func TestAnswersNowSurvivesSourceOnlyReadsItsSource(t *testing.T) {
	cases := []struct {
		name, oid, at           string
		mondrak, spirit, mantle string
	}{
		// The Retreat: no creature, and the sacrifice can't pay with an
		// enchantment, so Mondrak's row answers nothing.
		{"a destroy at your enchantment", oidSageSO, "retreat", "false", "false", "true"},
		// Mondrak itself: its counter saves it.
		{"a destroy at Mondrak", oidMurderST, "mondrak", "true", "true", "true"},
		// The Bear: Mondrak can sacrifice it (#7925's payment), the Spirit
		// saves creatures, the Mantle regenerates it.
		{"a destroy at your enchanted Bear", oidMurderST, "bear", "true", "true", "true"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, me, opp, ids := mondrakBoard(t)
			pushSpellAW(g, opp, game.Card{Name: "Removal", TypeLine: "Instant", ManaCost: "{1}{G}", OracleID: tc.oid},
				game.TargetRef{Kind: game.TargetCard, ID: ids[tc.at].InstanceID})
			for _, row := range []struct{ who, want string }{{"mondrak", tc.mondrak}, {"spirit", tc.spirit}, {"mantle", tc.mantle}} {
				if got := onlyVerdict(t, g, me, ids[row.who].InstanceID, legal.KindActivate); got != row.want {
					t.Errorf("%s under %s: answers_now %s, want %s", ids[row.who].Name, tc.name, got, row.want)
				}
			}
		})
	}
}

// TestAnswersNowSurvivesSourceOnlyUnderASweep: a wipe could destroy
// Mondrak, so the counter keeps the stop.
func TestAnswersNowSurvivesSourceOnlyUnderASweep(t *testing.T) {
	g, me, opp, ids := mondrakBoard(t)
	pushSpellAW(g, opp, game.Card{Name: "Wrath", TypeLine: "Sorcery", ManaCost: "{2}{W}{W}"})
	if got := onlyVerdict(t, g, me, ids["mondrak"].InstanceID, legal.KindActivate); got != "true" {
		t.Errorf("Mondrak under an untargeted wipe: answers_now %s, want true", got)
	}
}

// TestAnswersNowRegenerateThisReadsItsSource: "{1}{G}: Regenerate this
// creature." (Blight Mamba, through effects.RegenerateThisRow) declares
// SurvivesSourceOnly too (#8243, pass55). A Murder at another creature
// of yours is nothing its shield answers; a Murder at the Mamba, or a
// wipe, keeps the stop.
func TestAnswersNowRegenerateThisReadsItsSource(t *testing.T) {
	cases := []struct {
		name, at string
		wipe     bool
		want     string
	}{
		{"a destroy at your other creature", "bear", false, "false"},
		{"a destroy at the Mamba", "mamba", false, "true"},
		{"an untargeted wipe", "", true, "true"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, me, opp, _, bear, _, _ := surviveBoard(t)
			withOracleTexts(t, map[string]string{oidMurderST: "Destroy target creature."})
			mamba := battlefieldCard(g, me, game.Card{Name: "Blight Mamba", TypeLine: "Creature — Snake", ManaCost: "{1}{B}", OracleID: oracleBlightMambaSO, Power: 1, Toughness: 1})
			lands(g, me, "Forest", "Forest", 2)
			if tc.wipe {
				pushSpellAW(g, opp, game.Card{Name: "Wrath", TypeLine: "Sorcery", ManaCost: "{2}{W}{W}"})
			} else {
				at := map[string]uuid.UUID{"bear": bear, "mamba": mamba}[tc.at]
				pushSpellAW(g, opp, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oidMurderST},
					game.TargetRef{Kind: game.TargetCard, ID: at})
			}
			if got := onlyVerdict(t, g, me, mamba, legal.KindActivate); got != tc.want {
				t.Errorf("Blight Mamba's regenerate under %s: answers_now %s, want %s", tc.name, got, tc.want)
			}
		})
	}
}
