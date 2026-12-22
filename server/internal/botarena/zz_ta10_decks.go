package botarena

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Probe only (tapaudit10): Standard audit decks. Never merge.

func init() {
	wideDecks = append(wideDecks, ta10Deck00, ta10Deck01, ta10Deck02, ta10Deck03, ta10Deck04, ta10Deck05, ta10Deck06, ta10Deck07, ta10Deck08, ta10Deck09, ta10Deck10, ta10Deck11, ta10Deck12, ta10Deck13, ta10Deck14, ta10Deck15, ta10Deck16, ta10Deck17, ta10Deck18, ta10Deck19)
}

var ta10Deck00 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-00-wu", Name: "ta10-00-wu", Archetype: "audit", Identity: "WU", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "North Pole Gates", OracleID: "3fcd1432-66d0-40e1-85ef-b57a6fa94b7c", Identity: "WU", Count: 4},
		{Name: "Tranquil Cove", OracleID: "5d641bf6-0f93-4189-8dc1-ec7ea446dade", Identity: "WU", Count: 4},
		{Name: "Abandoned Campground", OracleID: "0eec9984-cd11-4a52-9234-469c6a5fb9aa", Identity: "WU", Count: 4},
		{Name: "Surveillance Room", OracleID: "a3648376-dc8b-409b-b2d1-c29e326a059c", Identity: "", Count: 2},
		{Name: "Bilbo's Gambit", OracleID: "ef71ef07-8a35-41ec-a851-d95e9e3a221b", Identity: "W", Count: 4},
		{Name: "Fabrication Foundry", OracleID: "0bb20c36-689f-4a7c-80b5-a12bda821847", Identity: "W", Count: 4},
		{Name: "No More Lies", OracleID: "ead1ee6a-e0da-46d5-89e8-31e8c0270bc2", Identity: "WU", Count: 4},
		{Name: "Constable Odo", OracleID: "74b58f31-7634-4b51-a900-6fbfccfb3cd2", Identity: "WU", Count: 4},
		{Name: "SP//dr, Piloted by Peni", OracleID: "722ab6e4-a2e0-4aaa-a050-7b6436e22b40", Identity: "WU", Count: 4},
		{Name: "Prudent Fateseer", OracleID: "63f67baa-3f37-41b8-9ee6-3c37f828917d", Identity: "WU", Count: 4},
		{Name: "Guardian of the Great Door", OracleID: "18ba355d-a25f-4a5d-b734-11739b0b86af", Identity: "W", Count: 4},
		{Name: "Malamet War Scribe", OracleID: "8978a30a-7918-4851-92ef-f40fdf90c379", Identity: "W", Count: 4},
		{Name: "Werefox Bodyguard", OracleID: "d5ee2ced-29f4-430f-962e-2f930b92624c", Identity: "W", Count: 4},
		{Name: "Plains", Identity: "W", Count: 5, Basic: true},
		{Name: "Island", Identity: "U", Count: 5, Basic: true},
	},
}

var ta10Deck01 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-01-ub", Name: "ta10-01-ub", Archetype: "audit", Identity: "UB", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Serpent's Pass", OracleID: "f715f701-a735-42ab-b31a-8e1bd04ac5ff", Identity: "UB", Count: 4},
		{Name: "Theorix Annex", OracleID: "00ad5200-5179-4d1b-8bb3-a09e1b31be58", Identity: "UB", Count: 4},
		{Name: "Soured Springs", OracleID: "e579edd7-4f6c-4f22-a72f-0a20d7a698a2", Identity: "UB", Count: 4},
		{Name: "Jasmine Dragon Tea Shop", OracleID: "d9a24444-289f-473f-9985-8df275257555", Identity: "", Count: 2},
		{Name: "Chandra, Chill of Compliance", OracleID: "c3dfa1e2-6785-49a0-a194-fb842a8eb63c", Identity: "U", Count: 4},
		{Name: "Honest Work", OracleID: "12956c07-e679-471b-8dcb-2a2d15b0be55", Identity: "U", Count: 4},
		{Name: "Lazav, Familiar Stranger", OracleID: "ca60623a-1a98-4153-a0ee-2f34981de5cb", Identity: "UB", Count: 4},
		{Name: "Haunted Hellride", OracleID: "47944bf1-b954-4143-b479-45c10071e35a", Identity: "UB", Count: 4},
		{Name: "Skullsnap Nuisance", OracleID: "99348e1d-e95e-4911-aae0-8fd1a7345a82", Identity: "UB", Count: 4},
		{Name: "Mind Drill Assailant", OracleID: "3b10ab39-3050-475c-af8b-f293794d498c", Identity: "UB", Count: 4},
		{Name: "Guidelight Optimizer", OracleID: "045488b3-0206-4dcd-91ab-59ec542f06c0", Identity: "U", Count: 4},
		{Name: "Sleep Magic", OracleID: "33d6f4f0-e1ad-4363-a012-46a1bd9daeb7", Identity: "U", Count: 4},
		{Name: "Think Twice", OracleID: "fa85c5a2-8e83-4624-a35a-a0bbf17ecbb4", Identity: "U", Count: 4},
		{Name: "Island", Identity: "U", Count: 5, Basic: true},
		{Name: "Swamp", Identity: "B", Count: 5, Basic: true},
	},
}

