package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Blame Game (mkc-blame-game) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Murders at Karlov Manor Commander
// (mkc) cards in the dump. Goad and suspect: the opponents' creatures fight each other while Nelly draws cards.

var preconMkcBlameGame = decks.Deck{
	ID:        "mkc-blame-game",
	Name:      "Blame Game",
	Archetype: "goad",
	Identity:  "WR",
	Summary:   "Goad and suspect: the opponents' creatures fight each other while Nelly draws cards.",
	Commander: decks.Card{Name: "Nelly Borca, Impulsive Accuser", OracleID: "7ef5b2b6-86da-4e4a-9456-dcbb878936c4", Identity: "WR"},
	Mainboard: []decks.Card{
		// set
		{Name: "Gisela, Blade of Goldnight", OracleID: "66f9f325-5e8e-4ebf-b5b3-c6410d80f2c5", Identity: "WR"},
		{Name: "Bennie Bracks, Zoologist", OracleID: "17bd7ef7-8b4b-4a2d-a667-c751e10e2a47", Identity: "W"},
		{Name: "Agitator Ant", OracleID: "abe377f8-35f0-4dea-a681-91d31a36815c", Identity: "R"},
		{Name: "Selfless Squire", OracleID: "7d079c78-b2a9-444f-ab54-c61c041baa6d", Identity: "W"},
		{Name: "Ancient Stone Idol", OracleID: "5f981cca-5cd9-49e4-ab1a-bbbf6fc7e737", Identity: ""},
		{Name: "Spectacular Showdown", OracleID: "b6f61b77-d571-4508-a5e8-435b4e097f3a", Identity: "R"},
		{Name: "Frontier Warmonger", OracleID: "9cb741ae-14d6-4a8d-bfad-703abfe3682c", Identity: "R"},
		{Name: "Take the Bait", OracleID: "5d39cce9-afa1-422a-8e6c-8f50c710a681", Identity: "WR"},
		{Name: "Seal of Cleansing", OracleID: "a75dbe70-7e3e-446f-9a76-9fbb414f2e7c", Identity: "W"},
		{Name: "Prisoner's Dilemma", OracleID: "fecbbc79-2f74-46b3-a049-45736f904f58", Identity: "R"},
		{Name: "Ugin's Mastery", OracleID: "d6158860-ada8-4e39-8156-23dee2f68f79", Identity: ""},
		{Name: "Boros Reckoner", OracleID: "5f079a75-899e-467d-b443-3b87ce2fb548", Identity: "WR"},
		{Name: "Hot Pursuit", OracleID: "00bf9859-d5bf-455a-a4be-965ea4250c7e", Identity: "R"},
		{Name: "Soul Snare", OracleID: "52bd4331-67b6-4eb8-9566-e00359889fc6", Identity: "W"},
		{Name: "Unexplained Absence", OracleID: "71faaee5-70ff-449c-85c8-560eb189a0a7", Identity: "W"},
		{Name: "Havoc Eater", OracleID: "769c511c-37ce-4a9d-85f8-1ba91c2daf82", Identity: "R"},
		{Name: "Mob Verdict", OracleID: "cb91e09e-f7fb-44bc-b78f-de29705bd2d6", Identity: "R"},
		{Name: "Immortal Obligation", OracleID: "b34080fe-69d1-4cc9-9feb-c37762f26a23", Identity: "W"},
		{Name: "Panoptic Projektor", OracleID: "1e1a787a-2294-472d-908d-d4d72821a7cc", Identity: ""},
		{Name: "Stalking Leonin", OracleID: "6ec98a34-5c04-423c-98e5-8cf3047135c1", Identity: "W"},
		{Name: "Boltbender", OracleID: "055e1799-8188-48f4-854e-d3e28363084f", Identity: "R"},
		{Name: "Anya, Merciless Angel", OracleID: "0665daf5-e12a-4b59-81fc-63fec2807571", Identity: "WR"},
		{Name: "Ransom Note", OracleID: "49c0aac5-d650-4ada-a194-3bf77f104bc1", Identity: ""},
		{Name: "Ashcloud Phoenix", OracleID: "fb2d7c3d-b68f-410e-9a73-cfcbfe702ade", Identity: "R"},
		{Name: "Armed with Proof", OracleID: "b401a490-d25f-4029-bb91-8999e140c6a1", Identity: "W"},
		{Name: "Tesak, Judith's Hellhound", OracleID: "4117e428-0c78-4dea-9019-dd1836fbb03e", Identity: "R"},
		{Name: "Showstopping Surprise", OracleID: "e16cbcbd-b03a-404c-8d1e-0a05848181d9", Identity: "R"},
		{Name: "Feather, Radiant Arbiter", OracleID: "957413ae-e756-4afe-886a-b57bf59d5f8d", Identity: "WR"},
		{Name: "Exalted Angel", OracleID: "2f6e9ab8-6951-4c5f-bcde-0e96e0fe87f2", Identity: "W"},
		{Name: "Hidden Dragonslayer", OracleID: "862af5c4-cb34-4bfa-a7ff-209e103defd6", Identity: "W"},
		{Name: "Veiled Ascension", OracleID: "cbf0190a-198b-49cc-8c79-4028da07fa77", Identity: "W"},
		{Name: "Mastery of the Unseen", OracleID: "ae0701c1-7a99-46fe-bcb1-ea33ad2a0fc9", Identity: "W"},
		{Name: "True Identity", OracleID: "901d3027-4394-481e-9a0e-dec4513d9f88", Identity: "W"},
		{Name: "Imperial Hellkite", OracleID: "99642419-ab24-4770-9f1c-84d2806441b5", Identity: "R"},
		{Name: "Otherworldly Escort", OracleID: "c0ebc1df-51ea-413b-bb88-7666a53ad783", Identity: "W"},
		{Name: "Master of Pearls", OracleID: "aca9df28-2df6-477c-b5b8-8e1863c84356", Identity: "W"},
		{Name: "Serene Sleuth", OracleID: "b0d639cb-71d4-454f-9dd6-89cd7a59b702", Identity: "W"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Laser Screwdriver", OracleID: "9602b5f7-65f9-4447-815e-f60d3e4f7290", Identity: ""},
		{Name: "Puppet Master, String Puller", OracleID: "376c6257-4a1a-42d4-8931-72068f38727f", Identity: "R"},
		{Name: "Sword of the Animist", OracleID: "d79cbc61-6c15-48ea-bbba-3cffb819ccba", Identity: ""},
		{Name: "Bitterthorn, Nissa's Animus", OracleID: "5a57fba3-01e3-4852-8c45-7c910502bd03", Identity: ""},
		{Name: "Gadrak, the Crown-Scourge", OracleID: "42d7ec93-0943-43e2-9b65-b7edc3349410", Identity: "R"},
		{Name: "Model of Unity", OracleID: "d7b69fd7-e575-4009-8549-f576249ba641", Identity: ""},

		// draw
		{Name: "Psychosis Crawler", OracleID: "2876e74f-a242-4995-9702-0b737a1ab67a", Identity: ""},

		// removal
		{Name: "Summon: Yojimbo", OracleID: "ff70d743-280e-476f-a3b8-92026419419d", Identity: "W"},
		{Name: "Endbringer", OracleID: "db1ea6e0-4076-49dd-92f7-7e6d7eb65a27", Identity: ""},
		{Name: "Skysovereign, Consul Flagship", OracleID: "50b14338-9318-4327-a1dd-c0ef38903cc4", Identity: ""},

		// wipe
		{Name: "Dismantling Wave", OracleID: "25012c1f-c069-43d7-b930-a3a5a7eb1389", Identity: "W"},
		{Name: "Thundermaw Hellkite", OracleID: "e958144e-01bc-46ff-8f56-ddf2eb098630", Identity: "R"},

		// theme
		{Name: "Curse of Opulence", OracleID: "ba0d3df2-3acf-46d7-8d64-8d67d1579adc", Identity: "R"},
		{Name: "Disrupt Decorum", OracleID: "9b084cd4-cc21-4f3a-9ac5-1e1160a31aa6", Identity: "R"},
		{Name: "Taunt from the Rampart", OracleID: "9138a768-d01d-4603-9bae-d3bff6cd2f61", Identity: "WR"},
		{Name: "Ainok Strike Leader", OracleID: "8c1fda45-09f1-4b58-a487-e11c868e1357", Identity: "W"},
		{Name: "Vengeful Ancestor", OracleID: "f3b3173b-f7ae-420e-84ec-ea61414674a0", Identity: "R"},
		{Name: "Giggling Skitterspike", OracleID: "ca02cb31-9850-48bf-bc8d-ed86a4d4d4f7", Identity: ""},
		{Name: "Geode Rager", OracleID: "3969d1d6-0aed-4fa8-aa09-d9be50576fb4", Identity: "R"},
		{Name: "Tectonic Giant", OracleID: "0e5e46e3-f9af-47cc-a740-bf808d5cb4b1", Identity: "R"},
		{Name: "Redemption Arc", OracleID: "c22e5fc6-9b4e-4197-b472-70d168eb4330", Identity: "W"},
		{Name: "Martial Impetus", OracleID: "c8decfdf-1421-4649-acde-5215e7f08bb9", Identity: "W"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Labyrinth of Skophos", OracleID: "9ec5a487-d8ed-459a-8f58-56f6e9a2dfe8", Identity: ""},
		{Name: "Tocasia's Dig Site", OracleID: "a91f93fd-e428-4a36-b1b3-604b47a34287", Identity: ""},
		{Name: "Zoetic Cavern", OracleID: "3763de30-28e1-4689-a71c-07d2fea3a466", Identity: ""},
		{Name: "Hostile Desert", OracleID: "41459587-7509-404e-bd7d-fb8831dee789", Identity: ""},
		{Name: "Clifftop Retreat", OracleID: "d7faa3c8-46cf-46b2-bfa4-89000307cf18", Identity: "WR"},
		{Name: "Spectator Seating", OracleID: "cf6d10ed-85c3-48f2-8ba0-2960e03b408b", Identity: "WR"},
		{Name: "Temple of Triumph", OracleID: "6f0d94d9-64bb-4175-83bc-301e8f79f54f", Identity: "WR"},

		// basics
		{Name: "Plains", Count: 12, Basic: true},
		{Name: "Mountain", Count: 16, Basic: true},
	},
}
