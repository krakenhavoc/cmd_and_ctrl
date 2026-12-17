package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Deep Clue Sea (mkc-deep-clue-sea) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Murders at Karlov Manor Commander
// (mkc) cards in the dump. Clues and card draw that grow Morska into a threat.

var preconMkcDeepClueSea = decks.Deck{
	ID:        "mkc-deep-clue-sea",
	Name:      "Deep Clue Sea",
	Archetype: "artifacts",
	Identity:  "WUG",
	Summary:   "Clues and card draw that grow Morska into a threat.",
	Commander: decks.Card{Name: "Morska, Undersea Sleuth", OracleID: "80ea3e65-946d-42c3-a26f-3d74e81d70b4", Identity: "WUG"},
	Mainboard: []decks.Card{
		// set
		{Name: "Talisman of Unity", OracleID: "e5fcc5d7-6a60-4a5b-9d02-6c30041a95b9", Identity: "WG"},
		{Name: "Lifecrafter's Bestiary", OracleID: "5f2a3797-28aa-4c7a-ba2b-fd243a1747fd", Identity: "G"},
		{Name: "Bennie Bracks, Zoologist", OracleID: "17bd7ef7-8b4b-4a2d-a667-c751e10e2a47", Identity: "W"},
		{Name: "Alandra, Sky Dreamer", OracleID: "97bb1589-2941-4a75-a5f6-916871e51e9e", Identity: "U"},
		{Name: "Selfless Squire", OracleID: "7d079c78-b2a9-444f-ab54-c61c041baa6d", Identity: "W"},
		{Name: "Ancient Stone Idol", OracleID: "5f981cca-5cd9-49e4-ab1a-bbbf6fc7e737", Identity: ""},
		{Name: "Seal of Cleansing", OracleID: "a75dbe70-7e3e-446f-9a76-9fbb414f2e7c", Identity: "W"},
		{Name: "Hooded Hydra", OracleID: "637ddd65-112d-40f7-9bab-a61724d9165c", Identity: "G"},
		{Name: "Tezzeret, Betrayer of Flesh", OracleID: "5dedd5a9-bc5d-47bb-9ae1-7d683843d041", Identity: "U"},
		{Name: "Ethereal Investigator", OracleID: "24038629-7c12-45ef-8ec4-0d2bb3e2265c", Identity: "U"},
		{Name: "Ugin's Mastery", OracleID: "d6158860-ada8-4e39-8156-23dee2f68f79", Identity: ""},
		{Name: "Curate", OracleID: "75e8907d-f726-4a63-ba8b-c0fd4936734e", Identity: "U"},
		{Name: "Mission Briefing", OracleID: "c3a68018-9eff-47e6-a612-182886d28fe3", Identity: "U"},
		{Name: "On the Trail", OracleID: "5a060788-a601-4c01-8341-73398b497a85", Identity: "G"},
		{Name: "Lonis, Cryptozoologist", OracleID: "0ee06ed0-717a-4bfa-b634-d00e013c1f16", Identity: "UG"},
		{Name: "Disorder in the Court", OracleID: "5e7586dd-d42e-4ac6-adb8-d46b6cdef923", Identity: "WU"},
		{Name: "Enhanced Surveillance", OracleID: "bfb5104b-01e3-4d37-ac93-1dc342121531", Identity: "U"},
		{Name: "Tangletrove Kelp", OracleID: "1d7d9404-cad6-4c1a-bd47-7a31ebb2791c", Identity: "U"},
		{Name: "Erdwal Illuminator", OracleID: "5ff4ef34-acb9-46c3-8530-f4b093807066", Identity: "U"},
		{Name: "Esix, Fractal Bloom", OracleID: "9d22960b-babc-4cf3-b228-d32e13bc6014", Identity: "UG"},
		{Name: "Detective of the Month", OracleID: "10d1d6ca-95f8-48da-8798-37c8aadb1f1f", Identity: "U"},
		{Name: "Soul Snare", OracleID: "52bd4331-67b6-4eb8-9566-e00359889fc6", Identity: "W"},
		{Name: "Unexplained Absence", OracleID: "71faaee5-70ff-449c-85c8-560eb189a0a7", Identity: "W"},
		{Name: "Den Protector", OracleID: "59324efc-65b7-4b31-89c5-17aed5c7eeb1", Identity: "G"},
		{Name: "Killer Service", OracleID: "0f30f32f-3c4c-4f73-8b2a-82045a40bda9", Identity: "G"},
		{Name: "Ainok Survivalist", OracleID: "7a5dae5f-29ab-4996-b236-c754de8769bc", Identity: "G"},
		{Name: "Immortal Obligation", OracleID: "b34080fe-69d1-4cc9-9feb-c37762f26a23", Identity: "W"},
		{Name: "Thelonite Hermit", OracleID: "69d2e5f3-2f4d-4a36-bcd5-181164ecd894", Identity: "G"},
		{Name: "Knowledge Is Power", OracleID: "8806ee05-10d5-4492-b672-2f6bcab94be0", Identity: "WU"},
		{Name: "Final-Word Phantom", OracleID: "f07db0f7-7d25-4395-9af3-6b0ca9197b61", Identity: "U"},
		{Name: "Experiment Twelve", OracleID: "67a10da3-76f2-4f4a-90d1-e77abb5842fe", Identity: "G"},
		{Name: "Case of the Shifting Visage", OracleID: "409697d5-ce3c-46aa-a97d-969d143a2a65", Identity: "U"},
		{Name: "Printlifter Ooze", OracleID: "3cbed112-9f2b-46b4-a9c3-bfd8a6856f79", Identity: "G"},
		{Name: "Panoptic Projektor", OracleID: "1e1a787a-2294-472d-908d-d4d72821a7cc", Identity: ""},
		{Name: "Stalking Leonin", OracleID: "6ec98a34-5c04-423c-98e5-8cf3047135c1", Identity: "W"},
		{Name: "Watcher of Hours", OracleID: "b2354092-7a4c-4e69-9c0a-0a2e146dc00c", Identity: "U"},
		{Name: "Confirm Suspicions", OracleID: "a30d076b-c942-45e4-b943-3749ce955291", Identity: "U"},
		{Name: "Ongoing Investigation", OracleID: "68227832-2916-49b9-92bb-c09b8a0c13f5", Identity: "UG"},
		{Name: "Ephara's Dispersal", OracleID: "1e0bb57a-f5c7-45e9-b5b9-5bb3ec930108", Identity: "U"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Weirding Wood", OracleID: "9ce5cc2f-e223-4c3b-adc1-c0109fd31762", Identity: "G"},
		{Name: "Dragon's Hoard", OracleID: "8cf77dc4-763b-41b7-a5da-0ef2734f08e6", Identity: ""},
		{Name: "Currency Converter", OracleID: "981298e6-ddee-49c0-9377-f47f019b4138", Identity: ""},
		{Name: "Pendant of Prosperity", OracleID: "d958321b-789d-4f9a-bdbe-f907166a0216", Identity: ""},

		// removal
		{Name: "Fateful Absence", OracleID: "35bba442-1aec-4d33-b502-4c580d61644b", Identity: "W"},
		{Name: "Root Out", OracleID: "bec03edc-261a-4b02-be37-2006f657e905", Identity: "G"},
		{Name: "Staff of Compleation", OracleID: "11c7662f-e688-40a6-98fd-6ae89d231b44", Identity: ""},

		// wipe
		{Name: "Dismantling Wave", OracleID: "25012c1f-c069-43d7-b930-a3a5a7eb1389", Identity: "W"},
		{Name: "Akroma's Vengeance", OracleID: "ae19dce5-c9fc-4fbe-99b5-dc6a12124a68", Identity: "W"},

		// theme
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Loran of the Third Path", OracleID: "b3d81980-76f2-44e2-b1c9-01e30c726312", Identity: "W"},
		{Name: "Psychosis Crawler", OracleID: "2876e74f-a242-4995-9702-0b737a1ab67a", Identity: ""},
		{Name: "Bident of Thassa", OracleID: "e1afaef7-9fa3-4662-a95f-adfb0da9fd11", Identity: "U"},
		{Name: "Hedron Archive", OracleID: "32263baa-d3f0-463f-92b3-4e9938476add", Identity: ""},
		{Name: "Scrawling Crawler", OracleID: "1d60c80d-9a95-4051-bbf7-02ca51ee1be2", Identity: ""},
		{Name: "Puresteel Paladin", OracleID: "74a62c7b-4753-4af2-b7a1-9a4ae8988801", Identity: "W"},
		{Name: "Ozolith, the Shattered Spire", OracleID: "41fed659-237c-4d8e-ad31-d17fa0d3f764", Identity: "G"},
		{Name: "Tireless Tracker", OracleID: "e6555cca-e608-4c87-b835-9cd47fd1f543", Identity: "G"},
		{Name: "Thought Monitor", OracleID: "9deded8b-cec4-4ede-a50b-131404d456d4", Identity: "U"},
		{Name: "Howling Mine", OracleID: "d26b27db-a567-4631-b4b6-7294222fbdd1", Identity: ""},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Labyrinth of Skophos", OracleID: "9ec5a487-d8ed-459a-8f58-56f6e9a2dfe8", Identity: ""},
		{Name: "Tocasia's Dig Site", OracleID: "a91f93fd-e428-4a36-b1b3-604b47a34287", Identity: ""},
		{Name: "Zoetic Cavern", OracleID: "3763de30-28e1-4689-a71c-07d2fea3a466", Identity: ""},
		{Name: "Hostile Desert", OracleID: "41459587-7509-404e-bd7d-fb8831dee789", Identity: ""},
		{Name: "Glacial Fortress", OracleID: "027dd013-baa7-4111-b3c9-f4d1414e9c45", Identity: "WU"},
		{Name: "Hinterland Harbor", OracleID: "fb5a3403-7f0b-406c-8c4f-d693be010ca6", Identity: "UG"},
		{Name: "Prairie Stream", OracleID: "5330e24a-8568-446e-840a-594cd08bd1bc", Identity: "WU"},
		{Name: "Canopy Vista", OracleID: "dcb7e046-f01b-497c-88e5-57794eb30ce5", Identity: "WG"},
		{Name: "Sunpetal Grove", OracleID: "402ec768-76fb-474e-ae74-babc90d833c4", Identity: "WG"},

		// basics
		{Name: "Plains", Count: 7, Basic: true},
		{Name: "Island", Count: 12, Basic: true},
		{Name: "Forest", Count: 7, Basic: true},
	},
}
