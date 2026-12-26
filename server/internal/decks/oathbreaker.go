package decks

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// oathbreaker.go is the curated Oathbreaker decks (ADR 0249, #8522):
// two 60-card decks, so a person can sit down at an Oathbreaker table
// against bots without owning a list, and so the arena can play the
// format.
//
// They are held to the Standard decks' bar (standard.go): every
// non-basic card is in the effect catalog and graded full
// (oathbreaker_test.go), the list is legal by the numbers offline
// (sixty cards, singleton), and by the card pool only against a real
// Scryfall dump (realdump_oathbreaker_manual_test.go), because
// deck.Validate reads legalities.oathbreaker. Each is mono-coloured, so
// the mana is basic lands. The cards are drawn from the curated
// mono-red and mono-green Commander decks, less the cards Oathbreaker
// bans (Sol Ring among them).

var oathbreakerChandraBolt = Deck{
	Format:         game.FormatOathbreaker,
	ID:             "oathbreaker-chandra-bolt",
	Name:           "Torch and Bolt",
	Archetype:      "aggro",
	Identity:       "R",
	Summary:        "Chandra, Torch of Defiance leads cheap Goblins and burn, and Lightning Bolt comes back to the command zone every time.",
	Commander:      Card{Name: "Chandra, Torch of Defiance", OracleID: "12cc800c-c7be-4811-8207-fd01a99cc892", Identity: "R"},
	SignatureSpell: Card{Name: "Lightning Bolt", OracleID: "4457ed35-7c10-48c8-9776-456485fdf070", Identity: "R"},
	Mainboard: []Card{
		{Name: "Agate Instigator", OracleID: "e1a2bd31-b800-47cd-8866-1b849a601b09", Identity: "R"},
		{Name: "Reckless Fireweaver", OracleID: "180e1a7e-890d-477c-80a5-da8a5f2857b3", Identity: "R"},
		{Name: "Firebrand Archer", OracleID: "2e9289d6-dbc6-456d-88cf-d1f534e731d6", Identity: "R"},
		{Name: "Kessig Flamebreather", OracleID: "eadd9559-6dcb-4b96-8c95-58abddd0e120", Identity: "R"},
		{Name: "Coruscation Mage", OracleID: "88bb91b5-2ccd-4ce9-8cd4-e54d63c12abf", Identity: "R"},
		{Name: "Goblin Instigator", OracleID: "8b022754-6d16-470e-b754-4df6e4f4709e", Identity: "R"},
		{Name: "Young Pyromancer", OracleID: "5fac139a-07d3-4e6c-98e3-d98b199f7a6f", Identity: "R"},
		{Name: "Loyal Apprentice", OracleID: "7f268b15-ac92-4e98-821b-78d15d9285d9", Identity: "R"},
		{Name: "Fearless Liberator", OracleID: "b0b93253-6432-401e-9a01-94c41fb72c10", Identity: "R"},
		{Name: "Legion Warboss", OracleID: "0ccb9af3-6902-4130-a59c-4c882dc3a2fd", Identity: "R"},
		{Name: "Goblin Rabblemaster", OracleID: "24661b81-6bee-4ad8-b3ab-53cb65005c51", Identity: "R"},
		{Name: "Krenko, Tin Street Kingpin", OracleID: "e8065e1d-e937-4b56-8011-78f0d07328a0", Identity: "R"},
		{Name: "Guttersnipe", OracleID: "c6bdaf76-6a03-4695-9c4b-f040e73435af", Identity: "R"},
		{Name: "Molten Gatekeeper", OracleID: "90fdfba8-f29e-44f9-91d2-7bf3c458a9c1", Identity: "R"},
		{Name: "Firespitter Whelp", OracleID: "1cad92ce-55c8-4b78-8d8c-56645ef8e6ee", Identity: "R"},
		{Name: "Witty Roastmaster", OracleID: "34edbf1b-0826-49f1-a04d-15cc8c543b22", Identity: "R"},
		{Name: "Beetleback Chief", OracleID: "f5c5f64c-6911-430c-a825-b32b96d39c7d", Identity: "R"},
		{Name: "Krenko, Mob Boss", OracleID: "68418069-f615-40ef-ae0d-764192acae00", Identity: "R"},
		{Name: "Hellrider", OracleID: "f02557b0-f422-48cb-875e-2c814c39967d", Identity: "R"},
		{Name: "Torbran, Thane of Red Fell", OracleID: "8c3495bf-02e7-4ad9-949d-92eb3d2b662a", Identity: "R"},
		{Name: "Siege-Gang Commander", OracleID: "ddc7f59a-bbb1-4ba1-82c8-6813fd191940", Identity: "R"},
		{Name: "Shock", OracleID: "a9d288b8-cdc1-4e55-a0c9-d6edfc95e65d", Identity: "R"},
		{Name: "Wild Slash", OracleID: "f76a0e5b-74c1-4ee8-b502-e8b988086de4", Identity: "R"},
		{Name: "Arc Trail", OracleID: "f1c26b25-371e-4fbf-a43d-7fd59a364d3a", Identity: "R"},
		{Name: "Abrade", OracleID: "f9db72dc-9a5b-48a4-a86e-7464d9a2166a", Identity: "R"},
		{Name: "Incinerate", OracleID: "d8fd7a34-8418-4e98-b79b-119c4348c667", Identity: "R"},
		{Name: "Lightning Strike", OracleID: "f34b9bc4-7bfe-47fd-ba23-4eeeb46026eb", Identity: "R"},
		{Name: "Chaos Warp", OracleID: "07a0cba9-8768-4fd9-a3d5-b0f83b4bf8e8", Identity: "R"},
		{Name: "Hordeling Outburst", OracleID: "a6450b8e-eb18-431c-9eb7-7daf107978b2", Identity: "R"},
		{Name: "Krenko's Command", OracleID: "9cfe86ae-eebe-44aa-a956-4b3e9e621105", Identity: "R"},
		{Name: "Dragon Fodder", OracleID: "d0d2c45b-b6e3-4999-bdab-976e8f0d6617", Identity: "R"},
		{Name: "Faithless Looting", OracleID: "3d6fa57a-aa53-4b5c-b8af-a7612c823117", Identity: "R"},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838"},
		{Name: "Fire Diamond", OracleID: "97b477d8-2e05-475e-8ed6-7d680cb21cd9", Identity: "R"},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2"},
		{Name: "Ruby Medallion", OracleID: "0c367958-729e-416d-988b-098e90e7a1fd"},
		{Name: "Mountain", Identity: "R", Count: 22, Basic: true},
	},
}

