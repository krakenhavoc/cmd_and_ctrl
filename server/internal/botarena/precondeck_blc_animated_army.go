package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Animated Army (blc-animated-army) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Bloomburrow Commander
// (blc) cards in the dump. Bello turns the noncreature artifacts and enchantments into 4/4 attackers that draw a card when they connect.

var preconBlcAnimatedArmy = decks.Deck{
	ID:        "blc-animated-army",
	Name:      "Animated Army",
	Archetype: "artifacts and enchantments",
	Identity:  "RG",
	Summary:   "Bello turns the noncreature artifacts and enchantments into 4/4 attackers that draw a card when they connect.",
	Commander: decks.Card{Name: "Bello, Bard of the Brambles", OracleID: "fb773114-6161-46a3-ab30-1853958fbcb0", Identity: "RG"},
	Mainboard: []decks.Card{
		// set
		{Name: "Gruul Signet", OracleID: "d36e0c9f-c025-4dfe-9644-9cad2461ce38", Identity: "RG"},
		{Name: "Kodama of the East Tree", OracleID: "cb1afab6-b9c8-4b9c-840b-24106523a783", Identity: "G"},
		{Name: "Kalonian Hydra", OracleID: "7bd36106-04fe-481f-b16e-e076dcbb183b", Identity: "G"},
		{Name: "Rain of Riches", OracleID: "ef1e2d3d-e977-4729-9430-eba6242e5dfe", Identity: "R"},
		{Name: "End-Raze Forerunners", OracleID: "69b52907-8aff-4f2a-a391-7d1ab2669b5c", Identity: "G"},
		{Name: "Nissa, Who Shakes the World", OracleID: "5aa3abf1-d56b-4f42-8c84-7e5a2c15ee0f", Identity: "G"},
		{Name: "Sunbird's Invocation", OracleID: "10d482fd-e034-4187-b148-51fe15885360", Identity: "R"},
		{Name: "Alchemist's Talent", OracleID: "5a2dfff5-9dba-42f5-bcca-918c16f23807", Identity: "R"},
		{Name: "Karn, the Great Creator", OracleID: "a20dd48d-d344-4db1-b0e9-a2b71c3cc9d1", Identity: ""},
		{Name: "Ghirapur Orrery", OracleID: "c6bb3a58-131a-4d7b-8c07-173a7de23b06", Identity: ""},
		{Name: "Spine of Ish Sah", OracleID: "02f062f5-8012-4440-ac12-49fc49822106", Identity: ""},
		{Name: "Domri, Anarch of Bolas", OracleID: "afc2269c-d3b5-487d-9445-800c7a8e526b", Identity: "RG"},
		{Name: "Jolrael, Mwonvuli Recluse", OracleID: "f8640899-2458-40f2-98a3-35c402ee9a7a", Identity: "G"},
		{Name: "Starstorm", OracleID: "34d112c3-cc2d-4428-bd7f-568bda61bd30", Identity: "R"},
		{Name: "Chitterspitter", OracleID: "4a338863-d599-46e7-9c30-e11b898ae1b0", Identity: "G"},
		{Name: "Trailtracker Scout", OracleID: "d38646dc-d1ea-473c-aaf1-df8ba327459f", Identity: "G"},
		{Name: "Devilish Valet", OracleID: "e1e0dc37-20c9-4236-ae01-e0891ce83afb", Identity: "R"},
		{Name: "Deep Forest Hermit", OracleID: "80e9a42e-f4f4-4bfc-91a2-ad124737dca2", Identity: "G"},
		{Name: "Brightcap Badger", OracleID: "f61c0fc0-7241-455e-bbf5-f1f3862d46e3", Identity: "G"},
		{Name: "Rose Room Treasurer", OracleID: "d73f02e0-53fa-4437-ab3a-89a9a1db27c5", Identity: "R"},
		{Name: "Echoing Assault", OracleID: "d15dba3a-3b85-43fb-b5f3-c4d8d1e23b1d", Identity: "R"},
		{Name: "Wildsear, Scouring Maw", OracleID: "9ceac4c6-e62e-4445-852c-b2c621e4a83b", Identity: "RG"},
		{Name: "Rootcast Apprenticeship", OracleID: "ffe13100-99dd-41e3-82ba-eaead6fd0113", Identity: "G"},
		{Name: "Bloodroot Apothecary", OracleID: "09ecb8df-2a17-4e5a-814c-474bce54794d", Identity: "G"},
		{Name: "Llanowar Loamspeaker", OracleID: "08377424-619e-48ae-bc3c-fb199cd77cf9", Identity: "G"},
		{Name: "Sword of the Squeak", OracleID: "6ede28a7-57ea-47d6-a5fb-b0f061da2689", Identity: ""},
		{Name: "Squirrel Sovereign", OracleID: "f43d1ea5-8127-4b64-a87b-ee5cc9b9e9fa", Identity: "G"},
		{Name: "Rolling Hamsphere", OracleID: "a6c3aa17-8338-4daa-889e-d36dc715e546", Identity: ""},
		{Name: "Grumgully, the Generous", OracleID: "fa4afcf7-9cf7-4f67-95b9-1f7fe66bf332", Identity: "RG"},
		{Name: "Wolfwillow Haven", OracleID: "7579f57d-c76e-4703-a030-34fb7160cb23", Identity: "G"},
		{Name: "Evercoat Ursine", OracleID: "65c32889-3d70-449f-af76-05385c78c5a9", Identity: "G"},
		{Name: "Squirrel Mob", OracleID: "451486df-6160-4ff7-b47c-dd3760417a31", Identity: "G"},
		{Name: "Prosperous Bandit", OracleID: "2a14670b-2ab6-4e1d-9b33-610a87bdb7ce", Identity: "R"},
		{Name: "Gourmand's Talent", OracleID: "e802bf11-d3c7-4aad-8e85-99b39ff50d70", Identity: "G"},
		{Name: "Grothama, All-Devouring", OracleID: "34fd52c1-3d81-4005-b826-eeefbd7fd874", Identity: "G"},
		{Name: "Calamity of Cinders", OracleID: "fbcf0c1c-29a7-4e83-8b06-869f83be49cd", Identity: "R"},
		{Name: "Thopter Engineer", OracleID: "4ac53b34-20d2-4a53-bade-4f998fb6ae67", Identity: "R"},
		{Name: "Ant Queen", OracleID: "50de88d4-0beb-45e5-9664-d4f0e280e652", Identity: "G"},
		{Name: "Pyreswipe Hawk", OracleID: "35a03b0f-9dac-476a-97e9-67767c1e453e", Identity: "R"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// draw
		{Name: "Arterial Alchemy", OracleID: "dfc982a2-9ae8-4206-a2d7-4dcfcde02451", Identity: "R"},
		{Name: "Weirding Wood", OracleID: "9ce5cc2f-e223-4c3b-adc1-c0109fd31762", Identity: "G"},
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Kenrith's Transformation", OracleID: "a492a323-df8a-40fd-bff0-50091baa7700", Identity: "G"},
		{Name: "Snake Umbra", OracleID: "70ed2052-f03c-461d-b32a-8835c97c559f", Identity: "G"},

		// removal
		{Name: "Decimate", OracleID: "a4e5693f-12a0-451e-818d-d6efc7b4ed25", Identity: "RG"},
		{Name: "Steelbane Hydra", OracleID: "e38e3723-05f5-4a51-8364-1cda19f9cc49", Identity: "G"},
		{Name: "Thrashing Brontodon", OracleID: "60bc63dc-ac9f-4a2f-aef5-c90d0aa31553", Identity: "G"},
		{Name: "Foundation Breaker", OracleID: "8b7a3613-f1bd-4262-9b11-b631167c2c2d", Identity: "G"},
		{Name: "Scion of Calamity", OracleID: "75fddffb-68f4-4b65-bf3b-4e2ada62a522", Identity: "G"},
		{Name: "Gemrazer", OracleID: "3dfb0c0a-b68f-43b9-8475-28d0192fc4ed", Identity: "G"},
		{Name: "Wickerbough Elder", OracleID: "3d794629-9014-460a-8d3b-785eadc1cdb5", Identity: "G"},

		// wipe
		{Name: "Bane of Progress", OracleID: "51f9a6cc-8eb2-44ed-a2d9-913ac514ad67", Identity: "G"},
		{Name: "Nevinyrral's Disk", OracleID: "96230edf-568a-47dd-b877-9d92aa58fac8", Identity: ""},

		// theme
		{Name: "Swiftfoot Boots", OracleID: "c8b143ad-43ec-4e0d-a440-e348daa31391", Identity: ""},
		{Name: "Lightning Greaves", OracleID: "ca204b66-8d0c-431a-8d34-282f7c2d17da", Identity: ""},
		{Name: "Sword of the Animist", OracleID: "d79cbc61-6c15-48ea-bbba-3cffb819ccba", Identity: ""},
		{Name: "Basilisk Collar", OracleID: "f5f4dd28-f4ae-4d39-b9b8-6ebfd63c93fe", Identity: ""},
		{Name: "Helm of the Host", OracleID: "83b43aba-bf9c-4da2-967d-9daa632e97d2", Identity: ""},
		{Name: "Haywire Mite", OracleID: "749d2994-44e7-40d3-8630-7bebed239e9e", Identity: "G"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Copperline Gorge", OracleID: "a05f641c-15c9-43dc-ae0d-1ea372fd33d5", Identity: "RG"},
		{Name: "Cinder Glade", OracleID: "dfac0258-e148-4d7d-8ded-fc2466d9caa6", Identity: "RG"},
		{Name: "Rootbound Crag", OracleID: "9516c4c1-d72d-434f-97e1-6a862434a169", Identity: "RG"},
		{Name: "Game Trail", OracleID: "00de57d2-7cb6-4337-9bc6-f6711e4dfabf", Identity: "RG"},
		{Name: "Gruul Turf", OracleID: "657243dd-e479-4f4b-99d2-09b55d833a35", Identity: "RG"},
		{Name: "Temple of Abandon", OracleID: "3baa8e38-ef93-435d-b63e-f781d5bfcc68", Identity: "RG"},
		{Name: "Wooded Ridgeline", OracleID: "c2ca3e20-23ca-4d2a-88a1-5e98ff884abb", Identity: "RG"},

		// basics
		{Name: "Mountain", Count: 8, Basic: true},
		{Name: "Forest", Count: 20, Basic: true},
	},
}