var ta10Deck02 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-02-br", Name: "ta10-02-br", Archetype: "audit", Identity: "BR", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Goblin-town", OracleID: "98d20908-6d68-4d31-b719-207f93c9b402", Identity: "BR", Count: 4},
		{Name: "Ominous Asylum", OracleID: "676141c3-a433-4aba-86fb-729628f96dfa", Identity: "BR", Count: 4},
		{Name: "Razortrap Gorge", OracleID: "8f69bd3a-244e-42d8-bfac-5a426f4b54b4", Identity: "BR", Count: 4},
		{Name: "Daily Bugle Building", OracleID: "483e0c6c-8131-486c-b482-cc3396c9786b", Identity: "", Count: 2},
		{Name: "Mine Raider", OracleID: "5d575b78-3d7b-4860-abc3-e99e429279a1", Identity: "R", Count: 4},
		{Name: "Prompto Argentum", OracleID: "e13d7600-0924-42eb-9d65-aa18548624a7", Identity: "R", Count: 4},
		{Name: "L'Rell, Fierce Visionary", OracleID: "ea684e78-483c-4b89-b184-b2aeede83cc7", Identity: "BR", Count: 4},
		{Name: "At Knifepoint", OracleID: "bddb2064-afdb-4184-ae4a-633745e64a3c", Identity: "BR", Count: 4},
		{Name: "Tokka & Rahzar, Terrible Twos", OracleID: "86ef86de-104f-4eae-a2db-893b50e95ad7", Identity: "BR", Count: 4},
		{Name: "Molten Collapse", OracleID: "f0d1636e-6f80-44fe-869a-1749ab249815", Identity: "BR", Count: 4},
		{Name: "Give In to Violence", OracleID: "2bf4811f-3462-4542-acb0-101e772bfec9", Identity: "B", Count: 4},
		{Name: "My Precious", OracleID: "2e728381-6db0-4c66-883d-82d718fef833", Identity: "B", Count: 4},
		{Name: "Cackling Slasher", OracleID: "b9671f4b-72d2-48d7-a497-2ea0ab72cd0b", Identity: "B", Count: 4},
		{Name: "Swamp", Identity: "B", Count: 5, Basic: true},
		{Name: "Mountain", Identity: "R", Count: 5, Basic: true},
	},
}

var ta10Deck03 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-03-rg", Name: "ta10-03-rg", Archetype: "audit", Identity: "RG", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Rockfall Vale", OracleID: "185c70c1-8403-4ae5-b45d-3679d4ee092a", Identity: "RG", Count: 4},
		{Name: "Restless Ridgeline", OracleID: "4c0f4a63-586a-4dde-9621-b0dd9118b2e5", Identity: "RG", Count: 4},
		{Name: "Orion", OracleID: "47e3aa22-8806-408f-b93e-0d0b800866f6", Identity: "RG", Count: 4},
		{Name: "Forgotten Monument", OracleID: "71393988-ad6f-43fd-9978-c0de15ae8e87", Identity: "", Count: 2},
		{Name: "Ruby, Daring Tracker", OracleID: "5d1b0eee-3a7a-4f22-a40d-7658a368962a", Identity: "RG", Count: 4},
		{Name: "J. Jonah Jameson", OracleID: "de861715-fd0b-493e-9a7c-c470a23044c0", Identity: "R", Count: 4},
		{Name: "Wildfire Wickerfolk", OracleID: "50c7b13d-f217-45de-837c-49f934840368", Identity: "RG", Count: 4},
		{Name: "Cactusfolk Sureshot", OracleID: "05f15b7b-28bf-4b63-a4ca-b57712a1a66a", Identity: "RG", Count: 4},
		{Name: "Biotech Specialist", OracleID: "78de77ef-c325-4342-869f-042921229577", Identity: "RG", Count: 4},
		{Name: "Toph, Hardheaded Teacher", OracleID: "8c1c0117-6fc0-43c5-a4c8-6472de6503d9", Identity: "RG", Count: 4},
		{Name: "Redirect Lightning", OracleID: "c62b5c22-e058-436f-9575-a01cb2112829", Identity: "R", Count: 4},
		{Name: "Terminal Velocity", OracleID: "cdda2f04-d59e-4ef8-a26d-964d80750940", Identity: "R", Count: 4},
		{Name: "Breeches, Eager Pillager", OracleID: "15361770-c6dc-4db7-b745-aa03e4b866ea", Identity: "R", Count: 4},
		{Name: "Mountain", Identity: "R", Count: 5, Basic: true},
		{Name: "Forest", Identity: "G", Count: 5, Basic: true},
	},
}

var ta10Deck04 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-04-gw", Name: "ta10-04-gw", Archetype: "audit", Identity: "WG", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Risa", OracleID: "365a4644-74f4-4af9-81ab-0d328ca5edce", Identity: "WG", Count: 4},
		{Name: "Lush Portico", OracleID: "d51831b1-7394-456e-a1de-6787a59f5932", Identity: "WG", Count: 4},
		{Name: "Creosote Heath", OracleID: "c116b787-5f7e-47ef-a694-58709770dd32", Identity: "WG", Count: 4},
		{Name: "Promising Vein", OracleID: "861eb7d7-7616-4620-a4fd-4b8c3bf00dd1", Identity: "", Count: 2},
		{Name: "Goobbue Gardener", OracleID: "b5c64331-2ba5-43ad-b77c-979875cc39e3", Identity: "G", Count: 4},
		{Name: "Llanowar Elves", OracleID: "68954295-54e3-4303-a6bc-fc4547a4e3a3", Identity: "G", Count: 4},
		{Name: "Syr Armont, the Redeemer", OracleID: "53fc09e1-1e5d-4f22-b623-2c5c770183ab", Identity: "WG", Count: 4},
		{Name: "Emergency Phytomedic", OracleID: "7737ccdc-49f2-463e-8ffd-43ab98d11f45", Identity: "WG", Count: 4},
		{Name: "Miriam, Herd Whisperer", OracleID: "1d88014b-8189-4a88-bee3-c2310d36f6e8", Identity: "WG", Count: 4},
		{Name: "Rinoa Heartilly", OracleID: "8896c74b-d466-4c25-94cf-82b5e2b1fdef", Identity: "WG", Count: 4},
		{Name: "Wary Watchdog", OracleID: "7e063f60-876a-48fe-8bc6-9888180176d1", Identity: "G", Count: 4},
		{Name: "Reptil, Dinomorpher", OracleID: "c6284597-1983-4a21-a461-724135220e0d", Identity: "G", Count: 4},
		{Name: "Hexhaven Invigorator", OracleID: "12d617b1-c95b-4b1c-a586-ccfdf5898b03", Identity: "G", Count: 4},
		{Name: "Forest", Identity: "G", Count: 5, Basic: true},
		{Name: "Plains", Identity: "W", Count: 5, Basic: true},
	},
}

