package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Explorers of the Deep (lcc-explorers-of-the-deep) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the The Lost Caverns of Ixalan Commander
// (lcc) cards in the dump. Merfolk that explore every attack and drop lands with Hakbal.

var preconLccExplorersOfTheDeep = decks.Deck{
	ID:        "lcc-explorers-of-the-deep",
	Name:      "Explorers of the Deep",
	Archetype: "tribal",
	Identity:  "UG",
	Summary:   "Merfolk that explore every attack and drop lands with Hakbal.",
	Commander: decks.Card{Name: "Hakbal of the Surging Soul", OracleID: "687e772a-cdfe-41fd-a066-6cb3aee04193", Identity: "UG"},
	Mainboard: []decks.Card{
		// set
		{Name: "Strionic Resonator", OracleID: "cf751552-156f-4f81-ac94-9814dce099f9", Identity: ""},
		{Name: "Amulet of Vigor", OracleID: "dba16032-66c1-4ccb-9d65-d41ac550d182", Identity: ""},
		{Name: "Apex Altisaur", OracleID: "fc467fe5-85ab-4c95-8d21-49096778b107", Identity: "G"},
		{Name: "Kiora's Follower", OracleID: "22c044ad-77d7-4c93-953d-e2daa9686ff7", Identity: "UG"},
		{Name: "Temple Bell", OracleID: "fc8032e9-c83a-4cf9-92e1-b1d2d9642695", Identity: ""},
		{Name: "Thassa, God of the Sea", OracleID: "69e5df2f-be1f-4608-a90f-3e2f51e2fea4", Identity: "U"},
		{Name: "The Indomitable", OracleID: "276dc5c8-c8cf-4b9c-ad75-31876e6e040a", Identity: "U"},
		{Name: "Mimic Vat", OracleID: "6ebdc9f3-6b23-4716-8011-48f00d7e30c8", Identity: ""},
		{Name: "Regal Behemoth", OracleID: "797c2b1c-c373-4735-b397-f561559c7c61", Identity: "G"},
		{Name: "Runic Armasaur", OracleID: "48e8ae59-a234-498e-9dae-bac8d1424ea5", Identity: "G"},
		{Name: "Ranging Raptors", OracleID: "2a86b70b-34ca-45df-8aa1-c3fb2da72dc3", Identity: "G"},
		{Name: "Stonybrook Banneret", OracleID: "0d6202c7-b19c-429a-85c4-332024381dd7", Identity: "U"},
		{Name: "Malcolm, Keen-Eyed Navigator", OracleID: "a66f8b44-0163-4456-b152-4acefab896a4", Identity: "U"},
		{Name: "Vorel of the Hull Clade", OracleID: "3001f971-c4db-4176-89b5-e7f4a8890c0f", Identity: "UG"},
		{Name: "Scion of Calamity", OracleID: "75fddffb-68f4-4b65-bf3b-4e2ada62a522", Identity: "G"},
		{Name: "Commit", OracleID: "56fd8895-3be2-4591-86fa-87567d9cdc14", Identity: "U"},
		{Name: "Master of the Pearl Trident", OracleID: "9f6ea9fe-eee5-4dca-a34e-c66d3e218716", Identity: "U"},
		{Name: "Svyelun of Sea and Sky", OracleID: "872bebff-720d-459b-8f86-fb9129a8d1fb", Identity: "U"},
		{Name: "Sunfrill Imitator", OracleID: "2f618a4a-8b76-4c87-baa7-fb6a17f6f51c", Identity: "G"},
		{Name: "Merrow Reejerey", OracleID: "6b7e6ae4-2ee1-44bf-ac93-79fc87494515", Identity: "U"},
		{Name: "Merfolk Sovereign", OracleID: "16aba9af-7a12-4c3d-87eb-06278921cb7c", Identity: "U"},
		{Name: "Kopala, Warden of Waves", OracleID: "0237cccc-3161-4d91-8e69-e3d315dcb246", Identity: "U"},
		{Name: "Emperor Mihail II", OracleID: "6c901ff4-15c3-468f-9a1b-4c69a7bbc31a", Identity: "U"},
		{Name: "Deeproot Waters", OracleID: "8e7b31eb-7a91-4992-b24a-d81173e1dbc8", Identity: "U"},
		{Name: "Seafloor Oracle", OracleID: "f9f719cb-7778-4109-bbd3-4504ee1b5f49", Identity: "U"},
		{Name: "Contest of Claws", OracleID: "e30d5114-40d7-4dc5-8067-9c5e9625e097", Identity: "G"},
		{Name: "Xolatoyac, the Smiling Flood", OracleID: "2c0fc559-857f-4239-97fa-379ced3dfc1f", Identity: "UG"},
		{Name: "Benthic Biomancer", OracleID: "b9000917-4f09-42f4-ae85-fc1ac7571d93", Identity: "U"},
		{Name: "Mist Dancer", OracleID: "bf76ba01-e06f-4451-a4b4-cf548b43eafc", Identity: "U"},
		{Name: "Ruinous Intrusion", OracleID: "4f945baa-40a9-4494-b2f9-f1926f3fec84", Identity: "G"},
		{Name: "Thunderherd Migration", OracleID: "006bbd8b-2007-419d-8b84-9ff73f2f95b7", Identity: "G"},
		{Name: "Zegana, Utopian Speaker", OracleID: "04260930-ff38-4b35-9ec4-e89196a4f2c7", Identity: "UG"},
		{Name: "Tishana, Voice of Thunder", OracleID: "479dd04b-0048-446a-9202-a4dc9472e5c3", Identity: "UG"},
		{Name: "Dinosaur Egg", OracleID: "ac4d5a97-6177-4eac-b0f2-cf10531ad879", Identity: "G"},
		{Name: "Deeproot Elite", OracleID: "764e8e6e-0ace-4fc8-8ca5-468a10ae3b73", Identity: "G"},
		{Name: "Singer of Swift Rivers", OracleID: "7df43670-c948-464d-9bb9-db672e755f0c", Identity: "UG"},
		{Name: "Topography Tracker", OracleID: "0171861e-98d5-4e58-834f-899d8ad7acea", Identity: "G"},
		{Name: "Merfolk Mistbinder", OracleID: "be56dfea-1ece-4f06-b1cc-d7425b5018b4", Identity: "UG"},
		{Name: "Warkite Marauder", OracleID: "8b566757-e5e4-4d47-b5ef-80ed7d853679", Identity: "U"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Incubation Druid", OracleID: "34428f42-03ac-4795-8286-6cbea796df2b", Identity: "G"},
		{Name: "Purestrain Genestealer", OracleID: "3d4c7f1a-deca-4bae-90c7-68d623da400e", Identity: "G"},
		{Name: "Cultivate", OracleID: "8b755881-a72d-4e21-a369-d2924eb4585a", Identity: "G"},

		// removal
		{Name: "Walking Ballista", OracleID: "4b515bb0-f275-4400-8032-3173b799ab40", Identity: ""},
		{Name: "Steelbane Hydra", OracleID: "e38e3723-05f5-4a51-8364-1cda19f9cc49", Identity: "G"},
		{Name: "Eldrazi Confluence", OracleID: "01160cb5-6d83-4317-9522-74083b3a83bb", Identity: ""},
		{Name: "World Breaker", OracleID: "deeb7e22-b207-42de-b9d4-f790403d52a9", Identity: "G"},
		{Name: "Aberrant", OracleID: "46b5f12e-9fe5-44f6-b895-ee8c33205521", Identity: "G"},
		{Name: "Ainok Survivalist", OracleID: "7a5dae5f-29ab-4996-b236-c754de8769bc", Identity: "G"},

		// wipe
		{Name: "Bane of Progress", OracleID: "51f9a6cc-8eb2-44ed-a2d9-913ac514ad67", Identity: "G"},
		{Name: "Whiptongue Hydra", OracleID: "53d5d961-d6a3-49b1-b335-2c2b49972008", Identity: "G"},

		// theme
		{Name: "Tireless Tracker", OracleID: "e6555cca-e608-4c87-b835-9cd47fd1f543", Identity: "G"},
		{Name: "Chasm Skulker", OracleID: "69facbc7-3859-4716-b627-5199571fb3cf", Identity: "U"},
		{Name: "Nissa, Who Shakes the World", OracleID: "5aa3abf1-d56b-4f42-8c84-7e5a2c15ee0f", Identity: "G"},
		{Name: "Cold-Eyed Selkie", OracleID: "f33cd975-ab70-4209-a6d8-e0d727772bf2", Identity: "UG"},
		{Name: "Alandra, Sky Dreamer", OracleID: "97bb1589-2941-4a75-a5f6-916871e51e9e", Identity: "U"},
		{Name: "Pip-Boy 3000", OracleID: "1e2ee630-9d37-4396-ae18-697c1a3a4e62", Identity: ""},
		{Name: "Genesis Hydra", OracleID: "4345c359-b9d6-43c8-997f-e00746e6e318", Identity: "G"},
		{Name: "Will of the Sultai", OracleID: "951a0e34-e610-477f-b441-6680df55a29b", Identity: "G"},
		{Name: "Fertilid", OracleID: "21f1c6d7-8289-44b2-b88f-c09e202be200", Identity: "G"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Llanowar Reborn", OracleID: "92acb789-0e42-465c-ac16-40fefec48805", Identity: "G"},
		{Name: "Arch of Orazca", OracleID: "3bb518ff-399b-4ce7-b9ad-a1d563dd7792", Identity: ""},
		{Name: "Hinterland Harbor", OracleID: "fb5a3403-7f0b-406c-8c4f-d693be010ca6", Identity: "UG"},
		{Name: "Rejuvenating Springs", OracleID: "d1620449-930a-4895-a143-fd2a0a3c8b17", Identity: "UG"},
		{Name: "Simic Growth Chamber", OracleID: "046f5783-cc7b-416a-8cf6-2bcef9c2cc1a", Identity: "UG"},
		{Name: "Temple of Mystery", OracleID: "7e26f0b7-20e6-46d5-8130-d98c14d6aa29", Identity: "UG"},
		{Name: "Vineglimmer Snarl", OracleID: "33f52df8-4b44-4422-8b0a-37fead9c894b", Identity: "UG"},

		// basics
		{Name: "Island", Count: 13, Basic: true},
		{Name: "Forest", Count: 15, Basic: true},
	},
}
