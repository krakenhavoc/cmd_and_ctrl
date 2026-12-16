package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Blood Ties (mardu-vampires) is one of the wide tables' decks (widedecks.go):
// an evaluation-only list the pickers never offer. Edgar makes a Vampire for every Vampire cast, and drain and lifelink finish the job.

var marduVampires = decks.Deck{
	ID:        "mardu-vampires",
	Name:      "Blood Ties",
	Archetype: "tribal",
	Identity:  "WBR",
	Summary:   "Edgar makes a Vampire for every Vampire cast, and drain and lifelink finish the job.",
	Commander: decks.Card{Name: "Edgar Markov", OracleID: "41e2790d-49f5-4e98-b8d9-04179f47f13a", Identity: "WBR"},
	Mainboard: []decks.Card{
		// vampires
		{Name: "Blood Artist", OracleID: "310f141c-7f37-4729-aed6-dd9c09db448d", Identity: "B"},
		{Name: "Viscera Seer", OracleID: "f82a4e85-526d-4456-b700-7760043a31be", Identity: "B"},
		{Name: "Welcoming Vampire", OracleID: "605c1ee0-5e8a-4e0a-a99b-42a38873f822", Identity: "W"},
		{Name: "Vito, Thorn of the Dusk Rose", OracleID: "7336a541-3ae9-4ab2-acb8-f574c0a5b3a9", Identity: "B"},
		{Name: "Bloodthirsty Conqueror", OracleID: "fd505c02-c59e-476d-8e88-35da862ddc23", Identity: "B"},
		{Name: "Bloodletter of Aclazotz", OracleID: "469956a2-7cd4-4695-b8f4-c841526f160d", Identity: "B"},
		{Name: "Bloodghast", OracleID: "e97f9c2b-b41e-4f36-9245-77c0ac125647", Identity: "B"},
		{Name: "Cruel Celebrant", OracleID: "3ee78cfc-0e9e-4737-a7e2-b42f94228040", Identity: "WB"},
		{Name: "Yahenni, Undying Partisan", OracleID: "fdba89eb-1cf5-46e6-9d09-1adb9bc40fcd", Identity: "B"},
		{Name: "Charismatic Conqueror", OracleID: "3dcc35f3-74dc-46a8-8aa9-3411189f0547", Identity: "W"},
		{Name: "Marauding Blight-Priest", OracleID: "814b87fe-2a75-4ff2-8637-7e69e3fb285b", Identity: "B"},
		{Name: "Twilight Prophet", OracleID: "a3afd8b9-d499-40f7-be41-f8fee6636a1d", Identity: "B"},
		{Name: "Elenda, the Dusk Rose", OracleID: "ce35f262-b93f-4409-8b33-26a7ed7abac8", Identity: "WB"},
		{Name: "Butcher of Malakir", OracleID: "a85197ab-dc94-4b72-9716-8dbdbbe90ff8", Identity: "B"},
		{Name: "Pawn of Ulamog", OracleID: "9bcaf141-1f1f-491f-aced-13dc093b9e2c", Identity: "B"},
		{Name: "Creeping Bloodsucker", OracleID: "0bdddaf9-579a-4588-b5b3-faa189d4bdcc", Identity: "B"},
		{Name: "Drana, Liberator of Malakir", OracleID: "89b24b5f-d837-4274-8877-8ff7dc2708ba", Identity: "B"},
		{Name: "Vengeful Bloodwitch", OracleID: "4cdbc466-42fc-471f-beab-397caec18101", Identity: "B"},
		{Name: "Vampire Nighthawk", OracleID: "feb244f8-bcb1-44cf-9940-2719221a7309", Identity: "B"},
		{Name: "Bartolom\u00e9 del Presidio", OracleID: "f47e4c56-0a0b-422d-bf3d-7a20ee289f15", Identity: "WB"},
		{Name: "Elenda's Hierophant", OracleID: "cb99c675-adc5-4dad-8be8-524f5f921213", Identity: "W"},
		{Name: "Cordial Vampire", OracleID: "d61fb9e8-d05a-481a-a90f-5def300c9abb", Identity: "B"},
		{Name: "Drana and Linvala", OracleID: "7abc2a1b-b758-480b-9415-f8f5369ab52f", Identity: "WB"},
		{Name: "Nighthawk Scavenger", OracleID: "379ed4ec-8f2e-448b-9ed2-a3181e2f877e", Identity: "B"},
		{Name: "Sangromancer", OracleID: "920445ab-0ac2-4de7-bc1c-f5e58eb4424c", Identity: "B"},
		{Name: "Falkenrath Noble", OracleID: "3739b179-bc81-4737-8376-66a57e16b942", Identity: "B"},
		{Name: "Qarsi Revenant", OracleID: "bbea79bc-71d4-4100-92f4-783c2c4b46da", Identity: "B"},
		{Name: "Sanctum Seeker", OracleID: "afb71560-0fc9-4ea5-9d52-d93c17d72519", Identity: "B"},
		{Name: "Captivating Vampire", OracleID: "acd382ee-94fb-4a29-b14e-c2a3c6dde7e0", Identity: "B"},
		{Name: "Indulgent Aristocrat", OracleID: "c7054a2d-2e7b-4487-8fc3-f6a47a716fd3", Identity: "B"},

		// lords
		{Name: "Olivia's Wrath", OracleID: "9aebd891-c8c5-4309-a07b-6cab1b204172", Identity: "B"},
		{Name: "Legion Lieutenant", OracleID: "5fa1b2f0-3ba4-49db-9cb5-b6130e4c255e", Identity: "WB"},
		{Name: "Malakir Bloodwitch", OracleID: "870e199e-1d54-44ec-8e24-f24af93ae9c5", Identity: "B"},

		// ramp
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Fellwar Stone", OracleID: "95560508-7ac9-4be9-8a3f-3c7d5b52807b", Identity: ""},
		{Name: "Thought Vessel", OracleID: "9965d9c5-2ebf-4a6c-930e-55c5890979be", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Chromatic Lantern", OracleID: "539f5396-d99a-417d-a84c-dff7930b5900", Identity: ""},
		{Name: "Talisman of Indulgence", OracleID: "1d9aeaaa-66f6-41cb-9bac-162d6fd8662c", Identity: "BR"},
		{Name: "Talisman of Hierarchy", OracleID: "b693c3de-2eaf-4850-b405-e79d00adefda", Identity: "WB"},
		{Name: "Talisman of Conviction", OracleID: "6c326439-5620-4ec6-a56a-fe9c3d5d2a46", Identity: "WR"},

		// removal
		{Name: "Swords to Plowshares", OracleID: "b1544f21-7e98-461b-aed5-e748b0168c52", Identity: "W"},
		{Name: "Path to Exile", OracleID: "d683d985-9888-4d21-8b5f-69e69ce4a03b", Identity: "W"},
		{Name: "Generous Gift", OracleID: "fae37e28-e137-4177-b973-fa8b4dd8f409", Identity: "W"},
		{Name: "Feed the Swarm", OracleID: "5825997b-10d7-4a36-972c-a80ddd90b8ed", Identity: "B"},
		{Name: "Vandalblast", OracleID: "3567c3c8-b3c7-45b7-935b-b1fdbc973720", Identity: "R"},
		{Name: "Deadly Rollick", OracleID: "0456ec64-2c81-4763-a352-8ff64a4c3d6b", Identity: "B"},
		{Name: "Abrade", OracleID: "f9db72dc-9a5b-48a4-a86e-7464d9a2166a", Identity: "R"},

		// wipe
		{Name: "Austere Command", OracleID: "09cc8709-fe10-472a-b05c-e89f3523018d", Identity: "W"},
		{Name: "Damnation", OracleID: "d57a8f0b-7989-4db5-8756-6f2690097252", Identity: "B"},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Esper Sentinel", OracleID: "5def9f38-0a0b-4e8d-9f9d-29dcb46520b4", Identity: "W"},
		{Name: "Faithless Looting", OracleID: "3d6fa57a-aa53-4b5c-b8af-a7612c823117", Identity: "R"},
		{Name: "Deadly Dispute", OracleID: "457af74a-02b3-4659-846d-63e482667f34", Identity: "B"},

		// filler
		{Name: "Swiftfoot Boots", OracleID: "c8b143ad-43ec-4e0d-a440-e348daa31391", Identity: ""},
		{Name: "Lightning Greaves", OracleID: "ca204b66-8d0c-431a-8d34-282f7c2d17da", Identity: ""},
		{Name: "Blasphemous Act", OracleID: "7a2484a9-04fd-41a0-8224-610c1c07ed10", Identity: "R"},
		{Name: "Chaos Warp", OracleID: "07a0cba9-8768-4fd9-a3d5-b0f83b4bf8e8", Identity: "R"},
		{Name: "Solemn Simulacrum", OracleID: "00c0543c-2a1f-4425-8283-4062d74a1637", Identity: ""},
		{Name: "Toxic Deluge", OracleID: "afaef788-34d1-460b-b884-9d7ae6ddeb18", Identity: "B"},
		{Name: "Deflecting Swat", OracleID: "ae120613-97d6-4393-b39d-c3e6c076f5d6", Identity: "R"},
		{Name: "Phyrexian Arena", OracleID: "ee579a32-a048-4335-b966-231ba731cdea", Identity: "B"},

		// lands
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Exotic Orchard", OracleID: "27b047e3-0d41-45e2-98e9-9391d7923a1e", Identity: ""},
		{Name: "Path of Ancestry", OracleID: "b473e293-59e3-4e04-acf2-622604aeb25f", Identity: ""},
		{Name: "Godless Shrine", OracleID: "73864fcc-1bde-4bc0-831e-2b93e546e417", Identity: "WB"},
		{Name: "Blood Crypt", OracleID: "43985bbc-a0f6-4812-984e-392bc8562633", Identity: "BR"},
		{Name: "Sacred Foundry", OracleID: "45181cb8-2090-4471-ba90-e5a8f04d525f", Identity: "WR"},
		{Name: "Clifftop Retreat", OracleID: "d7faa3c8-46cf-46b2-bfa4-89000307cf18", Identity: "WR"},
		{Name: "Dragonskull Summit", OracleID: "63398c02-6fb1-481d-9d9f-81063532fbc0", Identity: "BR"},
		{Name: "Isolated Chapel", OracleID: "7e5d9efe-48a9-434b-bb09-056e0e09cc9a", Identity: "WB"},
		{Name: "City of Brass", OracleID: "f25351e3-539b-4bbc-b92d-6480acf4d722", Identity: ""},
		{Name: "Smoldering Marsh", OracleID: "390f1b56-264e-4336-83be-dc1fe79bfdcf", Identity: "BR"},
		{Name: "Battlefield Forge", OracleID: "6b75b94e-83b7-457e-ac41-7ca90b5a59aa", Identity: "WR"},
		{Name: "Caves of Koilos", OracleID: "33de01e9-ce5a-42d4-afcb-343cd54a6d80", Identity: "WB"},
		{Name: "Sulfurous Springs", OracleID: "f5c38c01-4a40-469f-91a0-7479daf4e8e7", Identity: "BR"},
		{Name: "Plains", Count: 4, Basic: true},
		{Name: "Swamp", Count: 16, Basic: true},
		{Name: "Mountain", Count: 2, Basic: true},
	},
}