var ta10Deck05 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-05-wb", Name: "ta10-05-wb", Archetype: "audit", Identity: "WB", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Scoured Barrens", OracleID: "d37f858e-03c8-4594-9b92-cd03699a1591", Identity: "WB", Count: 4},
		{Name: "Misty Palms Oasis", OracleID: "dfd2c57a-4557-4df1-8f6f-da2cbd317f12", Identity: "WB", Count: 4},
		{Name: "Orzhov Guildgate", OracleID: "57b37df5-fee4-4720-931f-f0cb0a8b338c", Identity: "WB", Count: 4},
		{Name: "Maelstrom of the Spirit Dragon", OracleID: "49e9fba7-8465-4bbb-95db-73a7e149f494", Identity: "", Count: 2},
		{Name: "Treasure Dredger", OracleID: "9a691e96-fb47-4c23-a063-3b287c51147b", Identity: "B", Count: 4},
		{Name: "The Soul Stone", OracleID: "92cfba68-12f6-4f97-9187-0f6a39656a0f", Identity: "B", Count: 4},
		{Name: "Treacherous Greed", OracleID: "5483f787-7aca-4efe-a39a-ea29f8c07f0d", Identity: "WB", Count: 4},
		{Name: "Silverquill, the Disputant", OracleID: "66deb3f3-0314-427e-9cb8-6befa365ae94", Identity: "WB", Count: 4},
		{Name: "Zoraline, Cosmos Caller", OracleID: "5a775f50-20f8-4a8f-868c-8907305bfad6", Identity: "WB", Count: 4},
		{Name: "Pest Control", OracleID: "072db429-3838-42ba-89b6-e26cbce22af9", Identity: "WB", Count: 4},
		{Name: "United Battlefront", OracleID: "892a83a0-a3cb-4cfb-9106-4008e4e75c0f", Identity: "W", Count: 4},
		{Name: "Disenchant", OracleID: "a7e97fa9-4b72-4548-b854-5be5f18a6f1a", Identity: "W", Count: 4},
		{Name: "Unflinching Hortimancer", OracleID: "7cd0bd74-2463-4e9d-9802-69ac4ef6d543", Identity: "W", Count: 4},
		{Name: "Plains", Identity: "W", Count: 5, Basic: true},
		{Name: "Swamp", Identity: "B", Count: 5, Basic: true},
	},
}

var ta10Deck06 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-06-ur", Name: "ta10-06-ur", Archetype: "audit", Identity: "UR", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Eroded Canyon", OracleID: "852c6520-d148-4923-a312-05a9af821f24", Identity: "UR", Count: 4},
		{Name: "Innovative Commons", OracleID: "6812e4d3-0034-4fc8-9ee9-520f76a0ea94", Identity: "UR", Count: 4},
		{Name: "Spirebluff Canal", OracleID: "eb0d8093-5f93-4b25-9384-08f9731bfb28", Identity: "UR", Count: 4},
		{Name: "Villainous Hideout", OracleID: "cd2888aa-71f3-47ee-ba33-7bb95d5bc836", Identity: "", Count: 2},
		{Name: "Honest Work", OracleID: "12956c07-e679-471b-8dcb-2a2d15b0be55", Identity: "U", Count: 4},
		{Name: "Howlsquad Heavy", OracleID: "cd45a29f-73bc-435c-9d50-09a4ecaa77be", Identity: "R", Count: 4},
		{Name: "Ashling, Rekindled", OracleID: "31fc5d8b-94bc-4688-8a84-f15800e717a8", Identity: "UR", Count: 4},
		{Name: "Ill-Timed Explosion", OracleID: "6e3b3a3f-e32f-4c72-a9fb-dd1e877876b6", Identity: "UR", Count: 4},
		{Name: "Sanar, Innovative First-Year", OracleID: "2676ba6d-e7a7-48cf-9c86-6e2a11f03096", Identity: "UR", Count: 4},
		{Name: "Captain Howler, Sea Scourge", OracleID: "46c99d67-8307-4af0-afd0-377714806614", Identity: "UR", Count: 4},
		{Name: "Azure Beastbinder", OracleID: "7bb51602-60e8-4730-b11c-2870d6b42e20", Identity: "U", Count: 4},
		{Name: "Long Lake Nuisance", OracleID: "a833fdf1-db0c-4846-8452-d3b2059c2355", Identity: "U", Count: 4},
		{Name: "Mocking Sprite", OracleID: "013ca531-1ff7-4efc-a280-4bc3ab574072", Identity: "U", Count: 4},
		{Name: "Island", Identity: "U", Count: 5, Basic: true},
		{Name: "Mountain", Identity: "R", Count: 5, Basic: true},
	},
}

var ta10Deck07 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-07-bg", Name: "ta10-07-bg", Archetype: "audit", Identity: "BG", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Restless Cottage", OracleID: "7e16595f-bdeb-422e-b99a-bfc0ed52e9f8", Identity: "BG", Count: 4},
		{Name: "Strangled Cemetery", OracleID: "3a5b3405-a1e3-4aad-ab4e-1b8db2d1f3a8", Identity: "BG", Count: 4},
		{Name: "Gohn, Town of Ruin", OracleID: "13fbd525-c9ee-4bd6-b269-94fb264024b6", Identity: "BG", Count: 4},
		{Name: "Petrified Hamlet", OracleID: "78a2972c-14f4-41f3-99f9-167948bdd73a", Identity: "", Count: 2},
		{Name: "Thornvault Forager", OracleID: "7b18cfad-a1cf-46c2-bcdd-7762c13d50e5", Identity: "G", Count: 4},
		{Name: "Vraska, the Cutting Glare", OracleID: "580de511-863c-4b7a-9d2e-fcdf6e12d54b", Identity: "BG", Count: 4},
		{Name: "Witherbloom Charm", OracleID: "ee1db746-f5c1-4dce-82eb-24b273cc9507", Identity: "BG", Count: 4},
		{Name: "Ice Cream Kitty", OracleID: "f8131dca-ba6e-4ca4-943e-a3d26c75b8b8", Identity: "BG", Count: 4},
		{Name: "Dina's Guidance", OracleID: "a9abed25-9256-4fc7-8afb-edb4286e18f4", Identity: "BG", Count: 4},
		{Name: "Disruptive Stormbrood", OracleID: "ec74ae5d-1284-443c-9842-18954f8cf5a8", Identity: "BG", Count: 4},
		{Name: "Battle-Scarred Survivalist", OracleID: "0e0e15d9-bd29-495a-9975-d1bd2ebb4bff", Identity: "B", Count: 4},
		{Name: "Pattern Buffer Preservation", OracleID: "690d0d8f-48b9-40a6-b881-6f17ac19bf3b", Identity: "B", Count: 4},
		{Name: "Alesha's Legacy", OracleID: "c4229cc8-11e5-4221-b00d-86969701e21b", Identity: "B", Count: 4},
		{Name: "Swamp", Identity: "B", Count: 5, Basic: true},
		{Name: "Forest", Identity: "G", Count: 5, Basic: true},
	},
}

