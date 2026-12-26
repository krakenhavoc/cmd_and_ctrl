package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// unblocked_protect_test.go is #7702 (the owner's decision of 2026-12-24):
// against an unblocked attacker, `protect` matches only for a row that could
// stop its combat damage. Hexproof, on the permanents or on the player,
// stops none.

const (
	oracleWhisperwoodUP    = "8ec7c7ce-23a5-4ba7-8cfd-4caf8601a9c8"
	oracleMotherOfRunesUP  = "60433b48-d27f-413c-905c-43839b1943f1"
	oracleGuardianArchonUP = "c7748659-0206-448f-8567-83565cb0b51a"
	oracleSehtsTigerUP     = "7d71a78d-fda8-424d-b343-b901a0df3acf"
	oracleFogUP            = "27e9db49-7af7-4bef-ad4c-bf5dfb92030d"
	oracleRazorBarrierUP   = "669701a5-fd7a-43f8-93f4-da7a8c4dd3dc"
)

type unblockedBoard struct {
	g         *game.Game
	me, opp   *game.Player
	bear      uuid.UUID
	walker    uuid.UUID
	attackers []uuid.UUID
	hand      map[string]uuid.UUID
	rows      map[string]uuid.UUID
}

func newUnblockedBoard(t *testing.T) *unblockedBoard {
	t.Helper()
	g, me, opp, bear, hand := playerProtectBoard(t, map[string]string{
		oracleWhisperwoodUP:    "At the beginning of your end step, manifest the top card of your library.\nSacrifice this creature: Until end of turn, face-up nontoken creatures you control gain \"When this creature dies, manifest the top card of your library.\"",
		oracleMotherOfRunesUP:  "{T}: Target creature you control gains protection from the color of your choice until end of turn.",
		oracleGuardianArchonUP: "Flying\nAs this creature enters, secretly choose an opponent.\nReveal the player you chose: You and target permanent you control each gain protection from the chosen player until end of turn. Activate only once.",
		oracleSehtsTigerUP:     "Flash (You may cast this spell any time you could cast an instant.)\nWhen this creature enters, you gain protection from the color of your choice until end of turn. (You can't be targeted, dealt damage, or enchanted by anything of the chosen color.)",
		oracleFogUP:            "Prevent all combat damage that would be dealt this turn.",
		oracleRazorBarrierUP:   "Target permanent you control gains protection from artifacts or from the color of your choice until end of turn.",
	})
	tiger := creature("Seht's Tiger", "{2}{W}{W}", 3, 3)
	tiger.OracleID, tiger.Keywords = oracleSehtsTigerUP, []string{"flash"}
	hand["Seht's Tiger"] = handCard(me, tiger)
	hand["Fog"] = handCard(me, game.Card{Name: "Fog", TypeLine: "Instant", ManaCost: "{G}", OracleID: oracleFogUP})
	hand["Razor Barrier"] = handCard(me, game.Card{Name: "Razor Barrier", TypeLine: "Instant", ManaCost: "{1}{W}", OracleID: oracleRazorBarrierUP})
	whisper, mother := creature("Whisperwood Elemental", "{3}{G}{G}", 4, 4), creature("Mother of Runes", "{W}", 1, 1)
	whisper.OracleID, mother.OracleID = oracleWhisperwoodUP, oracleMotherOfRunesUP
	b := &unblockedBoard{g: g, me: me, opp: opp, bear: bear, hand: hand, rows: map[string]uuid.UUID{
		"Whisperwood Elemental": battlefieldCard(g, me, whisper),
		"Mother of Runes":       battlefieldCard(g, me, mother),
		"The Stasis Coffin":     battlefieldCard(g, me, game.Card{Name: "The Stasis Coffin", TypeLine: "Legendary Artifact", ManaCost: "{3}", OracleID: oracleStasisCoffinPP}),
	}}
	b.walker = battlefieldCard(g, me, game.Card{Name: "Your Walker", TypeLine: "Legendary Planeswalker — Test", Counters: map[string]int{game.CounterLoyalty: 5}})
	for i := 0; i < 2; i++ {
		b.attackers = append(b.attackers, battlefieldCard(g, opp, firstStriker))
	}
	return b
}

// fight has the first attacker attack `at`, blocked by the Bear when
// `block`, and the game in `step`.
func (b *unblockedBoard) fight(t *testing.T, at uuid.UUID, block bool, step game.Step) {
	t.Helper()
	advanceTo(t, b.g, game.StepDeclareAttackers)
	if err := b.g.DeclareAttacker(b.attackers[0], at); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	advanceTo(t, b.g, game.StepDeclareBlockers)
	if block {
		if err := b.g.DeclareBlocker(b.bear, b.attackers[0]); err != nil {
			t.Fatalf("DeclareBlocker: %v", err)
		}
	}
	if err := b.g.FinishBlocks(b.me.ID); err != nil {
		t.Fatalf("FinishBlocks: %v", err)
	}
	if step != game.StepDeclareBlockers {
		advanceTo(t, b.g, step)
	}
}

