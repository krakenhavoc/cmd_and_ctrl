package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Revenant Recon (mkc-revenant-recon) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Murders at Karlov Manor Commander
// (mkc) cards in the dump. Surveil fills the graveyard and Mirko returns a creature each end step.

var preconMkcRevenantRecon = decks.Deck{
	ID:        "mkc-revenant-recon",
	Name:      "Revenant Recon",
	Archetype: "reanimator",
	Identity:  "UB",
	Summary:   "Surveil fills the graveyard and Mirko returns a creature each end step.",
	Commander: decks.Card{Name: "Mirko, Obsessive Theorist", OracleID: "1692f19e-4906-4808-965f-5f0284004f55", Identity: "UB"},
	Mainboard: []decks.Card{
		// set
		{Name: "Necromancy", OracleID: "699b192c-f3f2-4ac5-9ca9-e35bcf08ad8a", Identity: "B"},
		{Name: "Twilight Prophet", OracleID: "a3afd8b9-d499-40f7-be41-f8fee6636a1d", Identity: "B"},
		{Name: "Alandra, Sky Dreamer", OracleID: "97bb1589-2941-4a75-a5f6-916871e51e9e", Identity: "U"},
		{Name: "Ancient Stone Idol", OracleID: "5f981cca-5cd9-49e4-ab1a-bbbf6fc7e737", Identity: ""},
		{Name: "Overseer of the Damned", OracleID: "c1f085ce-5b52-45b3-aef0-f77f36b3da36", Identity: "B"},
		{Name: "Tezzeret, Betrayer of Flesh", OracleID: "5dedd5a9-bc5d-47bb-9ae1-7d683843d041", Identity: "U"},
		{Name: "Ethereal Investigator", OracleID: "24038629-7c12-45ef-8ec4-0d2bb3e2265c", Identity: "U"},
		{Name: "Ugin's Mastery", OracleID: "d6158860-ada8-4e39-8156-23dee2f68f79", Identity: ""},
		{Name: "Curate", OracleID: "75e8907d-f726-4a63-ba8b-c0fd4936734e", Identity: "U"},
		{Name: "Mission Briefing", OracleID: "c3a68018-9eff-47e6-a612-182886d28fe3", Identity: "U"},
		{Name: "Pile On", OracleID: "361b0d7f-1e43-45c5-92c2-92baacaf326f", Identity: "B"},
		{Name: "Enhanced Surveillance", OracleID: "bfb5104b-01e3-4d37-ac93-1dc342121531", Identity: "U"},
		{Name: "Tangletrove Kelp", OracleID: "1d7d9404-cad6-4c1a-bd47-7a31ebb2791c", Identity: "U"},
		{Name: "Erdwal Illuminator", OracleID: "5ff4ef34-acb9-46c3-8530-f4b093807066", Identity: "U"},
		{Name: "Detective of the Month", OracleID: "10d1d6ca-95f8-48da-8798-37c8aadb1f1f", Identity: "U"},
		{Name: "Dogged Detective", OracleID: "c5a1516a-5e01-48c5-88c7-2178f4b2ad24", Identity: "B"},
		{Name: "Master of Death", OracleID: "3a16bdda-8499-47e4-b870-b9576f4c1a83", Identity: "UB"},
		{Name: "Unshakable Tail", OracleID: "3d28e89d-d5e2-46b1-8dd2-d808b78f08fe", Identity: "B"},
		{Name: "Final-Word Phantom", OracleID: "f07db0f7-7d25-4395-9af3-6b0ca9197b61", Identity: "U"},
		{Name: "Case of the Shifting Visage", OracleID: "409697d5-ce3c-46aa-a97d-969d143a2a65", Identity: "U"},
		{Name: "Notion Rain", OracleID: "f93dbe17-71d1-4542-96ff-81ac6da9513f", Identity: "UB"},
		{Name: "Lazav, the Multifarious", OracleID: "c14bcef2-6d49-4430-86d0-e5a87ba442d9", Identity: "UB"},
		{Name: "Sinister Starfish", OracleID: "58321467-41d6-4419-bcb2-cd3e60f677b3", Identity: "B"},
		{Name: "Panoptic Projektor", OracleID: "1e1a787a-2294-472d-908d-d4d72821a7cc", Identity: ""},
		{Name: "Connive", OracleID: "6e07e7ae-1bb7-4831-adb9-a5e71b7d79e3", Identity: "UB"},
		{Name: "Counterpoint", OracleID: "dad4af15-5b26-417d-a41b-29e671e878f4", Identity: "UB"},
		{Name: "Watcher of Hours", OracleID: "b2354092-7a4c-4e69-9c0a-0a2e146dc00c", Identity: "U"},
		{Name: "Confirm Suspicions", OracleID: "a30d076b-c942-45e4-b943-3749ce955291", Identity: "U"},
		{Name: "Charnel Serenade", OracleID: "54c3d8ba-ee7c-4f15-8ee3-e5daf860b428", Identity: "B"},
		{Name: "Ephara's Dispersal", OracleID: "1e0bb57a-f5c7-45e9-b5b9-5bb3ec930108", Identity: "U"},
		{Name: "Ransom Note", OracleID: "49c0aac5-d650-4ada-a194-3bf77f104bc1", Identity: ""},
		{Name: "Follow the Bodies", OracleID: "2d6a0d89-7ebd-420e-9892-be1506ab3714", Identity: "U"},
		{Name: "Disinformation Campaign", OracleID: "1dd336b0-9b13-4180-b80a-e8ba5d63d04f", Identity: "UB"},
		{Name: "Dimir Spybug", OracleID: "3bb7041c-4f3e-4123-9181-3442ea0c98e8", Identity: "UB"},
		{Name: "Foreboding Steamboat", OracleID: "d97a0e41-9dd7-4466-afb7-3d8bd6cd0eed", Identity: "B"},
		{Name: "Thoughtbound Phantasm", OracleID: "ca14f1b6-e8c2-4ea5-9375-5ed63f355052", Identity: "U"},
		{Name: "Whispering Snitch", OracleID: "b6836023-4475-415e-9671-980d9eb6e762", Identity: "B"},
		{Name: "Copy Catchers", OracleID: "d8e276a8-1234-4b61-84cf-4bf231ea3129", Identity: "U"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Laser Screwdriver", OracleID: "9602b5f7-65f9-4447-815e-f60d3e4f7290", Identity: ""},
		{Name: "Eye of Ojer Taq", OracleID: "0b1557e8-3dd6-4276-8b8e-505e7ea944ec", Identity: ""},
		{Name: "Teval's Judgment", OracleID: "71fc2393-f55c-4b06-897c-fb7d4199b5f5", Identity: "B"},
		{Name: "Currency Converter", OracleID: "981298e6-ddee-49c0-9377-f47f019b4138", Identity: ""},
		{Name: "H.E.R.B.I.E., Lovable Robot", OracleID: "064a2f4a-ff3f-4622-8727-24b22965416d", Identity: ""},
		{Name: "Forger's Foundry", OracleID: "118da256-d1ea-44e8-9026-317e49694d29", Identity: "U"},

		// removal
		{Name: "Cryptic Command", OracleID: "a3e51a35-09df-4189-b131-08a21e6a557d", Identity: "U"},
		{Name: "Cemetery Reaper", OracleID: "70fa209f-5e79-44de-81ce-1d8d0d8c1006", Identity: "B"},
		{Name: "Eldrazi Confluence", OracleID: "01160cb5-6d83-4317-9522-74083b3a83bb", Identity: ""},
		{Name: "Lamentation", OracleID: "88e43e62-8bce-41b3-ac2d-47043fcc7077", Identity: "B"},

		// wipe
		{Name: "Nevinyrral's Disk", OracleID: "96230edf-568a-47dd-b877-9d92aa58fac8", Identity: ""},
		{Name: "Deadly Tempest", OracleID: "b5516bc9-ec8d-4323-8748-96c49d7d0622", Identity: "B"},

		// theme
		{Name: "Emry, Lurker of the Loch", OracleID: "da3e7d3d-2ca0-40c3-9602-fca37c92f507", Identity: "U"},
		{Name: "Reassembling Skeleton", OracleID: "9dbc3530-b278-4c8d-b2cc-a09dfac9d5e5", Identity: "B"},
		{Name: "Myr Retriever", OracleID: "d07d3be3-f69d-4484-8467-cffd43871788", Identity: ""},
		{Name: "Scrap Trawler", OracleID: "164f3f85-21fc-40b7-9871-4f303ba98428", Identity: ""},
		{Name: "Phyrexian Reclamation", OracleID: "647ca69e-cc01-4b2b-b376-bee2a98331e8", Identity: "B"},
		{Name: "Millikin", OracleID: "fa4dffda-6f04-4d0b-829d-28a1a5794dee", Identity: ""},
		{Name: "Umbral Collar Zealot", OracleID: "12db6263-75c2-442f-a1a5-7af7915f8f9f", Identity: "B"},
		{Name: "Persist", OracleID: "367d4cf2-270f-4236-af10-7d5e8ea8c9fe", Identity: "B"},
		{Name: "Hedron Crab", OracleID: "7216f974-3c84-40ef-b904-82019900c204", Identity: "U"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "River of Tears", OracleID: "8a83d284-75a0-4901-b7d9-c4b7586ee327", Identity: "UB"},
		{Name: "Port of Karfell", OracleID: "f500a8a4-6135-448c-9116-bd2695a72229", Identity: "UB"},
		{Name: "Labyrinth of Skophos", OracleID: "9ec5a487-d8ed-459a-8f58-56f6e9a2dfe8", Identity: ""},
		{Name: "Tocasia's Dig Site", OracleID: "a91f93fd-e428-4a36-b1b3-604b47a34287", Identity: ""},
		{Name: "Sunken Hollow", OracleID: "cd2c90ac-2b04-461c-92f3-939871b6b6a3", Identity: "UB"},
		{Name: "Drowned Catacomb", OracleID: "819fc966-434e-470f-91e9-a38df974ad17", Identity: "UB"},
		{Name: "Morphic Pool", OracleID: "bd004c9d-771e-4e63-a97d-a2259c096af8", Identity: "UB"},

		// basics
		{Name: "Island", Count: 15, Basic: true},
		{Name: "Swamp", Count: 13, Basic: true},
	},
}