var ta10Deck08 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-08-rw", Name: "ta10-08-rw", Archetype: "audit", Identity: "WR", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Raucous Carnival", OracleID: "24a97436-ba61-4ebc-a560-a6c027ccfdf3", Identity: "WR", Count: 4},
		{Name: "Sunbillow Verge", OracleID: "a202276b-1f1b-4277-95ee-26877a204f5e", Identity: "WR", Count: 4},
		{Name: "Fields of Strife", OracleID: "a32e08fa-bea4-4ba9-a126-9bf0a91f67e2", Identity: "WR", Count: 4},
		{Name: "Baxter Building", OracleID: "71bc69a5-7cec-4abd-b97d-13f8e1f9afac", Identity: "", Count: 2},
		{Name: "Redcap Thief", OracleID: "e055bc6d-d395-4f85-8e15-3bce65b7fcca", Identity: "R", Count: 4},
		{Name: "Scuzzback Scrounger", OracleID: "af38d683-77a3-4599-ad2a-1c293ae01d45", Identity: "R", Count: 4},
		{Name: "Worf, Honor-Bound Warrior", OracleID: "2ecda53d-ac24-4b28-aed8-2a5fb1449f85", Identity: "WR", Count: 4},
		{Name: "Thorin Oakenshield", OracleID: "bdd41af0-bbd1-4ecd-a699-99f006f5e5ce", Identity: "WR", Count: 4},
		{Name: "Dog Walker", OracleID: "10d24900-cd40-4c98-bb1e-b9e66113f703", Identity: "WR", Count: 4},
		{Name: "Swiftblade Vindicator", OracleID: "44240b1e-c104-4eb4-8ab9-0d56607ba241", Identity: "WR", Count: 4},
		{Name: "Rubble Rouser", OracleID: "f35aa497-bd0f-4642-8713-820b9f014da5", Identity: "R", Count: 4},
		{Name: "Goblin-town Flunkies", OracleID: "85ceb4ac-7a1c-4c7e-95a3-515a5b5d6116", Identity: "R", Count: 4},
		{Name: "Sabotender", OracleID: "65385311-1158-4e94-892a-683997706ca8", Identity: "R", Count: 4},
		{Name: "Mountain", Identity: "R", Count: 5, Basic: true},
		{Name: "Plains", Identity: "W", Count: 5, Basic: true},
	},
}

var ta10Deck09 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-09-gu", Name: "ta10-09-gu", Archetype: "audit", Identity: "UG", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Breeding Pool", OracleID: "20283c4a-f1f0-42f0-bc08-6da87474426b", Identity: "UG", Count: 4},
		{Name: "Lakeside Shack", OracleID: "c56cd2ec-5907-4282-9162-d93b7dfd63b5", Identity: "UG", Count: 4},
		{Name: "Dreamroot Cascade", OracleID: "dd8538e6-cd5f-4a88-aff5-eb5e76ce8ddb", Identity: "UG", Count: 4},
		{Name: "The Gold Saucer", OracleID: "93e38650-ce22-4ab9-b79d-cc7b6477c075", Identity: "", Count: 2},
		{Name: "Hydro-Man, Fluid Felon", OracleID: "a93a8edf-2879-4cae-b3b9-b46298270823", Identity: "U", Count: 4},
		{Name: "Creeping Peeper", OracleID: "acf22340-7ff9-443f-a846-c44bb5a3f4e7", Identity: "U", Count: 4},
		{Name: "Growth Curve", OracleID: "1efd6082-15a8-4322-892d-02d01e381e2a", Identity: "UG", Count: 4},
		{Name: "The Astonishing Ant-Man", OracleID: "6c7e4e51-099a-4398-a4b7-e2f0ddd36429", Identity: "UG", Count: 4},
		{Name: "Applied Geometry", OracleID: "88fc179c-055b-47c2-b830-1fd2b1377147", Identity: "UG", Count: 4},
		{Name: "Vannifar, Evolved Enigma", OracleID: "e8aa0d7d-e5f6-4d66-bdc1-315483e1b256", Identity: "UG", Count: 4},
		{Name: "Scout the City", OracleID: "ecb8e283-5cdb-4e6a-bdff-546c1617363c", Identity: "G", Count: 4},
		{Name: "Formation Breaker", OracleID: "82f59ac4-bf94-4fa2-9457-f0bec8360bd9", Identity: "G", Count: 4},
		{Name: "Pawpatch Formation", OracleID: "fa99cf82-ebf1-4526-ab9c-b24eb2970f2a", Identity: "G", Count: 4},
		{Name: "Forest", Identity: "G", Count: 5, Basic: true},
		{Name: "Island", Identity: "U", Count: 5, Basic: true},
	},
}

