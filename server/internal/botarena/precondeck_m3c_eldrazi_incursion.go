package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Eldrazi Incursion (m3c-eldrazi-incursion) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Modern Horizons 3 Commander
// (m3c) cards in the dump. Eldrazi: Spawn and Scions ramp into colorless titans.

var preconM3cEldraziIncursion = decks.Deck{
	ID:        "m3c-eldrazi-incursion",
	Name:      "Eldrazi Incursion",
	Archetype: "eldrazi",
	Identity:  "WUBRG",
	Summary:   "Eldrazi: Spawn and Scions ramp into colorless titans.",
	Commander: decks.Card{Name: "Ulalek, Fused Atrocity", OracleID: "9f6828e3-39d9-45d9-9bf1-0e3737a0321e", Identity: "WUBRG"},
	Mainboard: []decks.Card{
		// set
		{Name: "Eldritch Immunity", OracleID: "7dce1e8c-5cfd-4626-9f23-7bb3f1b10c1e", Identity: ""},
		{Name: "Dreamstone Hedron", OracleID: "0e2575be-c596-4c8c-bf07-7941ca065721", Identity: ""},
		{Name: "Endbringer", OracleID: "db1ea6e0-4076-49dd-92f7-7e6d7eb65a27", Identity: ""},
		{Name: "Eldrazi Confluence", OracleID: "01160cb5-6d83-4317-9522-74083b3a83bb", Identity: ""},
		{Name: "Spawnbed Protector", OracleID: "256a7f54-0e8e-4d22-a0f7-ff2830e8884e", Identity: ""},
		{Name: "Eldrazi Displacer", OracleID: "9b1f552a-bddc-4fcb-ac67-b4a65b2f48ba", Identity: "W"},
		{Name: "Ulamog's Dreadsire", OracleID: "2afefaab-c614-4fca-afba-d8d206d9a8b9", Identity: ""},
		{Name: "Sifter of Skulls", OracleID: "688e5e19-8f28-45c4-ace4-a38144f494f1", Identity: "B"},
		{Name: "Hideous Taskmaster", OracleID: "8f48c43e-fa70-4c4f-bb88-be0526303453", Identity: "R"},
		{Name: "Benthic Anomaly", OracleID: "c12e2563-4ad4-4637-b9ae-72f23cca31d8", Identity: "U"},
		{Name: "Chittering Dispatcher", OracleID: "c1b276b7-f1b3-4f6f-b6a2-1315d805e0f2", Identity: "G"},
		{Name: "Azlask, the Swelling Scourge", OracleID: "55bc7f55-f73b-40b5-8912-9bf76c129ccc", Identity: "WUBRG"},
		{Name: "Deepfathom Skulker", OracleID: "a09a4556-8913-495c-8768-e05413c48f0b", Identity: "U"},
		{Name: "Drowner of Hope", OracleID: "2b3f2e85-5ea4-44d6-86e8-e8ce6d4f98c0", Identity: "U"},
		{Name: "Angelic Aberration", OracleID: "60d0c941-39f6-4144-abef-02b0a84d602e", Identity: "W"},
		{Name: "Vile Redeemer", OracleID: "a7a88bcc-eac2-4f74-804f-b49d16560184", Identity: "G"},
		{Name: "Mystic Forge", OracleID: "994bc16d-fdc6-475c-96df-beeb4d5aa03e", Identity: ""},
		{Name: "Ugin, the Ineffable", OracleID: "18bdc181-9592-4147-81fb-7f83ce137f70", Identity: ""},
		{Name: "Oblivion Sower", OracleID: "d39b9f64-dc9b-413f-8d05-e21ef46d6756", Identity: ""},
		{Name: "Selective Obliteration", OracleID: "9f95027a-5f04-48b4-99a0-8913be3a520a", Identity: ""},
		{Name: "Cayth, Famed Mechanist", OracleID: "d18a014e-16a0-4641-9546-ff3729437eed", Identity: "WUR"},
		{Name: "Conversion Apparatus", OracleID: "931d3dcb-4bbb-4f1a-95e2-7e315faf4158", Identity: ""},
		{Name: "Stone Idol Generator", OracleID: "411c3636-a5b3-42fa-8020-ceacf581a4f3", Identity: ""},
		{Name: "Bismuth Mindrender", OracleID: "12b859f8-36f3-43cd-b537-6e07857b247e", Identity: "B"},
		{Name: "Mutated Cultist", OracleID: "5168be9b-ffca-41c5-a944-92a1a2e30779", Identity: "B"},
		{Name: "Kozilek's Return", OracleID: "6caafe5a-884d-49e8-a62a-7bf609f0ce53", Identity: "R"},
		{Name: "Inversion Behemoth", OracleID: "fedcb737-723b-4a38-b86c-dad6ac7bec7b", Identity: ""},
		{Name: "Ulamog's Nullifier", OracleID: "bd213210-42d1-49af-9959-08188abe692a", Identity: "UB"},
		{Name: "Eternal Witness", OracleID: "30b24e8e-3b0e-4d8e-90f3-f66eb7c1858c", Identity: "G"},
		{Name: "Sylvan Scrying", OracleID: "ee24bf27-484d-4e1c-998e-6a74e3d3f6c4", Identity: "G"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Cultivate", OracleID: "8b755881-a72d-4e21-a369-d2924eb4585a", Identity: "G"},
		{Name: "Thought Vessel", OracleID: "9965d9c5-2ebf-4a6c-930e-55c5890979be", Identity: ""},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Arcane Denial", OracleID: "ab1cc360-b9de-48d9-9983-4dfe4a7d2a37", Identity: "U"},
		{Name: "Brainstorm", OracleID: "36cd2364-d113-47d1-b2c4-b088d9eb88dd", Identity: "U"},
		{Name: "Garruk's Uprising", OracleID: "3127ae9b-a7a7-43ec-89d7-688f8445b33d", Identity: "G"},
		{Name: "Frantic Search", OracleID: "16e015b2-f8a3-4b1a-80be-58a8f5fb5e8c", Identity: "U"},

		// removal
		{Name: "Swords to Plowshares", OracleID: "b1544f21-7e98-461b-aed5-e748b0168c52", Identity: "W"},
		{Name: "Path to Exile", OracleID: "d683d985-9888-4d21-8b5f-69e69ce4a03b", Identity: "W"},
		{Name: "Beast Within", OracleID: "7735eeba-693b-47e2-bd51-414379cf1016", Identity: "G"},
		{Name: "Abrade", OracleID: "f9db72dc-9a5b-48a4-a86e-7464d9a2166a", Identity: "R"},
		{Name: "Anguished Unmaking", OracleID: "ad09b3c3-c8e7-481c-8c45-e7f234935117", Identity: "WB"},

		// wipe
		{Name: "Toxic Deluge", OracleID: "afaef788-34d1-460b-b884-9d7ae6ddeb18", Identity: "B"},

		// theme
		{Name: "Talisman of Dominance", OracleID: "4c0a0448-b9d6-43a0-8549-64066dac63f0", Identity: "UB"},
		{Name: "Thran Dynamo", OracleID: "a699c663-8131-4045-9265-a83e86609374", Identity: ""},
		{Name: "Talisman of Creativity", OracleID: "14d2979d-5728-42d7-a027-0eb1f754655d", Identity: "UR"},
		{Name: "Talisman of Indulgence", OracleID: "1d9aeaaa-66f6-41cb-9bac-162d6fd8662c", Identity: "BR"},
		{Name: "Black Market Connections", OracleID: "d2664f28-49e1-46f8-a863-b217e961a57c", Identity: "B"},
		{Name: "Talisman of Hierarchy", OracleID: "b693c3de-2eaf-4850-b405-e79d00adefda", Identity: "WB"},
		{Name: "Talisman of Progress", OracleID: "00e35322-1a9a-41e3-9ce1-359c8eaa3bc7", Identity: "WU"},
		{Name: "Talisman of Conviction", OracleID: "6c326439-5620-4ec6-a56a-fe9c3d5d2a46", Identity: "WR"},
		{Name: "Everflowing Chalice", OracleID: "0a79237e-0811-4a8a-bd4d-db3ca91bff22", Identity: ""},
		{Name: "Hedron Archive", OracleID: "32263baa-d3f0-463f-92b3-4e9938476add", Identity: ""},
		{Name: "Forsaken Monument", OracleID: "7777fab1-df3f-467f-b9e2-46dd2bd2166e", Identity: ""},
		{Name: "Palladium Myr", OracleID: "7b0767b8-b504-456e-93bd-218502f73b3d", Identity: ""},
		{Name: "Talisman of Curiosity", OracleID: "8c34b089-aad1-476e-958a-3077bf1bbb51", Identity: "UG"},
		{Name: "Talisman of Resilience", OracleID: "42b8aa14-10bc-4bd6-88d9-4bb287eadd19", Identity: "BG"},
		{Name: "Talisman of Impulse", OracleID: "f2ccc9e8-8e92-4f8c-8728-8c748630e0dd", Identity: "RG"},
		{Name: "Pawn of Ulamog", OracleID: "9bcaf141-1f1f-491f-aced-13dc093b9e2c", Identity: "B"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Urza's Tower", OracleID: "32fbb638-ab14-4e8b-a07a-d4c44e3496f2", Identity: ""},
		{Name: "Urza's Mine", OracleID: "33e85a8a-86df-4cdc-a9cc-8cbabe92c3c0", Identity: ""},
		{Name: "Urza's Power Plant", OracleID: "e11966cd-2ee3-4df4-b099-abf42dcdf0db", Identity: ""},
		{Name: "Shrine of the Forsaken Gods", OracleID: "8ea46945-d5ab-4209-b473-4769e7b8b962", Identity: ""},
		{Name: "Path of Ancestry", OracleID: "b473e293-59e3-4e04-acf2-622604aeb25f", Identity: ""},
		{Name: "Sulfur Falls", OracleID: "6a6c5e17-6465-4a1f-9d63-8a3ce2edc522", Identity: "UR"},
		{Name: "Clifftop Retreat", OracleID: "d7faa3c8-46cf-46b2-bfa4-89000307cf18", Identity: "WR"},
		{Name: "Dragonskull Summit", OracleID: "63398c02-6fb1-481d-9d9f-81063532fbc0", Identity: "BR"},
		{Name: "Glacial Fortress", OracleID: "027dd013-baa7-4111-b3c9-f4d1414e9c45", Identity: "WU"},
		{Name: "Sunken Hollow", OracleID: "cd2c90ac-2b04-461c-92f3-939871b6b6a3", Identity: "UB"},
		{Name: "Isolated Chapel", OracleID: "7e5d9efe-48a9-434b-bb09-056e0e09cc9a", Identity: "WB"},

		// basics
		{Name: "Plains", Count: 4, Basic: true},
		{Name: "Island", Count: 5, Basic: true},
		{Name: "Swamp", Count: 7, Basic: true},
		{Name: "Mountain", Count: 3, Basic: true},
		{Name: "Forest", Count: 5, Basic: true},
	},
}
