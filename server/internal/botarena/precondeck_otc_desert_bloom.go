package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Desert Bloom (otc-desert-bloom) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Outlaws of Thunder Junction Commander
// (otc) cards in the dump. Deserts and landfall: lands go to the graveyard and come back as Plants and power.

var preconOtcDesertBloom = decks.Deck{
	ID:        "otc-desert-bloom",
	Name:      "Desert Bloom",
	Archetype: "landfall",
	Identity:  "WRG",
	Summary:   "Deserts and landfall: lands go to the graveyard and come back as Plants and power.",
	Commander: decks.Card{Name: "Yuma, Proud Protector", OracleID: "b8a0b967-3b5b-46f5-830b-5c8f1037784a", Identity: "WRG"},
	Mainboard: []decks.Card{
		// set
		{Name: "Hazezon, Shaper of Sand", OracleID: "66b16cb3-c2b1-447c-a4b0-a67326c99f20", Identity: "WRG"},
		{Name: "Dune Chanter", OracleID: "7811b50d-af76-43cd-8753-43cf65fbefa3", Identity: "G"},
		{Name: "Turntimber Sower", OracleID: "23d7d8ba-5237-4ffc-bd5f-b07ff9ec73af", Identity: "G"},
		{Name: "Wreck and Rebuild", OracleID: "7e10c141-dfb0-409b-b8c9-cdfe93b42a06", Identity: "RG"},
		{Name: "Genesis Hydra", OracleID: "4345c359-b9d6-43c8-997f-e00746e6e318", Identity: "G"},
		{Name: "Sand Scout", OracleID: "ca9f9017-c952-4e89-b284-02396e6be0af", Identity: "W"},
		{Name: "Rumbleweed", OracleID: "9cfc01a7-e291-4388-bd09-94846d72e291", Identity: "G"},
		{Name: "Vengeful Regrowth", OracleID: "c4d05f64-d1bb-4725-81ba-baf737f3066c", Identity: "G"},
		{Name: "Cataclysmic Prospecting", OracleID: "76dc9452-4e81-4152-bb4d-cdec6db767ed", Identity: "R"},
		{Name: "Scaretiller", OracleID: "e4b32e47-5484-4ee9-bac3-4ba37558a56a", Identity: ""},
		{Name: "Thrilling Discovery", OracleID: "c5f5a234-c751-4976-a3e1-fbd52b3255c9", Identity: "WR"},
		{Name: "Heaven // Earth", OracleID: "03d3fee8-f7de-4152-8c18-6d279cc6c125", Identity: "RG"},
		{Name: "Glittering Stockpile", OracleID: "feaf9dcb-d845-4cf9-b35d-cd58175162e7", Identity: "R"},
		{Name: "Arcane Bombardment", OracleID: "1e36a42f-58e2-49bc-8c14-7f75e1d8ef98", Identity: "R"},
		{Name: "Angrath's Marauders", OracleID: "2d4976d4-649c-4d42-ac5a-ada4b46a480c", Identity: "R"},
		{Name: "Dire Fleet Daredevil", OracleID: "7a3e50a5-c163-4c41-b62d-d52c233c55b7", Identity: "R"},
		{Name: "The Mending of Dominaria", OracleID: "9b0b8f00-6367-4dc9-b33e-680470b3a36c", Identity: "G"},
		{Name: "Captivating Crew", OracleID: "1049bc06-83de-4ed6-ae38-f259e5038a95", Identity: "R"},
		{Name: "Perennial Behemoth", OracleID: "ee4b7aca-31dd-4369-8e85-b300892b9b41", Identity: "G"},
		{Name: "Savvy Trader", OracleID: "c1aba8c7-d940-4d5d-a176-68cc226906de", Identity: "G"},
		{Name: "Tower Winder", OracleID: "c1aecc8a-db3a-4158-b1f1-bfe06d782482", Identity: "G"},
		{Name: "Marshal's Anthem", OracleID: "41fb2b0e-d0a0-4e47-a6f3-fc9860ade65a", Identity: "W"},
		{Name: "Finale of Promise", OracleID: "d6fafb50-9531-4fbf-bb1e-ebb4dd39281c", Identity: "R"},
		{Name: "Elemental Eruption", OracleID: "8629fdef-dbbe-4a97-a7e1-6b1646f4ca0b", Identity: "R"},
		{Name: "Embrace the Unknown", OracleID: "9f36dd20-350c-4046-b57f-e6b5cc9aa999", Identity: "R"},
		{Name: "Mass Mutiny", OracleID: "d96763a0-6a6e-4520-899a-468b4bb307c8", Identity: "R"},
		{Name: "Cazur, Ruthless Stalker", OracleID: "ccfc74f7-bf32-4201-ad8f-f552ed7f96f8", Identity: "G"},
		{Name: "Angelic Sell-Sword", OracleID: "60c77b18-c111-4e16-ad19-2ef32582cd9e", Identity: "W"},
		{Name: "Crackling Spellslinger", OracleID: "ed7ba558-5341-4c7b-a9c5-b382dee88a13", Identity: "R"},
		{Name: "We Ride at Dawn", OracleID: "5675ac63-b69b-41b9-a7ed-4085a4e431b2", Identity: "W"},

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

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Garruk's Uprising", OracleID: "3127ae9b-a7a7-43ec-89d7-688f8445b33d", Identity: "G"},
		{Name: "Beast Whisperer", OracleID: "5da7eea8-bb9e-47ce-a554-8a1ee058bd7a", Identity: "G"},
		{Name: "Thrill of Possibility", OracleID: "1cb0610b-a731-42c2-b93f-0a29f63cebf4", Identity: "R"},
		{Name: "Rishkar's Expertise", OracleID: "97407cd0-2bd2-4074-94d3-4ec3d243fa78", Identity: "G"},
		{Name: "Guardian Project", OracleID: "4f9e07ae-6341-4b46-9f77-f17ab659d266", Identity: "G"},

		// removal
		{Name: "Swords to Plowshares", OracleID: "b1544f21-7e98-461b-aed5-e748b0168c52", Identity: "W"},
		{Name: "Path to Exile", OracleID: "d683d985-9888-4d21-8b5f-69e69ce4a03b", Identity: "W"},
		{Name: "Beast Within", OracleID: "7735eeba-693b-47e2-bd51-414379cf1016", Identity: "G"},
		{Name: "Abrade", OracleID: "f9db72dc-9a5b-48a4-a86e-7464d9a2166a", Identity: "R"},
		{Name: "Stroke of Midnight", OracleID: "9a107e48-3d50-4941-95b1-10f2b29a4245", Identity: "W"},
		{Name: "Walking Ballista", OracleID: "4b515bb0-f275-4400-8032-3173b799ab40", Identity: ""},

		// wipe

		// theme
		{Name: "Avenger of Zendikar", OracleID: "4ba5b3f6-503b-43e6-b66e-4f8c55cffed7", Identity: "G"},
		{Name: "Harrow", OracleID: "705509e9-a034-4a5a-9c65-66f58748b8a2", Identity: "G"},
		{Name: "Lotus Cobra", OracleID: "8ad91f64-ccab-4edc-bd54-b2ee9267d614", Identity: "G"},
		{Name: "Evolution Sage", OracleID: "b45fdeab-00cc-4422-af9f-66f30a880a7c", Identity: "G"},
		{Name: "Incubation Druid", OracleID: "34428f42-03ac-4795-8286-6cbea796df2b", Identity: "G"},
		{Name: "Tireless Tracker", OracleID: "e6555cca-e608-4c87-b835-9cd47fd1f543", Identity: "G"},
		{Name: "Omnath, Locus of Rage", OracleID: "1816eede-c5bd-49df-958f-a3af64cb2932", Identity: "RG"},
		{Name: "Moraug, Fury of Akoum", OracleID: "6288c0cb-cf32-4ae9-abf0-104ec71654fa", Identity: "R"},
		{Name: "Wilderness Reclamation", OracleID: "6f856f99-4cb4-479d-958d-964220965ed6", Identity: "G"},
		{Name: "Multani, Yavimaya's Avatar", OracleID: "4b8bf64b-4800-45ff-81c6-2857f34999b5", Identity: "G"},
		{Name: "Nissa, Who Shakes the World", OracleID: "5aa3abf1-d56b-4f42-8c84-7e5a2c15ee0f", Identity: "G"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Sunhome, Fortress of the Legion", OracleID: "a9f8344c-1705-4254-81d6-aa05e0c69c29", Identity: "WR"},
		{Name: "Cactus Preserve", OracleID: "8da29533-f389-4bc2-ab9b-b469f893a362", Identity: ""},
		{Name: "Shefet Dunes", OracleID: "8305715e-f711-47d6-8efe-d0efe4ced418", Identity: "W"},
		{Name: "Dunes of the Dead", OracleID: "c761f71c-785c-4533-a2b7-2da3667688b8", Identity: ""},
		{Name: "Clifftop Retreat", OracleID: "d7faa3c8-46cf-46b2-bfa4-89000307cf18", Identity: "WR"},
		{Name: "Cinder Glade", OracleID: "dfac0258-e148-4d7d-8ded-fc2466d9caa6", Identity: "RG"},
		{Name: "Canopy Vista", OracleID: "dcb7e046-f01b-497c-88e5-57794eb30ce5", Identity: "WG"},
		{Name: "Rootbound Crag", OracleID: "9516c4c1-d72d-434f-97e1-6a862434a169", Identity: "RG"},
		{Name: "Sunpetal Grove", OracleID: "402ec768-76fb-474e-ae74-babc90d833c4", Identity: "WG"},
		{Name: "Spectator Seating", OracleID: "cf6d10ed-85c3-48f2-8ba0-2960e03b408b", Identity: "WR"},
		{Name: "Temple of Triumph", OracleID: "6f0d94d9-64bb-4175-83bc-301e8f79f54f", Identity: "WR"},

		// basics
		{Name: "Plains", Count: 3, Basic: true},
		{Name: "Mountain", Count: 9, Basic: true},
		{Name: "Forest", Count: 12, Basic: true},
	},
}
