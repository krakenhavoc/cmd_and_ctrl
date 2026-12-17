package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Ahoy Mateys (lcc-ahoy-mateys) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the The Lost Caverns of Ixalan Commander
// (lcc) cards in the dump. Pirates that make Treasure and come back from the graveyard with Admiral Brass.

var preconLccAhoyMateys = decks.Deck{
	ID:        "lcc-ahoy-mateys",
	Name:      "Ahoy Mateys",
	Archetype: "tribal",
	Identity:  "UBR",
	Summary:   "Pirates that make Treasure and come back from the graveyard with Admiral Brass.",
	Commander: decks.Card{Name: "Admiral Brass, Unsinkable", OracleID: "4df179b4-7c6b-4e63-9d7d-62f4df377989", Identity: "UBR"},
	Mainboard: []decks.Card{
		// set
		{Name: "Strionic Resonator", OracleID: "cf751552-156f-4f81-ac94-9814dce099f9", Identity: ""},
		{Name: "Amulet of Vigor", OracleID: "dba16032-66c1-4ccb-9d65-d41ac550d182", Identity: ""},
		{Name: "Drana, Liberator of Malakir", OracleID: "89b24b5f-d837-4274-8877-8ff7dc2708ba", Identity: "B"},
		{Name: "Temple Bell", OracleID: "fc8032e9-c83a-4cf9-92e1-b1d2d9642695", Identity: ""},
		{Name: "Cordial Vampire", OracleID: "d61fb9e8-d05a-481a-a90f-5def300c9abb", Identity: "B"},
		{Name: "Thassa, God of the Sea", OracleID: "69e5df2f-be1f-4608-a90f-3e2f51e2fea4", Identity: "U"},
		{Name: "The Indomitable", OracleID: "276dc5c8-c8cf-4b9c-ad75-31876e6e040a", Identity: "U"},
		{Name: "Mimic Vat", OracleID: "6ebdc9f3-6b23-4716-8011-48f00d7e30c8", Identity: ""},
		{Name: "Wrathful Raptors", OracleID: "1ba92b64-d821-4c24-aed6-fc90d0c63c10", Identity: "R"},
		{Name: "Master of Dark Rites", OracleID: "a65250f6-55e2-47ed-a355-d690047db6f2", Identity: "B"},
		{Name: "Olivia's Wrath", OracleID: "9aebd891-c8c5-4309-a07b-6cab1b204172", Identity: "B"},
		{Name: "Marauding Raptor", OracleID: "b3fe2f61-c58e-4ebc-a5e3-99d6b6f62caf", Identity: "R"},
		{Name: "Stonybrook Banneret", OracleID: "0d6202c7-b19c-429a-85c4-332024381dd7", Identity: "U"},
		{Name: "Otepec Huntmaster", OracleID: "41623eab-38b5-4058-8de2-e6b8706de7a2", Identity: "R"},
		{Name: "Malcolm, Keen-Eyed Navigator", OracleID: "a66f8b44-0163-4456-b152-4acefab896a4", Identity: "U"},
		{Name: "Commit", OracleID: "56fd8895-3be2-4591-86fa-87567d9cdc14", Identity: "U"},
		{Name: "Master of the Pearl Trident", OracleID: "9f6ea9fe-eee5-4dca-a34e-c66d3e218716", Identity: "U"},
		{Name: "Champion of Dusk", OracleID: "5f7f0a38-fb7e-4ee8-a712-9aa911f17dae", Identity: "B"},
		{Name: "Patron of the Vein", OracleID: "8dbc8fdb-36ce-4f30-b679-9c2029fcd9c6", Identity: "B"},
		{Name: "Coercive Recruiter", OracleID: "ad33530c-a8df-4c1c-a863-501e583290b6", Identity: "R"},
		{Name: "Svyelun of Sea and Sky", OracleID: "872bebff-720d-459b-8f86-fb9129a8d1fb", Identity: "U"},
		{Name: "Merrow Reejerey", OracleID: "6b7e6ae4-2ee1-44bf-ac93-79fc87494515", Identity: "U"},
		{Name: "Bloodline Necromancer", OracleID: "f2a54e85-dd8b-462c-a811-c9553dc349a5", Identity: "B"},
		{Name: "Merfolk Sovereign", OracleID: "16aba9af-7a12-4c3d-87eb-06278921cb7c", Identity: "U"},
		{Name: "Kopala, Warden of Waves", OracleID: "0237cccc-3161-4d91-8e69-e3d315dcb246", Identity: "U"},
		{Name: "Emperor Mihail II", OracleID: "6c901ff4-15c3-468f-9a1b-4c69a7bbc31a", Identity: "U"},
		{Name: "Deeproot Waters", OracleID: "8e7b31eb-7a91-4992-b24a-d81173e1dbc8", Identity: "U"},
		{Name: "Dusk Legion Zealot", OracleID: "ea2dce18-195e-4681-a687-f9819edaf9fc", Identity: "B"},
		{Name: "New Blood", OracleID: "021d654e-b731-40d0-a18e-eaff43f9fdb9", Identity: "B"},
		{Name: "Seafloor Oracle", OracleID: "f9f719cb-7778-4109-bbd3-4504ee1b5f49", Identity: "U"},
		{Name: "Glass-Cast Heart", OracleID: "3edd6272-20fa-4c3a-bf34-2f253cc8ac9e", Identity: "B"},
		{Name: "Benthic Biomancer", OracleID: "b9000917-4f09-42f4-ae85-fc1ac7571d93", Identity: "U"},
		{Name: "Don Andres, the Renegade", OracleID: "060ef981-db05-436b-b1c1-f55071375344", Identity: "UBR"},
		{Name: "Mist Dancer", OracleID: "bf76ba01-e06f-4451-a4b4-cf548b43eafc", Identity: "U"},
		{Name: "Ramirez DePietro, Pillager", OracleID: "a3b8690e-ac47-444f-924e-ab2a12a85431", Identity: "UB"},
		{Name: "Gemcutter Buccaneer", OracleID: "68e45c07-96c5-4f87-a816-d9fa4f119740", Identity: "R"},
		{Name: "Skeleton Crew", OracleID: "2536750c-3c4f-4e00-b517-680ad4fd2ecc", Identity: "B"},
		{Name: "Kari Zev, Skyship Raider", OracleID: "786baa29-afd4-40f0-95c8-920a972b9175", Identity: "R"},
		{Name: "Oathsworn Vampire", OracleID: "e1fb696f-1df8-4571-9710-0d79001326d3", Identity: "B"},
		{Name: "Bloodtracker", OracleID: "fcf9ced2-867d-4bc5-b7b6-6153ed2cac97", Identity: "B"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Teval's Judgment", OracleID: "71fc2393-f55c-4b06-897c-fb7d4199b5f5", Identity: "B"},
		{Name: "Currency Converter", OracleID: "981298e6-ddee-49c0-9377-f47f019b4138", Identity: ""},

		// removal
		{Name: "Lamentation", OracleID: "88e43e62-8bce-41b3-ac2d-47043fcc7077", Identity: "B"},
		{Name: "Prismari Command", OracleID: "fa3e28b1-131c-4223-81e0-18dfbab22c26", Identity: "UR"},
		{Name: "Drakuseth, Maw of Flames", OracleID: "060deaff-44d6-4f03-9568-bcb7add80255", Identity: "R"},
		{Name: "Cemetery Reaper", OracleID: "70fa209f-5e79-44de-81ce-1d8d0d8c1006", Identity: "B"},
		{Name: "Endbringer", OracleID: "db1ea6e0-4076-49dd-92f7-7e6d7eb65a27", Identity: ""},
		{Name: "Spine of Ish Sah", OracleID: "02f062f5-8012-4440-ac12-49fc49822106", Identity: ""},
		{Name: "Skysovereign, Consul Flagship", OracleID: "50b14338-9318-4327-a1dd-c0ef38903cc4", Identity: ""},

		// wipe
		{Name: "Necromantic Selection", OracleID: "b48a149c-aead-43b2-a99e-c964d6d28aa0", Identity: "B"},
		{Name: "Village Pillagers", OracleID: "54b44499-398b-47ad-b790-bd5b5994d1a6", Identity: "R"},

		// theme
		{Name: "Pitiless Plunderer", OracleID: "a784481f-eccb-4112-bb38-04a659319660", Identity: "B"},
		{Name: "Goldspan Dragon", OracleID: "716b3ea2-45b7-4a8f-af72-de7f4e510eff", Identity: "R"},
		{Name: "Laelia, the Blade Reforged", OracleID: "a0be9bb2-3234-4c6c-b8ce-0879b1f43003", Identity: "R"},
		{Name: "Hazel's Brewmaster", OracleID: "e8180024-1979-4677-9a0d-e08d4b7c825a", Identity: "B"},
		{Name: "Kellogg, Dangerous Mind", OracleID: "904b2603-00c3-44d2-a43c-c25439dd8038", Identity: "BR"},
		{Name: "Eye of Nidhogg", OracleID: "c288f184-0beb-4cc9-9b0a-5f3c4b9e70d7", Identity: "B"},
		{Name: "Dire Fleet Daredevil", OracleID: "7a3e50a5-c163-4c41-b62d-d52c233c55b7", Identity: "R"},
		{Name: "Amphin Mutineer", OracleID: "8910f79a-66c9-41b3-b55a-e3e651ae6f26", Identity: "U"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Arch of Orazca", OracleID: "3bb518ff-399b-4ce7-b9ad-a1d563dd7792", Identity: ""},
		{Name: "Nephalia Drownyard", OracleID: "6429b4ed-1845-4643-9a3d-85f7c12f2bba", Identity: "UB"},
		{Name: "Sulfur Falls", OracleID: "6a6c5e17-6465-4a1f-9d63-8a3ce2edc522", Identity: "UR"},
		{Name: "Dragonskull Summit", OracleID: "63398c02-6fb1-481d-9d9f-81063532fbc0", Identity: "BR"},
		{Name: "Sunken Hollow", OracleID: "cd2c90ac-2b04-461c-92f3-939871b6b6a3", Identity: "UB"},
		{Name: "Smoldering Marsh", OracleID: "390f1b56-264e-4336-83be-dc1fe79bfdcf", Identity: "BR"},
		{Name: "Drowned Catacomb", OracleID: "819fc966-434e-470f-91e9-a38df974ad17", Identity: "UB"},
		{Name: "Morphic Pool", OracleID: "bd004c9d-771e-4e63-a97d-a2259c096af8", Identity: "UB"},
		{Name: "Training Center", OracleID: "e3570ac7-c593-40e3-bbd6-ec3da6d8158d", Identity: "UR"},

		// basics
		{Name: "Island", Count: 9, Basic: true},
		{Name: "Swamp", Count: 11, Basic: true},
		{Name: "Mountain", Count: 6, Basic: true},
	},
}
