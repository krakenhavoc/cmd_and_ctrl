package decks

// preview.go is the preview decks: ready-made decks built around cards
// spoiled from a set that is not out yet, so players can try them before
// release (#8363). Scryfall marks a spoiled card not_legal in every format
// until its release date, so a preview deck is Casual-only: Load checks it
// as a Casual table would (seam S7-32), and the lobby refuses it at any
// other table with the deck check's own "not released yet" message. The
// picker shows it with a Preview mark and says so.
//
// A preview deck is not in All(): the bot arena, the strength suite and
// every test written against the Commander catalog keep meaning what they
// meant, and In() leaves it out too. It is in Every() and Lookup(), so the
// human picker and the Add-bot picker offer it, and a bot can fill a
// Casual table with it.
//
// It is held to the curated bar all the same (preview_test.go): one
// hundred cards, singleton, inside its commander's colours, and every
// non-basic card registered in the effect catalog and graded full.
//
// When the set is released Scryfall makes its cards legal, the Casual
// requirement falls away by itself, and the deck can move into all (or
// be retired) like any other.

// previewDecks is the preview registry, in picker order, after the
// Commander and constructed decks.
var previewDecks = []Deck{
	nauctisSeaMonsters,
}

// Preview returns the preview decks. Like All, the slice is fresh and the
// Deck values are read-only.
func Preview() []Deck {
	out := make([]Deck, len(previewDecks))
	copy(out, previewDecks)
	return out
}

