package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Draw-Go (azorius-counters) is one of the wide tables' decks (widedecks.go):
// an evaluation-only list the pickers never offer. Hold up countermagic, draw cards at instant speed and win with an untapped Dragonlord nobody can target.

var azoriusCounters = decks.Deck{
	ID:        "azorius-counters",
	Name:      "Draw-Go",
	Archetype: "control",
	Identity:  "WU",
	Summary:   "Hold up countermagic, draw cards at instant speed and win with an untapped Dragonlord nobody can target.",
	Commander: decks.Card{Name: "Dragonlord Ojutai", OracleID: "654ff673-4630-4068-9bcf-e88a7877eb58", Identity: "WU"},
	Mainboard: []decks.Card{
		// counter
		{Name: "Counterspell", OracleID: "cc187110-1148-4090-bbb8-e205694a39f5", Identity: "U"},
		{Name: "An Offer You Can't Refuse", OracleID: "234a734b-ba28-4f1b-9d01-3c3e7d516590", Identity: "U"},
		{Name: "Arcane Denial", OracleID: "ab1cc360-b9de-48d9-9983-4dfe4a7d2a37", Identity: "U"},
		{Name: "Negate", OracleID: "3407fe41-fdd3-4119-8f70-4bc4590a379f", Identity: "U"},
		{Name: "Mana Drain", OracleID: "74d3277a-38e5-4732-afed-084a56148f20", Identity: "U"},
		{Name: "Dovin's Veto", OracleID: "1b388371-f9ef-45b4-82a3-ca20a8cd7807", Identity: "WU"},
		{Name: "Force of Negation", OracleID: "ac2173f9-f223-440a-9231-fd98762bdc6f", Identity: "U"},
		{Name: "Flusterstorm", OracleID: "86bf58f2-7f25-4e10-b797-25e0e8e67769", Identity: "U"},
		{Name: "Muddle the Mixture", OracleID: "0826cf7d-7ccc-459b-a92f-29dc169628f8", Identity: "U"},
		{Name: "Spell Pierce", OracleID: "d64b0848-0193-4025-ba62-63ecd8fb9f50", Identity: "U"},
		{Name: "Dispel", OracleID: "6d7be242-a072-40ce-b540-95880506cccd", Identity: "U"},
		{Name: "Rewind", OracleID: "bb27bfdf-fe8d-45bd-ad62-8118dce06eda", Identity: "U"},
		{Name: "Three Steps Ahead", OracleID: "282dfeaa-6243-4f92-838a-5cb54fa85184", Identity: "U"},
		{Name: "Unwind", OracleID: "e38b8ecb-e7ae-474d-b6a4-29cc1aa8ccd9", Identity: "U"},
		{Name: "Flare of Denial", OracleID: "437cfd16-94bc-43ba-afd8-e9e9d028a4ca", Identity: "U"},

		// flash
		{Name: "Hullbreaker Horror", OracleID: "d4a84e78-d9b9-4c67-8a4b-4329e65f0f15", Identity: "U"},
		{Name: "Faerie Mastermind", OracleID: "a984db23-40ea-428d-829f-e944267280f8", Identity: "U"},
		{Name: "Archivist of Oghma", OracleID: "08b13e1f-27ca-40a8-b5ed-88ac933d24bf", Identity: "W"},
		{Name: "Valley Floodcaller", OracleID: "4879c8f0-8832-4290-bc71-9838940f75cd", Identity: "U"},
		{Name: "High Fae Trickster", OracleID: "28c1a4a0-f58c-4d07-a918-51ff8a74f050", Identity: "U"},
		{Name: "Enduring Curiosity", OracleID: "9d2460c3-8eeb-4f35-b6f6-748c478664c7", Identity: "U"},
		{Name: "Wan Shi Tong, Librarian", OracleID: "2bace3ea-7d28-4a1c-857a-d3c3a1c11b59", Identity: "U"},
		{Name: "Liberator, Urza's Battlethopter", OracleID: "798a4a6f-7443-4e8e-afcb-0a694fdfcbb3", Identity: ""},
		{Name: "Shimmer Myr", OracleID: "e110ee80-37af-4989-a5fb-95d51dc7f102", Identity: ""},

		// spells
		{Name: "Brainstorm", OracleID: "36cd2364-d113-47d1-b2c4-b088d9eb88dd", Identity: "U"},
		{Name: "Frantic Search", OracleID: "16e015b2-f8a3-4b1a-80be-58a8f5fb5e8c", Identity: "U"},
		{Name: "Ponder", OracleID: "02090581-61aa-4348-ad57-451be8ee91c2", Identity: "U"},
		{Name: "Windfall", OracleID: "08becc07-28bc-4a2f-a6b0-28a2998d2f50", Identity: "U"},
		{Name: "Preordain", OracleID: "ac641490-ca14-48d7-8cc4-b69ce984befa", Identity: "U"},
		{Name: "Opt", OracleID: "713332c1-5bd8-400f-bfff-c1ca0697a043", Identity: "U"},
		{Name: "Consider", OracleID: "4c9bcba6-87b5-4fb3-97ee-6fe5b739337d", Identity: "U"},
		{Name: "Dawn's Truce", OracleID: "37c06f89-db36-4937-9404-2b07cd22e1a6", Identity: "W"},
		{Name: "Gitaxian Probe", OracleID: "1d67f5ff-1fce-45e5-b6a1-416c569351e2", Identity: "U"},
		{Name: "Reprieve", OracleID: "f0449cbd-855c-4c20-a1f5-f76a395d8d39", Identity: "W"},

		// ramp
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Fellwar Stone", OracleID: "95560508-7ac9-4be9-8a3f-3c7d5b52807b", Identity: ""},
		{Name: "Thought Vessel", OracleID: "9965d9c5-2ebf-4a6c-930e-55c5890979be", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Chromatic Lantern", OracleID: "539f5396-d99a-417d-a84c-dff7930b5900", Identity: ""},
		{Name: "Talisman of Progress", OracleID: "00e35322-1a9a-41e3-9ce1-359c8eaa3bc7", Identity: "WU"},
		{Name: "Thran Dynamo", OracleID: "a699c663-8131-4045-9265-a83e86609374", Identity: ""},
		{Name: "Azorius Signet", OracleID: "e018773f-95b3-49a3-9674-6f04ddef2092", Identity: "WU"},
		{Name: "Ornithopter of Paradise", OracleID: "3a940dfa-a026-4969-8981-ef90cdfbe9ef", Identity: ""},

		// removal
		{Name: "Swords to Plowshares", OracleID: "b1544f21-7e98-461b-aed5-e748b0168c52", Identity: "W"},
		{Name: "Path to Exile", OracleID: "d683d985-9888-4d21-8b5f-69e69ce4a03b", Identity: "W"},
		{Name: "Generous Gift", OracleID: "fae37e28-e137-4177-b973-fa8b4dd8f409", Identity: "W"},
		{Name: "Pongify", OracleID: "05849bd6-8f38-4031-be2b-e2aa03beb8cc", Identity: "U"},
		{Name: "Stroke of Midnight", OracleID: "9a107e48-3d50-4941-95b1-10f2b29a4245", Identity: "W"},
		{Name: "Rapid Hybridization", OracleID: "06692cd9-ac2f-4a32-8fd1-043ba3c0fe71", Identity: "U"},
		{Name: "Reality Shift", OracleID: "70dc830e-d05b-4fc7-88dd-879e140b3fbf", Identity: "U"},
		{Name: "Resculpt", OracleID: "814e321d-16fd-4f7b-a8d8-2b089be76f2c", Identity: "U"},

		// wipe
		{Name: "Austere Command", OracleID: "09cc8709-fe10-472a-b05c-e89f3523018d", Identity: "W"},
		{Name: "Supreme Verdict", OracleID: "0230de18-8d15-4cfa-9d42-7ccddd9f9570", Identity: "WU"},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Esper Sentinel", OracleID: "5def9f38-0a0b-4e8d-9f9d-29dcb46520b4", Identity: "W"},
		{Name: "Mystic Remora", OracleID: "8a52f3c0-2552-4425-b2e3-5496eb2232a7", Identity: "U"},
		{Name: "Archmage Emeritus", OracleID: "8305d576-21d8-4ce7-8eda-a7cd9793aca5", Identity: "U"},
		{Name: "Psychosis Crawler", OracleID: "2876e74f-a242-4995-9702-0b737a1ab67a", Identity: ""},
		{Name: "Welcoming Vampire", OracleID: "605c1ee0-5e8a-4e0a-a99b-42a38873f822", Identity: "W"},

		// filler
		{Name: "Swiftfoot Boots", OracleID: "c8b143ad-43ec-4e0d-a440-e348daa31391", Identity: ""},
		{Name: "Lightning Greaves", OracleID: "ca204b66-8d0c-431a-8d34-282f7c2d17da", Identity: ""},

		// lands
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Exotic Orchard", OracleID: "27b047e3-0d41-45e2-98e9-9391d7923a1e", Identity: ""},
		{Name: "Path of Ancestry", OracleID: "b473e293-59e3-4e04-acf2-622604aeb25f", Identity: ""},
		{Name: "Hallowed Fountain", OracleID: "f1750962-a87c-49f6-b731-02ae971ac6ea", Identity: "WU"},
		{Name: "Glacial Fortress", OracleID: "027dd013-baa7-4111-b3c9-f4d1414e9c45", Identity: "WU"},
		{Name: "City of Brass", OracleID: "f25351e3-539b-4bbc-b92d-6480acf4d722", Identity: ""},
		{Name: "Prairie Stream", OracleID: "5330e24a-8568-446e-840a-594cd08bd1bc", Identity: "WU"},
		{Name: "Adarkar Wastes", OracleID: "d5ad26cc-2bdb-46b7-b8bf-dd099d5fa09b", Identity: "WU"},
		{Name: "Sea of Clouds", OracleID: "672e190d-8ea0-4a2e-b74f-5d35304631e4", Identity: "WU"},
		{Name: "Deserted Beach", OracleID: "f0ec8681-da50-466b-8cdd-1dc710deccd9", Identity: "WU"},
		{Name: "Temple of Enlightenment", OracleID: "89f43e27-790b-4ca1-8ba7-0882b31e0783", Identity: "WU"},
		{Name: "Plains", Count: 6, Basic: true},
		{Name: "Island", Count: 20, Basic: true},
	},
}
