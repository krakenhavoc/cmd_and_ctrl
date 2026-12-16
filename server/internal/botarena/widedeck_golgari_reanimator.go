package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Second Wind (golgari-reanimator) is one of the wide tables' decks (widedecks.go):
// an evaluation-only list the pickers never offer. Fill the graveyard, sacrifice what is there, and let Meren and the reanimation spells bring the big ones back.

var golgariReanimator = decks.Deck{
	ID:        "golgari-reanimator",
	Name:      "Second Wind",
	Archetype: "reanimator",
	Identity:  "BG",
	Summary:   "Fill the graveyard, sacrifice what is there, and let Meren and the reanimation spells bring the big ones back.",
	Commander: decks.Card{Name: "Meren of Clan Nel Toth", OracleID: "0310dfdb-0498-488d-9f1a-279f8239e024", Identity: "BG"},
	Mainboard: []decks.Card{
		// reanimate
		{Name: "Dread Return", OracleID: "352b64d2-2ae5-44ee-a64f-94932ef545d3", Identity: "B"},
		{Name: "Whip of Erebos", OracleID: "53987a39-c18c-4c13-b1ea-fd1b2a369f9e", Identity: "B"},
		{Name: "Sheoldred, Whispering One", OracleID: "9218b56d-aaec-482f-99e9-d95d227bfe25", Identity: "B"},
		{Name: "The Soul Stone", OracleID: "92cfba68-12f6-4f97-9187-0f6a39656a0f", Identity: "B"},
		{Name: "Cauldron of Essence", OracleID: "a2f8cde8-bf7b-4234-89f0-a95f9dc937e3", Identity: "BG"},
		{Name: "Liliana, Death's Majesty", OracleID: "7fca595e-1902-40fd-a359-622caa612b6a", Identity: "B"},
		{Name: "Will of the Abzan", OracleID: "1ae29791-aa7c-4050-bf72-dd0f739b11b8", Identity: "B"},
		{Name: "Vat of Rebirth", OracleID: "10c31317-71e8-42e0-85e0-3e64bd0c3dd3", Identity: "B"},
		{Name: "Metamorphosis Fanatic", OracleID: "017aa9b3-a8ea-4588-9c50-e914a7d8e4ee", Identity: "B"},
		{Name: "Zombify", OracleID: "bb95db4d-5017-4121-bf79-d68476602d8c", Identity: "B"},

		// selfmill
		{Name: "Ripples of Undeath", OracleID: "2acf8e34-9215-4a72-a24f-09d3bdd0083a", Identity: "B"},
		{Name: "Six", OracleID: "dbcbdf37-c40f-4068-b4a7-a849cab1056c", Identity: "G"},
		{Name: "Stitcher's Supplier", OracleID: "7fd61a18-6e4f-40c5-aa00-3d101ec1ec82", Identity: "B"},
		{Name: "Aftermath Analyst", OracleID: "374e54d8-8e73-4268-9dde-c28c77bbbf32", Identity: "G"},
		{Name: "Life from the Loam", OracleID: "ac8fba34-512c-4f24-999a-ab72f1ce4acb", Identity: "G"},
		{Name: "Lumra, Bellow of the Woods", OracleID: "97a84e9d-bfc4-4ca2-b1e8-908dba56ccdb", Identity: "G"},
		{Name: "Umbral Collar Zealot", OracleID: "12db6263-75c2-442f-a1a5-7af7915f8f9f", Identity: "B"},
		{Name: "Hedge Shredder", OracleID: "f22665cd-4710-48df-83c1-3c9081097cb5", Identity: "G"},

		// sac
		{Name: "Viscera Seer", OracleID: "f82a4e85-526d-4456-b700-7760043a31be", Identity: "B"},
		{Name: "Warren Soultrader", OracleID: "ace86e56-efde-4eb7-8815-71456a4c3abe", Identity: "B"},
		{Name: "Carrion Feeder", OracleID: "a1cc5e37-b09a-4b7f-afd5-77c1c35aa425", Identity: "B"},
		{Name: "Greater Good", OracleID: "dc0593c2-ccb4-4648-a592-c5bcd121dc72", Identity: "G"},

		// fatties
		{Name: "Gray Merchant of Asphodel", OracleID: "38f3b157-0df4-409b-89cc-086e1531cd5b", Identity: "B"},
		{Name: "Avenger of Zendikar", OracleID: "4ba5b3f6-503b-43e6-b66e-4f8c55cffed7", Identity: "G"},
		{Name: "Massacre Wurm", OracleID: "93cf50cf-0ecc-4d3e-abea-778c1ebacec4", Identity: "B"},
		{Name: "Meteor Golem", OracleID: "d9f11aa1-9219-42a8-85a9-a8f204160706", Identity: ""},
		{Name: "Myr Battlesphere", OracleID: "c53ba31a-ba27-4e17-9a92-311acb1cab29", Identity: ""},
		{Name: "Noxious Gearhulk", OracleID: "a77b5be2-f361-4135-ba25-670a74d268ac", Identity: "B"},
		{Name: "Ghalta, Stampede Tyrant", OracleID: "b8f16311-be5a-4648-b024-849a61dff0bc", Identity: "G"},
		{Name: "Titania, Protector of Argoth", OracleID: "d0ade00d-a496-441d-9b7e-7dc033d3292c", Identity: "G"},

		// ramp
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Fellwar Stone", OracleID: "95560508-7ac9-4be9-8a3f-3c7d5b52807b", Identity: ""},
		{Name: "Thought Vessel", OracleID: "9965d9c5-2ebf-4a6c-930e-55c5890979be", Identity: ""},
		{Name: "Farseek", OracleID: "495e52e6-4c2b-4574-9474-eadbdcc8b4ac", Identity: "G"},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},
		{Name: "Birds of Paradise", OracleID: "d3a0b660-358c-41bd-9cd2-41fbf3491b1a", Identity: "G"},
		{Name: "Llanowar Elves", OracleID: "68954295-54e3-4303-a6bc-fc4547a4e3a3", Identity: "G"},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Chromatic Lantern", OracleID: "539f5396-d99a-417d-a84c-dff7930b5900", Identity: ""},
		{Name: "Elvish Mystic", OracleID: "3f3b2c10-21f8-4e13-be83-4ef3fa36e123", Identity: "G"},

		// removal
		{Name: "Beast Within", OracleID: "7735eeba-693b-47e2-bd51-414379cf1016", Identity: "G"},
		{Name: "Feed the Swarm", OracleID: "5825997b-10d7-4a36-972c-a80ddd90b8ed", Identity: "B"},
		{Name: "Deadly Rollick", OracleID: "0456ec64-2c81-4763-a352-8ff64a4c3d6b", Identity: "B"},
		{Name: "Assassin's Trophy", OracleID: "ac10d218-f9a6-4058-9cda-a15ca1b0b7b5", Identity: "BG"},
		{Name: "Infernal Grasp", OracleID: "94f0a572-e91c-4b56-a5d1-6cbbeabd210d", Identity: "B"},
		{Name: "Withering Torment", OracleID: "ffce81c5-1b58-4882-a4e7-6f8d7cb170de", Identity: "B"},
		{Name: "Putrefy", OracleID: "9b271430-f53d-42d6-a547-2f286dd9bcb6", Identity: "BG"},

		// wipe
		{Name: "Damnation", OracleID: "d57a8f0b-7989-4db5-8756-6f2690097252", Identity: "B"},
		{Name: "Kindred Dominance", OracleID: "ccaa44f2-96be-44e2-884f-c31baa3908d5", Identity: "B"},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Garruk's Uprising", OracleID: "3127ae9b-a7a7-43ec-89d7-688f8445b33d", Identity: "G"},
		{Name: "Deadly Dispute", OracleID: "457af74a-02b3-4659-846d-63e482667f34", Identity: "B"},
		{Name: "Night's Whisper", OracleID: "7ffae8f8-3006-4969-a339-6d30678f87ea", Identity: "B"},
		{Name: "Village Rites", OracleID: "365548fb-5acc-4a8a-b20b-26d28b7d029f", Identity: "B"},
		{Name: "Beast Whisperer", OracleID: "5da7eea8-bb9e-47ce-a554-8a1ee058bd7a", Identity: "G"},

		// filler
		{Name: "Swiftfoot Boots", OracleID: "c8b143ad-43ec-4e0d-a440-e348daa31391", Identity: ""},
		{Name: "Lightning Greaves", OracleID: "ca204b66-8d0c-431a-8d34-282f7c2d17da", Identity: ""},
		{Name: "Cultivate", OracleID: "8b755881-a72d-4e21-a369-d2924eb4585a", Identity: "G"},
		{Name: "Nature's Lore", OracleID: "78826359-fe63-44ad-adc4-a17ffcd710e4", Identity: "G"},
		{Name: "Heroic Intervention", OracleID: "24882fa2-3fe9-4c1b-aa3d-0e6488b9db27", Identity: "G"},
		{Name: "Rampant Growth", OracleID: "8539f295-5d58-4436-a73a-b9277c4c7795", Identity: "G"},
		{Name: "Three Visits", OracleID: "1b882a0e-0ede-4d1a-bd1a-9b7cffbcde8e", Identity: "G"},
		{Name: "Kodama's Reach", OracleID: "1593ea18-2f2f-4ab4-83fb-6ccc0bec8a90", Identity: "G"},

		// lands
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Exotic Orchard", OracleID: "27b047e3-0d41-45e2-98e9-9391d7923a1e", Identity: ""},
		{Name: "Path of Ancestry", OracleID: "b473e293-59e3-4e04-acf2-622604aeb25f", Identity: ""},
		{Name: "Overgrown Tomb", OracleID: "975ec9a3-6f20-4177-8211-82526e092538", Identity: "BG"},
		{Name: "City of Brass", OracleID: "f25351e3-539b-4bbc-b92d-6480acf4d722", Identity: ""},
		{Name: "Woodland Cemetery", OracleID: "c9fe1383-1331-4a58-a45a-3320250221a9", Identity: "BG"},
		{Name: "Llanowar Wastes", OracleID: "32116127-cf96-4a1b-8896-a1ebc087b597", Identity: "BG"},
		{Name: "Undergrowth Stadium", OracleID: "7c69f718-acc8-4851-8e5d-0cbaaa86192c", Identity: "BG"},
		{Name: "Deathcap Glade", OracleID: "f6d24565-5b32-4eff-b2e0-6e2c25516ff0", Identity: "BG"},
		{Name: "Golgari Rot Farm", OracleID: "1b301478-b14f-4ef8-94e6-9647d582eabe", Identity: "BG"},
		{Name: "Twilight Mire", OracleID: "db623754-e078-4030-ba07-818803c348a8", Identity: "BG"},
		{Name: "Swamp", Count: 14, Basic: true},
		{Name: "Forest", Count: 11, Basic: true},
	},
}