// Tides of the Deep — Nauctis: The Sunken Realm (nau, nac; releases
// 2027-02-05). Xeketh gives every sea monster emerge, so the deck plays
// creatures that leave something behind, sacrifices them to cast a
// Kraken, Leviathan, Octopus, Serpent or Whale for less, and draws off
// Xeketh each time. Tecton draws on every sacrifice; Salinae copies each
// creature spell; Reanimate and Dread Return bring a monster back. Abyssal Lotus, Ring of Unity and the nac reprint of Crucible of
// Worlds are the set's colourless cards.
//
// The Noble Serpent is left out until its name settles: the catalog still
// has it under its preview name, "The Ignoble Serpent", and a deck file
// must name a card as both Scryfall and the catalog do.
//
// The spoiled cards are named as Scryfall names them now. A preview card
// is sometimes renamed before release (Xeketh was previewed as "Zekes,
// Acid Rock Fan"); the oracle-ID check in Load catches a name that now
// resolves to another card, and a host whose dump predates a rename
// cannot load the deck until its next Scryfall refresh.
var nauctisSeaMonsters = Deck{
	ID:        "preview-nauctis-sea-monsters",
	Name:      "Tides of the Deep",
	Archetype: "sea monsters",
	Identity:  "UBG",
	Summary:   "Preview of Nauctis: The Sunken Realm, for Casual tables: sacrifice creatures to emerge sea monsters through Xeketh, draw off every sacrifice with Tecton, and copy each creature spell with Salinae.",
	Preview:   true,
	Commander: Card{Name: "Xeketh, Revenist Faithful", OracleID: "b08dc5e4-04fc-48ae-a5f8-7d6cbad00a74", Identity: "UBG"},
	Mainboard: []Card{
		// The spoiled Nauctis cards in the deck's colours.
		{Name: "Tecton, Malignant Ruin", OracleID: "2ffc69c3-04bf-4f28-8739-fffd13350300", Identity: "B"},
		{Name: "Salinae, the Ocean Mother", OracleID: "763382f5-146b-45aa-a306-03406dd6abd6", Identity: "U"},
		{Name: "Abyssal Lotus", OracleID: "3424cd7f-4fe8-4ab5-8e24-fb2eb2478d1b", Identity: ""},
		{Name: "Ring of Unity", OracleID: "27833a39-7a80-4cb4-9c57-88c4b323709a", Identity: ""},
		{Name: "Crucible of Worlds", OracleID: "33c722cf-b4bf-431f-aefd-ee96241a7fbf", Identity: ""},

		// Sea monsters: every one has emerge from Xeketh.
		{Name: "Hullbreaker Horror", OracleID: "d4a84e78-d9b9-4c67-8a4b-4329e65f0f15", Identity: "U"},
		{Name: "Koma, Cosmos Serpent", OracleID: "6ba0656f-e0d2-4735-9c66-3a00afa9fc23", Identity: "UG"},
		{Name: "Arixmethes, Slumbering Isle", OracleID: "caeb39ee-f0bb-4305-9e8b-b30ba0a74c78", Identity: "UG"},
		{Name: "Scourge of Fleets", OracleID: "57308fc8-8915-4211-a5fd-9363caea9ab9", Identity: "U"},
		{Name: "Nadir Kraken", OracleID: "5a73d439-bd78-42e1-90ae-eedd30536881", Identity: "U"},
		{Name: "Stormtide Leviathan", OracleID: "131a7475-0b9e-46eb-9ade-fef1b9820184", Identity: "U"},
		{Name: "Gyruda, Doom of Depths", OracleID: "25eaa977-ca85-4f8d-8be5-9297a3edb14f", Identity: "UB"},
		{Name: "Nemesis of Reason", OracleID: "b1d70845-869b-45f7-b4bf-1549bac51d58", Identity: "UB"},
		{Name: "Sin, Spira's Punishment", OracleID: "3bcc378c-4470-4757-a0d5-025a32c918ea", Identity: "UBG"},
		{Name: "Wrexial, the Risen Deep", OracleID: "fd36cc16-d3d9-4c9d-9d28-bbe7e5459d75", Identity: "UB"},
		{Name: "Marvo, Deep Operative", OracleID: "317ab0b3-1163-4893-a881-4c397feb213d", Identity: "UB"},
		{Name: "Tromokratis", OracleID: "9aa2f27b-4c00-44c1-8bc4-014350f05b6d", Identity: "U"},
		{Name: "Dreamtide Whale", OracleID: "ee8c0b4c-03c5-4da5-b4f1-028c845384af", Identity: "U"},
		{Name: "The Watcher in the Water", OracleID: "a9ddb3dc-f289-46a1-af17-3a8523a26b0d", Identity: "U"},
		{Name: "Simic Sky Swallower", OracleID: "e5c48c6d-a7bf-45b3-b48c-dc884d49c5f7", Identity: "UG"},
		{Name: "Verdant Kraken", OracleID: "83c61083-b357-4775-a855-5a9013cc2bdf", Identity: "G"},
		{Name: "Spawning Kraken", OracleID: "f0357833-80b5-40ba-874a-bd22ea6e4e46", Identity: "U"},

		// Creatures to emerge from: each leaves something behind when it is sacrificed or enters.
		{Name: "Sakura-Tribe Elder", OracleID: "e3afc704-220f-498f-9eaa-0821b17dc24c", Identity: "G"},
		{Name: "Baleful Strix", OracleID: "37688720-03de-4eca-a82d-a0afe8d58adc", Identity: "UB"},
		{Name: "Mulldrifter", OracleID: "24d0f5e7-0d9e-4b76-900e-a7274e80312d", Identity: "U"},
		{Name: "Eternal Witness", OracleID: "30b24e8e-3b0e-4d8e-90f3-f66eb7c1858c", Identity: "G"},
		{Name: "Fleshbag Marauder", OracleID: "4b1bf05e-753e-4350-a913-894cf3cecc0c", Identity: "B"},
		{Name: "Woe Strider", OracleID: "3adbd963-e85d-4569-963a-4472594f06f9", Identity: "B"},
		{Name: "Ophiomancer", OracleID: "55eca80c-dcd8-4c2f-aa0f-fb0aec7b80f7", Identity: "B"},
		{Name: "Morbid Opportunist", OracleID: "322f44f0-e6da-4ee0-b474-e7d5e9a461c5", Identity: "B"},
		{Name: "Uro, Titan of Nature's Wrath", OracleID: "ee302659-59ed-4eef-babe-451b9ccf7f14", Identity: "UG"},
		{Name: "Hydroid Krasis", OracleID: "6bd872b2-5c40-4e11-9a7f-0136a51b0642", Identity: "UG"},
		{Name: "Viscera Seer", OracleID: "f82a4e85-526d-4456-b700-7760043a31be", Identity: "B"},

		// Mana.
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Dimir Signet", OracleID: "7d881c57-0bd9-4c57-aa4a-b10808b86143", Identity: "UB"},
		{Name: "Simic Signet", OracleID: "44503105-3e13-408d-a44f-37d503c61d72", Identity: "UG"},
		{Name: "Talisman of Curiosity", OracleID: "8c34b089-aad1-476e-958a-3077bf1bbb51", Identity: "UG"},
		{Name: "Rampant Growth", OracleID: "8539f295-5d58-4436-a73a-b9277c4c7795", Identity: "G"},
		{Name: "Farseek", OracleID: "495e52e6-4c2b-4574-9474-eadbdcc8b4ac", Identity: "G"},
		{Name: "Nature's Lore", OracleID: "78826359-fe63-44ad-adc4-a17ffcd710e4", Identity: "G"},
		{Name: "Cultivate", OracleID: "8b755881-a72d-4e21-a369-d2924eb4585a", Identity: "G"},
		{Name: "Kodama's Reach", OracleID: "1593ea18-2f2f-4ab4-83fb-6ccc0bec8a90", Identity: "G"},
		{Name: "Three Visits", OracleID: "1b882a0e-0ede-4d1a-bd1a-9b7cffbcde8e", Identity: "G"},
		{Name: "Birds of Paradise", OracleID: "d3a0b660-358c-41bd-9cd2-41fbf3491b1a", Identity: "G"},

		// Answers.
		{Name: "Counterspell", OracleID: "cc187110-1148-4090-bbb8-e205694a39f5", Identity: "U"},
		{Name: "Swan Song", OracleID: "8ddfc283-c9b4-41a5-af88-cf0068e986cc", Identity: "U"},
		{Name: "Go for the Throat", OracleID: "2f092562-9e17-43cd-aeb8-d0567f99363e", Identity: "B"},
		{Name: "Infernal Grasp", OracleID: "94f0a572-e91c-4b56-a5d1-6cbbeabd210d", Identity: "B"},
		{Name: "Hero's Downfall", OracleID: "03df6a57-37c9-46d3-83b3-4a6240100714", Identity: "B"},
		{Name: "Beast Within", OracleID: "7735eeba-693b-47e2-bd51-414379cf1016", Identity: "G"},
		{Name: "Krosan Grip", OracleID: "3e39224c-72ce-4ecc-aa17-12c071ea1f3e", Identity: "G"},
		{Name: "Cyclonic Rift", OracleID: "d75b9c82-1b49-4c3e-a1b5-aeef57d6644b", Identity: "U"},
		{Name: "Rapid Hybridization", OracleID: "06692cd9-ac2f-4a32-8fd1-043ba3c0fe71", Identity: "U"},
		{Name: "Damnation", OracleID: "d57a8f0b-7989-4db5-8756-6f2690097252", Identity: "B"},

		// Cards and recursion.
		{Name: "Rhystic Study", OracleID: "53236dd7-845a-444c-96d5-f41ed7325d8f", Identity: "U"},
		{Name: "Fact or Fiction", OracleID: "437b2dab-15e0-4b9a-a204-58622d37a3b3", Identity: "U"},
		{Name: "Night's Whisper", OracleID: "7ffae8f8-3006-4969-a339-6d30678f87ea", Identity: "B"},
		{Name: "Read the Bones", OracleID: "5bf4d8d9-a2b2-4dba-ac05-9d4470a89db2", Identity: "B"},
		{Name: "Deadly Dispute", OracleID: "457af74a-02b3-4659-846d-63e482667f34", Identity: "B"},
		{Name: "Reanimate", OracleID: "a044474a-cd72-4e9d-bd8d-a08f2de9cdc0", Identity: "B"},
		{Name: "Dread Return", OracleID: "352b64d2-2ae5-44ee-a64f-94932ef545d3", Identity: "B"},
		{Name: "Sylvan Library", OracleID: "92eed395-62ca-4293-882b-8565c40daab5", Identity: "G"},

		// Lands.
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Drowned Catacomb", OracleID: "819fc966-434e-470f-91e9-a38df974ad17", Identity: "UB"},
		{Name: "Shipwreck Marsh", OracleID: "5f42b67f-87fd-4f98-a0e8-0c8313f4bbc8", Identity: "UB"},
		{Name: "Underground River", OracleID: "857febd9-cdd7-4f8e-a852-d88084b0cfbc", Identity: "UB"},
		{Name: "Underground Sea", OracleID: "4b22be3a-8ce1-47d1-b82e-6c3ccfb0548b", Identity: "UB"},
		{Name: "Watery Grave", OracleID: "fc9ec820-4245-4a96-b009-5308a818ca58", Identity: "UB"},
		{Name: "Breeding Pool", OracleID: "20283c4a-f1f0-42f0-bc08-6da87474426b", Identity: "UG"},
		{Name: "Hinterland Harbor", OracleID: "fb5a3403-7f0b-406c-8c4f-d693be010ca6", Identity: "UG"},
		{Name: "Yavimaya Coast", OracleID: "40b36bc6-c185-4bda-99e7-0118953c2c97", Identity: "UG"},
		{Name: "Tropical Island", OracleID: "74b7fe23-5d3a-4092-8d78-7c0eba8f6f73", Identity: "UG"},
		{Name: "Flooded Grove", OracleID: "dc974eb4-72b9-4213-887b-8ee684b93420", Identity: "UG"},
		{Name: "Temple of Mystery", OracleID: "7e26f0b7-20e6-46d5-8130-d98c14d6aa29", Identity: "UG"},
		{Name: "Otawara, Soaring City", OracleID: "e9b6a394-691c-425a-9307-76d8edc7375e", Identity: "U"},
		{Name: "Bojuka Bog", OracleID: "04b7362d-0490-4cb0-b5d7-2a7732f659ce", Identity: "B"},
		{Name: "Overgrown Tomb", OracleID: "975ec9a3-6f20-4177-8211-82526e092538", Identity: "BG"},
		{Name: "Woodland Cemetery", OracleID: "c9fe1383-1331-4a58-a45a-3320250221a9", Identity: "BG"},
		{Name: "Llanowar Wastes", OracleID: "32116127-cf96-4a1b-8896-a1ebc087b597", Identity: "BG"},
		{Name: "Opulent Palace", OracleID: "f9e7e855-1e3b-42d3-91b0-64ba8b5b8982", Identity: "UBG"},
		{Name: "Zagoth Triome", OracleID: "fdd46004-eaba-4024-8687-39b23dc6a58c", Identity: "UBG"},
		{Name: "Bayou", OracleID: "b76d1ae6-ad1d-4bac-b4c3-2e03e0e84d9b", Identity: "BG"},

		{Name: "Island", Count: 7, Basic: true},
		{Name: "Swamp", Count: 5, Basic: true},
		{Name: "Forest", Count: 5, Basic: true},
	},
}
