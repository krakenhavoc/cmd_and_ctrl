package botarena

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// standarddeck_boros.go is the arena's two-colour 60-card deck (#9506).
//
// The shipped Standard decks (internal/decks/standard.go) are both one
// colour on basic lands, so a 1v1 Standard audit could check the
// heuristic's keep rule against land count and curve but never against
// colours: Config.KeepNeedsColour (#6653) and the London bottom pick's
// colour cover (openingColourCover) had no hand to fire on. This deck
// gives them one. It is an evaluation deck, like the wide decks, so the
// pickers do not offer it and decks.Lookup does not see it.
//
// It is Boros (red and white) on 24 lands: six duals (two each of
// Sacred Foundry, Inspiring Vantage and Wind-Scarred Crag) and nine of
// each basic, so a seven-card hand often has lands of one colour only.
// The spells are split about two white to one red, with single-pip
// one- and two-drops in both colours, double-pip threes to fives in
// both (Dauntless Veteran, Sunspine Lynx, Serra Angel, Twinflame
// Tyrant) and two gold cards (Lightning Helix). Every card is
// Standard-legal in the work/s82-cards dump and graded full in the
// effects catalog (standarddeck_boros_test.go).

// StandardArenaDecks are the arena-only 60-card decks, by id.
var StandardArenaDecks = []decks.Deck{standardBorosMidrange}

// standardArenaDeck is the arena Standard deck with this id, if there
// is one.
func standardArenaDeck(id string) (decks.Deck, bool) {
	for _, d := range StandardArenaDecks {
		if d.ID == id {
			return d, true
		}
	}
	return decks.Deck{}, false
}

var standardBorosMidrange = decks.Deck{
	Format:    game.FormatStandard,
	ID:        "arena-standard-boros",
	Name:      "Boros Midrange (arena)",
	Archetype: "midrange",
	Identity:  "RW",
	Summary:   "Two-colour 60-card deck for the arena's Standard keep audit: white creatures, red burn, a few duals.",
	Mainboard: []decks.Card{
		{Name: "Savannah Lions", OracleID: "60ba93eb-39e6-4af2-9c66-cd38f72daff2", Identity: "W", Count: 4},
		{Name: "Knight of Grace", OracleID: "7b51a979-47e0-4b98-8ec5-8064c83422e1", Identity: "W", Count: 4},
		{Name: "Ajani's Pridemate", OracleID: "95e94dea-5ac0-4d6f-adec-ca147aee861f", Identity: "W", Count: 3},
		{Name: "Dauntless Veteran", OracleID: "97b2fb8b-0c69-4ed2-b2d0-8a780f9b5b97", Identity: "W", Count: 3},
		{Name: "Inspiring Overseer", OracleID: "d646e42b-5635-4798-b633-29c093b66a55", Identity: "W", Count: 3},
		{Name: "Serra Angel", OracleID: "4b7ac066-e5c7-43e6-9e7e-2739b24a905d", Identity: "W", Count: 2},

		{Name: "Fanatical Firebrand", OracleID: "d36e11f1-6ab3-4273-8114-a8fbbe21c1c3", Identity: "R", Count: 2},
		{Name: "Emberheart Challenger", OracleID: "5b4b21ed-c24e-4038-83fb-bd7f3c3426cd", Identity: "R", Count: 3},
		{Name: "Viashino Pyromancer", OracleID: "5e78e6e0-60f0-4c3c-b8dd-bd673f5152b8", Identity: "R", Count: 2},
		{Name: "Sunspine Lynx", OracleID: "479adf64-f42c-4cb6-bf25-648c044bca8b", Identity: "R", Count: 2},
		{Name: "Twinflame Tyrant", OracleID: "321b5cc6-8df6-4292-97a0-a6a3a22f3b55", Identity: "R", Count: 1},

		{Name: "Burst Lightning", OracleID: "ac2086fe-98ee-4280-9c7c-c5c2d6548a8b", Identity: "R", Count: 3},
		{Name: "Lightning Strike", OracleID: "f34b9bc4-7bfe-47fd-ba23-4eeeb46026eb", Identity: "R", Count: 2},
		{Name: "Lightning Helix", OracleID: "800c258a-cfc4-4a54-a667-065ea8dea69e", Identity: "RW", Count: 2},

		{Name: "Sacred Foundry", OracleID: "45181cb8-2090-4471-ba90-e5a8f04d525f", Identity: "RW", Count: 2},
		{Name: "Inspiring Vantage", OracleID: "3f17c60e-923a-4392-9da8-87d9ded009b7", Identity: "RW", Count: 2},
		{Name: "Wind-Scarred Crag", OracleID: "b0af0c54-2a59-4075-8543-d41ff20c4c87", Identity: "RW", Count: 2},
		{Name: "Mountain", Identity: "R", Count: 9, Basic: true},
		{Name: "Plains", Identity: "W", Count: 9, Basic: true},
	},
}