func (b *unblockedBoard) check(t *testing.T, want map[string]string) {
	t.Helper()
	got := castVerdicts(t, b.g, b.me, b.hand)
	moves := legal.EnumerateFor(b.g, b.me.ID)
	for name, id := range b.rows {
		got[name] = "no move"
		for _, m := range movesFrom(moves, id, legal.KindActivate) {
			got[name] = verdictString(m.AnswersNow)
		}
	}
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s: answers_now %s, want %s", name, got[name], w)
		}
	}
}

func TestAnswersNowProtectAgainstAnUnblockedAttackerAtYou(t *testing.T) {
	for _, step := range []game.Step{game.StepDeclareBlockers, game.StepFirstStrikeDamage} {
		t.Run(string(step), func(t *testing.T) {
			b := newUnblockedBoard(t)
			if step == game.StepFirstStrikeDamage {
				// #8347: a double striker, so its damage is still to come.
				b.g.WithWriteLock(func() {
					for i := range b.g.Battlefield.Cards {
						if c := &b.g.Battlefield.Cards[i]; c.InstanceID == b.attackers[0] {
							c.Keywords = []string{"double strike"}
						}
					}
				})
			}
			b.fight(t, b.me.ID, false, step)
			b.check(t, map[string]string{
				// Nothing here stops the damage.
				"Heroic Intervention":   "false",
				"Dawn's Truce":          "false",
				"Blossoming Calm":       "false",
				"Razor Barrier":         "false",
				"Whisperwood Elemental": "false",
				"Mother of Runes":       "false",
				// Prevented, or it does nothing to you.
				"Teferi's Protection": "true",
				"Fog":                 "true",
				"Seht's Tiger":        "true",
				"The Stasis Coffin":   "true",
				"Flare of Fortitude":  "true",
				"Faith's Shield":      "true",
				"Withstand":           "true",
			})
		})
	}
}

// TestAnswersNowProtectWithABlockToo: your blocker is in danger, so a row
// that saves permanents is a play again.
func TestAnswersNowProtectWithABlockToo(t *testing.T) {
	b := newUnblockedBoard(t)
	// #8356: with deathtouch, the blocked 1/1 can kill the Bear.
	b.g.WithWriteLock(func() {
		for i := range b.g.Battlefield.Cards {
			if c := &b.g.Battlefield.Cards[i]; c.InstanceID == b.attackers[0] {
				c.Keywords = append(c.Keywords, "deathtouch")
			}
		}
	})
	b.fight(t, b.me.ID, true, game.StepDeclareBlockers)
	b.check(t, map[string]string{"Heroic Intervention": "true", "Dawn's Truce": "true", "Mother of Runes": "true", "Whisperwood Elemental": "true"})
}

// TestAnswersNowProtectAgainstAnUnblockedAttackerAtYourWalker: protection on
// the planeswalker stops the damage, protection on you doesn't, and
// indestructible stops no loyalty loss (CR 120.3c).
func TestAnswersNowProtectAgainstAnUnblockedAttackerAtYourWalker(t *testing.T) {
	b := newUnblockedBoard(t)
	b.fight(t, b.walker, false, game.StepDeclareBlockers)
	b.check(t, map[string]string{
		"Heroic Intervention": "false", "Dawn's Truce": "false", "Mother of Runes": "false", "Seht's Tiger": "false",
		"Razor Barrier": "true", "Faith's Shield": "true", "Teferi's Protection": "true", "Fog": "true",
	})
}

// TestAnswersNowProtectUnblockedAttackerAndAnItem: the item keeps its own
// match beside the attack.
func TestAnswersNowProtectUnblockedAttackerAndAnItem(t *testing.T) {
	bolt := game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oidBoltPP}
	b := newUnblockedBoard(t)
	b.fight(t, b.me.ID, false, game.StepDeclareBlockers)
	pushSpellAW(b.g, b.opp, bolt, game.TargetRef{Kind: game.TargetPlayer, ID: b.me.ID})
	// Hexproof stops the Bolt, though not the attacker.
	b.check(t, map[string]string{"Heroic Intervention": "false", "Dawn's Truce": "true", "The Stasis Coffin": "true"})

	b = newUnblockedBoard(t)
	b.fight(t, b.me.ID, false, game.StepDeclareBlockers)
	pushSpellAW(b.g, b.opp, bolt, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
	b.check(t, map[string]string{"Heroic Intervention": "true", "Dawn's Truce": "true"})
}

// TestAnswersNowProtectUnblockedUnreadable: a row with no readable text
// keeps the stop.
func TestAnswersNowProtectUnblockedUnreadable(t *testing.T) {
	b := newUnblockedBoard(t)
	withOracleTexts(t, nil)
	b.fight(t, b.me.ID, false, game.StepDeclareBlockers)
	b.check(t, map[string]string{"Heroic Intervention": "true"})
}
