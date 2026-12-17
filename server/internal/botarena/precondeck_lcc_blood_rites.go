package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Blood Rites (lcc-blood-rites) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the The Lost Caverns of Ixalan Commander
// (lcc) cards in the dump. Vampires that turn sacrifices into drains and Demons.

var preconLccBloodRites = decks.Deck{
	ID:        "lcc-blood-rites",
	Name:      "Blood Rites",
	Archetype: "tribal",
	Identity:  "WB",
	Summary:   "Vampires that turn sacrifices into drains and Demons.",
	Commander: decks.Card{Name: "Clavile\u00f1o, First of the Blessed", OracleID: "2b62a716-7831-4c76-8f2d-b99b04e33350", Identity: "WB"},
	Mainboard: []decks.Card{
		// set
		{Name: "Strionic Resonator", OracleID: "cf751552-156f-4f81-ac94-9814dce099f9", Identity: ""},
		{Name: "Cruel Celebrant", OracleID: "3ee78cfc-0e9e-4737-a7e2-b42f94228040", Identity: "WB"},
		{Name: "Charismatic Conqueror", OracleID: "3dcc35f3-74dc-46a8-8aa9-3411189f0547", Identity: "W"},
		{Name: "Amulet of Vigor", OracleID: "dba16032-66c1-4ccb-9d65-d41ac550d182", Identity: ""},
		{Name: "Drana, Liberator of Malakir", OracleID: "89b24b5f-d837-4274-8877-8ff7dc2708ba", Identity: "B"},
		{Name: "Temple Bell", OracleID: "fc8032e9-c83a-4cf9-92e1-b1d2d9642695", Identity: ""},
		{Name: "Cordial Vampire", OracleID: "d61fb9e8-d05a-481a-a90f-5def300c9abb", Identity: "B"},
		{Name: "Illustrious Wanderglyph", OracleID: "72adf091-4491-4afe-b893-b8d20ad38a86", Identity: "W"},
		{Name: "Mimic Vat", OracleID: "6ebdc9f3-6b23-4716-8011-48f00d7e30c8", Identity: ""},
		{Name: "Master of Dark Rites", OracleID: "a65250f6-55e2-47ed-a355-d690047db6f2", Identity: "B"},
		{Name: "Olivia's Wrath", OracleID: "9aebd891-c8c5-4309-a07b-6cab1b204172", Identity: "B"},
		{Name: "Carmen, Cruel Skymarcher", OracleID: "84c24e62-26bd-4ca4-b6b9-d31e2065f13b", Identity: "WB"},
		{Name: "Legion Lieutenant", OracleID: "5fa1b2f0-3ba4-49db-9cb5-b6130e4c255e", Identity: "WB"},
		{Name: "Temple Altisaur", OracleID: "1f499d39-b963-45c0-9604-d3cab98c9e05", Identity: "W"},
		{Name: "Wakening Sun's Avatar", OracleID: "3c2aec69-ffd9-4a34-888c-58adbbb99bb5", Identity: "W"},
		{Name: "Kinjalli's Sunwing", OracleID: "b9243163-b726-432e-830f-86132aa7f34a", Identity: "W"},
		{Name: "Champion of Dusk", OracleID: "5f7f0a38-fb7e-4ee8-a712-9aa911f17dae", Identity: "B"},
		{Name: "Patron of the Vein", OracleID: "8dbc8fdb-36ce-4f30-b679-9c2029fcd9c6", Identity: "B"},
		{Name: "Mavren Fein, Dusk Apostle", OracleID: "1b94a11b-21b0-4465-a520-69608f022fb4", Identity: "W"},
		{Name: "Bronzebeak Foragers", OracleID: "0f5f6f3e-1b3c-43e2-b11d-bd454366845c", Identity: "W"},
		{Name: "Bloodline Necromancer", OracleID: "f2a54e85-dd8b-462c-a811-c9553dc349a5", Identity: "B"},
		{Name: "Dusk Legion Zealot", OracleID: "ea2dce18-195e-4681-a687-f9819edaf9fc", Identity: "B"},
		{Name: "New Blood", OracleID: "021d654e-b731-40d0-a18e-eaff43f9fdb9", Identity: "B"},
		{Name: "Sorin, Lord of Innistrad", OracleID: "5c780dda-ee76-482a-a610-53c321c4fdec", Identity: "WB"},
		{Name: "Glass-Cast Heart", OracleID: "3edd6272-20fa-4c3a-bf34-2f253cc8ac9e", Identity: "B"},
		{Name: "March of the Canonized", OracleID: "9eb427ab-1483-4c40-8cb2-fd463e1e5fe0", Identity: "W"},
		{Name: "Skeleton Crew", OracleID: "2536750c-3c4f-4e00-b517-680ad4fd2ecc", Identity: "B"},
		{Name: "Oathsworn Vampire", OracleID: "e1fb696f-1df8-4571-9710-0d79001326d3", Identity: "B"},
		{Name: "Redemption Choir", OracleID: "90c62b27-027a-44a3-8d21-3c62701b18a8", Identity: "W"},
		{Name: "Bloodtracker", OracleID: "fcf9ced2-867d-4bc5-b7b6-6153ed2cac97", Identity: "B"},
		{Name: "Francisco, Fowl Marauder", OracleID: "1dbe4eb4-8313-459a-89ce-982442cd0cd0", Identity: "B"},
		{Name: "Altar of the Wretched", OracleID: "c551f007-9740-4a2a-8ef5-7be1a7afe14b", Identity: "B"},
		{Name: "Promise of Aclazotz", OracleID: "4ef4b4f9-47cd-4862-8cbb-b6e624d6e6fc", Identity: "B"},
		{Name: "Dusk Legion Sergeant", OracleID: "f8b12c43-d83a-4e5b-a525-5ee1ae850817", Identity: "B"},
		{Name: "Chalice of the Void", OracleID: "74027ba4-a6ba-4696-baf1-60ef0b27ee0a", Identity: ""},
		{Name: "Majestic Heliopterus", OracleID: "d3b49970-46b7-441b-bff8-8403d982b8a7", Identity: "W"},
		{Name: "Fathom Fleet Captain", OracleID: "7bcf3090-95c6-4384-a857-9fe571e6da85", Identity: "B"},
		{Name: "Timothar, Baron of Bats", OracleID: "82e03151-3990-451c-99cc-c7d386872df2", Identity: "B"},
		{Name: "The Grim Captain's Locker", OracleID: "29931e18-9dac-46fe-b9a4-72d838d79882", Identity: "B"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Crowded Crypt", OracleID: "25712827-626a-484d-bc52-f3bd6087857f", Identity: "B"},
		{Name: "Mari, the Killing Quill", OracleID: "5f1fdc23-9af0-41a1-aeba-7288f9642734", Identity: "B"},
		{Name: "Bounty Board", OracleID: "e40c66cf-0a4a-4833-98bf-c685d35b9309", Identity: ""},
		{Name: "Common Crook", OracleID: "ebcbfdba-34c7-40eb-91a9-d306ff5ae8b9", Identity: "B"},
		{Name: "Black Market Connections", OracleID: "d2664f28-49e1-46f8-a863-b217e961a57c", Identity: "B"},
		{Name: "Wayfarer's Bauble", OracleID: "31f15274-301b-47c5-ba19-0ced04520878", Identity: ""},

		// removal
		{Name: "Murderous Rider", OracleID: "1080c5b5-6651-4c6a-93e6-099fbe389e26", Identity: "B"},
		{Name: "Summon: Ixion", OracleID: "1ccb8122-9135-4b8d-b1d1-18997fd7e9d2", Identity: "W"},
		{Name: "Lamentation", OracleID: "88e43e62-8bce-41b3-ac2d-47043fcc7077", Identity: "B"},
		{Name: "Sanguinary Priest", OracleID: "22f5f39d-0898-4c47-8fa8-7d97102d3229", Identity: "B"},
		{Name: "Swords to Plowshares", OracleID: "b1544f21-7e98-461b-aed5-e748b0168c52", Identity: "W"},
		{Name: "Anguished Unmaking", OracleID: "ad09b3c3-c8e7-481c-8c45-e7f234935117", Identity: "WB"},
		{Name: "Infernal Grasp", OracleID: "94f0a572-e91c-4b56-a5d1-6cbbeabd210d", Identity: "B"},

		// wipe
		{Name: "The Night of the Doctor", OracleID: "a9c1fa95-34a8-42ef-af2f-1394df23cad8", Identity: "W"},
		{Name: "Fumigate", OracleID: "b17ea905-0696-4e58-b564-557e87236e27", Identity: "W"},

		// theme
		{Name: "Pitiless Plunderer", OracleID: "a784481f-eccb-4112-bb38-04a659319660", Identity: "B"},
		{Name: "Zulaport Cutthroat", OracleID: "76b003e0-15af-4f22-bdf2-1ade5430964a", Identity: "B"},
		{Name: "Viscera Seer", OracleID: "f82a4e85-526d-4456-b700-7760043a31be", Identity: "B"},
		{Name: "Ayara, First of Locthwain", OracleID: "388168b3-ec68-4af2-b88c-6a5ec88c15f6", Identity: "B"},
		{Name: "Archon of Cruelty", OracleID: "aa1a6646-c1e6-4bff-9092-43ee3e137914", Identity: "B"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Arch of Orazca", OracleID: "3bb518ff-399b-4ce7-b9ad-a1d563dd7792", Identity: ""},
		{Name: "Isolated Chapel", OracleID: "7e5d9efe-48a9-434b-bb09-056e0e09cc9a", Identity: "WB"},
		{Name: "Vault of Champions", OracleID: "ebc5ac83-08d4-4d6b-b840-0c4ba71a38ab", Identity: "WB"},
		{Name: "Shineshadow Snarl", OracleID: "c9fc13d6-bd10-47bc-b2b6-7f67a1f3371e", Identity: "WB"},
		{Name: "Orzhov Basilica", OracleID: "aa00ae0b-7c0f-427e-8102-ce0e2a6af5df", Identity: "WB"},
		{Name: "Sunlit Marsh", OracleID: "a5e5a259-5fa7-4b01-93cb-a2b4aaf80927", Identity: "WB"},
		{Name: "Goldmire Bridge", OracleID: "c9b7ea9c-3bcb-4538-aa25-cdb82a52037e", Identity: "WB"},

		// basics
		{Name: "Plains", Count: 9, Basic: true},
		{Name: "Swamp", Count: 19, Basic: true},
	},
}
