package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Deadly Disguise (mkc-deadly-disguise) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Murders at Karlov Manor Commander
// (mkc) cards in the dump. Face-down creatures that turn up with a surprise, Kaust drawing for each.

var preconMkcDeadlyDisguise = decks.Deck{
	ID:        "mkc-deadly-disguise",
	Name:      "Deadly Disguise",
	Archetype: "morph",
	Identity:  "WRG",
	Summary:   "Face-down creatures that turn up with a surprise, Kaust drawing for each.",
	Commander: decks.Card{Name: "Kaust, Eyes of the Glade", OracleID: "af78c13f-67f8-42bf-b012-482a48af4f31", Identity: "WRG"},
	Mainboard: []decks.Card{
		// set
		{Name: "Talisman of Unity", OracleID: "e5fcc5d7-6a60-4a5b-9d02-6c30041a95b9", Identity: "WG"},
		{Name: "Gisela, Blade of Goldnight", OracleID: "66f9f325-5e8e-4ebf-b5b3-c6410d80f2c5", Identity: "WR"},
		{Name: "Lifecrafter's Bestiary", OracleID: "5f2a3797-28aa-4c7a-ba2b-fd243a1747fd", Identity: "G"},
		{Name: "Bennie Bracks, Zoologist", OracleID: "17bd7ef7-8b4b-4a2d-a667-c751e10e2a47", Identity: "W"},
		{Name: "Agitator Ant", OracleID: "abe377f8-35f0-4dea-a681-91d31a36815c", Identity: "R"},
		{Name: "Selfless Squire", OracleID: "7d079c78-b2a9-444f-ab54-c61c041baa6d", Identity: "W"},
		{Name: "Ancient Stone Idol", OracleID: "5f981cca-5cd9-49e4-ab1a-bbbf6fc7e737", Identity: ""},
		{Name: "Spectacular Showdown", OracleID: "b6f61b77-d571-4508-a5e8-435b4e097f3a", Identity: "R"},
		{Name: "Frontier Warmonger", OracleID: "9cb741ae-14d6-4a8d-bfad-703abfe3682c", Identity: "R"},
		{Name: "Take the Bait", OracleID: "5d39cce9-afa1-422a-8e6c-8f50c710a681", Identity: "WR"},
		{Name: "Seal of Cleansing", OracleID: "a75dbe70-7e3e-446f-9a76-9fbb414f2e7c", Identity: "W"},
		{Name: "Hooded Hydra", OracleID: "637ddd65-112d-40f7-9bab-a61724d9165c", Identity: "G"},
		{Name: "Prisoner's Dilemma", OracleID: "fecbbc79-2f74-46b3-a049-45736f904f58", Identity: "R"},
		{Name: "Ugin's Mastery", OracleID: "d6158860-ada8-4e39-8156-23dee2f68f79", Identity: ""},
		{Name: "Nelly Borca, Impulsive Accuser", OracleID: "7ef5b2b6-86da-4e4a-9456-dcbb878936c4", Identity: "WR"},
		{Name: "On the Trail", OracleID: "5a060788-a601-4c01-8341-73398b497a85", Identity: "G"},
		{Name: "Boros Reckoner", OracleID: "5f079a75-899e-467d-b443-3b87ce2fb548", Identity: "WR"},
		{Name: "Hot Pursuit", OracleID: "00bf9859-d5bf-455a-a4be-965ea4250c7e", Identity: "R"},
		{Name: "Soul Snare", OracleID: "52bd4331-67b6-4eb8-9566-e00359889fc6", Identity: "W"},
		{Name: "Unexplained Absence", OracleID: "71faaee5-70ff-449c-85c8-560eb189a0a7", Identity: "W"},
		{Name: "Den Protector", OracleID: "59324efc-65b7-4b31-89c5-17aed5c7eeb1", Identity: "G"},
		{Name: "Killer Service", OracleID: "0f30f32f-3c4c-4f73-8b2a-82045a40bda9", Identity: "G"},
		{Name: "Ainok Survivalist", OracleID: "7a5dae5f-29ab-4996-b236-c754de8769bc", Identity: "G"},
		{Name: "Havoc Eater", OracleID: "769c511c-37ce-4a9d-85f8-1ba91c2daf82", Identity: "R"},
		{Name: "Mob Verdict", OracleID: "cb91e09e-f7fb-44bc-b78f-de29705bd2d6", Identity: "R"},
		{Name: "Immortal Obligation", OracleID: "b34080fe-69d1-4cc9-9feb-c37762f26a23", Identity: "W"},
		{Name: "Thelonite Hermit", OracleID: "69d2e5f3-2f4d-4a36-bcd5-181164ecd894", Identity: "G"},
		{Name: "Experiment Twelve", OracleID: "67a10da3-76f2-4f4a-90d1-e77abb5842fe", Identity: "G"},
		{Name: "Printlifter Ooze", OracleID: "3cbed112-9f2b-46b4-a9c3-bfd8a6856f79", Identity: "G"},
		{Name: "Panoptic Projektor", OracleID: "1e1a787a-2294-472d-908d-d4d72821a7cc", Identity: ""},
		{Name: "Stalking Leonin", OracleID: "6ec98a34-5c04-423c-98e5-8cf3047135c1", Identity: "W"},
		{Name: "Boltbender", OracleID: "055e1799-8188-48f4-854e-d3e28363084f", Identity: "R"},
		{Name: "Anya, Merciless Angel", OracleID: "0665daf5-e12a-4b59-81fc-63fec2807571", Identity: "WR"},
		{Name: "Duskana, the Rage Mother", OracleID: "68d97ebb-63f8-4795-bddb-03582e13b34d", Identity: "WRG"},
		{Name: "Ransom Note", OracleID: "49c0aac5-d650-4ada-a194-3bf77f104bc1", Identity: ""},
		{Name: "Obscuring Aether", OracleID: "70bfb805-2009-44c8-b5bd-2ca281637566", Identity: "G"},
		{Name: "Ashcloud Phoenix", OracleID: "fb2d7c3d-b68f-410e-9a73-cfcbfe702ade", Identity: "R"},
		{Name: "Armed with Proof", OracleID: "b401a490-d25f-4029-bb91-8999e140c6a1", Identity: "W"},
		{Name: "Salt Road Ambushers", OracleID: "2373e035-25f7-473a-9386-2093f77d3f94", Identity: "G"},
		{Name: "Tesak, Judith's Hellhound", OracleID: "4117e428-0c78-4dea-9019-dd1836fbb03e", Identity: "R"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Trail of Mystery", OracleID: "0e09aaba-5c32-4a45-8a07-b69e873510ef", Identity: "G"},
		{Name: "Cultivate", OracleID: "8b755881-a72d-4e21-a369-d2924eb4585a", Identity: "G"},
		{Name: "Thought Vessel", OracleID: "9965d9c5-2ebf-4a6c-930e-55c5890979be", Identity: ""},
		{Name: "Rampant Growth", OracleID: "8539f295-5d58-4436-a73a-b9277c4c7795", Identity: "G"},

		// removal
		{Name: "Swords to Plowshares", OracleID: "b1544f21-7e98-461b-aed5-e748b0168c52", Identity: "W"},
		{Name: "Path to Exile", OracleID: "d683d985-9888-4d21-8b5f-69e69ce4a03b", Identity: "W"},
		{Name: "Beast Within", OracleID: "7735eeba-693b-47e2-bd51-414379cf1016", Identity: "G"},
		{Name: "Abrade", OracleID: "f9db72dc-9a5b-48a4-a86e-7464d9a2166a", Identity: "R"},

		// wipe
		{Name: "Blasphemous Act", OracleID: "7a2484a9-04fd-41a0-8224-610c1c07ed10", Identity: "R"},
		{Name: "Austere Command", OracleID: "09cc8709-fe10-472a-b05c-e89f3523018d", Identity: "W"},

		// theme
		{Name: "Deathmist Raptor", OracleID: "a7d4f5aa-26d4-4363-aa5a-a26d6f791b82", Identity: "G"},
		{Name: "Temur War Shaman", OracleID: "fb683e18-50b8-4821-9a1a-86c6dea63ac9", Identity: "G"},
		{Name: "Root Elemental", OracleID: "182d38b4-48bb-4050-a19a-c0a6bb241bbd", Identity: "G"},
		{Name: "Scroll of Fate", OracleID: "c15c13d2-8db9-4801-a1f0-f087f2551c92", Identity: ""},
		{Name: "Whisperwood Elemental", OracleID: "8ec7c7ce-23a5-4ba7-8cfd-4caf8601a9c8", Identity: "G"},
		{Name: "Curator Beastie", OracleID: "6cf8a502-6620-460f-8fab-b4ede28beb11", Identity: "G"},
		{Name: "Triumph of Saint Katherine", OracleID: "6f8a4998-35c7-4e30-a9e7-7d4ec933238a", Identity: "W"},

		// filler
		{Name: "Swiftfoot Boots", OracleID: "c8b143ad-43ec-4e0d-a440-e348daa31391", Identity: ""},
		{Name: "Lightning Greaves", OracleID: "ca204b66-8d0c-431a-8d34-282f7c2d17da", Identity: ""},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Labyrinth of Skophos", OracleID: "9ec5a487-d8ed-459a-8f58-56f6e9a2dfe8", Identity: ""},
		{Name: "Tocasia's Dig Site", OracleID: "a91f93fd-e428-4a36-b1b3-604b47a34287", Identity: ""},
		{Name: "Zoetic Cavern", OracleID: "3763de30-28e1-4689-a71c-07d2fea3a466", Identity: ""},
		{Name: "Hostile Desert", OracleID: "41459587-7509-404e-bd7d-fb8831dee789", Identity: ""},
		{Name: "Clifftop Retreat", OracleID: "d7faa3c8-46cf-46b2-bfa4-89000307cf18", Identity: "WR"},
		{Name: "Cinder Glade", OracleID: "dfac0258-e148-4d7d-8ded-fc2466d9caa6", Identity: "RG"},
		{Name: "Canopy Vista", OracleID: "dcb7e046-f01b-497c-88e5-57794eb30ce5", Identity: "WG"},
		{Name: "Rootbound Crag", OracleID: "9516c4c1-d72d-434f-97e1-6a862434a169", Identity: "RG"},
		{Name: "Sunpetal Grove", OracleID: "402ec768-76fb-474e-ae74-babc90d833c4", Identity: "WG"},

		// basics
		{Name: "Plains", Count: 7, Basic: true},
		{Name: "Mountain", Count: 9, Basic: true},
		{Name: "Forest", Count: 10, Basic: true},
	},
}