var ta10Deck10 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-10-wub", Name: "ta10-10-wub", Archetype: "audit", Identity: "WUB", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Tranquil Cove", OracleID: "5d641bf6-0f93-4189-8dc1-ec7ea446dade", Identity: "WU", Count: 4},
		{Name: "Restless Fortress", OracleID: "8b3726f1-20b8-42ec-8f9b-b361515c3f05", Identity: "WB", Count: 4},
		{Name: "Temple of Enlightenment", OracleID: "89f43e27-790b-4ca1-8ba7-0882b31e0783", Identity: "WU", Count: 4},
		{Name: "Restless Anchorage", OracleID: "91320daf-f69c-4350-b0fc-4bb37a6904b1", Identity: "WU", Count: 4},
		{Name: "Castle Doom", OracleID: "9bd013df-ad75-4099-940b-1765c58faf26", Identity: "", Count: 2},
		{Name: "Common Crook", OracleID: "ebcbfdba-34c7-40eb-91a9-d306ff5ae8b9", Identity: "B", Count: 4},
		{Name: "Hydraulic Helper", OracleID: "503928cd-1abd-44cd-92c3-6dc19bb07f78", Identity: "U", Count: 4},
		{Name: "Splinter, Radical Rat", OracleID: "fb2cd508-f5cd-4d5b-b8e7-3cae1f39fd58", Identity: "WUB", Count: 4},
		{Name: "Guidelight Pathmaker", OracleID: "f8103865-5086-4f16-a35a-a56acdab1547", Identity: "WU", Count: 4},
		{Name: "Eclipsed Merrow", OracleID: "a3a00b62-f07e-44ef-8d97-22a3e7a06f72", Identity: "WU", Count: 4},
		{Name: "Elenda, Saint of Dusk", OracleID: "bfd614d5-4c7f-416b-9cb2-bb167c0893a0", Identity: "WB", Count: 4},
		{Name: "Petrify", OracleID: "ebec110e-aff3-48aa-abf6-309dd2ffb478", Identity: "W", Count: 4},
		{Name: "Colleen Wing, Street Samurai", OracleID: "685181dd-0124-4c76-9270-f9dd17e6a221", Identity: "W", Count: 4},
		{Name: "Homunculus Horde", OracleID: "b3c69bf4-880f-4198-a67c-87d23d9c3d41", Identity: "U", Count: 4},
		{Name: "Plains", Identity: "W", Count: 2, Basic: true},
		{Name: "Island", Identity: "U", Count: 2, Basic: true},
		{Name: "Swamp", Identity: "B", Count: 2, Basic: true},
	},
}

var ta10Deck11 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-11-ubr", Name: "ta10-11-ubr", Archetype: "audit", Identity: "UBR", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Eroded Canyon", OracleID: "852c6520-d148-4923-a312-05a9af821f24", Identity: "UR", Count: 4},
		{Name: "Romulus", OracleID: "14c4ad24-7f38-409b-8ef0-341f233982da", Identity: "UB", Count: 4},
		{Name: "Restless Reef", OracleID: "df20f85b-5f81-4ee4-8487-55d90109ac36", Identity: "UB", Count: 4},
		{Name: "Raucous Theater", OracleID: "04e5e84f-8fd4-43ab-8f9d-5b24646f7ae5", Identity: "BR", Count: 4},
		{Name: "Eclipsed Realms", OracleID: "5715ed43-395c-4877-99a7-8e28e7bf9dce", Identity: "", Count: 2},
		{Name: "Treasure Dredger", OracleID: "9a691e96-fb47-4c23-a063-3b287c51147b", Identity: "B", Count: 4},
		{Name: "Freya Crescent", OracleID: "7e3085d8-9d46-41e0-ad9d-54c44d9ef267", Identity: "R", Count: 4},
		{Name: "Captain Storm, Cosmium Raider", OracleID: "431e85e3-15e6-471b-ba71-6058394c9a96", Identity: "UR", Count: 4},
		{Name: "Rapturous Moment", OracleID: "c997afb7-82cb-4579-885e-3628cb1b51e4", Identity: "UR", Count: 4},
		{Name: "Akul the Unrepentant", OracleID: "d6b56d6d-e2f6-47f5-a9d1-cd0e17f94a0d", Identity: "BR", Count: 4},
		{Name: "Taskmaster, Mercenary Mimic", OracleID: "dcd97730-b793-4c0c-b158-625ac3656b4a", Identity: "UB", Count: 4},
		{Name: "Giant-Sized Flying Ant", OracleID: "233e3b4b-faaf-451d-8a2e-e9f5a6ced671", Identity: "U", Count: 4},
		{Name: "Fugitive Droid", OracleID: "c04d4fd4-e5aa-431d-824b-8bc94245f103", Identity: "U", Count: 4},
		{Name: "Heartless Act", OracleID: "3641d572-8335-4804-88ad-edf4dc67a8e4", Identity: "B", Count: 4},
		{Name: "Island", Identity: "U", Count: 2, Basic: true},
		{Name: "Swamp", Identity: "B", Count: 2, Basic: true},
		{Name: "Mountain", Identity: "R", Count: 2, Basic: true},
	},
}

var ta10Deck12 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-12-brg", Name: "ta10-12-brg", Archetype: "audit", Identity: "BRG", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Underground Mortuary", OracleID: "840119bf-e60f-4ff7-9c9b-d420d09df545", Identity: "BG", Count: 4},
		{Name: "Haunted Ridge", OracleID: "e2a37967-4212-4553-9f77-bcb613405807", Identity: "BR", Count: 4},
		{Name: "Overgrown Tomb", OracleID: "975ec9a3-6f20-4177-8211-82526e092538", Identity: "BG", Count: 4},
		{Name: "Mirkwood", OracleID: "cd49aa99-bf84-4edd-aecc-6dae78b73412", Identity: "BG", Count: 4},
		{Name: "Muraganda Raceway", OracleID: "b5fa5651-d714-44d6-867b-be0e3224b7ed", Identity: "", Count: 2},
		{Name: "Bolg's Company", OracleID: "fa602f8f-1d80-4f6d-8b8f-d1a1f36037bd", Identity: "BR", Count: 4},
		{Name: "Great Train Heist", OracleID: "afe2f7a4-9440-4d93-801f-a18b627efb21", Identity: "R", Count: 4},
		{Name: "Agatha of the Vile Cauldron", OracleID: "f398d222-f8e7-4983-9a77-267adef7f551", Identity: "RG", Count: 4},
		{Name: "Ruby, Daring Tracker", OracleID: "5d1b0eee-3a7a-4f22-a40d-7658a368962a", Identity: "RG", Count: 4},
		{Name: "Tannuk, Memorial Ensign", OracleID: "76cb1912-3791-44b8-b594-b92dab21bafc", Identity: "RG", Count: 4},
		{Name: "Hapatra, the Desert Fang", OracleID: "6894345f-52a6-46e4-b278-0783087daee1", Identity: "BG", Count: 4},
		{Name: "Too Evil to Stay Dead", OracleID: "e50fecff-8872-42f5-8882-41ad13d9d1ae", Identity: "B", Count: 4},
		{Name: "Hive Mind Coprocessor", OracleID: "8e6ae6ed-065c-47bd-a3c6-69b2608e7ddc", Identity: "B", Count: 4},
		{Name: "Tidings of War", OracleID: "5753f4d6-08d0-4e12-85c5-875ee6441626", Identity: "R", Count: 4},
		{Name: "Swamp", Identity: "B", Count: 2, Basic: true},
		{Name: "Mountain", Identity: "R", Count: 2, Basic: true},
		{Name: "Forest", Identity: "G", Count: 2, Basic: true},
	},
}

