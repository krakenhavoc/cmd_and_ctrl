package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Saturation Point (selesnya-tokens) is one of the wide tables' decks (widedecks.go):
// an evaluation-only list the pickers never offer. Trostani makes the tokens multiply: populate, doublers and anthems turn a wide board of 1/1s into an army.

var selesnyaTokens = decks.Deck{
	ID:        "selesnya-tokens",
	Name:      "Saturation Point",
	Archetype: "tokens",
	Identity:  "WG",
	Summary:   "Trostani makes the tokens multiply: populate, doublers and anthems turn a wide board of 1/1s into an army.",
	Commander: decks.Card{Name: "Trostani, Selesnya's Voice", OracleID: "e94ef397-f5c5-4b8d-ae27-528352fa1d1e", Identity: "WG"},
	Mainboard: []decks.Card{
		// tokens
		{Name: "Doubling Season", OracleID: "01546b7d-a233-4176-8843-d732074dc5b6", Identity: "G"},
		{Name: "Avenger of Zendikar", OracleID: "4ba5b3f6-503b-43e6-b66e-4f8c55cffed7", Identity: "G"},
		{Name: "Anointed Procession", OracleID: "7246d45b-2185-4cdd-981b-5419b7d52bce", Identity: "W"},
		{Name: "Rampaging Baloths", OracleID: "2d3e6549-6cc6-434f-a189-ba3b55e64c34", Identity: "G"},
		{Name: "Fanatic of Rhonas", OracleID: "7973820b-fdaf-46ec-9e3e-d4c0e77b5067", Identity: "G"},
		{Name: "Parallel Lives", OracleID: "84dc94b2-95fb-4d53-aaa2-191cb645639f", Identity: "G"},
		{Name: "Mondrak, Glory Dominus", OracleID: "fe83087d-c6c1-40be-9295-baaa1c6b2db1", Identity: "W"},
		{Name: "Voice of Victory", OracleID: "b12cbda1-ac09-49eb-96b3-a4df27bc37ea", Identity: "W"},
		{Name: "Adeline, Resplendent Cathar", OracleID: "38515f89-348b-4cf3-b7bd-1f6fe4ce2fba", Identity: "W"},
		{Name: "Felidar Retreat", OracleID: "16629f59-bae8-4c19-bf50-443eb0ed6856", Identity: "W"},
		{Name: "Second Harvest", OracleID: "61a6341e-0d36-44b6-8026-9c87c8ef61cb", Identity: "G"},
		{Name: "Elspeth, Storm Slayer", OracleID: "f78af825-023a-42e9-8374-5c52303a1417", Identity: "W"},
		{Name: "Caretaker's Talent", OracleID: "c97957a2-8310-4cff-8aad-871b7901d124", Identity: "W"},
		{Name: "Elspeth, Sun's Champion", OracleID: "05e6b243-48a6-4a42-bc5f-413441de9c33", Identity: "W"},
		{Name: "Myr Battlesphere", OracleID: "c53ba31a-ba27-4e17-9a92-311acb1cab29", Identity: ""},
		{Name: "Nettlecyst", OracleID: "04c7f4fe-2098-4311-866d-6733c08d5178", Identity: ""},
		{Name: "Arasta of the Endless Web", OracleID: "695eea46-1535-48c5-bbb6-0b8379e77bfc", Identity: "G"},
		{Name: "Pest Infestation", OracleID: "1b704798-0c69-4c18-ac7e-42933ce90028", Identity: "G"},
		{Name: "Oketra's Monument", OracleID: "0370afa0-07d3-4787-8a5b-10272cb3a486", Identity: ""},
		{Name: "Charismatic Conqueror", OracleID: "3dcc35f3-74dc-46a8-8aa9-3411189f0547", Identity: "W"},
		{Name: "Wurmcoil Engine", OracleID: "d1a60f44-7696-49ee-91fb-cab5b3102962", Identity: ""},
		{Name: "Ocelot Pride", OracleID: "b4ce2c8f-a19c-461e-8a2e-0ec2bd3ebca3", Identity: "W"},
		{Name: "Ugin, the Ineffable", OracleID: "18bdc181-9592-4147-81fb-7f83ce137f70", Identity: ""},
		{Name: "Grand Crescendo", OracleID: "dc600c06-8239-409e-b53d-20f813a3f5e7", Identity: "W"},
		{Name: "Secure the Wastes", OracleID: "b2347910-d6c6-4681-8316-7ef27056485c", Identity: "W"},
		{Name: "Titania, Protector of Argoth", OracleID: "d0ade00d-a496-441d-9b7e-7dc033d3292c", Identity: "G"},
		{Name: "Glaring Fleshraker", OracleID: "0ffce5e0-6b1d-4d1a-9318-1a1a219df532", Identity: ""},
		{Name: "Ezuri's Predation", OracleID: "d0dd425b-fdba-41b4-b9e6-f5161610bd7e", Identity: "G"},

		// anthem
		{Name: "Return of the Wildspeaker", OracleID: "2b76f9e9-cd28-4eaf-8674-215c34263f96", Identity: "G"},
		{Name: "Finale of Devastation", OracleID: "69872a9a-fe54-4e58-940c-89395af71acd", Identity: "G"},
		{Name: "Beastmaster Ascension", OracleID: "11b5308d-5bc0-4782-875f-a28be36e665d", Identity: "G"},
		{Name: "Intangible Virtue", OracleID: "d21c3c8f-d105-4ba9-bf69-e5f26f0f8ec5", Identity: "W"},
		{Name: "Mirari's Wake", OracleID: "852657c0-18a4-4b28-b9ae-7728acdb5044", Identity: "WG"},
		{Name: "Flowering of the White Tree", OracleID: "3cda958a-f777-433d-850e-a6c8f581db4e", Identity: "W"},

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
		{Name: "Stroke of Midnight", OracleID: "9a107e48-3d50-4941-95b1-10f2b29a4245", Identity: "W"},
		{Name: "Nature's Claim", OracleID: "6d4e558e-9109-4918-a082-fdcbaffd516b", Identity: "G"},
		{Name: "Archdruid's Charm", OracleID: "3c1ef404-e2c6-486d-a5a2-d5779c71d498", Identity: "G"},

		// wipe
		{Name: "Austere Command", OracleID: "09cc8709-fe10-472a-b05c-e89f3523018d", Identity: "W"},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Esper Sentinel", OracleID: "5def9f38-0a0b-4e8d-9f9d-29dcb46520b4", Identity: "W"},
		{Name: "Garruk's Uprising", OracleID: "3127ae9b-a7a7-43ec-89d7-688f8445b33d", Identity: "G"},
		{Name: "Beast Whisperer", OracleID: "5da7eea8-bb9e-47ce-a554-8a1ee058bd7a", Identity: "G"},
		{Name: "Inspiring Call", OracleID: "9b9a10ff-5a5d-4df8-88aa-18d84ff9117c", Identity: "G"},
		{Name: "Guardian Project", OracleID: "4f9e07ae-6341-4b46-9f77-f17ab659d266", Identity: "G"},

		// filler
		{Name: "Swiftfoot Boots", OracleID: "c8b143ad-43ec-4e0d-a440-e348daa31391", Identity: ""},
		{Name: "Lightning Greaves", OracleID: "ca204b66-8d0c-431a-8d34-282f7c2d17da", Identity: ""},
		{Name: "Cultivate", OracleID: "8b755881-a72d-4e21-a369-d2924eb4585a", Identity: "G"},
		{Name: "Nature's Lore", OracleID: "78826359-fe63-44ad-adc4-a17ffcd710e4", Identity: "G"},
		{Name: "Heroic Intervention", OracleID: "24882fa2-3fe9-4c1b-aa3d-0e6488b9db27", Identity: "G"},

		// lands
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Exotic Orchard", OracleID: "27b047e3-0d41-45e2-98e9-9391d7923a1e", Identity: ""},
		{Name: "Path of Ancestry", OracleID: "b473e293-59e3-4e04-acf2-622604aeb25f", Identity: ""},
		{Name: "Temple Garden", OracleID: "f413a83d-a40d-434c-b20a-4c707c0527fa", Identity: "WG"},
		{Name: "City of Brass", OracleID: "f25351e3-539b-4bbc-b92d-6480acf4d722", Identity: ""},
		{Name: "Canopy Vista", OracleID: "dcb7e046-f01b-497c-88e5-57794eb30ce5", Identity: "WG"},
		{Name: "Sunpetal Grove", OracleID: "402ec768-76fb-474e-ae74-babc90d833c4", Identity: "WG"},
		{Name: "Bountiful Promenade", OracleID: "761cb262-f83b-4a99-9345-b773182a7671", Identity: "WG"},
		{Name: "Brushland", OracleID: "5eb8b497-ec9a-4a89-ad29-1ec3ca82da7c", Identity: "WG"},
		{Name: "Overgrown Farmland", OracleID: "709d2f10-1585-48c3-9058-ddd5f62f0452", Identity: "WG"},
		{Name: "Fortified Village", OracleID: "56f1a16a-9f41-41fb-b580-c200bca27cd6", Identity: "WG"},
		{Name: "Forest", Count: 15, Basic: true},
		{Name: "Plains", Count: 10, Basic: true},
	},
}
