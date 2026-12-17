package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Endless Punishment (dsc-endless-punishment) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Duskmourn: House of Horror Commander
// (dsc) cards in the dump. Punisher effects: every opponent loses life, and Valgavoth grows on it.

var preconDscEndlessPunishment = decks.Deck{
	ID:        "dsc-endless-punishment",
	Name:      "Endless Punishment",
	Archetype: "punisher",
	Identity:  "BR",
	Summary:   "Punisher effects: every opponent loses life, and Valgavoth grows on it.",
	Commander: decks.Card{Name: "Valgavoth, Harrower of Souls", OracleID: "5401439c-4068-4490-8d53-8ffd0026dd7d", Identity: "BR"},
	Mainboard: []decks.Card{
		// set
		{Name: "Professor Onyx", OracleID: "9df2e909-ed13-456a-9636-7398732009a9", Identity: "B"},
		{Name: "Persistent Constrictor", OracleID: "bf0ee9da-6071-440c-9149-d441f730fcfb", Identity: "B"},
		{Name: "Ob Nixilis Reignited", OracleID: "65481ae1-54b2-44d2-91e1-20cd486386da", Identity: "B"},
		{Name: "Polluted Cistern // Dim Oubliette", OracleID: "cfcf34ba-b412-447f-b200-d841371c0a1c", Identity: "B"},
		{Name: "Stormfist Crusader", OracleID: "0d3bebc6-662a-4cd4-ad1e-aeed0c5e04f6", Identity: "BR"},
		{Name: "Fate Unraveler", OracleID: "7d66f67d-3148-4636-ac5a-2cf8a51d5e50", Identity: "B"},
		{Name: "Kederekt Parasite", OracleID: "fc7b46af-6c07-455a-99c7-f1bccaa2a5f4", Identity: "B"},
		{Name: "Ancient Cellarspawn", OracleID: "b8510b34-0e5f-4639-9db1-1ba40d84b800", Identity: "B"},
		{Name: "Blood Seeker", OracleID: "41087db6-34c4-4e2b-9f54-5e4488ca9c0b", Identity: "B"},
		{Name: "Tectonic Giant", OracleID: "0e5e46e3-f9af-47cc-a740-bf808d5cb4b1", Identity: "R"},
		{Name: "Blood Pact", OracleID: "cfc5a284-7238-4c98-9d2f-7e5c3329be7b", Identity: "B"},
		{Name: "Nightshade Harvester", OracleID: "875c3db1-2752-48e7-9664-bbb12120c032", Identity: "B"},
		{Name: "Arvinox, the Mind Flail", OracleID: "9abecd23-a2d9-43c7-8d01-f8afdc53026e", Identity: "B"},
		{Name: "Suspended Sentence", OracleID: "98641070-93bd-4088-90cb-956c2b21979e", Identity: "B"},
		{Name: "Demonic Covenant", OracleID: "393b9d9e-9d71-43e7-aede-eac7f85d2365", Identity: "B"},
		{Name: "Giggling Skitterspike", OracleID: "ca02cb31-9850-48bf-bc8d-ed86a4d4d4f7", Identity: ""},
		{Name: "Spiteful Visions", OracleID: "922cf963-2b1b-43ad-819e-6e49133e6aae", Identity: "BR"},
		{Name: "The Lord of Pain", OracleID: "b194f277-5045-4391-8b48-d555a6d657a7", Identity: "BR"},
		{Name: "Rakdos, Lord of Riots", OracleID: "143a269a-b9ee-48ba-bd7b-4aa46eb36778", Identity: "BR"},
		{Name: "Kaervek the Merciless", OracleID: "c7b72d38-0aa0-4e17-9dd5-9276d7cb21ec", Identity: "BR"},
		{Name: "Florian, Voldaren Scion", OracleID: "d74a2cbf-4d13-401d-9b3f-bfbde4942afd", Identity: "BR"},
		{Name: "Theater of Horrors", OracleID: "b391a4ce-52ce-4a8c-bbe5-6053951ee1d4", Identity: "BR"},
		{Name: "Brash Taunter", OracleID: "3e41648f-c5a9-4b26-b97e-8176fe5e9c85", Identity: "R"},
		{Name: "The Eldest Reborn", OracleID: "44ed4c0c-a012-4895-a547-b04150553bba", Identity: "B"},
		{Name: "Harsh Mentor", OracleID: "168336e2-d795-4b75-bf21-ce128b0dd7b0", Identity: "R"},
		{Name: "Gleeful Arsonist", OracleID: "9025b3ce-f6ae-431d-9eb5-02d713b8c9b8", Identity: "R"},
		{Name: "Cemetery Tampering", OracleID: "9babcd0a-531f-417d-905e-b916a87112bb", Identity: "B"},
		{Name: "Metamorphosis Fanatic", OracleID: "017aa9b3-a8ea-4588-9c50-e914a7d8e4ee", Identity: "B"},
		{Name: "Mask of Griselbrand", OracleID: "b46da6bd-578c-4040-97c3-0005b78e31be", Identity: "B"},
		{Name: "Demon of Fate's Design", OracleID: "53716e0b-4d4e-40b0-8370-38e11f73d195", Identity: "B"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Thought Vessel", OracleID: "9965d9c5-2ebf-4a6c-930e-55c5890979be", Identity: ""},
		{Name: "Talisman of Indulgence", OracleID: "1d9aeaaa-66f6-41cb-9bac-162d6fd8662c", Identity: "BR"},
		{Name: "Black Market Connections", OracleID: "d2664f28-49e1-46f8-a863-b217e961a57c", Identity: "B"},
		{Name: "Wayfarer's Bauble", OracleID: "31f15274-301b-47c5-ba19-0ced04520878", Identity: ""},
		{Name: "Deadly Dispute", OracleID: "457af74a-02b3-4659-846d-63e482667f34", Identity: "B"},
		{Name: "Rakdos Signet", OracleID: "3adb7681-977f-4a32-9ec8-51481b958268", Identity: "BR"},
		{Name: "Thran Dynamo", OracleID: "a699c663-8131-4045-9265-a83e86609374", Identity: ""},
		{Name: "Professional Face-Breaker", OracleID: "04152e7a-969c-4858-841b-0a569a9fc1bf", Identity: "R"},
		{Name: "Pitiless Plunderer", OracleID: "a784481f-eccb-4112-bb38-04a659319660", Identity: "B"},
		{Name: "Sword of the Animist", OracleID: "d79cbc61-6c15-48ea-bbba-3cffb819ccba", Identity: ""},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Phyrexian Arena", OracleID: "ee579a32-a048-4335-b966-231ba731cdea", Identity: "B"},
		{Name: "Night's Whisper", OracleID: "7ffae8f8-3006-4969-a339-6d30678f87ea", Identity: "B"},
		{Name: "Thrill of Possibility", OracleID: "1cb0610b-a731-42c2-b93f-0a29f63cebf4", Identity: "R"},

		// removal
		{Name: "Abrade", OracleID: "f9db72dc-9a5b-48a4-a86e-7464d9a2166a", Identity: "R"},
		{Name: "Terminate", OracleID: "6257c2fd-005f-41e3-8a72-af76df1eb134", Identity: "BR"},
		{Name: "Infernal Grasp", OracleID: "94f0a572-e91c-4b56-a5d1-6cbbeabd210d", Identity: "B"},
		{Name: "Withering Torment", OracleID: "ffce81c5-1b58-4882-a4e7-6f8d7cb170de", Identity: "B"},
		{Name: "Walking Ballista", OracleID: "4b515bb0-f275-4400-8032-3173b799ab40", Identity: ""},
		{Name: "Bedevil", OracleID: "bceecc64-96f1-4e7b-8904-0aef90377764", Identity: "BR"},

		// wipe
		{Name: "Blasphemous Act", OracleID: "7a2484a9-04fd-41a0-8224-610c1c07ed10", Identity: "R"},
		{Name: "Toxic Deluge", OracleID: "afaef788-34d1-460b-b884-9d7ae6ddeb18", Identity: "B"},

		// theme
		{Name: "Zulaport Cutthroat", OracleID: "76b003e0-15af-4f22-bdf2-1ade5430964a", Identity: "B"},
		{Name: "Gray Merchant of Asphodel", OracleID: "38f3b157-0df4-409b-89cc-086e1531cd5b", Identity: "B"},
		{Name: "Psychosis Crawler", OracleID: "2876e74f-a242-4995-9702-0b737a1ab67a", Identity: ""},
		{Name: "Scrawling Crawler", OracleID: "1d60c80d-9a95-4051-bbf7-02ca51ee1be2", Identity: ""},
		{Name: "Bontu's Monument", OracleID: "940ba435-7abc-40f8-a5af-c1c653b3284e", Identity: ""},
		{Name: "Chandra's Ignition", OracleID: "f61680da-606e-4d16-b0a0-361aa5210901", Identity: "R"},
		{Name: "Ayara, First of Locthwain", OracleID: "388168b3-ec68-4af2-b88c-6a5ec88c15f6", Identity: "B"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Tainted Peak", OracleID: "b2bae7fc-0668-4b34-9cd6-0d80aea52275", Identity: "BR"},
		{Name: "Blackcleave Cliffs", OracleID: "5ad94412-6f79-4c5d-bbd4-4ef5779a7b6d", Identity: "BR"},
		{Name: "Obscura Storefront", OracleID: "dc31a6f8-6228-4a25-b937-5d8d78514333", Identity: ""},
		{Name: "Shivan Gorge", OracleID: "e90a1381-c9c1-4f57-928c-5d19dc065274", Identity: "R"},
		{Name: "Dragonskull Summit", OracleID: "63398c02-6fb1-481d-9d9f-81063532fbc0", Identity: "BR"},
		{Name: "Smoldering Marsh", OracleID: "390f1b56-264e-4336-83be-dc1fe79bfdcf", Identity: "BR"},
		{Name: "Luxury Suite", OracleID: "819e1765-8325-4e6f-89c1-63ea86de369f", Identity: "BR"},
		{Name: "Foreboding Ruins", OracleID: "5c87e2fa-77f1-4978-b25f-f14d227301d1", Identity: "BR"},

		// basics
		{Name: "Swamp", Count: 20, Basic: true},
		{Name: "Mountain", Count: 7, Basic: true},
	},
}
