package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Death Toll (dsc-death-toll) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Duskmourn: House of Horror Commander
// (dsc) cards in the dump. Self-mill and recursion: the graveyard is a second hand.

var preconDscDeathToll = decks.Deck{
	ID:        "dsc-death-toll",
	Name:      "Death Toll",
	Archetype: "graveyard",
	Identity:  "BG",
	Summary:   "Self-mill and recursion: the graveyard is a second hand.",
	Commander: decks.Card{Name: "Winter, Cynical Opportunist", OracleID: "e70a01dd-4dbe-4811-ac93-1c6d0142e06e", Identity: "BG"},
	Mainboard: []decks.Card{
		// set
		{Name: "Grist, the Hunger Tide", OracleID: "0efb0d7e-dea0-4817-a243-15066e9ef333", Identity: "BG"},
		{Name: "Deadbridge Chant", OracleID: "506667b1-7922-4959-a5b3-0f8abe8c3615", Identity: "BG"},
		{Name: "Old Stickfingers", OracleID: "1d85eec2-80db-466c-bd48-d2a12866e8bd", Identity: "BG"},
		{Name: "Ishkanah, Grafwidow", OracleID: "6f4861f4-1b3b-4dbc-b55b-196075d0a693", Identity: "BG"},
		{Name: "Convert to Slime", OracleID: "b4429e71-434e-480c-a8d1-2ad11de8b2d9", Identity: "BG"},
		{Name: "Deathcap Cultivator", OracleID: "26e555f1-e0ed-4b84-8783-1c0c968f462d", Identity: "BG"},
		{Name: "Grim Flayer", OracleID: "21254bdb-7b1f-4ac6-8fdd-f0ac2c35f47d", Identity: "BG"},
		{Name: "Worldspine Wurm", OracleID: "254f87cc-e0c2-484d-b5e8-1ea8c366990c", Identity: "G"},
		{Name: "Cemetery Tampering", OracleID: "9babcd0a-531f-417d-905e-b916a87112bb", Identity: "B"},
		{Name: "Titania, Nature's Force", OracleID: "46c3a69a-4984-40b0-905f-4b0762c7ad72", Identity: "G"},
		{Name: "Demolisher Spawn", OracleID: "17bdd827-2e89-4559-939a-fc5c153189ed", Identity: "G"},
		{Name: "Polluted Cistern // Dim Oubliette", OracleID: "cfcf34ba-b412-447f-b200-d841371c0a1c", Identity: "B"},
		{Name: "Moldgraf Monstrosity", OracleID: "3c4d5392-27cf-492e-9ae1-dee330b82223", Identity: "G"},
		{Name: "Demonic Covenant", OracleID: "393b9d9e-9d71-43e7-aede-eac7f85d2365", Identity: "B"},
		{Name: "Gnarlwood Dryad", OracleID: "e823639f-1308-47f6-9b51-8fd9a682489a", Identity: "G"},
		{Name: "Ursine Monstrosity", OracleID: "647feda9-2876-4430-902f-10dc1f4f99a9", Identity: "G"},
		{Name: "Deluge of Doom", OracleID: "a81fcdf8-59e7-471d-96ce-f87e656572b1", Identity: "B"},
		{Name: "Carrion Grub", OracleID: "c54b375d-a456-4886-96f2-8dc7a0024a5b", Identity: "B"},
		{Name: "Skola Grovedancer", OracleID: "0e3246ef-e0b4-49bc-a715-b69c4b6be461", Identity: "G"},
		{Name: "Obsessive Skinner", OracleID: "e7e59437-cdd0-476a-b1ec-231be4139d31", Identity: "G"},
		{Name: "Rendmaw, Creaking Nest", OracleID: "2207fb3f-45a1-401b-99e9-f75723495c3f", Identity: "BG"},
		{Name: "The Eldest Reborn", OracleID: "44ed4c0c-a012-4895-a547-b04150553bba", Identity: "B"},
		{Name: "Professor Onyx", OracleID: "9df2e909-ed13-456a-9636-7398732009a9", Identity: "B"},
		{Name: "Persistent Constrictor", OracleID: "bf0ee9da-6071-440c-9149-d441f730fcfb", Identity: "B"},
		{Name: "Metamorphosis Fanatic", OracleID: "017aa9b3-a8ea-4588-9c50-e914a7d8e4ee", Identity: "B"},
		{Name: "Mask of Griselbrand", OracleID: "b46da6bd-578c-4040-97c3-0005b78e31be", Identity: "B"},
		{Name: "Yedora, Grave Gardener", OracleID: "1fa20b05-cc06-4fb7-ae76-677a29e2185a", Identity: "G"},
		{Name: "Nightmare Shepherd", OracleID: "b8ee0dfc-f588-43b6-ab96-f3a3c58a8a3d", Identity: "B"},
		{Name: "Mulch", OracleID: "12c03a03-36bf-487e-b8be-e55399525da5", Identity: "G"},
		{Name: "Whisperwood Elemental", OracleID: "8ec7c7ce-23a5-4ba7-8cfd-4caf8601a9c8", Identity: "G"},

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
		{Name: "Black Market Connections", OracleID: "d2664f28-49e1-46f8-a863-b217e961a57c", Identity: "B"},
		{Name: "Wayfarer's Bauble", OracleID: "31f15274-301b-47c5-ba19-0ced04520878", Identity: ""},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Garruk's Uprising", OracleID: "3127ae9b-a7a7-43ec-89d7-688f8445b33d", Identity: "G"},
		{Name: "Phyrexian Arena", OracleID: "ee579a32-a048-4335-b966-231ba731cdea", Identity: "B"},
		{Name: "Deadly Dispute", OracleID: "457af74a-02b3-4659-846d-63e482667f34", Identity: "B"},
		{Name: "Night's Whisper", OracleID: "7ffae8f8-3006-4969-a339-6d30678f87ea", Identity: "B"},
		{Name: "Beast Whisperer", OracleID: "5da7eea8-bb9e-47ce-a554-8a1ee058bd7a", Identity: "G"},

		// removal
		{Name: "Beast Within", OracleID: "7735eeba-693b-47e2-bd51-414379cf1016", Identity: "G"},
		{Name: "Infernal Grasp", OracleID: "94f0a572-e91c-4b56-a5d1-6cbbeabd210d", Identity: "B"},
		{Name: "Withering Torment", OracleID: "ffce81c5-1b58-4882-a4e7-6f8d7cb170de", Identity: "B"},
		{Name: "Putrefy", OracleID: "9b271430-f53d-42d6-a547-2f286dd9bcb6", Identity: "BG"},
		{Name: "Walking Ballista", OracleID: "4b515bb0-f275-4400-8032-3173b799ab40", Identity: ""},
		{Name: "Bitter Triumph", OracleID: "776341cb-d2ec-423f-9250-92dc8bd8d503", Identity: "B"},
		{Name: "Tear Asunder", OracleID: "610af0f7-b5e3-43fb-9d02-7c59bd99034c", Identity: "BG"},

		// wipe
		{Name: "Toxic Deluge", OracleID: "afaef788-34d1-460b-b884-9d7ae6ddeb18", Identity: "B"},

		// theme
		{Name: "Eternal Witness", OracleID: "30b24e8e-3b0e-4d8e-90f3-f66eb7c1858c", Identity: "G"},
		{Name: "Pitiless Plunderer", OracleID: "a784481f-eccb-4112-bb38-04a659319660", Identity: "B"},
		{Name: "Zulaport Cutthroat", OracleID: "76b003e0-15af-4f22-bdf2-1ade5430964a", Identity: "B"},
		{Name: "Aftermath Analyst", OracleID: "374e54d8-8e73-4268-9dde-c28c77bbbf32", Identity: "G"},
		{Name: "Guardian Project", OracleID: "4f9e07ae-6341-4b46-9f77-f17ab659d266", Identity: "G"},
		{Name: "Conduit of Worlds", OracleID: "ed14be15-8f8d-4fe3-a147-f5da8ed873bf", Identity: "G"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Tainted Wood", OracleID: "fa6d05a1-3df4-4751-b1a0-8d9693faec73", Identity: "BG"},
		{Name: "Obscura Storefront", OracleID: "dc31a6f8-6228-4a25-b937-5d8d78514333", Identity: ""},
		{Name: "Leechridden Swamp", OracleID: "d83c86c1-126d-49e9-9b13-9e55784c49c5", Identity: "B"},
		{Name: "Darkmoss Bridge", OracleID: "2065cada-4078-41c4-9e06-2460d2a2e8ee", Identity: "BG"},
		{Name: "Woodland Cemetery", OracleID: "c9fe1383-1331-4a58-a45a-3320250221a9", Identity: "BG"},
		{Name: "Golgari Rot Farm", OracleID: "1b301478-b14f-4ef8-94e6-9647d582eabe", Identity: "BG"},
		{Name: "Temple of Malady", OracleID: "dc55421f-dee8-4263-9df0-2365df5f14bb", Identity: "BG"},
		{Name: "Necroblossom Snarl", OracleID: "761ee6f9-b0fa-43c9-8d1f-9591ea18e52d", Identity: "BG"},

		// basics
		{Name: "Swamp", Count: 12, Basic: true},
		{Name: "Forest", Count: 15, Basic: true},
	},
}