var ta10Deck13 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-13-rgw", Name: "ta10-13-rgw", Archetype: "audit", Identity: "WRG", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Hushwood Verge", OracleID: "cce328b9-6100-417e-9ddf-808bbe3e3bc5", Identity: "WG", Count: 4},
		{Name: "Selesnya Guildgate", OracleID: "75b235d3-595a-4859-be45-9559d8445db5", Identity: "WG", Count: 4},
		{Name: "Vigorbloom Annex", OracleID: "fcb35d42-bcd2-427c-9640-ff3602b79912", Identity: "WG", Count: 4},
		{Name: "Konstrari Annex", OracleID: "31ea4f3f-392a-4319-a95b-eb28790a80e6", Identity: "RG", Count: 4},
		{Name: "Branch of Vitu-Ghazi", OracleID: "7a30316b-dcd5-4a4b-b959-eecde7ca92e7", Identity: "", Count: 2},
		{Name: "Ant-Man's Army", OracleID: "34c0f75d-10a9-428d-b202-3defb3949090", Identity: "G", Count: 4},
		{Name: "The Mind Stone", OracleID: "b175e826-09e8-4fae-9f2e-b902f95b282d", Identity: "W", Count: 4},
		{Name: "Samut, the Driving Force", OracleID: "ee89c719-5ae8-4316-bfd0-cfe3684b5859", Identity: "WRG", Count: 4},
		{Name: "Caparocti Sunborn", OracleID: "7f87a770-af47-4345-8dc1-0a1e8bae75c5", Identity: "WR", Count: 4},
		{Name: "Brigid's Command", OracleID: "6487fc1b-5c83-4d09-94d3-175725bcb922", Identity: "WG", Count: 4},
		{Name: "Congregation Gryff", OracleID: "376cbc85-2941-4d97-b031-bffff86550e7", Identity: "WG", Count: 4},
		{Name: "Maelstrom Artisan", OracleID: "03931270-504a-4b0b-af3f-918bf124ea07", Identity: "R", Count: 4},
		{Name: "Imodane, the Pyrohammer", OracleID: "d70d4686-2c35-4149-aed1-7e3b9e022702", Identity: "R", Count: 4},
		{Name: "Tanglespan Lookout", OracleID: "d6a767c2-8bc8-4686-899a-0ba3a525977a", Identity: "G", Count: 4},
		{Name: "Mountain", Identity: "R", Count: 2, Basic: true},
		{Name: "Forest", Identity: "G", Count: 2, Basic: true},
		{Name: "Plains", Identity: "W", Count: 2, Basic: true},
	},
}

var ta10Deck14 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-14-gwu", Name: "ta10-14-gwu", Archetype: "audit", Identity: "WUG", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Mutant Town", OracleID: "f6059731-2e10-4f72-a214-b257f1677e9e", Identity: "UG", Count: 4},
		{Name: "Tranquil Cove", OracleID: "5d641bf6-0f93-4189-8dc1-ec7ea446dade", Identity: "WU", Count: 4},
		{Name: "Gathering Place", OracleID: "36b58705-c5a5-4547-8d8b-a7c35e1f69ae", Identity: "WG", Count: 4},
		{Name: "Restless Vinestalk", OracleID: "0935faa2-fb90-48db-8a92-906ba0f374c7", Identity: "UG", Count: 4},
		{Name: "Amonkhet Raceway", OracleID: "fe174586-d36b-40f6-babd-1f98e76eec22", Identity: "", Count: 2},
		{Name: "Gold Rush", OracleID: "45687a24-e8cb-4864-8721-410eb8320aab", Identity: "G", Count: 4},
		{Name: "Goobbue Gardener", OracleID: "b5c64331-2ba5-43ad-b77c-979875cc39e3", Identity: "G", Count: 4},
		{Name: "Wistfulness", OracleID: "e5e8fce4-c97a-4ae4-9583-003c565e3bd6", Identity: "UG", Count: 4},
		{Name: "Caradora, Heart of Alacria", OracleID: "a9d60d80-bcef-45e0-8ded-d70bd3c2780f", Identity: "WG", Count: 4},
		{Name: "Phlox, Unorthodox Doctor", OracleID: "b04cb333-ca7a-464f-a084-03cf8f468baf", Identity: "WG", Count: 4},
		{Name: "Applied Geometry", OracleID: "88fc179c-055b-47c2-b830-1fd2b1377147", Identity: "UG", Count: 4},
		{Name: "Hulking Raptor", OracleID: "9f2e7533-cfc1-4dd8-a9b8-09cdc712ef2f", Identity: "G", Count: 4},
		{Name: "Slavering Branchsnapper", OracleID: "29326487-6d95-40a8-9bcc-f94ada4e27c3", Identity: "G", Count: 4},
		{Name: "Bovine Intervention", OracleID: "7402d98f-6d58-4ff2-a0db-9eec4417a75f", Identity: "W", Count: 4},
		{Name: "Forest", Identity: "G", Count: 2, Basic: true},
		{Name: "Plains", Identity: "W", Count: 2, Basic: true},
		{Name: "Island", Identity: "U", Count: 2, Basic: true},
	},
}

