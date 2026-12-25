package testsl

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// loyalty_token_bodies_test.go — bot112 (#8179): a planeswalker's
// ordinary token-making loyalty row declared no purpose, so the heuristic
// priced it at the flat activation whatever it made. Elspeth, Sun's
// Champion's +1 (three 1/1 Soldiers) read +0.90, the same as one Soldier
// and as an undeclared "draw a card". Each non-ultimate loyalty row that
// creates a fixed number of tokens now declares them, and a creature
// token's printed body as Config.PriceTokenBodies reads it. Keywords the
// body field can't spell (double strike) are left out, so The Eternal
// Wanderer's Samurai is priced as a plain 2/2: under, never over. Rows
// whose count or body is read at resolution (Mordenkainen's Dog,
// Elminster's Faerie Dragons), that make a token only if something else
// happened (Garruk, Veiled Butcher; Kiora, the Tide's Fury), that give
// the token away (Dungeon Master), that copy a permanent, or that are an
// ultimate or an emblem (#7912) are not declared here.

func TestLoyaltyTokenRowsDeclareTheirTokens(t *testing.T) {
	for _, tc := range []struct {
		name, oracleID                  string
		row                             int
		tokens, creatures, power, tough int
		keywords                        string
	}{
		{"Ajani Resolute", "0d60c095-4c6c-4618-8ef3-508f3d454efa", 1, 1, 1, 2, 2, ""},
		{"Archangel Elspeth", "0b2481d6-97a0-4f92-b7e5-3451863fd7fb", 0, 1, 1, 1, 1, "lifelink"},
		{"Arlinn, the Pack's Hope", "f227ce07-7e96-4a36-ab7c-9be6e777d649", 1, 2, 2, 2, 2, ""},
		{"Chandra, Gremlin Wrangler", "486757df-23c0-4b53-97c3-c38c4eb32a56", 0, 1, 1, 2, 2, ""},
		{"Chandra, Spark Hunter", "30bb01c1-9253-4251-80e7-fb8236b3d858", 1, 1, 0, 0, 0, ""},
		{"Dovin, Grand Arbiter", "596237da-3d51-4052-a8ca-2218efc1afb3", 1, 1, 1, 1, 1, "flying"},
		{"Elspeth, Storm Slayer", "f78af825-023a-42e9-8374-5c52303a1417", 0, 1, 1, 1, 1, ""},
		{"Elspeth, Sun's Champion", "05e6b243-48a6-4a42-bc5f-413441de9c33", 0, 3, 3, 1, 1, ""},
		{"Elspeth, Sun's Nemesis", "faf296b0-59e5-4ec9-9912-e5e21c0ce9f5", 1, 2, 2, 1, 1, ""},
		{"Garruk Relentless", "7cec9021-6f25-4fd8-b40e-adf4ffd3a7b8", 1, 1, 1, 2, 2, ""},
		{"Garruk Wildspeaker", "186b4def-4fff-4a2b-bcbf-5318b0ac5fa9", 1, 1, 1, 3, 3, ""},
		{"Garruk, Curse Breaker", "184d4672-05a9-4182-8b3f-3561fb33ed62", 1, 1, 1, 4, 4, "trample"},
		{"Garruk, Primal Hunter", "298a7e1a-b254-442e-bc1d-2a3e5296d849", 0, 1, 1, 3, 3, ""},
		{"Garruk, the Veil-Cursed", "7cec9021-6f25-4fd8-b40e-adf4ffd3a7b8#1", 0, 1, 1, 1, 1, "deathtouch"},
		{"Gideon, Ally of Zendikar", "51eae7ff-fed9-4afe-8053-7690379449dd", 1, 1, 1, 2, 2, ""},
		{"Kaito, Cunning Infiltrator", "f6d3f145-00e0-47cd-91d8-0381c19a000d", 1, 1, 1, 2, 1, ""},
		{"Kaito, Dancing Shadow", "17fd42f6-f388-4ffc-8fec-ca9ada2506ee", 2, 1, 1, 2, 2, "deathtouch"},
		{"Karn, Living Legacy", "09ab1278-811f-4b97-bd34-7493d6e081e9", 0, 1, 0, 0, 0, ""},
		{"Kaya, Spirits' Justice", "0a094c5f-cefb-4ba1-90c8-dd78ae8efe95", 1, 1, 1, 1, 1, "flying"},
		{"Lolth, Spider Queen", "7a8edf45-206e-4d0e-bd69-06f1ca70d17c", 1, 2, 2, 2, 1, "reach,menace"},
		{"Nissa, Voice of Zendikar", "b0f36bf7-bdde-4576-9eca-ec02d41326ab", 0, 1, 1, 0, 1, ""},
		{"Oko, Thief of Crowns", "60c60923-ff1b-43f7-8768-731499fcffc9", 0, 1, 0, 0, 0, ""},
		{"Quintorius Kand", "91babc5f-ebeb-4894-8c35-b0f60249cb80", 0, 1, 1, 3, 2, ""},
		{"Quintorius, Fate Splitter", "cfdfdcfa-af0f-44d9-938e-395de3e6cbd1", 2, 1, 1, 2, 2, ""},
		{"Ral, Crackling Wit", "3c970f43-17da-4187-a084-efd53b579067", 0, 1, 1, 1, 1, "prowess"},
		{"Saheeli, Filigree Master", "68cf7415-b434-4284-89b4-c7d44a003eb8", 1, 2, 2, 1, 1, "flying"},
		{"Saheeli, the Gifted", "0e084342-31ff-47a5-9fd8-5b385add7a1a", 0, 1, 1, 1, 1, ""},
		{"Sarkhan Unbroken", "1d37b453-f10c-42f2-8390-626a8a8eb27c", 1, 1, 1, 4, 4, "flying"},
		{"Sarkhan the Masterless", "67dbc5dd-6d05-43e7-83f7-70e10eb54807", 1, 1, 1, 4, 4, "flying"},
		{"Sorin the Mirthless", "fbffaf9f-40e7-4113-a037-533b733cebce", 1, 1, 1, 2, 3, "flying,lifelink"},
		{"Sorin, Lord of Innistrad", "5c780dda-ee76-482a-a610-53c321c4fdec", 0, 1, 1, 1, 1, "lifelink"},
		{"Sorin, Ravenous Neonate", "84e84532-498b-40ea-9510-46fb2403939b#1", 0, 1, 0, 0, 0, ""},
		{"Sorin, Solemn Visitor", "1f1f1ae7-dd00-4825-832e-3a049cf8ce73", 1, 1, 1, 2, 2, "flying"},
		{"Teferi, Temporal Pilgrim", "5f0fa785-37ab-46a8-9ec0-6f8b29576d93", 1, 1, 1, 2, 2, "vigilance"},
		{"Teyo, the Shieldmage", "cda93cf5-da51-4117-b461-f4448aa2d16c", 0, 1, 1, 0, 3, "defender"},
		{"The Eternal Wanderer", "20a1671d-e8a4-4cf1-87a7-f2f6319f4b9e", 1, 1, 1, 2, 2, ""},
		{"The Theorist, Jace Beleren", "89a6e876-0b00-4671-9652-766fd7ef9bf2", 0, 1, 1, 1, 1, ""},
		{"The Wandering Emperor", "0c7f18d5-36cb-4bc6-a358-443b97666215", 1, 1, 1, 2, 2, "vigilance"},
		{"Tibalt, Rakish Instigator", "0b768f8f-2213-45b9-bced-8fb1bbb441c3", 0, 1, 1, 1, 1, ""},
		{"Tyvar Kell", "14c8a590-88ec-4982-ad7b-36a219ff6de7", 1, 1, 1, 1, 1, ""},
		{"Vraska, Swarm's Eminence", "cff8b4e9-c60c-42c1-ad2e-74ae9d7f3afb", 0, 1, 1, 1, 1, "deathtouch"},
		{"Zariel, Archduke of Avernus", "04ddb495-e9b0-47bf-b892-c7ae7b87c10c", 1, 1, 1, 1, 1, ""},
	} {
		spec, ok := effects.Lookup(tc.oracleID)
		if !ok {
			t.Errorf("%s is not registered", tc.name)
			continue
		}
		if tc.row >= len(spec.Activated) {
			t.Errorf("%s has no activated row %d", tc.name, tc.row)
			continue
		}
		p := spec.Activated[tc.row].Purpose
		if p.Tokens != tc.tokens || p.CreatureTokens != tc.creatures || p.CreatureTokenPower != tc.power ||
			p.CreatureTokenToughness != tc.tough || p.CreatureTokenKeywords != tc.keywords {
			t.Errorf("%s row %d declares tokens %d, creature tokens %d, body %d/%d %q; want %d %d, %d/%d %q",
				tc.name, tc.row, p.Tokens, p.CreatureTokens, p.CreatureTokenPower, p.CreatureTokenToughness, p.CreatureTokenKeywords,
				tc.tokens, tc.creatures, tc.power, tc.tough, tc.keywords)
		}
	}
}
