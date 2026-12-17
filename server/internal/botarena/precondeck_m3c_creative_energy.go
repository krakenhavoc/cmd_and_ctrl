package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Creative Energy (m3c-creative-energy) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Modern Horizons 3 Commander
// (m3c) cards in the dump. Energy and blink: Satya copies a creature each combat and energy pays for more.

var preconM3cCreativeEnergy = decks.Deck{
	ID:        "m3c-creative-energy",
	Name:      "Creative Energy",
	Archetype: "energy",
	Identity:  "WUR",
	Summary:   "Energy and blink: Satya copies a creature each combat and energy pays for more.",
	Commander: decks.Card{Name: "Satya, Aetherflux Genius", OracleID: "ce8af7dd-49df-4419-9776-4157efc60b0f", Identity: "WUR"},
	Mainboard: []decks.Card{
		// set
		{Name: "Sphinx of the Revelation", OracleID: "9b8f6c6a-49a1-4061-a2c4-5be612e138fa", Identity: "WU"},
		{Name: "Aether Refinery", OracleID: "9e9cde32-0568-44bc-a00a-9709f15c1350", Identity: "R"},
		{Name: "Hourglass of the Lost", OracleID: "bf89bd6d-aa6c-4fd8-9278-151529ab0e62", Identity: "W"},
		{Name: "Salvation Colossus", OracleID: "8b5c6754-36bd-44ac-b0c0-5a3cd2d9f2c3", Identity: "W"},
		{Name: "Razorfield Ripper", OracleID: "ef842299-8a31-4793-9142-2bcd7a8b2fab", Identity: "W"},
		{Name: "Blaster Hulk", OracleID: "4b8ca7fd-3c8e-44fe-ab0a-0ddc2f2b047c", Identity: "R"},
		{Name: "Aurora Shifter", OracleID: "d499e473-aed8-4c8b-8cf0-a43bcc5f40cf", Identity: "U"},
		{Name: "Localized Destruction", OracleID: "810e1371-e028-47e7-b97e-a627a35932e0", Identity: "W"},
		{Name: "Aetherstorm Roc", OracleID: "06f09e5a-5cfb-437f-9dd1-1682d71f4e7f", Identity: "W"},
		{Name: "Aethergeode Miner", OracleID: "92045f6c-9ec2-4bf0-826c-e21ef253011c", Identity: "W"},
		{Name: "Overclocked Electromancer", OracleID: "8e576de0-0846-4665-a07c-83fe483ac196", Identity: "R"},
		{Name: "Filigree Racer", OracleID: "5d93b4a9-0d51-45bd-a0e7-90737d019822", Identity: "R"},
		{Name: "Conversion Apparatus", OracleID: "931d3dcb-4bbb-4f1a-95e2-7e315faf4158", Identity: ""},
		{Name: "Stone Idol Generator", OracleID: "411c3636-a5b3-42fa-8020-ceacf581a4f3", Identity: ""},
		{Name: "Aethersphere Harvester", OracleID: "7b3e74ad-0179-480b-871c-9e3bc30a43ff", Identity: ""},
		{Name: "Cayth, Famed Mechanist", OracleID: "d18a014e-16a0-4641-9546-ff3729437eed", Identity: "WUR"},
		{Name: "Mystic Forge", OracleID: "994bc16d-fdc6-475c-96df-beeb4d5aa03e", Identity: ""},
		{Name: "Eldrazi Monument", OracleID: "c7ee1b21-d02e-49ef-95d6-d6dbf2f886ae", Identity: ""},
		{Name: "Dreamstone Hedron", OracleID: "0e2575be-c596-4c8c-bf07-7941ca065721", Identity: ""},
		{Name: "Oblivion Stone", OracleID: "2fd61c9f-44d2-48d7-a271-8e4208407cca", Identity: ""},
		{Name: "Evacuation", OracleID: "fdd94383-b573-439a-8e1c-925af887c5a6", Identity: "U"},
		{Name: "Eldrazi Displacer", OracleID: "9b1f552a-bddc-4fcb-ac67-b4a65b2f48ba", Identity: "W"},
		{Name: "Hideous Taskmaster", OracleID: "8f48c43e-fa70-4c4f-bb88-be0526303453", Identity: "R"},
		{Name: "Benthic Anomaly", OracleID: "c12e2563-4ad4-4637-b9ae-72f23cca31d8", Identity: "U"},
		{Name: "Tempt with Mayhem", OracleID: "cbf64c58-664f-431f-987e-08ae70d23f2b", Identity: "R"},
		{Name: "Copy Land", OracleID: "caa208bd-92e9-40ec-95c0-86e89d4facbb", Identity: "U"},
		{Name: "Sawhorn Nemesis", OracleID: "2f9107c5-991a-4c20-9b77-2e2fb4b9dc53", Identity: "R"},
		{Name: "Pyrogoyf", OracleID: "7fd7457a-388d-4cca-a7cf-86b4ea922037", Identity: "R"},
		{Name: "Deepfathom Skulker", OracleID: "a09a4556-8913-495c-8768-e05413c48f0b", Identity: "U"},
		{Name: "Drowner of Hope", OracleID: "2b3f2e85-5ea4-44d6-86e8-e8ce6d4f98c0", Identity: "U"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Thought Vessel", OracleID: "9965d9c5-2ebf-4a6c-930e-55c5890979be", Identity: ""},
		{Name: "Talisman of Creativity", OracleID: "14d2979d-5728-42d7-a027-0eb1f754655d", Identity: "UR"},
		{Name: "Wayfarer's Bauble", OracleID: "31f15274-301b-47c5-ba19-0ced04520878", Identity: ""},
		{Name: "Talisman of Progress", OracleID: "00e35322-1a9a-41e3-9ce1-359c8eaa3bc7", Identity: "WU"},
		{Name: "Talisman of Conviction", OracleID: "6c326439-5620-4ec6-a56a-fe9c3d5d2a46", Identity: "WR"},
		{Name: "Izzet Signet", OracleID: "2fda4fe7-8b0c-489c-a000-6d358e614e34", Identity: "UR"},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Arcane Denial", OracleID: "ab1cc360-b9de-48d9-9983-4dfe4a7d2a37", Identity: "U"},
		{Name: "Brainstorm", OracleID: "36cd2364-d113-47d1-b2c4-b088d9eb88dd", Identity: "U"},
		{Name: "Frantic Search", OracleID: "16e015b2-f8a3-4b1a-80be-58a8f5fb5e8c", Identity: "U"},
		{Name: "Ponder", OracleID: "02090581-61aa-4348-ad57-451be8ee91c2", Identity: "U"},
		{Name: "Thrill of Possibility", OracleID: "1cb0610b-a731-42c2-b93f-0a29f63cebf4", Identity: "R"},

		// removal
		{Name: "Swords to Plowshares", OracleID: "b1544f21-7e98-461b-aed5-e748b0168c52", Identity: "W"},
		{Name: "Path to Exile", OracleID: "d683d985-9888-4d21-8b5f-69e69ce4a03b", Identity: "W"},
		{Name: "Abrade", OracleID: "f9db72dc-9a5b-48a4-a86e-7464d9a2166a", Identity: "R"},
		{Name: "Pongify", OracleID: "05849bd6-8f38-4031-be2b-e2aa03beb8cc", Identity: "U"},
		{Name: "Stroke of Midnight", OracleID: "9a107e48-3d50-4941-95b1-10f2b29a4245", Identity: "W"},
		{Name: "Reality Shift", OracleID: "70dc830e-d05b-4fc7-88dd-879e140b3fbf", Identity: "U"},
		{Name: "Walking Ballista", OracleID: "4b515bb0-f275-4400-8032-3173b799ab40", Identity: ""},
		{Name: "Grapeshot", OracleID: "ebd2d760-5ad8-4027-b124-171822f3edfe", Identity: "R"},

		// wipe
		{Name: "Austere Command", OracleID: "09cc8709-fe10-472a-b05c-e89f3523018d", Identity: "W"},

		// theme
		{Name: "Everflowing Chalice", OracleID: "0a79237e-0811-4a8a-bd4d-db3ca91bff22", Identity: ""},
		{Name: "Phyrexian Metamorph", OracleID: "340bbe8b-e987-4c3e-ab4e-9dee63e57d4f", Identity: "U"},
		{Name: "Panharmonicon", OracleID: "76678885-3674-443d-b9a2-2a460cf6aac0", Identity: ""},
		{Name: "Emry, Lurker of the Loch", OracleID: "da3e7d3d-2ca0-40c3-9602-fca37c92f507", Identity: "U"},
		{Name: "Loran of the Third Path", OracleID: "b3d81980-76f2-44e2-b1c9-01e30c726312", Identity: "W"},
		{Name: "Goldspan Dragon", OracleID: "716b3ea2-45b7-4a8f-af72-de7f4e510eff", Identity: "R"},
		{Name: "Sai, Master Thopterist", OracleID: "52241b9c-7a69-4176-9234-8bdab09d8e64", Identity: "U"},
		{Name: "Cursed Mirror", OracleID: "4d67e2a7-4aa7-44cc-853b-500d7aac046d", Identity: "R"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Urza's Tower", OracleID: "32fbb638-ab14-4e8b-a07a-d4c44e3496f2", Identity: ""},
		{Name: "Urza's Mine", OracleID: "33e85a8a-86df-4cdc-a9cc-8cbabe92c3c0", Identity: ""},
		{Name: "Urza's Power Plant", OracleID: "e11966cd-2ee3-4df4-b099-abf42dcdf0db", Identity: ""},
		{Name: "Shrine of the Forsaken Gods", OracleID: "8ea46945-d5ab-4209-b473-4769e7b8b962", Identity: ""},
		{Name: "Sulfur Falls", OracleID: "6a6c5e17-6465-4a1f-9d63-8a3ce2edc522", Identity: "UR"},
		{Name: "Clifftop Retreat", OracleID: "d7faa3c8-46cf-46b2-bfa4-89000307cf18", Identity: "WR"},
		{Name: "Glacial Fortress", OracleID: "027dd013-baa7-4111-b3c9-f4d1414e9c45", Identity: "WU"},
		{Name: "Prairie Stream", OracleID: "5330e24a-8568-446e-840a-594cd08bd1bc", Identity: "WU"},
		{Name: "Training Center", OracleID: "e3570ac7-c593-40e3-bbd6-ec3da6d8158d", Identity: "UR"},
		{Name: "Sea of Clouds", OracleID: "672e190d-8ea0-4a2e-b74f-5d35304631e4", Identity: "WU"},
		{Name: "Spectator Seating", OracleID: "cf6d10ed-85c3-48f2-8ba0-2960e03b408b", Identity: "WR"},

		// basics
		{Name: "Plains", Count: 8, Basic: true},
		{Name: "Island", Count: 8, Basic: true},
		{Name: "Mountain", Count: 8, Basic: true},
	},
}