var ta10Deck15 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-15-wbg", Name: "ta10-15-wbg", Archetype: "audit", Identity: "WBG", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Godless Shrine", OracleID: "73864fcc-1bde-4bc0-831e-2b93e546e417", Identity: "WB", Count: 4},
		{Name: "Restless Prairie", OracleID: "c071257a-63e7-48d0-a677-0b396a09b624", Identity: "WG", Count: 4},
		{Name: "Subterranean Cavern", OracleID: "d49a7525-eca5-48e1-b94b-d618a706fd02", Identity: "BG", Count: 4},
		{Name: "Shattered Sanctum", OracleID: "c854ecb0-cc60-4c48-a9aa-7f2348a7a8c6", Identity: "WB", Count: 4},
		{Name: "Promising Vein", OracleID: "861eb7d7-7616-4620-a4fd-4b8c3bf00dd1", Identity: "", Count: 2},
		{Name: "Rootrider Faun", OracleID: "87bedc9b-b4d2-41b6-b9f1-e1aeb8e75ec3", Identity: "G", Count: 4},
		{Name: "Common Crook", OracleID: "ebcbfdba-34c7-40eb-91a9-d306ff5ae8b9", Identity: "B", Count: 4},
		{Name: "Silverquill Charm", OracleID: "d985b12e-2731-4ccf-9f51-90218b20b42a", Identity: "WB", Count: 4},
		{Name: "Ygra, Eater of All", OracleID: "62511d43-8eaf-405a-9c81-7bd593d3a01e", Identity: "BG", Count: 4},
		{Name: "Brigid's Command", OracleID: "6487fc1b-5c83-4d09-94d3-175725bcb922", Identity: "WG", Count: 4},
		{Name: "Byrke, Long Ear of the Law", OracleID: "e9c6e4e6-0c3f-4048-93e6-161a1221ea36", Identity: "WG", Count: 4},
		{Name: "Thoughtweft Imbuer", OracleID: "9dee8c0b-71e0-4a94-b411-78b29b599847", Identity: "W", Count: 4},
		{Name: "Anti-Venom, Horrifying Healer", OracleID: "3c7bafe9-80cd-48d0-bcae-e7910c9fb83b", Identity: "W", Count: 4},
		{Name: "Danitha, Spear of Agony", OracleID: "4b5c7f11-75f2-4bad-86cd-f0232861f569", Identity: "B", Count: 4},
		{Name: "Plains", Identity: "W", Count: 2, Basic: true},
		{Name: "Swamp", Identity: "B", Count: 2, Basic: true},
		{Name: "Forest", Identity: "G", Count: 2, Basic: true},
	},
}

var ta10Deck16 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-16-urw", Name: "ta10-16-urw", Archetype: "audit", Identity: "WUR", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Peculiar Lighthouse", OracleID: "d55f7e20-11c6-44e2-8a21-dca67d3dbc68", Identity: "UR", Count: 4},
		{Name: "Avengers Hangar", OracleID: "10fc2009-4212-47c6-8a97-ab0f45c1f91b", Identity: "WU", Count: 4},
		{Name: "Azorius Guildgate", OracleID: "ad1712d8-809f-410c-8b91-ffe6fb8a69a1", Identity: "WU", Count: 4},
		{Name: "North Pole Gates", OracleID: "3fcd1432-66d0-40e1-85ef-b57a6fa94b7c", Identity: "WU", Count: 4},
		{Name: "Scene of the Crime", OracleID: "ba11a517-1dbd-4797-9f5e-46ce0f6c77c0", Identity: "", Count: 2},
		{Name: "The Mind Stone", OracleID: "b175e826-09e8-4fae-9f2e-b902f95b282d", Identity: "W", Count: 4},
		{Name: "Sarkhan, Dragon Ascendant", OracleID: "71cb48e2-2328-471c-a04a-7b6461f378f4", Identity: "R", Count: 4},
		{Name: "Constable Odo", OracleID: "74b58f31-7634-4b51-a900-6fbfccfb3cd2", Identity: "WU", Count: 4},
		{Name: "Katara, Water Tribe's Hope", OracleID: "234fb291-0b62-4092-9071-81311c71bd53", Identity: "WU", Count: 4},
		{Name: "Kirk, Commanding Officer", OracleID: "e85ad29a-ebd6-4f81-af99-556deaedbfe0", Identity: "WR", Count: 4},
		{Name: "Enigma Drake", OracleID: "62007675-8a0d-4211-83b2-0daf3641dedc", Identity: "UR", Count: 4},
		{Name: "Data, New Life", OracleID: "010630c6-5d7b-43e0-90a9-3e3cef9a4e6b", Identity: "U", Count: 4},
		{Name: "Ms. Marvel, Kamala Khan", OracleID: "ebedff30-ae43-4861-aab2-afe1fc88337e", Identity: "U", Count: 4},
		{Name: "Hawkeye's Bow", OracleID: "83798eb8-b14f-4620-bce2-1a6804a24dc7", Identity: "R", Count: 4},
		{Name: "Island", Identity: "U", Count: 2, Basic: true},
		{Name: "Mountain", Identity: "R", Count: 2, Basic: true},
		{Name: "Plains", Identity: "W", Count: 2, Basic: true},
	},
}

var ta10Deck17 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-17-bgu", Name: "ta10-17-bgu", Archetype: "audit", Identity: "UBG", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Shipwreck Marsh", OracleID: "5f42b67f-87fd-4f98-a0e8-0c8313f4bbc8", Identity: "UB", Count: 4},
		{Name: "Gloomlake Verge", OracleID: "d71bda4c-3dee-4398-8fd0-f77d8743b887", Identity: "UB", Count: 4},
		{Name: "Pym Technologies", OracleID: "5a8977fc-0732-4807-b876-01819aedd70b", Identity: "UG", Count: 4},
		{Name: "Titan's Grave", OracleID: "595f0eb5-f521-4174-9c48-b89e85ea907c", Identity: "BG", Count: 4},
		{Name: "Great Hall of the Biblioplex", OracleID: "a8c70dab-1e27-4a9c-bd2d-910d5720d02d", Identity: "", Count: 2},
		{Name: "Cargo Ship", OracleID: "93e336e3-2be7-4581-8ab3-9bea422d81c3", Identity: "U", Count: 4},
		{Name: "Patient Naturalist", OracleID: "ba7c1062-f777-4ba9-84df-ec340a9ec514", Identity: "G", Count: 4},
		{Name: "Clement, the Worrywort", OracleID: "57ce5ebd-cfac-4bb9-b010-04d0c285be27", Identity: "UG", Count: 4},
		{Name: "Glacierwood Siege", OracleID: "295a831c-490e-42ba-afc1-dab3524a4f0c", Identity: "UG", Count: 4},
		{Name: "Titania, Rugged Rumbler", OracleID: "e380e37d-926b-4a4b-a275-7844bf4956d5", Identity: "BG", Count: 4},
		{Name: "The Lion-Turtle", OracleID: "fff728a1-56f5-4e97-91e2-19aba5772909", Identity: "UG", Count: 4},
		{Name: "Conceited Witch", OracleID: "1c751201-24ba-4e5c-bf44-71c3e4693a92", Identity: "B", Count: 4},
		{Name: "Hundred-Battle Veteran", OracleID: "9ed6aa5b-4369-42f7-9853-aae1ac9b17e2", Identity: "B", Count: 4},
		{Name: "Galewind Moose", OracleID: "b0747a4f-d041-4750-aef5-a5d101696f65", Identity: "G", Count: 4},
		{Name: "Swamp", Identity: "B", Count: 2, Basic: true},
		{Name: "Forest", Identity: "G", Count: 2, Basic: true},
		{Name: "Island", Identity: "U", Count: 2, Basic: true},
	},
}

