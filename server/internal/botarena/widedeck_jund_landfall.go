package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Shifting Ground (jund-landfall) is one of the wide tables' decks (widedecks.go):
// an evaluation-only list the pickers never offer. Extra land drops and recursion trigger landfall over and over, with Lord Windgrace bringing the lands back.

var jundLandfall = decks.Deck{
	ID:        "jund-landfall",
	Name:      "Shifting Ground",
	Archetype: "landfall",
	Identity:  "BRG",
	Summary:   "Extra land drops and recursion trigger landfall over and over, with Lord Windgrace bringing the lands back.",
	Commander: decks.Card{Name: "Lord Windgrace", OracleID: "38a55562-1e2d-4240-9454-219a4a25d38d", Identity: "BRG"},
	Mainboard: []decks.Card{
		// landfall
		{Name: "Tireless Provisioner", OracleID: "ab8d5f5c-1976-4f77-8ed2-8d28ee666741", Identity: "G"},
		{Name: "Avenger of Zendikar", OracleID: "4ba5b3f6-503b-43e6-b66e-4f8c55cffed7", Identity: "G"},
		{Name: "Lotus Cobra", OracleID: "8ad91f64-ccab-4edc-bd54-b2ee9267d614", Identity: "G"},
		{Name: "Rampaging Baloths", OracleID: "2d3e6549-6cc6-434f-a189-ba3b55e64c34", Identity: "G"},
		{Name: "Evolution Sage", OracleID: "b45fdeab-00cc-4422-af9f-66f30a880a7c", Identity: "G"},
		{Name: "Icetill Explorer", OracleID: "109cdefd-e8cc-4ac7-b6ba-2cfdef8d780f", Identity: "G"},
		{Name: "Mossborn Hydra", OracleID: "84122d81-9634-4d3f-85a5-f6cf4303691a", Identity: "G"},
		{Name: "Bristly Bill, Spine Sower", OracleID: "d3b2d8a2-d3bc-448c-9cf6-6bead6010c28", Identity: "G"},
		{Name: "Omnath, Locus of Rage", OracleID: "1816eede-c5bd-49df-958f-a3af64cb2932", Identity: "RG"},
		{Name: "Moraug, Fury of Akoum", OracleID: "6288c0cb-cf32-4ae9-abf0-104ec71654fa", Identity: "R"},
		{Name: "Bloodghast", OracleID: "e97f9c2b-b41e-4f36-9245-77c0ac125647", Identity: "B"},
		{Name: "Courser of Kruphix", OracleID: "46779609-4fa7-4fd2-b5b4-7d4d749339e6", Identity: "G"},
		{Name: "Valakut Exploration", OracleID: "d6861319-ae16-4e6c-af87-a264f667d694", Identity: "R"},
		{Name: "Tannuk, Memorial Ensign", OracleID: "76cb1912-3791-44b8-b594-b92dab21bafc", Identity: "RG"},
		{Name: "Druid Class", OracleID: "dcbcbf42-4654-487a-acad-21f2606d229b", Identity: "G"},
		{Name: "Ob Nixilis, the Fallen", OracleID: "154104b7-4125-4276-8bc7-9a6edfe48cb9", Identity: "B"},
		{Name: "Earthbender Ascension", OracleID: "f8966fd5-2926-4ba0-b7d6-cfea40cd4e05", Identity: "G"},
		{Name: "Nissa, Resurgent Animist", OracleID: "c1fc5923-c3cd-448a-98d1-c154661c2812", Identity: "G"},

		// extra
		{Name: "Explore", OracleID: "b8f566ea-8283-4afa-9ac8-737e26419283", Identity: "G"},
		{Name: "Exploration", OracleID: "0c2841bb-038c-4fbf-8360-bc0a1522b58d", Identity: "G"},
		{Name: "Dryad of the Ilysian Grove", OracleID: "bdbde5d0-f5e4-44da-b27c-b4ad6f374cc9", Identity: "G"},
		{Name: "Oracle of Mul Daya", OracleID: "6c5b02eb-7829-436a-8555-fea200e4b67f", Identity: "G"},
		{Name: "Aftermath Analyst", OracleID: "374e54d8-8e73-4268-9dde-c28c77bbbf32", Identity: "G"},
		{Name: "Life from the Loam", OracleID: "ac8fba34-512c-4f24-999a-ab72f1ce4acb", Identity: "G"},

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
		{Name: "Talisman of Indulgence", OracleID: "1d9aeaaa-66f6-41cb-9bac-162d6fd8662c", Identity: "BR"},
		{Name: "Delighted Halfling", OracleID: "f9d3b046-0b95-4103-a630-4b3fb88bb60b", Identity: "G"},

		// removal
		{Name: "Beast Within", OracleID: "7735eeba-693b-47e2-bd51-414379cf1016", Identity: "G"},
		{Name: "Feed the Swarm", OracleID: "5825997b-10d7-4a36-972c-a80ddd90b8ed", Identity: "B"},
		{Name: "Vandalblast", OracleID: "3567c3c8-b3c7-45b7-935b-b1fdbc973720", Identity: "R"},
		{Name: "Deadly Rollick", OracleID: "0456ec64-2c81-4763-a352-8ff64a4c3d6b", Identity: "B"},
		{Name: "Assassin's Trophy", OracleID: "ac10d218-f9a6-4058-9cda-a15ca1b0b7b5", Identity: "BG"},
		{Name: "Abrade", OracleID: "f9db72dc-9a5b-48a4-a86e-7464d9a2166a", Identity: "R"},
		{Name: "Lightning Bolt", OracleID: "4457ed35-7c10-48c8-9776-456485fdf070", Identity: "R"},

		// wipe
		{Name: "Damnation", OracleID: "d57a8f0b-7989-4db5-8756-6f2690097252", Identity: "B"},
		{Name: "Kindred Dominance", OracleID: "ccaa44f2-96be-44e2-884f-c31baa3908d5", Identity: "B"},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Garruk's Uprising", OracleID: "3127ae9b-a7a7-43ec-89d7-688f8445b33d", Identity: "G"},
		{Name: "Faithless Looting", OracleID: "3d6fa57a-aa53-4b5c-b8af-a7612c823117", Identity: "R"},
		{Name: "Deadly Dispute", OracleID: "457af74a-02b3-4659-846d-63e482667f34", Identity: "B"},
		{Name: "Big Score", OracleID: "a5cbd257-c836-493e-bb1a-76242619dea2", Identity: "R"},
		{Name: "Night's Whisper", OracleID: "7ffae8f8-3006-4969-a339-6d30678f87ea", Identity: "B"},

		// filler
		{Name: "Swiftfoot Boots", OracleID: "c8b143ad-43ec-4e0d-a440-e348daa31391", Identity: ""},
		{Name: "Lightning Greaves", OracleID: "ca204b66-8d0c-431a-8d34-282f7c2d17da", Identity: ""},
		{Name: "Cultivate", OracleID: "8b755881-a72d-4e21-a369-d2924eb4585a", Identity: "G"},
		{Name: "Blasphemous Act", OracleID: "7a2484a9-04fd-41a0-8224-610c1c07ed10", Identity: "R"},
		{Name: "Nature's Lore", OracleID: "78826359-fe63-44ad-adc4-a17ffcd710e4", Identity: "G"},
		{Name: "Heroic Intervention", OracleID: "24882fa2-3fe9-4c1b-aa3d-0e6488b9db27", Identity: "G"},
		{Name: "Rampant Growth", OracleID: "8539f295-5d58-4436-a73a-b9277c4c7795", Identity: "G"},
		{Name: "Chaos Warp", OracleID: "07a0cba9-8768-4fd9-a3d5-b0f83b4bf8e8", Identity: "R"},
		{Name: "Three Visits", OracleID: "1b882a0e-0ede-4d1a-bd1a-9b7cffbcde8e", Identity: "G"},
		{Name: "Kodama's Reach", OracleID: "1593ea18-2f2f-4ab4-83fb-6ccc0bec8a90", Identity: "G"},

		// lands
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Exotic Orchard", OracleID: "27b047e3-0d41-45e2-98e9-9391d7923a1e", Identity: ""},
		{Name: "Path of Ancestry", OracleID: "b473e293-59e3-4e04-acf2-622604aeb25f", Identity: ""},
		{Name: "Blood Crypt", OracleID: "43985bbc-a0f6-4812-984e-392bc8562633", Identity: "BR"},
		{Name: "Stomping Ground", OracleID: "16052b52-ade1-406f-a06b-ce7ea607fb63", Identity: "RG"},
		{Name: "Overgrown Tomb", OracleID: "975ec9a3-6f20-4177-8211-82526e092538", Identity: "BG"},
		{Name: "Dragonskull Summit", OracleID: "63398c02-6fb1-481d-9d9f-81063532fbc0", Identity: "BR"},
		{Name: "Cinder Glade", OracleID: "dfac0258-e148-4d7d-8ded-fc2466d9caa6", Identity: "RG"},
		{Name: "City of Brass", OracleID: "f25351e3-539b-4bbc-b92d-6480acf4d722", Identity: ""},
		{Name: "Smoldering Marsh", OracleID: "390f1b56-264e-4336-83be-dc1fe79bfdcf", Identity: "BR"},
		{Name: "Woodland Cemetery", OracleID: "c9fe1383-1331-4a58-a45a-3320250221a9", Identity: "BG"},
		{Name: "Rootbound Crag", OracleID: "9516c4c1-d72d-434f-97e1-6a862434a169", Identity: "RG"},
		{Name: "Llanowar Wastes", OracleID: "32116127-cf96-4a1b-8896-a1ebc087b597", Identity: "BG"},
		{Name: "Sulfurous Springs", OracleID: "f5c38c01-4a40-469f-91a0-7479daf4e8e7", Identity: "BR"},
		{Name: "Swamp", Count: 5, Basic: true},
		{Name: "Mountain", Count: 5, Basic: true},
		{Name: "Forest", Count: 14, Basic: true},
	},
}
