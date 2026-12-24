package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// player_protect_test.go — #7540. An opponent's Lightning Bolt at the
// player matches `protect` through #7334's reading (it harms you), but
// only protection, hexproof or shroud on the player stops it: Heroic
// Intervention ("Permanents you control gain hexproof") does nothing for
// it, while Dawn's Truce ("You and permanents you control gain hexproof")
// does.

const (
	oidBoltPP = "7540a000-0000-4000-8000-000000000001"

	oracleDawnsTrucePP        = "37c06f89-db36-4937-9404-2b07cd22e1a6"
	oracleTeferisProtectionPP = "0d4ecdb1-ec90-497f-a7a4-1c68092b8757"
	oracleBlossomingCalmPP    = "489a60f1-83f8-465b-918f-7d63d4f76d14"
	oracleHeroicIntervPP      = "24882fa2-3fe9-4c1b-aa3d-0e6488b9db27"
	oracleFlareFortitudePP    = "4ff07b7c-e97a-4b57-bcf1-2f22c37a8bd6"
	oracleFaithsShieldPP      = "dd3cc9e5-b99a-429c-baeb-663a7af70081"
	oracleWithstandPP         = "ebf2816b-e042-43e9-8734-d3a896334c69"
	oracleBoltBendPP          = "c20a96f7-aa5a-4c15-b8b1-806685c99b27"
	oracleMizziumMeddlerPP    = "48a909b6-e6ee-4148-8b50-b35f11bc065f"
	oracleSpotlightPP         = "21570481-190e-4cfa-a5fd-a0642e2af569"
	oracleStasisCoffinPP      = "a46bfaf5-e631-4603-850a-f0074395b2f5"

	oidFlameWavePP = "7540a000-0000-4000-8000-000000000003"
)

