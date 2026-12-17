package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Family Matters (blc-family-matters) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Bloomburrow Commander
// (blc) cards in the dump. Small creatures of many types, pumped by Zinnia's offspring and anthems.

var preconBlcFamilyMatters = decks.Deck{
	ID:        "blc-family-matters",
	Name:      "Family Matters",
	Archetype: "tribal",
	Identity:  "WUR",
	Summary:   "Small creatures of many types, pumped by Zinnia's offspring and anthems.",
	Commander: decks.Card{Name: "Zinnia, Valley's Voice", OracleID: "d8c16a3a-dd9d-410c-a5d5-06339a89970f", Identity: "WUR"},
	Mainboard: []decks.Card{
		// set
		{Name: "Bident of Thassa", OracleID: "e1afaef7-9fa3-4662-a95f-adfb0da9fd11", Identity: "U"},
		{Name: "Wizard Class", OracleID: "36f68aa3-9955-46f1-bc87-497f16ef5222", Identity: "U"},
		{Name: "Pollywog Prodigy", OracleID: "99a3cea9-f4ab-4da3-a085-c09dc93fc8cb", Identity: "U"},
		{Name: "Rain of Riches", OracleID: "ef1e2d3d-e977-4729-9430-eba6242e5dfe", Identity: "R"},
		{Name: "Loyal Warhound", OracleID: "cc6a83c7-e645-4a53-9550-be79b42cd851", Identity: "W"},
		{Name: "Junk Winder", OracleID: "5b677e88-bcc9-4a55-9c89-8bbd0e2344dc", Identity: "U"},
		{Name: "Sunbird's Invocation", OracleID: "10d482fd-e034-4187-b148-51fe15885360", Identity: "R"},
		{Name: "Alchemist's Talent", OracleID: "5a2dfff5-9dba-42f5-bcca-918c16f23807", Identity: "R"},
		{Name: "Karn, the Great Creator", OracleID: "a20dd48d-d344-4db1-b0e9-a2b71c3cc9d1", Identity: ""},
		{Name: "Jacked Rabbit", OracleID: "5a343a5f-3f9b-43c3-8532-8391de7a5443", Identity: "W"},
		{Name: "Riot Control", OracleID: "a189e20f-1072-4608-9e50-da2a9d7a7ee3", Identity: "W"},
		{Name: "Baird, Steward of Argive", OracleID: "69aa6809-5468-413a-94c9-562e6de93957", Identity: "W"},
		{Name: "Ghirapur Orrery", OracleID: "c6bb3a58-131a-4d7b-8c07-173a7de23b06", Identity: ""},
		{Name: "Spine of Ish Sah", OracleID: "02f062f5-8012-4440-ac12-49fc49822106", Identity: ""},
		{Name: "Kykar, Wind's Fury", OracleID: "71a80491-eea2-4661-9446-26a87efbf4a8", Identity: "WUR"},
		{Name: "Starstorm", OracleID: "34d112c3-cc2d-4428-bd7f-568bda61bd30", Identity: "R"},
		{Name: "Jace, the Mind Sculptor", OracleID: "7f77a84e-5a4b-4834-aefa-3cecc175ae8e", Identity: "U"},
		{Name: "Tenuous Truce", OracleID: "f0bf2923-aea2-4bac-b061-64bc84437ef1", Identity: "W"},
		{Name: "Devilish Valet", OracleID: "e1e0dc37-20c9-4236-ae01-e0891ce83afb", Identity: "R"},
		{Name: "Rose Room Treasurer", OracleID: "d73f02e0-53fa-4437-ab3a-89a9a1db27c5", Identity: "R"},
		{Name: "Echoing Assault", OracleID: "d15dba3a-3b85-43fb-b5f3-c4d8d1e23b1d", Identity: "R"},
		{Name: "Fortune Teller's Talent", OracleID: "1b430f67-3686-4452-8594-b060f1a5a04e", Identity: "U"},
		{Name: "Sword of the Squeak", OracleID: "6ede28a7-57ea-47d6-a5fb-b0f061da2689", Identity: ""},
		{Name: "Murmuration", OracleID: "84e7be36-b8cd-4111-a91b-3628f421d5d5", Identity: "W"},
		{Name: "Rolling Hamsphere", OracleID: "a6c3aa17-8338-4daa-889e-d36dc715e546", Identity: ""},
		{Name: "Blade Splicer", OracleID: "194166ad-0179-42a3-86b9-ba7f322ec576", Identity: "W"},
		{Name: "Storm of Souls", OracleID: "7022ae9a-2589-493b-a050-a230fd02f80b", Identity: "W"},
		{Name: "Prosperous Bandit", OracleID: "2a14670b-2ab6-4e1d-9b33-610a87bdb7ce", Identity: "R"},
		{Name: "Boss's Chauffeur", OracleID: "5a6176cc-98bf-43ac-815a-1f19c4e9329c", Identity: "W"},
		{Name: "Hanged Executioner", OracleID: "6ff4ff67-ad08-447f-a112-1a071c1474a4", Identity: "W"},
		{Name: "Calamity of Cinders", OracleID: "fbcf0c1c-29a7-4e83-8b06-869f83be49cd", Identity: "R"},
		{Name: "Steelburr Champion", OracleID: "d1f3d5ca-cb17-400f-8ed9-3b9a4f151b62", Identity: "W"},
		{Name: "Intellectual Offering", OracleID: "73ec7a0b-274a-4a10-a173-ff1625d62fce", Identity: "U"},
		{Name: "Thopter Engineer", OracleID: "4ac53b34-20d2-4a53-bade-4f998fb6ae67", Identity: "R"},
		{Name: "Rapid Augmenter", OracleID: "098a43e3-341d-4b27-8c17-ef5990e21b0a", Identity: "UR"},
		{Name: "Arthur, Marigold Knight", OracleID: "8d6ce07f-b21b-42eb-a3d6-df810664e2be", Identity: "WUR"},
		{Name: "Pyreswipe Hawk", OracleID: "35a03b0f-9dac-476a-97e9-67767c1e453e", Identity: "R"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Professional Face-Breaker", OracleID: "04152e7a-969c-4858-841b-0a569a9fc1bf", Identity: "R"},
		{Name: "Tataru Taru", OracleID: "70dd5013-f18f-4501-882f-70590c424e20", Identity: "W"},

		// removal
		{Name: "Pongify", OracleID: "05849bd6-8f38-4031-be2b-e2aa03beb8cc", Identity: "U"},
		{Name: "Stroke of Midnight", OracleID: "9a107e48-3d50-4941-95b1-10f2b29a4245", Identity: "W"},
		{Name: "Resculpt", OracleID: "814e321d-16fd-4f7b-a8d8-2b089be76f2c", Identity: "U"},
		{Name: "Ugin, the Ineffable", OracleID: "18bdc181-9592-4147-81fb-7f83ce137f70", Identity: ""},
		{Name: "Prismari Command", OracleID: "fa3e28b1-131c-4223-81e0-18dfbab22c26", Identity: "UR"},
		{Name: "Summon: Yojimbo", OracleID: "ff70d743-280e-476f-a3b8-92026419419d", Identity: "W"},

		// wipe
		{Name: "Elspeth, Sun's Champion", OracleID: "05e6b243-48a6-4a42-bc5f-413441de9c33", Identity: "W"},
		{Name: "Martial Coup", OracleID: "2b7c4dab-e432-4b34-b058-3cec5c0d72df", Identity: "W"},

		// theme
		{Name: "Curiosity Crafter", OracleID: "0be907b2-54f9-4c8c-b6af-7c0093892e42", Identity: "U"},
		{Name: "Emeria Angel", OracleID: "ea6616e4-db8d-4905-80f8-cb0162906850", Identity: "W"},
		{Name: "Hermes, Overseer of Elpis", OracleID: "63e2cba7-ec1a-44bf-b915-d2ae75851430", Identity: "U"},
		{Name: "Nesting Dovehawk", OracleID: "fe8fc442-ed17-40b2-8624-69f2eed3f9be", Identity: "W"},
		{Name: "Soaring Lightbringer", OracleID: "65ea7eb1-751b-4ecd-83cb-e9b6015ec194", Identity: "W"},
		{Name: "Combat Calligrapher", OracleID: "ee7ebbc1-2f9e-4867-a522-424869b6d772", Identity: "W"},
		{Name: "Gwaihir, Greatest of the Eagles", OracleID: "77572e70-4b8b-46ae-8c8d-f71b7dd456e0", Identity: "W"},
		{Name: "Wingmantle Chaplain", OracleID: "99e24041-910e-4ae2-a55b-b938d752eeff", Identity: "W"},
		{Name: "Migratory Route", OracleID: "f6a74582-62b6-48d1-89d6-e26059229840", Identity: "WU"},
		{Name: "Owlin Spiralmancer", OracleID: "36d6d6c0-721c-40c3-b81f-4f027fcf847e", Identity: "U"},
		{Name: "Skycat Sovereign", OracleID: "84adce5c-39c7-425e-b163-4a1a3977364b", Identity: "WU"},
		{Name: "Wingmate Roc", OracleID: "5badc2e8-a7d6-48c7-b594-65db953d9d57", Identity: "W"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Seachrome Coast", OracleID: "9e7a240d-dc33-47ac-9f17-77fab4c1c340", Identity: "WU"},
		{Name: "Sulfur Falls", OracleID: "6a6c5e17-6465-4a1f-9d63-8a3ce2edc522", Identity: "UR"},
		{Name: "Clifftop Retreat", OracleID: "d7faa3c8-46cf-46b2-bfa4-89000307cf18", Identity: "WR"},
		{Name: "Glacial Fortress", OracleID: "027dd013-baa7-4111-b3c9-f4d1414e9c45", Identity: "WU"},
		{Name: "Prairie Stream", OracleID: "5330e24a-8568-446e-840a-594cd08bd1bc", Identity: "WU"},
		{Name: "Training Center", OracleID: "e3570ac7-c593-40e3-bbd6-ec3da6d8158d", Identity: "UR"},
		{Name: "Sea of Clouds", OracleID: "672e190d-8ea0-4a2e-b74f-5d35304631e4", Identity: "WU"},
		{Name: "Spectator Seating", OracleID: "cf6d10ed-85c3-48f2-8ba0-2960e03b408b", Identity: "WR"},
		{Name: "Temple of Epiphany", OracleID: "79f94050-d850-41ca-b1db-5ae0cf743f0a", Identity: "UR"},

		// basics
		{Name: "Plains", Count: 12, Basic: true},
		{Name: "Island", Count: 7, Basic: true},
		{Name: "Mountain", Count: 7, Basic: true},
	},
}
