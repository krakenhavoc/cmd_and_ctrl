package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Squirreled Away (blc-squirreled-away) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Bloomburrow Commander
// (blc) cards in the dump. Tokens, Food and Squirrels, copied each end step by Hazel.

var preconBlcSquirreledAway = decks.Deck{
	ID:        "blc-squirreled-away",
	Name:      "Squirreled Away",
	Archetype: "tokens",
	Identity:  "BG",
	Summary:   "Tokens, Food and Squirrels, copied each end step by Hazel.",
	Commander: decks.Card{Name: "Hazel of the Rootbloom", OracleID: "845b40b1-dc09-44fa-9910-22544c1424ba", Identity: "BG"},
	Mainboard: []decks.Card{
		// set
		{Name: "Plaguecrafter", OracleID: "2e3ee458-fa3f-4452-ab95-5a7fb5a0483b", Identity: "B"},
		{Name: "Kodama of the East Tree", OracleID: "cb1afab6-b9c8-4b9c-840b-24106523a783", Identity: "G"},
		{Name: "Chatterfang, Squirrel General", OracleID: "f15b3b76-d38a-48db-bb44-3296183c8641", Identity: "BG"},
		{Name: "Kalonian Hydra", OracleID: "7bd36106-04fe-481f-b16e-e076dcbb183b", Identity: "G"},
		{Name: "End-Raze Forerunners", OracleID: "69b52907-8aff-4f2a-a391-7d1ab2669b5c", Identity: "G"},
		{Name: "Nissa, Who Shakes the World", OracleID: "5aa3abf1-d56b-4f42-8c84-7e5a2c15ee0f", Identity: "G"},
		{Name: "Ogre Slumlord", OracleID: "0a5e3748-2e58-4e53-9653-8af4e21cf223", Identity: "B"},
		{Name: "Karn, the Great Creator", OracleID: "a20dd48d-d344-4db1-b0e9-a2b71c3cc9d1", Identity: ""},
		{Name: "Swarmyard Massacre", OracleID: "50e7ae38-2a66-4e32-bfb3-fefbae0caa61", Identity: "B"},
		{Name: "Hazel's Brewmaster", OracleID: "e8180024-1979-4677-9a0d-e08d4b7c825a", Identity: "B"},
		{Name: "Ghirapur Orrery", OracleID: "c6bb3a58-131a-4d7b-8c07-173a7de23b06", Identity: ""},
		{Name: "Spine of Ish Sah", OracleID: "02f062f5-8012-4440-ac12-49fc49822106", Identity: ""},
		{Name: "Jolrael, Mwonvuli Recluse", OracleID: "f8640899-2458-40f2-98a3-35c402ee9a7a", Identity: "G"},
		{Name: "Chitterspitter", OracleID: "4a338863-d599-46e7-9c30-e11b898ae1b0", Identity: "G"},
		{Name: "Marrow-Gnawer", OracleID: "2b934761-5720-477b-94b7-d1d91dc581a6", Identity: "B"},
		{Name: "Trailtracker Scout", OracleID: "d38646dc-d1ea-473c-aaf1-df8ba327459f", Identity: "G"},
		{Name: "Deep Forest Hermit", OracleID: "80e9a42e-f4f4-4bfc-91a2-ad124737dca2", Identity: "G"},
		{Name: "Brightcap Badger", OracleID: "f61c0fc0-7241-455e-bbf5-f1f3862d46e3", Identity: "G"},
		{Name: "Garruk, Cursed Huntsman", OracleID: "e0cef79c-ad47-4cbc-9d73-a913e487ccb7", Identity: "BG"},
		{Name: "Rootcast Apprenticeship", OracleID: "ffe13100-99dd-41e3-82ba-eaead6fd0113", Identity: "G"},
		{Name: "Bloodroot Apothecary", OracleID: "09ecb8df-2a17-4e5a-814c-474bce54794d", Identity: "G"},
		{Name: "Llanowar Loamspeaker", OracleID: "08377424-619e-48ae-bc3c-fb199cd77cf9", Identity: "G"},
		{Name: "Nested Shambler", OracleID: "bfa882ee-de18-4ef8-8957-3e04ed6e3c1e", Identity: "B"},
		{Name: "Sword of the Squeak", OracleID: "6ede28a7-57ea-47d6-a5fb-b0f061da2689", Identity: ""},
		{Name: "Squirrel Sovereign", OracleID: "f43d1ea5-8127-4b64-a87b-ee5cc9b9e9fa", Identity: "G"},
		{Name: "Rolling Hamsphere", OracleID: "a6c3aa17-8338-4daa-889e-d36dc715e546", Identity: ""},
		{Name: "The Odd Acorn Gang", OracleID: "1d9d8028-d946-4245-ae0c-7508023f619a", Identity: "BG"},
		{Name: "Wolfwillow Haven", OracleID: "7579f57d-c76e-4703-a030-34fb7160cb23", Identity: "G"},
		{Name: "Evercoat Ursine", OracleID: "65c32889-3d70-449f-af76-05385c78c5a9", Identity: "G"},
		{Name: "Squirrel Mob", OracleID: "451486df-6160-4ff7-b47c-dd3760417a31", Identity: "G"},
		{Name: "Gourmand's Talent", OracleID: "e802bf11-d3c7-4aad-8e85-99b39ff50d70", Identity: "G"},
		{Name: "Skyfisher Spider", OracleID: "67158085-4807-4f0e-8599-c55ec7ec252e", Identity: "BG"},
		{Name: "Grothama, All-Devouring", OracleID: "34fd52c1-3d81-4005-b826-eeefbd7fd874", Identity: "G"},
		{Name: "Ant Queen", OracleID: "50de88d4-0beb-45e5-9664-d4f0e280e652", Identity: "G"},
		{Name: "Moonstone Eulogist", OracleID: "cf9190e0-6f53-44fb-8afa-c16f5bf9829e", Identity: "B"},
		{Name: "Insatiable Frugivore", OracleID: "4f31eea0-61b9-467d-8393-0ab9f1b6e882", Identity: "B"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Deadly Dispute", OracleID: "457af74a-02b3-4659-846d-63e482667f34", Identity: "B"},
		{Name: "Horizon Explorer", OracleID: "e8d20361-d9b7-4f9c-8ec5-3ac7c460dcb2", Identity: "G"},

		// draw
		{Name: "Savvy Hunter", OracleID: "602132c2-8ee8-41f8-bfac-cb17d32203f5", Identity: "BG"},
		{Name: "Survivor's Med Kit", OracleID: "fa08400f-b7ca-4c5c-b7ca-a6583b783878", Identity: ""},

		// removal
		{Name: "Grist, the Hunger Tide", OracleID: "0efb0d7e-dea0-4817-a243-15066e9ef333", Identity: "BG"},
		{Name: "Eldrazi Confluence", OracleID: "01160cb5-6d83-4317-9522-74083b3a83bb", Identity: ""},
		{Name: "Chittering Witch", OracleID: "8b1aa532-4f19-407e-83a5-13b3160ad8c2", Identity: "B"},
		{Name: "Lamentation", OracleID: "88e43e62-8bce-41b3-ac2d-47043fcc7077", Identity: "B"},
		{Name: "Crack Open", OracleID: "412197f2-0e95-47fb-83db-ae8301c90ff0", Identity: "G"},

		// wipe
		{Name: "Tegwyll's Scouring", OracleID: "58ebaaba-7e35-4588-9679-23b22e39789b", Identity: "B"},
		{Name: "Bane of Progress", OracleID: "51f9a6cc-8eb2-44ed-a2d9-913ac514ad67", Identity: "G"},

		// theme
		{Name: "Pitiless Plunderer", OracleID: "a784481f-eccb-4112-bb38-04a659319660", Identity: "B"},
		{Name: "Tireless Tracker", OracleID: "e6555cca-e608-4c87-b835-9cd47fd1f543", Identity: "G"},
		{Name: "Gilded Goose", OracleID: "f2f09757-1931-47c0-a5f0-39280445489d", Identity: "G"},
		{Name: "Jadar, Ghoulcaller of Nephalia", OracleID: "fb3defc0-c93a-4423-9ff9-c399f8a8ef1f", Identity: "B"},
		{Name: "Pawn of Ulamog", OracleID: "9bcaf141-1f1f-491f-aced-13dc093b9e2c", Identity: "B"},
		{Name: "Awakening Zone", OracleID: "f955bc96-d602-4142-a9a2-87009cc7028c", Identity: "G"},
		{Name: "Woe Strider", OracleID: "3adbd963-e85d-4569-963a-4472594f06f9", Identity: "B"},
		{Name: "Threefold Thunderhulk", OracleID: "b8020a8b-557b-465d-865d-b59fecd7abc1", Identity: ""},
		{Name: "Mycoloth", OracleID: "d7fd16ce-282d-49cd-b2b4-0d25935e7a72", Identity: "G"},
		{Name: "Trading Post", OracleID: "63788566-e25a-44bb-bb55-197e1b93b3e8", Identity: ""},
		{Name: "Crowded Crypt", OracleID: "25712827-626a-484d-bc52-f3bd6087857f", Identity: "B"},
		{Name: "Fandaniel, Telophoroi Ascian", OracleID: "3909ff79-2103-407c-a812-a5a5a996fce2", Identity: "B"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Woodland Cemetery", OracleID: "c9fe1383-1331-4a58-a45a-3320250221a9", Identity: "BG"},
		{Name: "Golgari Rot Farm", OracleID: "1b301478-b14f-4ef8-94e6-9647d582eabe", Identity: "BG"},
		{Name: "Temple of Malady", OracleID: "dc55421f-dee8-4263-9df0-2365df5f14bb", Identity: "BG"},
		{Name: "Necroblossom Snarl", OracleID: "761ee6f9-b0fa-43c9-8d1f-9591ea18e52d", Identity: "BG"},
		{Name: "Vernal Fen", OracleID: "40544d12-0391-4a61-af95-9b8ec01ed8fc", Identity: "BG"},
		{Name: "Haunted Mire", OracleID: "b0b58a03-462c-4964-97c7-42bc777ec23e", Identity: "BG"},
		{Name: "Festering Thicket", OracleID: "bdb9b2ce-342c-4935-8943-d0c3971b1e38", Identity: "BG"},

		// basics
		{Name: "Swamp", Count: 11, Basic: true},
		{Name: "Forest", Count: 17, Basic: true},
	},
}