func playerProtectBoard(t *testing.T, texts map[string]string) (g *game.Game, me, opp *game.Player, bear uuid.UUID, hand map[string]uuid.UUID) {
	t.Helper()
	all := map[string]string{
		oidBoltPP:                 "Lightning Bolt deals 3 damage to any target.",
		oracleDawnsTrucePP:        "Gift a card (You may promise an opponent a gift as you cast this spell. If you do, they draw a card before its other effects.)\nYou and permanents you control gain hexproof until end of turn. If the gift was promised, permanents you control also gain indestructible until end of turn.",
		oracleTeferisProtectionPP: "Until your next turn, your life total can't change and you gain protection from everything. All permanents you control phase out. (While they're phased out, they're treated as though they don't exist. They phase in before you untap during your untap step.)\nExile Teferi's Protection.",
		oracleBlossomingCalmPP:    "You gain hexproof until your next turn. You gain 3 life.\nRebound (If you cast this spell from your hand, exile it as it resolves. At the beginning of your next upkeep, you may cast this card from exile without paying its mana cost.)",
		oracleHeroicIntervPP:      "Permanents you control gain hexproof and indestructible until end of turn.",
		oracleFlareFortitudePP:    "You may sacrifice a nontoken white creature rather than pay this spell's mana cost.\nUntil end of turn, your life total can't change, and permanents you control gain hexproof and indestructible.",
		oracleFaithsShieldPP:      "Target permanent you control gains protection from the color of your choice until end of turn.\nFateful hour — If you have 5 or less life, instead you and each permanent you control gain protection from the color of your choice until end of turn.",
		oracleWithstandPP:         "Prevent the next 3 damage that would be dealt to any target this turn.\nDraw a card.",
		oracleBoltBendPP:          "This spell costs {3} less to cast if you control a creature with power 4 or greater.\nChange the target of target spell or ability with a single target.",
		oracleMizziumMeddlerPP:    "Flash (You may cast this spell any time you could cast an instant.)\nWhen this creature enters, you may change a target of target spell or ability to this creature.",
		oracleSpotlightPP:         "Creatures your opponents control with hexproof can be the targets of spells and abilities you control as though they didn't have hexproof.\n{3}, Sacrifice this artifact: Creatures you control gain hexproof until end of turn and can't be blocked this turn.",
		oracleStasisCoffinPP:      "{2}, {T}, Exile The Stasis Coffin: You gain protection from everything until your next turn.",
		oidFlameWavePP:            "Flame Wave deals 4 damage to target player or planeswalker and each creature that player or that planeswalker's controller controls.",
	}
	for k, v := range texts {
		all[k] = v
	}
	withOracleTexts(t, all)
	g = newTable(t)
	for _, p := range g.Seats {
		clearHand(p)
	}
	opp = g.Seats[g.Turn.ActiveSeat]
	me = g.Seats[(g.Turn.ActiveSeat+1)%4]
	advanceTo(t, g, game.StepPrecombatMain)
	bear = battlefieldCard(g, me, creature("Your Bear", "{1}{G}", 2, 2))
	lands(g, me, "Plains", "Plains", 4)
	lands(g, me, "Forest", "Forest", 1)
	lands(g, me, "Island", "Island", 1)
	lands(g, me, "Mountain", "Mountain", 1)
	meddler := creature("Mizzium Meddler", "{2}{U}", 1, 4)
	meddler.OracleID, meddler.Keywords = oracleMizziumMeddlerPP, []string{"flash"}
	hand = map[string]uuid.UUID{
		"Dawn's Truce":        handCard(me, game.Card{Name: "Dawn's Truce", TypeLine: "Instant", ManaCost: "{1}{W}", OracleID: oracleDawnsTrucePP}),
		"Teferi's Protection": handCard(me, game.Card{Name: "Teferi's Protection", TypeLine: "Instant", ManaCost: "{2}{W}", OracleID: oracleTeferisProtectionPP}),
		"Blossoming Calm":     handCard(me, game.Card{Name: "Blossoming Calm", TypeLine: "Instant", ManaCost: "{W}", OracleID: oracleBlossomingCalmPP}),
		"Heroic Intervention": handCard(me, game.Card{Name: "Heroic Intervention", TypeLine: "Instant", ManaCost: "{1}{G}", OracleID: oracleHeroicIntervPP}),
		"Flare of Fortitude":  handCard(me, game.Card{Name: "Flare of Fortitude", TypeLine: "Instant", ManaCost: "{2}{W}{W}", OracleID: oracleFlareFortitudePP}),
		"Faith's Shield":      handCard(me, game.Card{Name: "Faith's Shield", TypeLine: "Instant", ManaCost: "{W}", OracleID: oracleFaithsShieldPP}),
		"Withstand":           handCard(me, game.Card{Name: "Withstand", TypeLine: "Instant", ManaCost: "{2}{W}", OracleID: oracleWithstandPP}),
		"Bolt Bend":           handCard(me, game.Card{Name: "Bolt Bend", TypeLine: "Instant", ManaCost: "{3}{R}", OracleID: oracleBoltBendPP}),
		"Mizzium Meddler":     handCard(me, meddler),
	}
	return g, me, opp, bear, hand
}

// castVerdicts is every hand card's cast verdict, its first cast move's.
func castVerdicts(t *testing.T, g *game.Game, me *game.Player, hand map[string]uuid.UUID) map[string]string {
	t.Helper()
	givePriority(g, me)
	moves := legal.EnumerateFor(g, me.ID)
	out := map[string]string{}
	for name, id := range hand {
		got := movesFrom(moves, id, legal.KindCast)
		if len(got) == 0 {
			out[name] = "no move"
			continue
		}
		out[name] = verdictString(got[0].AnswersNow)
	}
	return out
}

func TestAnswersNowProtectUnderABoltAtThePlayer(t *testing.T) {
	g, me, opp, _, hand := playerProtectBoard(t, nil)
	pushSpellAW(g, opp, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oidBoltPP},
		game.TargetRef{Kind: game.TargetPlayer, ID: me.ID})
	want := map[string]string{
		// Only the permanents gain hexproof: the Bolt still hits you.
		"Heroic Intervention": "false",
		// You gain protection or hexproof: the Bolt can't target you.
		"Dawn's Truce":        "true",
		"Teferi's Protection": "true",
		"Blossoming Calm":     "true",
		"Faith's Shield":      "true",
		// The damage changes nothing, is prevented, or goes elsewhere.
		"Flare of Fortitude": "true",
		"Withstand":          "true",
		"Bolt Bend":          "true",
		"Mizzium Meddler":    "true",
	}
	got := castVerdicts(t, g, me, hand)
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s under a Bolt at the player: answers_now %s, want %s", name, got[name], w)
		}
	}
}

