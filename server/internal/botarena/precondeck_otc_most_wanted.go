package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Most Wanted (otc-most-wanted) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Outlaws of Thunder Junction Commander
// (otc) cards in the dump. Outlaws and Treasure: Olivia turns every hit into gold and spends it on more crime.

var preconOtcMostWanted = decks.Deck{
	ID:        "otc-most-wanted",
	Name:      "Most Wanted",
	Archetype: "treasure",
	Identity:  "WBR",
	Summary:   "Outlaws and Treasure: Olivia turns every hit into gold and spends it on more crime.",
	Commander: decks.Card{Name: "Olivia, Opulent Outlaw", OracleID: "4e5e0b22-ee5a-4c19-be95-2f9bd50641bc", Identity: "WBR"},
	Mainboard: []decks.Card{
		// set
		{Name: "Vihaan, Goldwaker", OracleID: "0613a0d8-f6bc-41ca-8070-b2506f756fc8", Identity: "WBR"},
		{Name: "Graywater's Fixer", OracleID: "93438939-3909-4e59-bfe4-760ec73eb57d", Identity: "BR"},
		{Name: "Mari, the Killing Quill", OracleID: "5f1fdc23-9af0-41a1-aeba-7288f9642734", Identity: "B"},
		{Name: "Orochi Soul-Reaver", OracleID: "6d9ab641-ba99-4b27-a84e-8c2ae57a2fc1", Identity: "B"},
		{Name: "Back in Town", OracleID: "ce723db6-2a80-42a5-a176-cd322b4e1e27", Identity: "B"},
		{Name: "Angelic Sell-Sword", OracleID: "60c77b18-c111-4e16-ad19-2ef32582cd9e", Identity: "W"},
		{Name: "Discreet Retreat", OracleID: "0158634a-08a3-4eb8-8216-bf85161fd168", Identity: "B"},
		{Name: "Dead Before Sunrise", OracleID: "949a02ad-7530-4b2b-a1e3-0c70324e23d6", Identity: "R"},
		{Name: "Misfortune Teller", OracleID: "bd1ccc6f-d281-413e-889e-1e022c3f2a99", Identity: "B"},
		{Name: "Charred Graverobber", OracleID: "960cff3b-678c-404e-a643-ac5e91e6b50c", Identity: "B"},
		{Name: "Nighthawk Scavenger", OracleID: "379ed4ec-8f2e-448b-9ed2-a3181e2f877e", Identity: "B"},
		{Name: "Nashi, Moon Sage's Scion", OracleID: "d04b6c2c-50fc-464d-9991-230efec70d2b", Identity: "B"},
		{Name: "Glittering Stockpile", OracleID: "feaf9dcb-d845-4cf9-b35d-cd58175162e7", Identity: "R"},
		{Name: "Angrath's Marauders", OracleID: "2d4976d4-649c-4d42-ac5a-ada4b46a480c", Identity: "R"},
		{Name: "Dire Fleet Daredevil", OracleID: "7a3e50a5-c163-4c41-b62d-d52c233c55b7", Identity: "R"},
		{Name: "Captivating Crew", OracleID: "1049bc06-83de-4ed6-ae38-f259e5038a95", Identity: "R"},
		{Name: "Dire Fleet Ravager", OracleID: "b83080af-9616-4dc3-bc47-6ef84b9ccc1b", Identity: "B"},
		{Name: "Predators' Hour", OracleID: "4d504d5f-02a4-4104-89b7-88884483f53a", Identity: "B"},
		{Name: "Kamber, the Plunderer", OracleID: "0b620775-70a5-4423-8453-e403a5b79554", Identity: "B"},
		{Name: "We Ride at Dawn", OracleID: "5675ac63-b69b-41b9-a7ed-4085a4e431b2", Identity: "W"},
		{Name: "Marshland Bloodcaster", OracleID: "5ecf35b1-0bfd-4c60-a791-5a3b918dd630", Identity: "B"},
		{Name: "Cataclysmic Prospecting", OracleID: "76dc9452-4e81-4152-bb4d-cdec6db767ed", Identity: "R"},
		{Name: "Laurine, the Diversion", OracleID: "f2f8847d-17a8-4c26-8a7a-1bb6c02f2b39", Identity: "R"},
		{Name: "Tenured Inkcaster", OracleID: "780536da-2923-48e7-916a-61c701382d28", Identity: "B"},
		{Name: "Aetherborn Marauder", OracleID: "ff6427f6-d2b1-4e33-984d-c06bd15d7c2c", Identity: "B"},
		{Name: "Dream-Thief's Bandana", OracleID: "3c958b5f-680b-45fc-8c3d-27b23677436e", Identity: ""},
		{Name: "Bladegriff Prototype", OracleID: "9fff90b6-98ef-4f78-b08d-7e46dfc03403", Identity: ""},
		{Name: "Thrilling Discovery", OracleID: "c5f5a234-c751-4976-a3e1-fbd52b3255c9", Identity: "WR"},
		{Name: "Baleful Mastery", OracleID: "adfcdadd-ddda-477b-8e72-0cae2430fb63", Identity: "B"},
		{Name: "Arcane Bombardment", OracleID: "1e36a42f-58e2-49bc-8c14-7f75e1d8ef98", Identity: "R"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Thought Vessel", OracleID: "9965d9c5-2ebf-4a6c-930e-55c5890979be", Identity: ""},
		{Name: "Talisman of Indulgence", OracleID: "1d9aeaaa-66f6-41cb-9bac-162d6fd8662c", Identity: "BR"},
		{Name: "Black Market Connections", OracleID: "d2664f28-49e1-46f8-a863-b217e961a57c", Identity: "B"},
		{Name: "Wayfarer's Bauble", OracleID: "31f15274-301b-47c5-ba19-0ced04520878", Identity: ""},
		{Name: "Deadly Dispute", OracleID: "457af74a-02b3-4659-846d-63e482667f34", Identity: "B"},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},

		// removal
		{Name: "Swords to Plowshares", OracleID: "b1544f21-7e98-461b-aed5-e748b0168c52", Identity: "W"},
		{Name: "Path to Exile", OracleID: "d683d985-9888-4d21-8b5f-69e69ce4a03b", Identity: "W"},
		{Name: "Abrade", OracleID: "f9db72dc-9a5b-48a4-a86e-7464d9a2166a", Identity: "R"},
		{Name: "Anguished Unmaking", OracleID: "ad09b3c3-c8e7-481c-8c45-e7f234935117", Identity: "WB"},
		{Name: "Stroke of Midnight", OracleID: "9a107e48-3d50-4941-95b1-10f2b29a4245", Identity: "W"},
		{Name: "Terminate", OracleID: "6257c2fd-005f-41e3-8a72-af76df1eb134", Identity: "BR"},

		// wipe
		{Name: "Blasphemous Act", OracleID: "7a2484a9-04fd-41a0-8224-610c1c07ed10", Identity: "R"},

		// theme
		{Name: "Professional Face-Breaker", OracleID: "04152e7a-969c-4858-841b-0a569a9fc1bf", Identity: "R"},
		{Name: "Pitiless Plunderer", OracleID: "a784481f-eccb-4112-bb38-04a659319660", Identity: "B"},
		{Name: "Zulaport Cutthroat", OracleID: "76b003e0-15af-4f22-bdf2-1ade5430964a", Identity: "B"},
		{Name: "Goldspan Dragon", OracleID: "716b3ea2-45b7-4a8f-af72-de7f4e510eff", Identity: "R"},
		{Name: "Morbid Opportunist", OracleID: "322f44f0-e6da-4ee0-b474-e7d5e9a461c5", Identity: "B"},
		{Name: "Hellkite Tyrant", OracleID: "d9b066ff-9519-415c-ae17-bfea703c9889", Identity: "R"},
		{Name: "Tataru Taru", OracleID: "70dd5013-f18f-4501-882f-70590c424e20", Identity: "W"},
		{Name: "Rain of Riches", OracleID: "ef1e2d3d-e977-4729-9430-eba6242e5dfe", Identity: "R"},
		{Name: "Monologue Tax", OracleID: "ace8e88e-ca6a-4bdf-8c6d-1b914fc00259", Identity: "W"},
		{Name: "Alchemist's Talent", OracleID: "5a2dfff5-9dba-42f5-bcca-918c16f23807", Identity: "R"},
		{Name: "Vraska, Betrayal's Sting", OracleID: "05d09c55-f551-4cb4-a8d2-4811dccc848d", Identity: "B"},
		{Name: "Kellogg, Dangerous Mind", OracleID: "904b2603-00c3-44d2-a43c-c25439dd8038", Identity: "BR"},
		{Name: "Atsushi, the Blazing Sky", OracleID: "535f405d-94df-4f45-aedc-b331103720b7", Identity: "R"},
		{Name: "Currency Converter", OracleID: "981298e6-ddee-49c0-9377-f47f019b4138", Identity: ""},
		{Name: "Drana, Liberator of Malakir", OracleID: "89b24b5f-d837-4274-8877-8ff7dc2708ba", Identity: "B"},
		{Name: "Bloodforged Battle-Axe", OracleID: "81a7f559-5edd-47ec-91f7-51e5ee998ed0", Identity: ""},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Sunhome, Fortress of the Legion", OracleID: "a9f8344c-1705-4254-81d6-aa05e0c69c29", Identity: "WR"},
		{Name: "Cactus Preserve", OracleID: "8da29533-f389-4bc2-ab9b-b469f893a362", Identity: ""},
		{Name: "Shefet Dunes", OracleID: "8305715e-f711-47d6-8efe-d0efe4ced418", Identity: "W"},
		{Name: "Dunes of the Dead", OracleID: "c761f71c-785c-4533-a2b7-2da3667688b8", Identity: ""},
		{Name: "Clifftop Retreat", OracleID: "d7faa3c8-46cf-46b2-bfa4-89000307cf18", Identity: "WR"},
		{Name: "Dragonskull Summit", OracleID: "63398c02-6fb1-481d-9d9f-81063532fbc0", Identity: "BR"},
		{Name: "Isolated Chapel", OracleID: "7e5d9efe-48a9-434b-bb09-056e0e09cc9a", Identity: "WB"},
		{Name: "Smoldering Marsh", OracleID: "390f1b56-264e-4336-83be-dc1fe79bfdcf", Identity: "BR"},
		{Name: "Luxury Suite", OracleID: "819e1765-8325-4e6f-89c1-63ea86de369f", Identity: "BR"},
		{Name: "Spectator Seating", OracleID: "cf6d10ed-85c3-48f2-8ba0-2960e03b408b", Identity: "WR"},
		{Name: "Vault of Champions", OracleID: "ebc5ac83-08d4-4d6b-b840-0c4ba71a38ab", Identity: "WB"},

		// basics
		{Name: "Plains", Count: 4, Basic: true},
		{Name: "Swamp", Count: 11, Basic: true},
		{Name: "Mountain", Count: 9, Basic: true},
	},
}