var ta10Deck18 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-18-rwb", Name: "ta10-18-rwb", Archetype: "audit", Identity: "WBR", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "Boiling Rock Prison", OracleID: "6caabc45-4644-4941-a2f3-f04ee7b50a89", Identity: "BR", Count: 4},
		{Name: "Sundown Pass", OracleID: "5ad0b405-cca4-475e-985c-4d7e3599d87e", Identity: "WR", Count: 4},
		{Name: "Raucous Theater", OracleID: "04e5e84f-8fd4-43ab-8f9d-5b24646f7ae5", Identity: "BR", Count: 4},
		{Name: "Qo'noS", OracleID: "cab718af-8e6f-4766-856e-3a61ba98f94d", Identity: "BR", Count: 4},
		{Name: "Subspace Anomaly", OracleID: "1a28a83a-de27-4aaa-b35f-1e7075fc1e43", Identity: "W", Count: 2},
		{Name: "Fake Your Own Death", OracleID: "ad01df89-29fe-44c7-a133-91425f8ff09c", Identity: "B", Count: 4},
		{Name: "Bolg's Company", OracleID: "fa602f8f-1d80-4f6d-8b8f-d1a1f36037bd", Identity: "BR", Count: 4},
		{Name: "Rune-Brand Juggler", OracleID: "8c105948-4b8f-4615-b66a-2bbdb3f3d6dd", Identity: "BR", Count: 4},
		{Name: "Zhao, Ruthless Admiral", OracleID: "d6b0198a-c1f2-4142-b5e2-8205adf14d0a", Identity: "BR", Count: 4},
		{Name: "Ayli, Eternal Pilgrim", OracleID: "e6a35729-edee-4a8c-9aa1-041114d66c69", Identity: "WB", Count: 4},
		{Name: "Ragost, Deft Gastronaut", OracleID: "76f5445a-5193-4794-8593-b44f961334b6", Identity: "WR", Count: 4},
		{Name: "Goblin Maskmaker", OracleID: "ff4b9723-d5f1-40d2-aa35-fa3d2a6f4b5c", Identity: "R", Count: 4},
		{Name: "How to Start a Riot", OracleID: "268d0056-0d3e-438a-ab17-625a6f5ec68a", Identity: "R", Count: 4},
		{Name: "Nettle Guard", OracleID: "9ac2dcb6-dacc-4fcb-b820-9fc6744ec503", Identity: "W", Count: 4},
		{Name: "Mountain", Identity: "R", Count: 2, Basic: true},
		{Name: "Plains", Identity: "W", Count: 2, Basic: true},
		{Name: "Swamp", Identity: "B", Count: 2, Basic: true},
	},
}

var ta10Deck19 = decks.Deck{
	Format: game.FormatStandard, ID: "ta10-19-gur", Name: "ta10-19-gur", Archetype: "audit", Identity: "URG", Summary: "tapaudit10 Standard audit deck.",
	Mainboard: []decks.Card{
		{Name: "TCRI Building", OracleID: "4139f40a-873b-4842-96a2-b7875de1c20a", Identity: "UR", Count: 4},
		{Name: "Thornspire Verge", OracleID: "e861bc08-4f0b-4d22-9b85-9d20227fd5b4", Identity: "RG", Count: 4},
		{Name: "Elvenking's Halls", OracleID: "a91e0154-14a9-4681-8236-04db231592a4", Identity: "UG", Count: 4},
		{Name: "Gruul Guildgate", OracleID: "d38476e9-2e47-4c0c-8129-483c0bd09ec0", Identity: "RG", Count: 4},
		{Name: "Echoing Deeps", OracleID: "2ef88214-f46d-473e-a55b-795a647e2f03", Identity: "", Count: 2},
		{Name: "Lys Alana Dignitary", OracleID: "ce7582a2-e014-41fb-8753-00d29cffc81a", Identity: "G", Count: 4},
		{Name: "Temporal Conqueror", OracleID: "306002e6-d68d-47ad-879b-e6060efebeff", Identity: "G", Count: 4},
		{Name: "The Traveler", OracleID: "b61718eb-dc6a-4199-b7c7-42eccf4158e8", Identity: "UG", Count: 4},
		{Name: "Ignis Scientia", OracleID: "23320d55-80cb-4da3-a53c-8c75abdc8c8f", Identity: "UG", Count: 4},
		{Name: "Slithering Cryptid", OracleID: "f570bac8-9987-4963-af02-476d18abc847", Identity: "UG", Count: 4},
		{Name: "Alien Invasion", OracleID: "7c854a07-e031-458e-a335-9c31865020b8", Identity: "RG", Count: 4},
		{Name: "Unlucky Cabbage Merchant", OracleID: "d8f7d4c8-bc50-4bcf-b930-797dcb3c2a21", Identity: "G", Count: 4},
		{Name: "Icecave Crasher", OracleID: "b9650a0e-5795-42ff-84c6-6040e5cf4c90", Identity: "G", Count: 4},
		{Name: "Diversion Unit", OracleID: "4d739edc-4e02-4b35-a2a0-e9685c6e2889", Identity: "U", Count: 4},
		{Name: "Forest", Identity: "G", Count: 2, Basic: true},
		{Name: "Island", Identity: "U", Count: 2, Basic: true},
		{Name: "Mountain", Identity: "R", Count: 2, Basic: true},
	},
}