// TestAnswersNowProtectUnderABoltAtYourCreature: aimed at your Bear, the
// Bolt is answered by a permanent's hexproof, so every row keeps it.
func TestAnswersNowProtectUnderABoltAtYourCreature(t *testing.T) {
	g, me, opp, bear, hand := playerProtectBoard(t, nil)
	pushSpellAW(g, opp, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oidBoltPP},
		game.TargetRef{Kind: game.TargetCard, ID: bear})
	got := castVerdicts(t, g, me, hand)
	for _, name := range []string{"Dawn's Truce", "Heroic Intervention", "Teferi's Protection", "Blossoming Calm"} {
		if got[name] != "true" {
			t.Errorf("%s under a Bolt at your creature: answers_now %s, want true", name, got[name])
		}
	}
}

// TestAnswersNowProtectBoltAtThePlayerBesideOne: a second Bolt at your
// Bear beside the one at you keeps Heroic Intervention answering.
func TestAnswersNowProtectBoltAtThePlayerBesideOne(t *testing.T) {
	g, me, opp, bear, hand := playerProtectBoard(t, nil)
	pushSpellAW(g, opp, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oidBoltPP},
		game.TargetRef{Kind: game.TargetCard, ID: bear})
	pushSpellAW(g, opp, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oidBoltPP},
		game.TargetRef{Kind: game.TargetPlayer, ID: me.ID})
	if got := castVerdicts(t, g, me, hand)["Heroic Intervention"]; got != "true" {
		t.Errorf("Heroic Intervention with a Bolt at your creature below: answers_now %s, want true", got)
	}
}

// TestAnswersNowProtectUnreadableRowKeepsTheStop: a protect row whose
// text the card database doesn't hold keeps the match.
func TestAnswersNowProtectUnreadableRowKeepsTheStop(t *testing.T) {
	g, me, opp, _, hand := playerProtectBoard(t, nil)
	withOracleTexts(t, map[string]string{oidBoltPP: "Lightning Bolt deals 3 damage to any target."})
	pushSpellAW(g, opp, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oidBoltPP},
		game.TargetRef{Kind: game.TargetPlayer, ID: me.ID})
	if got := castVerdicts(t, g, me, hand)["Heroic Intervention"]; got != "true" {
		t.Errorf("Heroic Intervention with no text under a Bolt at the player: answers_now %s, want true", got)
	}
}

// TestAnswersNowProtectUnderAnItemThatReachesPastThePlayer: Flame Wave
// targets the player and also hits their creatures, which a row that
// protects only permanents can save.
func TestAnswersNowProtectUnderAnItemThatReachesPastThePlayer(t *testing.T) {
	g, me, opp, _, hand := playerProtectBoard(t, nil)
	pushSpellAW(g, opp, game.Card{Name: "Flame Wave", TypeLine: "Sorcery", ManaCost: "{3}{R}{R}{R}{R}", OracleID: oidFlameWavePP},
		game.TargetRef{Kind: game.TargetPlayer, ID: me.ID})
	got := castVerdicts(t, g, me, hand)
	for _, name := range []string{"Heroic Intervention", "Dawn's Truce"} {
		if got[name] != "true" {
			t.Errorf("%s under Flame Wave at the player: answers_now %s, want true", name, got[name])
		}
	}
}

// TestAnswersNowProtectRowsUnderABoltAtThePlayer: activated rows are read
// the same way.
func TestAnswersNowProtectRowsUnderABoltAtThePlayer(t *testing.T) {
	g, me, opp, _, _ := playerProtectBoard(t, nil)
	spotlight := battlefieldCard(g, me, game.Card{Name: "Glaring Spotlight", TypeLine: "Artifact", ManaCost: "{1}", OracleID: oracleSpotlightPP})
	coffin := battlefieldCard(g, me, game.Card{Name: "The Stasis Coffin", TypeLine: "Legendary Artifact", ManaCost: "{3}", OracleID: oracleStasisCoffinPP})
	pushSpellAW(g, opp, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oidBoltPP},
		game.TargetRef{Kind: game.TargetPlayer, ID: me.ID})
	givePriority(g, me)
	moves := legal.EnumerateFor(g, me.ID)
	wantVerdict(t, moves, "Glaring Spotlight", spotlight, legal.KindActivate, verdict(false))
	wantVerdict(t, moves, "The Stasis Coffin", coffin, legal.KindActivate, verdict(true))
}
