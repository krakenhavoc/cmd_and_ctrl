package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Veloci-Ramp-Tor (lcc-veloci-ramp-tor) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the The Lost Caverns of Ixalan Commander
// (lcc) cards in the dump. Dinosaurs that discover more of themselves off Pantlaza.

var preconLccVelociRampTor = decks.Deck{
	ID:        "lcc-veloci-ramp-tor",
	Name:      "Veloci-Ramp-Tor",
	Archetype: "tribal",
	Identity:  "WRG",
	Summary:   "Dinosaurs that discover more of themselves off Pantlaza.",
	Commander: decks.Card{Name: "Pantlaza, Sun-Favored", OracleID: "b828ba28-e98d-498b-9ab4-d4aa7143e407", Identity: "WRG"},
	Mainboard: []decks.Card{
		// set
		{Name: "Strionic Resonator", OracleID: "cf751552-156f-4f81-ac94-9814dce099f9", Identity: ""},
		{Name: "Charismatic Conqueror", OracleID: "3dcc35f3-74dc-46a8-8aa9-3411189f0547", Identity: "W"},
		{Name: "Amulet of Vigor", OracleID: "dba16032-66c1-4ccb-9d65-d41ac550d182", Identity: ""},
		{Name: "Apex Altisaur", OracleID: "fc467fe5-85ab-4c95-8d21-49096778b107", Identity: "G"},
		{Name: "Zacama, Primal Calamity", OracleID: "23270e4a-a222-4ffb-a946-d0e20d665187", Identity: "WRG"},
		{Name: "Temple Bell", OracleID: "fc8032e9-c83a-4cf9-92e1-b1d2d9642695", Identity: ""},
		{Name: "Quartzwood Crasher", OracleID: "178a79e2-64fd-4777-95fe-98b7834a642a", Identity: "RG"},
		{Name: "Illustrious Wanderglyph", OracleID: "72adf091-4491-4afe-b893-b8d20ad38a86", Identity: "W"},
		{Name: "Mimic Vat", OracleID: "6ebdc9f3-6b23-4716-8011-48f00d7e30c8", Identity: ""},
		{Name: "Regal Behemoth", OracleID: "797c2b1c-c373-4735-b397-f561559c7c61", Identity: "G"},
		{Name: "Runic Armasaur", OracleID: "48e8ae59-a234-498e-9dae-bac8d1424ea5", Identity: "G"},
		{Name: "Wrathful Raptors", OracleID: "1ba92b64-d821-4c24-aed6-fc90d0c63c10", Identity: "R"},
		{Name: "Marauding Raptor", OracleID: "b3fe2f61-c58e-4ebc-a5e3-99d6b6f62caf", Identity: "R"},
		{Name: "Ranging Raptors", OracleID: "2a86b70b-34ca-45df-8aa1-c3fb2da72dc3", Identity: "G"},
		{Name: "Temple Altisaur", OracleID: "1f499d39-b963-45c0-9604-d3cab98c9e05", Identity: "W"},
		{Name: "Otepec Huntmaster", OracleID: "41623eab-38b5-4058-8de2-e6b8706de7a2", Identity: "R"},
		{Name: "Wakening Sun's Avatar", OracleID: "3c2aec69-ffd9-4a34-888c-58adbbb99bb5", Identity: "W"},
		{Name: "Scion of Calamity", OracleID: "75fddffb-68f4-4b65-bf3b-4e2ada62a522", Identity: "G"},
		{Name: "Kinjalli's Sunwing", OracleID: "b9243163-b726-432e-830f-86132aa7f34a", Identity: "W"},
		{Name: "Coercive Recruiter", OracleID: "ad33530c-a8df-4c1c-a863-501e583290b6", Identity: "R"},
		{Name: "Sunfrill Imitator", OracleID: "2f618a4a-8b76-4c87-baa7-fb6a17f6f51c", Identity: "G"},
		{Name: "Mavren Fein, Dusk Apostle", OracleID: "1b94a11b-21b0-4465-a520-69608f022fb4", Identity: "W"},
		{Name: "Bronzebeak Foragers", OracleID: "0f5f6f3e-1b3c-43e2-b11d-bd454366845c", Identity: "W"},
		{Name: "Atzocan Seer", OracleID: "affced7f-797d-4e50-8a24-2da14de44e43", Identity: "WG"},
		{Name: "Contest of Claws", OracleID: "e30d5114-40d7-4dc5-8067-9c5e9625e097", Identity: "G"},
		{Name: "March of the Canonized", OracleID: "9eb427ab-1483-4c40-8cb2-fd463e1e5fe0", Identity: "W"},
		{Name: "Ruinous Intrusion", OracleID: "4f945baa-40a9-4494-b2f9-f1926f3fec84", Identity: "G"},
		{Name: "Thunderherd Migration", OracleID: "006bbd8b-2007-419d-8b84-9ff73f2f95b7", Identity: "G"},
		{Name: "Dinosaur Egg", OracleID: "ac4d5a97-6177-4eac-b0f2-cf10531ad879", Identity: "G"},
		{Name: "Gemcutter Buccaneer", OracleID: "68e45c07-96c5-4f87-a816-d9fa4f119740", Identity: "R"},
		{Name: "Deeproot Elite", OracleID: "764e8e6e-0ace-4fc8-8ca5-468a10ae3b73", Identity: "G"},
		{Name: "Kari Zev, Skyship Raider", OracleID: "786baa29-afd4-40f0-95c8-920a972b9175", Identity: "R"},
		{Name: "Redemption Choir", OracleID: "90c62b27-027a-44a3-8d21-3c62701b18a8", Identity: "W"},
		{Name: "Topography Tracker", OracleID: "0171861e-98d5-4e58-834f-899d8ad7acea", Identity: "G"},
		{Name: "Deeproot Historian", OracleID: "4b8d82fe-571d-4fd6-8d0c-77b7e5ef3e23", Identity: "G"},
		{Name: "Raging Swordtooth", OracleID: "626709bc-6c29-434f-9e3f-b84bb8a5c431", Identity: "RG"},
		{Name: "Wayta, Trainer Prodigy", OracleID: "e507df33-d150-4b21-8ddb-90799f412dd8", Identity: "WRG"},
		{Name: "Tributary Instructor", OracleID: "1c70b9d8-b04e-48f8-a4e0-12ce077d22f2", Identity: "G"},
		{Name: "Shifting Ceratops", OracleID: "6cac6f76-f3c6-4b00-a468-166b07853401", Identity: "G"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Cultivate", OracleID: "8b755881-a72d-4e21-a369-d2924eb4585a", Identity: "G"},
		{Name: "Thought Vessel", OracleID: "9965d9c5-2ebf-4a6c-930e-55c5890979be", Identity: ""},

		// draw
		{Name: "Ripjaw Raptor", OracleID: "80bb9ce4-1f3c-42ca-b75f-9a6b2f42073b", Identity: "G"},
		{Name: "Curious Altisaur", OracleID: "80686908-abb5-4728-a5f6-71baca27f467", Identity: "G"},
		{Name: "Courageous Resolve", OracleID: "3f7452aa-b075-47d9-b61f-061d61c7d1b4", Identity: "W"},
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Garruk's Uprising", OracleID: "3127ae9b-a7a7-43ec-89d7-688f8445b33d", Identity: "G"},

		// removal
		{Name: "Thrashing Brontodon", OracleID: "60bc63dc-ac9f-4a2f-aef5-c90d0aa31553", Identity: "G"},
		{Name: "Flaming Tyrannosaurus", OracleID: "89505f24-6c96-4062-8171-1851f7e7395b", Identity: "R"},
		{Name: "Raging Regisaur", OracleID: "3d563149-7d4e-43e5-b701-28e3212051ec", Identity: "RG"},
		{Name: "Swords to Plowshares", OracleID: "b1544f21-7e98-461b-aed5-e748b0168c52", Identity: "W"},
		{Name: "Path to Exile", OracleID: "d683d985-9888-4d21-8b5f-69e69ce4a03b", Identity: "W"},

		// wipe
		{Name: "Austere Command", OracleID: "09cc8709-fe10-472a-b05c-e89f3523018d", Identity: "W"},
		{Name: "Wrath of God", OracleID: "34515b16-c9a4-4f98-8c77-416a7a523407", Identity: "W"},

		// theme
		{Name: "Strong, the Brutish Thespian", OracleID: "f0ef48e1-c3d7-4ce2-8f7c-653342778cae", Identity: "G"},
		{Name: "Chimil, the Inner Sun", OracleID: "119d9671-61ba-4629-89b1-f94bdec5cb74", Identity: ""},
		{Name: "Brash Taunter", OracleID: "3e41648f-c5a9-4b26-b97e-8176fe5e9c85", Identity: "R"},
		{Name: "Hulking Raptor", OracleID: "9f2e7533-cfc1-4dd8-a9b8-09cdc712ef2f", Identity: "G"},
		{Name: "Rampaging Ferocidon", OracleID: "3e5ca524-8dd1-4f7f-a467-5210d768b8a1", Identity: "R"},
		{Name: "Hornet Nest", OracleID: "123d2b6e-114e-4767-860d-50790382ca4a", Identity: "G"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Llanowar Reborn", OracleID: "92acb789-0e42-465c-ac16-40fefec48805", Identity: "G"},
		{Name: "Arch of Orazca", OracleID: "3bb518ff-399b-4ce7-b9ad-a1d563dd7792", Identity: ""},
		{Name: "Clifftop Retreat", OracleID: "d7faa3c8-46cf-46b2-bfa4-89000307cf18", Identity: "WR"},
		{Name: "Cinder Glade", OracleID: "dfac0258-e148-4d7d-8ded-fc2466d9caa6", Identity: "RG"},
		{Name: "Canopy Vista", OracleID: "dcb7e046-f01b-497c-88e5-57794eb30ce5", Identity: "WG"},
		{Name: "Rootbound Crag", OracleID: "9516c4c1-d72d-434f-97e1-6a862434a169", Identity: "RG"},
		{Name: "Sunpetal Grove", OracleID: "402ec768-76fb-474e-ae74-babc90d833c4", Identity: "WG"},
		{Name: "Spectator Seating", OracleID: "cf6d10ed-85c3-48f2-8ba0-2960e03b408b", Identity: "WR"},
		{Name: "Temple of Triumph", OracleID: "6f0d94d9-64bb-4175-83bc-301e8f79f54f", Identity: "WR"},

		// basics
		{Name: "Plains", Count: 8, Basic: true},
		{Name: "Mountain", Count: 5, Basic: true},
		{Name: "Forest", Count: 13, Basic: true},
	},
}
