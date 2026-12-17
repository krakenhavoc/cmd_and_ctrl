package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Peace Offering (blc-peace-offering) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Bloomburrow Commander
// (blc) cards in the dump. Gifts to the table and a bonus for the second card drawn each turn.

var preconBlcPeaceOffering = decks.Deck{
	ID:        "blc-peace-offering",
	Name:      "Peace Offering",
	Archetype: "group hug",
	Identity:  "WUG",
	Summary:   "Gifts to the table and a bonus for the second card drawn each turn.",
	Commander: decks.Card{Name: "Ms. Bumbleflower", OracleID: "25636214-c6ea-4655-a5e8-98e735da5b05", Identity: "WUG"},
	Mainboard: []decks.Card{
		// set
		{Name: "Bident of Thassa", OracleID: "e1afaef7-9fa3-4662-a95f-adfb0da9fd11", Identity: "U"},
		{Name: "Wizard Class", OracleID: "36f68aa3-9955-46f1-bc87-497f16ef5222", Identity: "U"},
		{Name: "Kodama of the East Tree", OracleID: "cb1afab6-b9c8-4b9c-840b-24106523a783", Identity: "G"},
		{Name: "Kalonian Hydra", OracleID: "7bd36106-04fe-481f-b16e-e076dcbb183b", Identity: "G"},
		{Name: "Pollywog Prodigy", OracleID: "99a3cea9-f4ab-4da3-a085-c09dc93fc8cb", Identity: "U"},
		{Name: "Coiling Oracle", OracleID: "69fd4ddf-9ed8-4c56-bef3-9944daf05e4f", Identity: "UG"},
		{Name: "End-Raze Forerunners", OracleID: "69b52907-8aff-4f2a-a391-7d1ab2669b5c", Identity: "G"},
		{Name: "Loyal Warhound", OracleID: "cc6a83c7-e645-4a53-9550-be79b42cd851", Identity: "W"},
		{Name: "Nissa, Who Shakes the World", OracleID: "5aa3abf1-d56b-4f42-8c84-7e5a2c15ee0f", Identity: "G"},
		{Name: "Junk Winder", OracleID: "5b677e88-bcc9-4a55-9c89-8bbd0e2344dc", Identity: "U"},
		{Name: "Karn, the Great Creator", OracleID: "a20dd48d-d344-4db1-b0e9-a2b71c3cc9d1", Identity: ""},
		{Name: "Jacked Rabbit", OracleID: "5a343a5f-3f9b-43c3-8532-8391de7a5443", Identity: "W"},
		{Name: "Riot Control", OracleID: "a189e20f-1072-4608-9e50-da2a9d7a7ee3", Identity: "W"},
		{Name: "Baird, Steward of Argive", OracleID: "69aa6809-5468-413a-94c9-562e6de93957", Identity: "W"},
		{Name: "Ghirapur Orrery", OracleID: "c6bb3a58-131a-4d7b-8c07-173a7de23b06", Identity: ""},
		{Name: "Spine of Ish Sah", OracleID: "02f062f5-8012-4440-ac12-49fc49822106", Identity: ""},
		{Name: "Jolrael, Mwonvuli Recluse", OracleID: "f8640899-2458-40f2-98a3-35c402ee9a7a", Identity: "G"},
		{Name: "Chitterspitter", OracleID: "4a338863-d599-46e7-9c30-e11b898ae1b0", Identity: "G"},
		{Name: "Jace, the Mind Sculptor", OracleID: "7f77a84e-5a4b-4834-aefa-3cecc175ae8e", Identity: "U"},
		{Name: "Tenuous Truce", OracleID: "f0bf2923-aea2-4bac-b061-64bc84437ef1", Identity: "W"},
		{Name: "Trailtracker Scout", OracleID: "d38646dc-d1ea-473c-aaf1-df8ba327459f", Identity: "G"},
		{Name: "Deep Forest Hermit", OracleID: "80e9a42e-f4f4-4bfc-91a2-ad124737dca2", Identity: "G"},
		{Name: "Brightcap Badger", OracleID: "f61c0fc0-7241-455e-bbf5-f1f3862d46e3", Identity: "G"},
		{Name: "Rootcast Apprenticeship", OracleID: "ffe13100-99dd-41e3-82ba-eaead6fd0113", Identity: "G"},
		{Name: "Bloodroot Apothecary", OracleID: "09ecb8df-2a17-4e5a-814c-474bce54794d", Identity: "G"},
		{Name: "Fortune Teller's Talent", OracleID: "1b430f67-3686-4452-8594-b060f1a5a04e", Identity: "U"},
		{Name: "Llanowar Loamspeaker", OracleID: "08377424-619e-48ae-bc3c-fb199cd77cf9", Identity: "G"},
		{Name: "Sword of the Squeak", OracleID: "6ede28a7-57ea-47d6-a5fb-b0f061da2689", Identity: ""},
		{Name: "Murmuration", OracleID: "84e7be36-b8cd-4111-a91b-3628f421d5d5", Identity: "W"},
		{Name: "Squirrel Sovereign", OracleID: "f43d1ea5-8127-4b64-a87b-ee5cc9b9e9fa", Identity: "G"},
		{Name: "Rolling Hamsphere", OracleID: "a6c3aa17-8338-4daa-889e-d36dc715e546", Identity: ""},
		{Name: "Octomancer", OracleID: "1cf7e5a0-cc8f-4bf7-9767-2f3bcae26339", Identity: "UG"},
		{Name: "Blade Splicer", OracleID: "194166ad-0179-42a3-86b9-ba7f322ec576", Identity: "W"},
		{Name: "Wolfwillow Haven", OracleID: "7579f57d-c76e-4703-a030-34fb7160cb23", Identity: "G"},
		{Name: "Evercoat Ursine", OracleID: "65c32889-3d70-449f-af76-05385c78c5a9", Identity: "G"},
		{Name: "Storm of Souls", OracleID: "7022ae9a-2589-493b-a050-a230fd02f80b", Identity: "W"},
		{Name: "Squirrel Mob", OracleID: "451486df-6160-4ff7-b47c-dd3760417a31", Identity: "G"},
		{Name: "Gourmand's Talent", OracleID: "e802bf11-d3c7-4aad-8e85-99b39ff50d70", Identity: "G"},
		{Name: "Boss's Chauffeur", OracleID: "5a6176cc-98bf-43ac-815a-1f19c4e9329c", Identity: "W"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Tataru Taru", OracleID: "70dd5013-f18f-4501-882f-70590c424e20", Identity: "W"},
		{Name: "Giada, Font of Hope", OracleID: "48e6d3d8-2f27-4017-acdd-40bce8cdbc02", Identity: "W"},

		// removal
		{Name: "Access Denied", OracleID: "353dd446-2ea6-41c9-a10f-5a03e4de19b4", Identity: "U"},
		{Name: "Hypnotic Sprite", OracleID: "1f9efad1-9f51-47aa-a5a7-9c8103435a01", Identity: "U"},
		{Name: "Transcendent Dragon", OracleID: "e83a629e-2d74-48e2-ad4d-f390067cc51a", Identity: "U"},
		{Name: "Summoner's Sending", OracleID: "46b01055-4839-4b95-aa53-b954e9669e03", Identity: "W"},
		{Name: "Counterspell", OracleID: "cc187110-1148-4090-bbb8-e205694a39f5", Identity: "U"},
		{Name: "Arcane Denial", OracleID: "ab1cc360-b9de-48d9-9983-4dfe4a7d2a37", Identity: "U"},
		{Name: "Walking Ballista", OracleID: "4b515bb0-f275-4400-8032-3173b799ab40", Identity: ""},

		// wipe
		{Name: "Whiptongue Hydra", OracleID: "53d5d961-d6a3-49b1-b335-2c2b49972008", Identity: "G"},
		{Name: "Oversimplify", OracleID: "25e1d5fe-c2d8-4a11-ad54-bf1626f9ab45", Identity: "UG"},

		// theme
		{Name: "Faerie Mastermind", OracleID: "a984db23-40ea-428d-829f-e944267280f8", Identity: "U"},
		{Name: "Scrawling Crawler", OracleID: "1d60c80d-9a95-4051-bbf7-02ca51ee1be2", Identity: ""},
		{Name: "Promise of Loyalty", OracleID: "e1d294e8-67b1-4a4a-86b8-f98f28a327d9", Identity: "W"},
		{Name: "Exemplar of Light", OracleID: "9ad730b5-8950-4215-9319-387e2970dd22", Identity: "W"},
		{Name: "Tekuthal, Inquiry Dominus", OracleID: "4716ab91-30e6-4c63-8389-a9db8f9414d8", Identity: "U"},
		{Name: "Luminous Broodmoth", OracleID: "28c7c816-07e7-42fb-923c-bf149ba28b38", Identity: "W"},
		{Name: "Abzan Falconer", OracleID: "8b972819-507a-40a9-ab1f-1a674ea56083", Identity: "W"},
		{Name: "Exploration Broodship", OracleID: "8a83ecee-092b-456c-803f-a9aaa17c4da9", Identity: "G"},
		{Name: "Hangarback Walker", OracleID: "dde55256-5259-44e7-a267-fca45a7f0d04", Identity: ""},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Seachrome Coast", OracleID: "9e7a240d-dc33-47ac-9f17-77fab4c1c340", Identity: "WU"},
		{Name: "Glacial Fortress", OracleID: "027dd013-baa7-4111-b3c9-f4d1414e9c45", Identity: "WU"},
		{Name: "Hinterland Harbor", OracleID: "fb5a3403-7f0b-406c-8c4f-d693be010ca6", Identity: "UG"},
		{Name: "Prairie Stream", OracleID: "5330e24a-8568-446e-840a-594cd08bd1bc", Identity: "WU"},
		{Name: "Canopy Vista", OracleID: "dcb7e046-f01b-497c-88e5-57794eb30ce5", Identity: "WG"},
		{Name: "Sunpetal Grove", OracleID: "402ec768-76fb-474e-ae74-babc90d833c4", Identity: "WG"},
		{Name: "Rejuvenating Springs", OracleID: "d1620449-930a-4895-a143-fd2a0a3c8b17", Identity: "UG"},
		{Name: "Sea of Clouds", OracleID: "672e190d-8ea0-4a2e-b74f-5d35304631e4", Identity: "WU"},
		{Name: "Temple of Enlightenment", OracleID: "89f43e27-790b-4ca1-8ba7-0882b31e0783", Identity: "WU"},

		// basics
		{Name: "Plains", Count: 7, Basic: true},
		{Name: "Island", Count: 9, Basic: true},
		{Name: "Forest", Count: 10, Basic: true},
	},
}
