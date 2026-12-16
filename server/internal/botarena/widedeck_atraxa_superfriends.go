package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Council of Walkers (atraxa-superfriends) is one of the wide tables' decks (widedecks.go):
// an evaluation-only list the pickers never offer. Planeswalkers backed by proliferate: Atraxa ticks every loyalty counter up at once.

var atraxaSuperfriends = decks.Deck{
	ID:        "atraxa-superfriends",
	Name:      "Council of Walkers",
	Archetype: "superfriends",
	Identity:  "WUBG",
	Summary:   "Planeswalkers backed by proliferate: Atraxa ticks every loyalty counter up at once.",
	Commander: decks.Card{Name: "Atraxa, Praetors' Voice", OracleID: "7e6b9b59-cd68-4e3c-827b-38833c92d6eb", Identity: "WUBG"},
	Mainboard: []decks.Card{
		// walkers
		{Name: "Elspeth, Storm Slayer", OracleID: "f78af825-023a-42e9-8374-5c52303a1417", Identity: "W"},
		{Name: "Elspeth, Sun's Champion", OracleID: "05e6b243-48a6-4a42-bc5f-413441de9c33", Identity: "W"},
		{Name: "Liliana, Dreadhorde General", OracleID: "5e958212-6a5b-4288-8d31-f1572619d7dc", Identity: "B"},
		{Name: "Ugin, the Ineffable", OracleID: "18bdc181-9592-4147-81fb-7f83ce137f70", Identity: ""},
		{Name: "Tezzeret, Cruel Captain", OracleID: "0eb11b2d-a397-48da-a0f3-9f0f83f42282", Identity: ""},
		{Name: "Teferi, Time Raveler", OracleID: "ae7604bb-4818-45a3-960c-cf3d83f15964", Identity: "WU"},
		{Name: "Vraska, Betrayal's Sting", OracleID: "05d09c55-f551-4cb4-a8d2-4811dccc848d", Identity: "B"},
		{Name: "Ugin, the Spirit Dragon", OracleID: "eecb3047-a563-441a-9175-200421981ac3", Identity: ""},
		{Name: "Ugin, Eye of the Storms", OracleID: "5c58353a-fd60-4528-bf0d-669626cda0b2", Identity: ""},
		{Name: "Nissa, Who Shakes the World", OracleID: "5aa3abf1-d56b-4f42-8c84-7e5a2c15ee0f", Identity: "G"},
		{Name: "The Aetherspark", OracleID: "483c747a-b602-4747-95bc-72c2c17ed509", Identity: ""},
		{Name: "Tezzeret the Seeker", OracleID: "4aeafdf3-7828-4114-8c74-3bd46357caec", Identity: "U"},
		{Name: "The Eternal Wanderer", OracleID: "20a1671d-e8a4-4cf1-87a7-f2f6319f4b9e", Identity: "W"},
		{Name: "Grist, the Hunger Tide", OracleID: "0efb0d7e-dea0-4817-a243-15066e9ef333", Identity: "BG"},
		{Name: "Liliana, Death's Majesty", OracleID: "7fca595e-1902-40fd-a359-622caa612b6a", Identity: "B"},
		{Name: "Oko, Thief of Crowns", OracleID: "60c60923-ff1b-43f7-8768-731499fcffc9", Identity: "UG"},
		{Name: "Garruk, Primal Hunter", OracleID: "298a7e1a-b254-442e-bc1d-2a3e5296d849", Identity: "G"},
		{Name: "Teferi, Master of Time", OracleID: "e802fb53-7cf5-46bc-8a0b-f99cf5c20f74", Identity: "U"},
		{Name: "Liliana of the Dark Realms", OracleID: "92301066-8904-41bc-84bd-4aa286cbab9c", Identity: "B"},
		{Name: "Karn, the Great Creator", OracleID: "a20dd48d-d344-4db1-b0e9-a2b71c3cc9d1", Identity: ""},
		{Name: "Tyvar, Jubilant Brawler", OracleID: "848c2b8f-8086-4047-8ad0-24b701dc4d0d", Identity: "BG"},
		{Name: "Kiora, Behemoth Beckoner", OracleID: "1efe485e-6874-4f4c-b981-e10f41670865", Identity: "UG"},

		// proliferate
		{Name: "Evolution Sage", OracleID: "b45fdeab-00cc-4422-af9f-66f30a880a7c", Identity: "G"},
		{Name: "Thrummingbird", OracleID: "eac94269-4baa-4b8e-a0fd-d6b227d1cde3", Identity: "U"},
		{Name: "Yawgmoth, Thran Physician", OracleID: "a1e232c0-dc38-47be-a5a0-f68bc1d86a29", Identity: "B"},
		{Name: "Ripples of Potential", OracleID: "45bcebd0-5e93-4433-b92f-b4c161d04bd6", Identity: "U"},
		{Name: "Cankerbloom", OracleID: "d5b80895-621a-40df-bf48-6c7295658f21", Identity: "G"},
		{Name: "Tezzeret's Gambit", OracleID: "b33d2b77-f068-4fdc-a1a8-0353a35e3973", Identity: "U"},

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
		{Name: "Talisman of Dominance", OracleID: "4c0a0448-b9d6-43a0-8549-64066dac63f0", Identity: "UB"},

		// removal
		{Name: "Swords to Plowshares", OracleID: "b1544f21-7e98-461b-aed5-e748b0168c52", Identity: "W"},
		{Name: "Path to Exile", OracleID: "d683d985-9888-4d21-8b5f-69e69ce4a03b", Identity: "W"},
		{Name: "Beast Within", OracleID: "7735eeba-693b-47e2-bd51-414379cf1016", Identity: "G"},
		{Name: "Generous Gift", OracleID: "fae37e28-e137-4177-b973-fa8b4dd8f409", Identity: "W"},
		{Name: "Feed the Swarm", OracleID: "5825997b-10d7-4a36-972c-a80ddd90b8ed", Identity: "B"},
		{Name: "Deadly Rollick", OracleID: "0456ec64-2c81-4763-a352-8ff64a4c3d6b", Identity: "B"},
		{Name: "Assassin's Trophy", OracleID: "ac10d218-f9a6-4058-9cda-a15ca1b0b7b5", Identity: "BG"},

		// wipe
		{Name: "Austere Command", OracleID: "09cc8709-fe10-472a-b05c-e89f3523018d", Identity: "W"},
		{Name: "Damnation", OracleID: "d57a8f0b-7989-4db5-8756-6f2690097252", Identity: "B"},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Brainstorm", OracleID: "36cd2364-d113-47d1-b2c4-b088d9eb88dd", Identity: "U"},
		{Name: "Esper Sentinel", OracleID: "5def9f38-0a0b-4e8d-9f9d-29dcb46520b4", Identity: "W"},
		{Name: "Garruk's Uprising", OracleID: "3127ae9b-a7a7-43ec-89d7-688f8445b33d", Identity: "G"},

		// filler
		{Name: "Swiftfoot Boots", OracleID: "c8b143ad-43ec-4e0d-a440-e348daa31391", Identity: ""},
		{Name: "Lightning Greaves", OracleID: "ca204b66-8d0c-431a-8d34-282f7c2d17da", Identity: ""},
		{Name: "Counterspell", OracleID: "cc187110-1148-4090-bbb8-e205694a39f5", Identity: "U"},
		{Name: "Cultivate", OracleID: "8b755881-a72d-4e21-a369-d2924eb4585a", Identity: "G"},
		{Name: "Nature's Lore", OracleID: "78826359-fe63-44ad-adc4-a17ffcd710e4", Identity: "G"},
		{Name: "Heroic Intervention", OracleID: "24882fa2-3fe9-4c1b-aa3d-0e6488b9db27", Identity: "G"},
		{Name: "Rampant Growth", OracleID: "8539f295-5d58-4436-a73a-b9277c4c7795", Identity: "G"},
		{Name: "An Offer You Can't Refuse", OracleID: "234a734b-ba28-4f1b-9d01-3c3e7d516590", Identity: "U"},
		{Name: "Three Visits", OracleID: "1b882a0e-0ede-4d1a-bd1a-9b7cffbcde8e", Identity: "G"},
		{Name: "Kodama's Reach", OracleID: "1593ea18-2f2f-4ab4-83fb-6ccc0bec8a90", Identity: "G"},
		{Name: "Solemn Simulacrum", OracleID: "00c0543c-2a1f-4425-8283-4062d74a1637", Identity: ""},
		{Name: "Arcane Denial", OracleID: "ab1cc360-b9de-48d9-9983-4dfe4a7d2a37", Identity: "U"},

		// lands
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Exotic Orchard", OracleID: "27b047e3-0d41-45e2-98e9-9391d7923a1e", Identity: ""},
		{Name: "Path of Ancestry", OracleID: "b473e293-59e3-4e04-acf2-622604aeb25f", Identity: ""},
		{Name: "Watery Grave", OracleID: "fc9ec820-4245-4a96-b009-5308a818ca58", Identity: "UB"},
		{Name: "Hallowed Fountain", OracleID: "f1750962-a87c-49f6-b731-02ae971ac6ea", Identity: "WU"},
		{Name: "Godless Shrine", OracleID: "73864fcc-1bde-4bc0-831e-2b93e546e417", Identity: "WB"},
		{Name: "Breeding Pool", OracleID: "20283c4a-f1f0-42f0-bc08-6da87474426b", Identity: "UG"},
		{Name: "Overgrown Tomb", OracleID: "975ec9a3-6f20-4177-8211-82526e092538", Identity: "BG"},
		{Name: "Temple Garden", OracleID: "f413a83d-a40d-434c-b20a-4c707c0527fa", Identity: "WG"},
		{Name: "Glacial Fortress", OracleID: "027dd013-baa7-4111-b3c9-f4d1414e9c45", Identity: "WU"},
		{Name: "Sunken Hollow", OracleID: "cd2c90ac-2b04-461c-92f3-939871b6b6a3", Identity: "UB"},
		{Name: "Isolated Chapel", OracleID: "7e5d9efe-48a9-434b-bb09-056e0e09cc9a", Identity: "WB"},
		{Name: "City of Brass", OracleID: "f25351e3-539b-4bbc-b92d-6480acf4d722", Identity: ""},
		{Name: "Hinterland Harbor", OracleID: "fb5a3403-7f0b-406c-8c4f-d693be010ca6", Identity: "UG"},
		{Name: "Drowned Catacomb", OracleID: "819fc966-434e-470f-91e9-a38df974ad17", Identity: "UB"},
		{Name: "Prairie Stream", OracleID: "5330e24a-8568-446e-840a-594cd08bd1bc", Identity: "WU"},
		{Name: "Canopy Vista", OracleID: "dcb7e046-f01b-497c-88e5-57794eb30ce5", Identity: "WG"},
		{Name: "Plains", Count: 4, Basic: true},
		{Name: "Island", Count: 4, Basic: true},
		{Name: "Swamp", Count: 5, Basic: true},
		{Name: "Forest", Count: 6, Basic: true},
	},
}
