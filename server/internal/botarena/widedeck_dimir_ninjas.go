package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Shadow Network (dimir-ninjas) is one of the wide tables' decks (widedecks.go):
// an evaluation-only list the pickers never offer. Cheap evasive bodies connect, ninjutsu swaps in a Ninja, and Yuriko reveals the top card for damage.

var dimirNinjas = decks.Deck{
	ID:        "dimir-ninjas",
	Name:      "Shadow Network",
	Archetype: "ninjas",
	Identity:  "UB",
	Summary:   "Cheap evasive bodies connect, ninjutsu swaps in a Ninja, and Yuriko reveals the top card for damage.",
	Commander: decks.Card{Name: "Yuriko, the Tiger's Shadow", OracleID: "a7043fbd-1dfd-42cf-be4b-cc343d0949e5", Identity: "UB"},
	Mainboard: []decks.Card{
		// ninjas
		{Name: "Fallen Shinobi", OracleID: "4fc5f871-a809-4a4a-adfb-eb4cd52837c8", Identity: "UB"},
		{Name: "Nashi, Moon Sage's Scion", OracleID: "d04b6c2c-50fc-464d-9991-230efec70d2b", Identity: "B"},
		{Name: "Prosperous Thief", OracleID: "6d03971a-8365-449a-8fbe-07b5b9bb42dc", Identity: "U"},
		{Name: "Silent-Blade Oni", OracleID: "4f515250-0f1f-4fb7-aa75-b703b81ccd4a", Identity: "UB"},
		{Name: "Silver-Fur Master", OracleID: "60ec735d-c9be-4776-beb7-f603ae22edbf", Identity: "UB"},
		{Name: "Ink-Eyes, Servant of Oni", OracleID: "5d520476-740a-4005-801e-472b24fa6497", Identity: "B"},
		{Name: "Ingenious Infiltrator", OracleID: "354defd2-f63f-4a48-9fd4-2526b3878a84", Identity: "UB"},
		{Name: "Mistblade Shinobi", OracleID: "16856e22-6f9e-4f8e-b4ee-622a7c2ee453", Identity: "U"},
		{Name: "Satoru, the Infiltrator", OracleID: "7555c429-5f2d-4171-b6b0-8e3c8da7f314", Identity: "UB"},
		{Name: "Ninja of the Deep Hours", OracleID: "1f3c2b00-0000-4ae1-9650-9553accac52e", Identity: "U"},
		{Name: "Moon-Circuit Hacker", OracleID: "7cd8b017-8d59-4b55-bb9a-8d8e492ef1ac", Identity: "U"},
		{Name: "Sakashima's Student", OracleID: "afcc68e2-3634-43ce-ae99-dd2ec735d146", Identity: "U"},
		{Name: "Satoru Umezawa", OracleID: "ed1d21ba-ddfe-4f82-9e37-93f9e2c7ba33", Identity: "UB"},
		{Name: "Orochi Soul-Reaver", OracleID: "6d9ab641-ba99-4b27-a84e-8c2ae57a2fc1", Identity: "B"},
		{Name: "Throat Slitter", OracleID: "56f782b7-d46c-4aa1-ae16-66d6401c72ae", Identity: "B"},
		{Name: "Super Shredder", OracleID: "b7ee76bf-d15a-489e-8f05-414788f8f649", Identity: "B"},
		{Name: "Kaito, Bane of Nightmares", OracleID: "fa43077b-5d8b-4fb1-8dda-2a9185e6715e", Identity: "UB"},
		{Name: "Shredder, Shadow Master", OracleID: "ee82947d-1cf0-4c53-84d4-81f81c6201ee", Identity: "B"},
		{Name: "Mist-Syndicate Naga", OracleID: "08109241-690f-4d09-ad2f-1cddab9b3c64", Identity: "U"},
		{Name: "Higure, the Still Wind", OracleID: "01197456-62f1-4bc0-9f2f-127f97f9b05d", Identity: "U"},

		// evasive
		{Name: "Ornithopter of Paradise", OracleID: "3a940dfa-a026-4969-8981-ef90cdfbe9ef", Identity: ""},
		{Name: "Faerie Mastermind", OracleID: "a984db23-40ea-428d-829f-e944267280f8", Identity: "U"},
		{Name: "Baleful Strix", OracleID: "37688720-03de-4eca-a82d-a0afe8d58adc", Identity: "UB"},
		{Name: "Ornithopter", OracleID: "a3a98bc9-caa0-49b7-951c-fe4e4f54e4ba", Identity: ""},
		{Name: "Thrummingbird", OracleID: "eac94269-4baa-4b8e-a0fd-d6b227d1cde3", Identity: "U"},
		{Name: "Ledger Shredder", OracleID: "e9117015-1050-44dd-a46b-e7ffe2085fae", Identity: "U"},
		{Name: "Wan Shi Tong, Librarian", OracleID: "2bace3ea-7d28-4a1c-857a-d3c3a1c11b59", Identity: "U"},
		{Name: "Siren Stormtamer", OracleID: "59c7496b-19a2-478b-b28f-6f153c2458ae", Identity: "U"},
		{Name: "Cloud of Faeries", OracleID: "adc1f3b4-cce7-42c9-a208-dbab1d1924f5", Identity: "U"},
		{Name: "Ghostly Pilferer", OracleID: "fe168bf1-f626-460c-890b-1ce758af01fc", Identity: "U"},

		// ramp
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Fellwar Stone", OracleID: "95560508-7ac9-4be9-8a3f-3c7d5b52807b", Identity: ""},
		{Name: "Thought Vessel", OracleID: "9965d9c5-2ebf-4a6c-930e-55c5890979be", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Chromatic Lantern", OracleID: "539f5396-d99a-417d-a84c-dff7930b5900", Identity: ""},
		{Name: "Talisman of Dominance", OracleID: "4c0a0448-b9d6-43a0-8549-64066dac63f0", Identity: "UB"},
		{Name: "Dimir Signet", OracleID: "7d881c57-0bd9-4c57-aa4a-b10808b86143", Identity: "UB"},

		// removal
		{Name: "Feed the Swarm", OracleID: "5825997b-10d7-4a36-972c-a80ddd90b8ed", Identity: "B"},
		{Name: "Deadly Rollick", OracleID: "0456ec64-2c81-4763-a352-8ff64a4c3d6b", Identity: "B"},
		{Name: "Pongify", OracleID: "05849bd6-8f38-4031-be2b-e2aa03beb8cc", Identity: "U"},
		{Name: "Rapid Hybridization", OracleID: "06692cd9-ac2f-4a32-8fd1-043ba3c0fe71", Identity: "U"},
		{Name: "Infernal Grasp", OracleID: "94f0a572-e91c-4b56-a5d1-6cbbeabd210d", Identity: "B"},
		{Name: "Withering Torment", OracleID: "ffce81c5-1b58-4882-a4e7-6f8d7cb170de", Identity: "B"},
		{Name: "Reality Shift", OracleID: "70dc830e-d05b-4fc7-88dd-879e140b3fbf", Identity: "U"},

		// wipe
		{Name: "Damnation", OracleID: "d57a8f0b-7989-4db5-8756-6f2690097252", Identity: "B"},
		{Name: "Kindred Dominance", OracleID: "ccaa44f2-96be-44e2-884f-c31baa3908d5", Identity: "B"},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Brainstorm", OracleID: "36cd2364-d113-47d1-b2c4-b088d9eb88dd", Identity: "U"},
		{Name: "Frantic Search", OracleID: "16e015b2-f8a3-4b1a-80be-58a8f5fb5e8c", Identity: "U"},
		{Name: "Mystic Remora", OracleID: "8a52f3c0-2552-4425-b2e3-5496eb2232a7", Identity: "U"},
		{Name: "Deadly Dispute", OracleID: "457af74a-02b3-4659-846d-63e482667f34", Identity: "B"},

		// filler
		{Name: "Swiftfoot Boots", OracleID: "c8b143ad-43ec-4e0d-a440-e348daa31391", Identity: ""},
		{Name: "Lightning Greaves", OracleID: "ca204b66-8d0c-431a-8d34-282f7c2d17da", Identity: ""},
		{Name: "Counterspell", OracleID: "cc187110-1148-4090-bbb8-e205694a39f5", Identity: "U"},
		{Name: "An Offer You Can't Refuse", OracleID: "234a734b-ba28-4f1b-9d01-3c3e7d516590", Identity: "U"},
		{Name: "Solemn Simulacrum", OracleID: "00c0543c-2a1f-4425-8283-4062d74a1637", Identity: ""},
		{Name: "Arcane Denial", OracleID: "ab1cc360-b9de-48d9-9983-4dfe4a7d2a37", Identity: "U"},
		{Name: "Negate", OracleID: "3407fe41-fdd3-4119-8f70-4bc4590a379f", Identity: "U"},
		{Name: "Swan Song", OracleID: "8ddfc283-c9b4-41a5-af88-cf0068e986cc", Identity: "U"},
		{Name: "Toxic Deluge", OracleID: "afaef788-34d1-460b-b884-9d7ae6ddeb18", Identity: "B"},
		{Name: "Phyrexian Arena", OracleID: "ee579a32-a048-4335-b966-231ba731cdea", Identity: "B"},
		{Name: "Propaganda", OracleID: "ea9709b6-4c37-4d5a-b04d-cd4c42e4f9dd", Identity: "U"},
		{Name: "Mana Drain", OracleID: "74d3277a-38e5-4732-afed-084a56148f20", Identity: "U"},

		// lands
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Exotic Orchard", OracleID: "27b047e3-0d41-45e2-98e9-9391d7923a1e", Identity: ""},
		{Name: "Path of Ancestry", OracleID: "b473e293-59e3-4e04-acf2-622604aeb25f", Identity: ""},
		{Name: "Watery Grave", OracleID: "fc9ec820-4245-4a96-b009-5308a818ca58", Identity: "UB"},
		{Name: "Sunken Hollow", OracleID: "cd2c90ac-2b04-461c-92f3-939871b6b6a3", Identity: "UB"},
		{Name: "City of Brass", OracleID: "f25351e3-539b-4bbc-b92d-6480acf4d722", Identity: ""},
		{Name: "Drowned Catacomb", OracleID: "819fc966-434e-470f-91e9-a38df974ad17", Identity: "UB"},
		{Name: "Underground River", OracleID: "857febd9-cdd7-4f8e-a852-d88084b0cfbc", Identity: "UB"},
		{Name: "Morphic Pool", OracleID: "bd004c9d-771e-4e63-a97d-a2259c096af8", Identity: "UB"},
		{Name: "Shipwreck Marsh", OracleID: "5f42b67f-87fd-4f98-a0e8-0c8313f4bbc8", Identity: "UB"},
		{Name: "Choked Estuary", OracleID: "d473b507-8c33-4118-bc10-b0a268776074", Identity: "UB"},
		{Name: "Island", Count: 14, Basic: true},
		{Name: "Swamp", Count: 10, Basic: true},
	},
}
