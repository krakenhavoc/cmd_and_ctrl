package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Graveyard Overdrive (m3c-graveyard-overdrive) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Modern Horizons 3 Commander
// (m3c) cards in the dump. Self-mill and Lhurgoyfs: cards in the graveyard make bodies.

var preconM3cGraveyardOverdrive = decks.Deck{
	ID:        "m3c-graveyard-overdrive",
	Name:      "Graveyard Overdrive",
	Archetype: "graveyard",
	Identity:  "BRG",
	Summary:   "Self-mill and Lhurgoyfs: cards in the graveyard make bodies.",
	Commander: decks.Card{Name: "Disa the Restless", OracleID: "283bfc53-afd3-4d21-b7d5-5baba4232422", Identity: "BRG"},
	Mainboard: []decks.Card{
		// set
		{Name: "Coram, the Undertaker", OracleID: "51c511c0-783a-456d-a7e2-959f6e8ddfc8", Identity: "BRG"},
		{Name: "Kolaghan's Command", OracleID: "45f1e957-09f0-4d46-8e32-238f26060a87", Identity: "BR"},
		{Name: "Bloodbraid Challenger", OracleID: "6e111622-c7cc-49cf-83e8-3555e06518c1", Identity: "RG"},
		{Name: "Necrogoyf", OracleID: "e034a02d-3482-44eb-90dc-c38be104197f", Identity: "B"},
		{Name: "Mortivore", OracleID: "2f554218-2072-4d9b-b4d4-34f161f1f2a9", Identity: "B"},
		{Name: "Pyrogoyf", OracleID: "7fd7457a-388d-4cca-a7cf-86b4ea922037", Identity: "R"},
		{Name: "Polygoyf", OracleID: "6021f2e3-f915-428c-8289-2aa675b5bc78", Identity: "G"},
		{Name: "Lhurgoyf", OracleID: "0fe76004-b2f4-4b11-abce-75fd76f68b4d", Identity: "G"},
		{Name: "Tarmogoyf Nest", OracleID: "29fede1b-e379-46d4-93e9-a589c896add6", Identity: "G"},
		{Name: "Filigree Racer", OracleID: "5d93b4a9-0d51-45bd-a0e7-90737d019822", Identity: "R"},
		{Name: "Artisan of Kozilek", OracleID: "19409704-09c4-4a4b-a5a7-f95120b425db", Identity: ""},
		{Name: "Altar of the Goyf", OracleID: "51d7bd70-0874-41d4-94bc-c3e14c968668", Identity: ""},
		{Name: "Riveteers Charm", OracleID: "54e1b7f3-096a-4eb0-bcce-cce036d6cbe5", Identity: "BRG"},
		{Name: "Izoni, Thousand-Eyed", OracleID: "5a210b32-6e1f-4578-bd8b-4e481b761159", Identity: "BG"},
		{Name: "Find // Finality", OracleID: "212af747-2ac1-4d33-9456-8b3cc8988f5d", Identity: "BG"},
		{Name: "Infested Thrinax", OracleID: "860b5e4c-45bd-4ba1-930a-36a1450ebd37", Identity: "BG"},
		{Name: "Eternal Witness", OracleID: "30b24e8e-3b0e-4d8e-90f3-f66eb7c1858c", Identity: "G"},
		{Name: "Brawn", OracleID: "00876e98-d062-4a12-85e6-86a2b20cf867", Identity: "G"},
		{Name: "Sifter of Skulls", OracleID: "688e5e19-8f28-45c4-ace4-a38144f494f1", Identity: "B"},
		{Name: "Rampant Frogantua", OracleID: "a08393b5-603b-41c4-aa03-2ae9c74884a7", Identity: "G"},
		{Name: "Desert Warfare", OracleID: "de301ef8-8ba0-423d-9117-a8492a58d01b", Identity: "G"},
		{Name: "Kozilek's Return", OracleID: "6caafe5a-884d-49e8-a62a-7bf609f0ce53", Identity: "R"},
		{Name: "Suffer the Past", OracleID: "edf46ef0-159d-4f0b-ae14-14e0c8446382", Identity: "B"},
		{Name: "Spawnbed Protector", OracleID: "256a7f54-0e8e-4d22-a0f7-ff2830e8884e", Identity: ""},
		{Name: "Gluttonous Hellkite", OracleID: "3093796d-c429-4c79-a33a-31226e00b12c", Identity: "BRG"},
		{Name: "Broodmate Tyrant", OracleID: "9b984236-39cf-4552-827b-e81c26cfb388", Identity: "BRG"},
		{Name: "Exterminator Magmarch", OracleID: "f42c0b5b-7a86-4f79-a5d3-859ec25ed870", Identity: "BR"},
		{Name: "Sylvan Scrying", OracleID: "ee24bf27-484d-4e1c-998e-6a74e3d3f6c4", Identity: "G"},
		{Name: "Mana Reflection", OracleID: "a3a8a044-283d-443e-bc40-c2f826d70c22", Identity: "G"},
		{Name: "Ulvenwald Hydra", OracleID: "40b85f70-78b6-427a-9fb9-c3a72b8528ed", Identity: "G"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Cultivate", OracleID: "8b755881-a72d-4e21-a369-d2924eb4585a", Identity: "G"},
		{Name: "Thought Vessel", OracleID: "9965d9c5-2ebf-4a6c-930e-55c5890979be", Identity: ""},
		{Name: "Rampant Growth", OracleID: "8539f295-5d58-4436-a73a-b9277c4c7795", Identity: "G"},
		{Name: "Kodama's Reach", OracleID: "1593ea18-2f2f-4ab4-83fb-6ccc0bec8a90", Identity: "G"},
		{Name: "Llanowar Elves", OracleID: "68954295-54e3-4303-a6bc-fc4547a4e3a3", Identity: "G"},
		{Name: "Elvish Mystic", OracleID: "3f3b2c10-21f8-4e13-be83-4ef3fa36e123", Identity: "G"},
		{Name: "Sakura-Tribe Elder", OracleID: "e3afc704-220f-498f-9eaa-0821b17dc24c", Identity: "G"},
		{Name: "Talisman of Indulgence", OracleID: "1d9aeaaa-66f6-41cb-9bac-162d6fd8662c", Identity: "BR"},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Garruk's Uprising", OracleID: "3127ae9b-a7a7-43ec-89d7-688f8445b33d", Identity: "G"},
		{Name: "Phyrexian Arena", OracleID: "ee579a32-a048-4335-b966-231ba731cdea", Identity: "B"},
		{Name: "Black Market Connections", OracleID: "d2664f28-49e1-46f8-a863-b217e961a57c", Identity: "B"},
		{Name: "Deadly Dispute", OracleID: "457af74a-02b3-4659-846d-63e482667f34", Identity: "B"},
		{Name: "Night's Whisper", OracleID: "7ffae8f8-3006-4969-a339-6d30678f87ea", Identity: "B"},
		{Name: "Beast Whisperer", OracleID: "5da7eea8-bb9e-47ce-a554-8a1ee058bd7a", Identity: "G"},

		// removal
		{Name: "Beast Within", OracleID: "7735eeba-693b-47e2-bd51-414379cf1016", Identity: "G"},
		{Name: "Abrade", OracleID: "f9db72dc-9a5b-48a4-a86e-7464d9a2166a", Identity: "R"},
		{Name: "Terminate", OracleID: "6257c2fd-005f-41e3-8a72-af76df1eb134", Identity: "BR"},
		{Name: "Infernal Grasp", OracleID: "94f0a572-e91c-4b56-a5d1-6cbbeabd210d", Identity: "B"},
		{Name: "Withering Torment", OracleID: "ffce81c5-1b58-4882-a4e7-6f8d7cb170de", Identity: "B"},
		{Name: "Putrefy", OracleID: "9b271430-f53d-42d6-a547-2f286dd9bcb6", Identity: "BG"},
		{Name: "Walking Ballista", OracleID: "4b515bb0-f275-4400-8032-3173b799ab40", Identity: ""},

		// wipe

		// theme
		{Name: "Thrill of Possibility", OracleID: "1cb0610b-a731-42c2-b93f-0a29f63cebf4", Identity: "R"},
		{Name: "Pitiless Plunderer", OracleID: "a784481f-eccb-4112-bb38-04a659319660", Identity: "B"},
		{Name: "Zulaport Cutthroat", OracleID: "76b003e0-15af-4f22-bdf2-1ade5430964a", Identity: "B"},
		{Name: "Aftermath Analyst", OracleID: "374e54d8-8e73-4268-9dde-c28c77bbbf32", Identity: "G"},
		{Name: "Guardian Project", OracleID: "4f9e07ae-6341-4b46-9f77-f17ab659d266", Identity: "G"},
		{Name: "Anger", OracleID: "eaabd151-2160-4bff-82c0-3fa88659be98", Identity: "R"},
		{Name: "Conduit of Worlds", OracleID: "ed14be15-8f8d-4fe3-a147-f5da8ed873bf", Identity: "G"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Urza's Tower", OracleID: "32fbb638-ab14-4e8b-a07a-d4c44e3496f2", Identity: ""},
		{Name: "Urza's Mine", OracleID: "33e85a8a-86df-4cdc-a9cc-8cbabe92c3c0", Identity: ""},
		{Name: "Urza's Power Plant", OracleID: "e11966cd-2ee3-4df4-b099-abf42dcdf0db", Identity: ""},
		{Name: "Shrine of the Forsaken Gods", OracleID: "8ea46945-d5ab-4209-b473-4769e7b8b962", Identity: ""},
		{Name: "Dragonskull Summit", OracleID: "63398c02-6fb1-481d-9d9f-81063532fbc0", Identity: "BR"},
		{Name: "Cinder Glade", OracleID: "dfac0258-e148-4d7d-8ded-fc2466d9caa6", Identity: "RG"},
		{Name: "Smoldering Marsh", OracleID: "390f1b56-264e-4336-83be-dc1fe79bfdcf", Identity: "BR"},
		{Name: "Woodland Cemetery", OracleID: "c9fe1383-1331-4a58-a45a-3320250221a9", Identity: "BG"},
		{Name: "Rootbound Crag", OracleID: "9516c4c1-d72d-434f-97e1-6a862434a169", Identity: "RG"},
		{Name: "Luxury Suite", OracleID: "819e1765-8325-4e6f-89c1-63ea86de369f", Identity: "BR"},
		{Name: "Foreboding Ruins", OracleID: "5c87e2fa-77f1-4978-b25f-f14d227301d1", Identity: "BR"},

		// basics
		{Name: "Swamp", Count: 9, Basic: true},
		{Name: "Mountain", Count: 4, Basic: true},
		{Name: "Forest", Count: 11, Basic: true},
	},
}
