package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Open Hands (group-hug) is one of the wide tables' decks (widedecks.go):
// an evaluation-only list the pickers never offer. Everyone draws and everyone ramps, while Propaganda and fogs keep the attackers off Kynaios and Tiro.

var groupHug = decks.Deck{
	ID:        "group-hug",
	Name:      "Open Hands",
	Archetype: "group hug",
	Identity:  "WURG",
	Summary:   "Everyone draws and everyone ramps, while Propaganda and fogs keep the attackers off Kynaios and Tiro.",
	Commander: decks.Card{Name: "Kynaios and Tiro of Meletis", OracleID: "53ee4254-fef7-49ec-aafc-0320987764e6", Identity: "WURG"},
	Mainboard: []decks.Card{
		// hug
		{Name: "Faerie Mastermind", OracleID: "a984db23-40ea-428d-829f-e944267280f8", Identity: "U"},
		{Name: "Scrawling Crawler", OracleID: "1d60c80d-9a95-4051-bbf7-02ca51ee1be2", Identity: ""},
		{Name: "Howling Mine", OracleID: "d26b27db-a567-4631-b4b6-7294222fbdd1", Identity: ""},
		{Name: "Descent into Avernus", OracleID: "1313da2f-92bb-4862-9153-373972cc1520", Identity: "R"},
		{Name: "Cut a Deal", OracleID: "8b5cffd5-5db3-4151-9275-d91387554412", Identity: "W"},
		{Name: "Alexios, Deimos of Kosmos", OracleID: "81c6c4f0-81ad-463c-a42b-60a73e6d70f3", Identity: "R"},
		{Name: "Rites of Flourishing", OracleID: "7080fb43-5d93-41f5-87d3-bc1801805ea0", Identity: "G"},
		{Name: "Kami of the Crescent Moon", OracleID: "38cfe4a0-6ead-435b-9f86-928205c0a52c", Identity: "U"},
		{Name: "Dictate of Kruphix", OracleID: "be74a4c1-d569-4203-b28a-3e2ac6a82990", Identity: "U"},
		{Name: "Temple Bell", OracleID: "fc8032e9-c83a-4cf9-92e1-b1d2d9642695", Identity: ""},
		{Name: "Tempt with Bunnies", OracleID: "6874be51-623d-4eaf-a67a-2fcbb9a8ceca", Identity: "W"},
		{Name: "Selvala, Explorer Returned", OracleID: "b628a39b-c923-473d-900a-1617f47ecb76", Identity: "WG"},
		{Name: "Horn of Greed", OracleID: "b8181d53-1954-4f46-8670-8696440208e8", Identity: ""},
		{Name: "Kwain, Itinerant Meddler", OracleID: "ce6a85b5-e249-4582-a6be-ce200da5fd53", Identity: "WU"},
		{Name: "Agitator Ant", OracleID: "abe377f8-35f0-4dea-a681-91d31a36815c", Identity: "R"},
		{Name: "Folio of Fancies", OracleID: "9030d508-5cfe-46ed-954b-21d970bc3b5a", Identity: "U"},
		{Name: "Struggle for Project Purity", OracleID: "5958e9e3-9457-48e1-afc1-a5c89e3b0ed0", Identity: "U"},
		{Name: "Orzhov Advokist", OracleID: "d5e9942e-096f-433f-8668-4b594f3c1b02", Identity: "W"},

		// fog
		{Name: "Fog", OracleID: "27e9db49-7af7-4bef-ad4c-bf5dfb92030d", Identity: "G"},
		{Name: "Spore Frog", OracleID: "97db6c39-e690-49b6-93a6-e51b8dfad10b", Identity: "G"},
		{Name: "Arachnogenesis", OracleID: "b655bee5-52d3-467e-b16c-cfc2edf2b1a1", Identity: "G"},

		// pillow
		{Name: "Propaganda", OracleID: "ea9709b6-4c37-4d5a-b04d-cd4c42e4f9dd", Identity: "U"},
		{Name: "Ghostly Prison", OracleID: "e828b189-0e8f-43b8-b909-4c23e742e028", Identity: "W"},
		{Name: "Sphere of Safety", OracleID: "92f6c063-a740-4c3c-a60a-569fd298854d", Identity: "W"},
		{Name: "Promise of Loyalty", OracleID: "e1d294e8-67b1-4a4a-86b8-f98f28a327d9", Identity: "W"},
		{Name: "Windborn Muse", OracleID: "75e09ac6-d789-4c4d-9aca-845d68f3899f", Identity: "W"},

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
		{Name: "Swords to Plowshares", OracleID: "b1544f21-7e98-461b-aed5-e748b0168c52", Identity: "W"},
		{Name: "Path to Exile", OracleID: "d683d985-9888-4d21-8b5f-69e69ce4a03b", Identity: "W"},
		{Name: "Beast Within", OracleID: "7735eeba-693b-47e2-bd51-414379cf1016", Identity: "G"},
		{Name: "Generous Gift", OracleID: "fae37e28-e137-4177-b973-fa8b4dd8f409", Identity: "W"},
		{Name: "Vandalblast", OracleID: "3567c3c8-b3c7-45b7-935b-b1fdbc973720", Identity: "R"},
		{Name: "Abrade", OracleID: "f9db72dc-9a5b-48a4-a86e-7464d9a2166a", Identity: "R"},

		// wipe
		{Name: "Austere Command", OracleID: "09cc8709-fe10-472a-b05c-e89f3523018d", Identity: "W"},
		{Name: "Supreme Verdict", OracleID: "0230de18-8d15-4cfa-9d42-7ccddd9f9570", Identity: "WU"},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Brainstorm", OracleID: "36cd2364-d113-47d1-b2c4-b088d9eb88dd", Identity: "U"},
		{Name: "Esper Sentinel", OracleID: "5def9f38-0a0b-4e8d-9f9d-29dcb46520b4", Identity: "W"},
		{Name: "Garruk's Uprising", OracleID: "3127ae9b-a7a7-43ec-89d7-688f8445b33d", Identity: "G"},
		{Name: "Frantic Search", OracleID: "16e015b2-f8a3-4b1a-80be-58a8f5fb5e8c", Identity: "U"},

		// filler
		{Name: "Swiftfoot Boots", OracleID: "c8b143ad-43ec-4e0d-a440-e348daa31391", Identity: ""},
		{Name: "Lightning Greaves", OracleID: "ca204b66-8d0c-431a-8d34-282f7c2d17da", Identity: ""},
		{Name: "Counterspell", OracleID: "cc187110-1148-4090-bbb8-e205694a39f5", Identity: "U"},
		{Name: "Cultivate", OracleID: "8b755881-a72d-4e21-a369-d2924eb4585a", Identity: "G"},
		{Name: "Blasphemous Act", OracleID: "7a2484a9-04fd-41a0-8224-610c1c07ed10", Identity: "R"},
		{Name: "Nature's Lore", OracleID: "78826359-fe63-44ad-adc4-a17ffcd710e4", Identity: "G"},
		{Name: "Heroic Intervention", OracleID: "24882fa2-3fe9-4c1b-aa3d-0e6488b9db27", Identity: "G"},
		{Name: "Rampant Growth", OracleID: "8539f295-5d58-4436-a73a-b9277c4c7795", Identity: "G"},
		{Name: "Chaos Warp", OracleID: "07a0cba9-8768-4fd9-a3d5-b0f83b4bf8e8", Identity: "R"},
		{Name: "An Offer You Can't Refuse", OracleID: "234a734b-ba28-4f1b-9d01-3c3e7d516590", Identity: "U"},
		{Name: "Three Visits", OracleID: "1b882a0e-0ede-4d1a-bd1a-9b7cffbcde8e", Identity: "G"},
		{Name: "Kodama's Reach", OracleID: "1593ea18-2f2f-4ab4-83fb-6ccc0bec8a90", Identity: "G"},
		{Name: "Solemn Simulacrum", OracleID: "00c0543c-2a1f-4425-8283-4062d74a1637", Identity: ""},
		{Name: "Arcane Denial", OracleID: "ab1cc360-b9de-48d9-9983-4dfe4a7d2a37", Identity: "U"},

		// lands
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Exotic Orchard", OracleID: "27b047e3-0d41-45e2-98e9-9391d7923a1e", Identity: ""},
		{Name: "Path of Ancestry", OracleID: "b473e293-59e3-4e04-acf2-622604aeb25f", Identity: ""},
		{Name: "Hallowed Fountain", OracleID: "f1750962-a87c-49f6-b731-02ae971ac6ea", Identity: "WU"},
		{Name: "Breeding Pool", OracleID: "20283c4a-f1f0-42f0-bc08-6da87474426b", Identity: "UG"},
		{Name: "Steam Vents", OracleID: "17039058-822d-409f-938c-b727a366ba63", Identity: "UR"},
		{Name: "Stomping Ground", OracleID: "16052b52-ade1-406f-a06b-ce7ea607fb63", Identity: "RG"},
		{Name: "Sacred Foundry", OracleID: "45181cb8-2090-4471-ba90-e5a8f04d525f", Identity: "WR"},
		{Name: "Sulfur Falls", OracleID: "6a6c5e17-6465-4a1f-9d63-8a3ce2edc522", Identity: "UR"},
		{Name: "Clifftop Retreat", OracleID: "d7faa3c8-46cf-46b2-bfa4-89000307cf18", Identity: "WR"},
		{Name: "Temple Garden", OracleID: "f413a83d-a40d-434c-b20a-4c707c0527fa", Identity: "WG"},
		{Name: "Glacial Fortress", OracleID: "027dd013-baa7-4111-b3c9-f4d1414e9c45", Identity: "WU"},
		{Name: "Cinder Glade", OracleID: "dfac0258-e148-4d7d-8ded-fc2466d9caa6", Identity: "RG"},
		{Name: "City of Brass", OracleID: "f25351e3-539b-4bbc-b92d-6480acf4d722", Identity: ""},
		{Name: "Hinterland Harbor", OracleID: "fb5a3403-7f0b-406c-8c4f-d693be010ca6", Identity: "UG"},
		{Name: "Prairie Stream", OracleID: "5330e24a-8568-446e-840a-594cd08bd1bc", Identity: "WU"},
		{Name: "Canopy Vista", OracleID: "dcb7e046-f01b-497c-88e5-57794eb30ce5", Identity: "WG"},
		{Name: "Plains", Count: 6, Basic: true},
		{Name: "Island", Count: 5, Basic: true},
		{Name: "Mountain", Count: 2, Basic: true},
		{Name: "Forest", Count: 6, Basic: true},
	},
}