var oathbreakerGarrukOverrun = Deck{
	Format:         game.FormatOathbreaker,
	ID:             "oathbreaker-garruk-overrun",
	Name:           "Wildspeaker Stampede",
	Archetype:      "stompy",
	Identity:       "G",
	Summary:        "Garruk Wildspeaker untaps lands and makes Beasts while Elves ramp into big creatures, and Overrun ends it again and again.",
	Commander:      Card{Name: "Garruk Wildspeaker", OracleID: "186b4def-4fff-4a2b-bcbf-5318b0ac5fa9", Identity: "G"},
	SignatureSpell: Card{Name: "Overrun", OracleID: "204f9afe-c20b-4933-b5cd-aa572784762a", Identity: "G"},
	Mainboard: []Card{
		{Name: "Llanowar Elves", OracleID: "68954295-54e3-4303-a6bc-fc4547a4e3a3", Identity: "G"},
		{Name: "Elvish Mystic", OracleID: "3f3b2c10-21f8-4e13-be83-4ef3fa36e123", Identity: "G"},
		{Name: "Fyndhorn Elves", OracleID: "df317532-7d36-40fd-938f-e972749c8792", Identity: "G"},
		{Name: "Arbor Elf", OracleID: "4567a528-75f0-4ea6-b927-3a500caf76ac", Identity: "G"},
		{Name: "Sakura-Tribe Elder", OracleID: "e3afc704-220f-498f-9eaa-0821b17dc24c", Identity: "G"},
		{Name: "Eternal Witness", OracleID: "30b24e8e-3b0e-4d8e-90f3-f66eb7c1858c", Identity: "G"},
		{Name: "Tireless Tracker", OracleID: "e6555cca-e608-4c87-b835-9cd47fd1f543", Identity: "G"},
		{Name: "Scavenging Ooze", OracleID: "1ff25f67-36a7-4cfa-a2b1-2135b5b6fb67", Identity: "G"},
		{Name: "Reclamation Sage", OracleID: "032ec6e2-6cc3-4a97-9cc7-3233f5e11904", Identity: "G"},
		{Name: "Courser of Kruphix", OracleID: "46779609-4fa7-4fd2-b5b4-7d4d749339e6", Identity: "G"},
		{Name: "Beast Whisperer", OracleID: "5da7eea8-bb9e-47ce-a554-8a1ee058bd7a", Identity: "G"},
		{Name: "Questing Beast", OracleID: "b685757b-521e-4353-a233-97052359723d", Identity: "G"},
		{Name: "Polukranos, World Eater", OracleID: "ecbf5560-853a-43a9-bf70-ac8d403b0ce8", Identity: "G"},
		{Name: "Bayou Groff", OracleID: "e83b2790-3cec-429c-a65d-6f4c7d025d37", Identity: "G"},
		{Name: "Thrashing Brontodon", OracleID: "60bc63dc-ac9f-4a2f-aef5-c90d0aa31553", Identity: "G"},
		{Name: "Wolfbriar Elemental", OracleID: "2f8872fe-84dc-4cda-a253-e7503a5c96a3", Identity: "G"},
		{Name: "Imperiosaur", OracleID: "e9ced5d8-8337-403f-86a3-bddb9c77d658", Identity: "G"},
		{Name: "Kalonian Hydra", OracleID: "7bd36106-04fe-481f-b16e-e076dcbb183b", Identity: "G"},
		{Name: "Bristling Hydra", OracleID: "b3b23c58-0b7a-4fe4-a8e8-5320a7605724", Identity: "G"},
		{Name: "Verdurous Gearhulk", OracleID: "3765e8bb-e70d-4503-b8dc-1e684e434c18", Identity: "G"},
		{Name: "Goreclaw, Terror of Qal Sisma", OracleID: "befb211f-37ca-4083-98d4-9ff1f28be3f2", Identity: "G"},
		{Name: "Thunderfoot Baloth", OracleID: "f55334d9-1ec2-4667-bf28-5a0384d6f053", Identity: "G"},
		{Name: "Rampaging Baloths", OracleID: "2d3e6549-6cc6-434f-a189-ba3b55e64c34", Identity: "G"},
		{Name: "Rampant Growth", OracleID: "8539f295-5d58-4436-a73a-b9277c4c7795", Identity: "G"},
		{Name: "Nature's Lore", OracleID: "78826359-fe63-44ad-adc4-a17ffcd710e4", Identity: "G"},
		{Name: "Kodama's Reach", OracleID: "1593ea18-2f2f-4ab4-83fb-6ccc0bec8a90", Identity: "G"},
		{Name: "Beast Within", OracleID: "7735eeba-693b-47e2-bd51-414379cf1016", Identity: "G"},
		{Name: "Naturalize", OracleID: "bdb3ca68-ec1f-4e16-81cc-d23f8f52c728", Identity: "G"},
		{Name: "Bite Down", OracleID: "623903de-3c04-4745-9af3-d7ec9fb2574d", Identity: "G"},
		{Name: "Harmonize", OracleID: "7eff84f1-f772-497a-b350-bbc93d0230f7", Identity: "G"},
		{Name: "Rancor", OracleID: "9d2d6479-531c-4ce1-b52b-00e36fa63b64", Identity: "G"},
		{Name: "Garruk's Uprising", OracleID: "3127ae9b-a7a7-43ec-89d7-688f8445b33d", Identity: "G"},
		{Name: "Wild Growth", OracleID: "706ae742-1807-44b7-a4fa-f2e26f61519a", Identity: "G"},
		{Name: "Utopia Sprawl", OracleID: "00d8efa6-a2d9-4249-8da7-b45173675329", Identity: "G"},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838"},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2"},
		{Name: "Forest", Identity: "G", Count: 22, Basic: true},
	},
}
