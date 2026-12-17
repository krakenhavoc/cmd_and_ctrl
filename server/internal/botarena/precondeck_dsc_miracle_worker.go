package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Miracle Worker (dsc-miracle-worker) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Duskmourn: House of Horror Commander
// (dsc) cards in the dump. Auras and enchantments, with miracles off the top.

var preconDscMiracleWorker = decks.Deck{
	ID:        "dsc-miracle-worker",
	Name:      "Miracle Worker",
	Archetype: "enchantress",
	Identity:  "WUB",
	Summary:   "Auras and enchantments, with miracles off the top.",
	Commander: decks.Card{Name: "Aminatou, Veil Piercer", OracleID: "bf45f5ee-4d5f-4920-b612-b5492c2f035d", Identity: "WUB"},
	Mainboard: []decks.Card{
		// set
		{Name: "The Master of Keys", OracleID: "37dc566e-a91a-448c-9967-b178a93ffb62", Identity: "WUB"},
		{Name: "Mirrormade", OracleID: "79a71fe5-38ce-4bb5-aea0-c9b9a856d397", Identity: "U"},
		{Name: "Sigil of the Empty Throne", OracleID: "3b9b5b22-5a7d-4e37-a870-ca0f0efa4f36", Identity: "W"},
		{Name: "Cemetery Tampering", OracleID: "9babcd0a-531f-417d-905e-b916a87112bb", Identity: "B"},
		{Name: "Demon of Fate's Design", OracleID: "53716e0b-4d4e-40b0-8370-38e11f73d195", Identity: "B"},
		{Name: "Fear of Sleep Paralysis", OracleID: "a3a1f149-febe-4ff6-9e34-8b82ef21c2ee", Identity: "U"},
		{Name: "Redress Fate", OracleID: "e8ff6780-5f22-42fa-a7c1-7406e8203063", Identity: "W"},
		{Name: "Soaring Lightbringer", OracleID: "65ea7eb1-751b-4ecd-83cb-e9b6015ec194", Identity: "W"},
		{Name: "Secret Arcade // Dusty Parlor", OracleID: "c8abde48-a07a-42a0-a43b-c357e6d9cad4", Identity: "W"},
		{Name: "They Came from the Pipes", OracleID: "1b8870fd-2d8a-42af-8173-b747d8d4c04f", Identity: "U"},
		{Name: "Polluted Cistern // Dim Oubliette", OracleID: "cfcf34ba-b412-447f-b200-d841371c0a1c", Identity: "B"},
		{Name: "Cramped Vents // Access Maze", OracleID: "1e847d69-e527-4bb9-a624-17c25ac4fed4", Identity: "B"},
		{Name: "Demonic Covenant", OracleID: "393b9d9e-9d71-43e7-aede-eac7f85d2365", Identity: "B"},
		{Name: "Athreos, Shroud-Veiled", OracleID: "9aacc1ce-8d0d-4a24-9a15-74635f2f127d", Identity: "WB"},
		{Name: "Life Insurance", OracleID: "50779f73-c538-4364-aca4-4ab069a00814", Identity: "WB"},
		{Name: "Spirit-Sister's Call", OracleID: "83914a83-4de2-4d64-9770-f68a12014167", Identity: "WB"},
		{Name: "Phenomenon Investigators", OracleID: "cc9088c4-6f6b-4a1a-90f1-794eb1e938c6", Identity: "UB"},
		{Name: "Mesa Enchantress", OracleID: "8f4b8a19-72f4-48ed-ac05-62a7c7525797", Identity: "W"},
		{Name: "Ondu Spiritdancer", OracleID: "d2ae893f-52af-4645-8712-d62fb78f901e", Identity: "W"},
		{Name: "Retreat to Coralhelm", OracleID: "c450f6b7-bb2a-4b8c-aec7-d27555137b63", Identity: "U"},
		{Name: "Fate Unraveler", OracleID: "7d66f67d-3148-4636-ac5a-2cf8a51d5e50", Identity: "B"},
		{Name: "Archetype of Imagination", OracleID: "a5458de0-0f61-49a3-a013-d90f92559809", Identity: "U"},
		{Name: "Moon-Blessed Cleric", OracleID: "89ed0598-a3ee-4d14-9a35-25e0dd80d9fb", Identity: "W"},
		{Name: "The Eldest Reborn", OracleID: "44ed4c0c-a012-4895-a547-b04150553bba", Identity: "B"},
		{Name: "Ancient Cellarspawn", OracleID: "b8510b34-0e5f-4639-9db1-1ba40d84b800", Identity: "B"},
		{Name: "Metamorphosis Fanatic", OracleID: "017aa9b3-a8ea-4588-9c50-e914a7d8e4ee", Identity: "B"},
		{Name: "Nightmare Shepherd", OracleID: "b8ee0dfc-f588-43b6-ab96-f3a3c58a8a3d", Identity: "B"},
		{Name: "Auramancer", OracleID: "bd5eb181-6a69-4dc2-93a0-fa000291bc3d", Identity: "W"},
		{Name: "Entreat the Angels", OracleID: "b349f018-c20b-48b0-9e65-d5fd56b24b88", Identity: "W"},
		{Name: "Terminus", OracleID: "3dd196b6-a85a-4e3e-bb57-ec34241f8117", Identity: "W"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Thought Vessel", OracleID: "9965d9c5-2ebf-4a6c-930e-55c5890979be", Identity: ""},
		{Name: "Talisman of Dominance", OracleID: "4c0a0448-b9d6-43a0-8549-64066dac63f0", Identity: "UB"},
		{Name: "Black Market Connections", OracleID: "d2664f28-49e1-46f8-a863-b217e961a57c", Identity: "B"},
		{Name: "Wayfarer's Bauble", OracleID: "31f15274-301b-47c5-ba19-0ced04520878", Identity: ""},
		{Name: "Deadly Dispute", OracleID: "457af74a-02b3-4659-846d-63e482667f34", Identity: "B"},
		{Name: "Talisman of Hierarchy", OracleID: "b693c3de-2eaf-4850-b405-e79d00adefda", Identity: "WB"},
		{Name: "Talisman of Progress", OracleID: "00e35322-1a9a-41e3-9ce1-359c8eaa3bc7", Identity: "WU"},
		{Name: "Dimir Signet", OracleID: "7d881c57-0bd9-4c57-aa4a-b10808b86143", Identity: "UB"},
		{Name: "Orzhov Signet", OracleID: "de3dcb5d-775a-479f-99f5-d1883ed9b1b5", Identity: "WB"},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Arcane Denial", OracleID: "ab1cc360-b9de-48d9-9983-4dfe4a7d2a37", Identity: "U"},

		// removal
		{Name: "Swords to Plowshares", OracleID: "b1544f21-7e98-461b-aed5-e748b0168c52", Identity: "W"},
		{Name: "Path to Exile", OracleID: "d683d985-9888-4d21-8b5f-69e69ce4a03b", Identity: "W"},
		{Name: "Anguished Unmaking", OracleID: "ad09b3c3-c8e7-481c-8c45-e7f234935117", Identity: "WB"},
		{Name: "Pongify", OracleID: "05849bd6-8f38-4031-be2b-e2aa03beb8cc", Identity: "U"},
		{Name: "Stroke of Midnight", OracleID: "9a107e48-3d50-4941-95b1-10f2b29a4245", Identity: "W"},
		{Name: "Infernal Grasp", OracleID: "94f0a572-e91c-4b56-a5d1-6cbbeabd210d", Identity: "B"},
		{Name: "Withering Torment", OracleID: "ffce81c5-1b58-4882-a4e7-6f8d7cb170de", Identity: "B"},

		// wipe
		{Name: "Toxic Deluge", OracleID: "afaef788-34d1-460b-b884-9d7ae6ddeb18", Identity: "B"},
		{Name: "Austere Command", OracleID: "09cc8709-fe10-472a-b05c-e89f3523018d", Identity: "W"},

		// theme
		{Name: "Phyrexian Arena", OracleID: "ee579a32-a048-4335-b966-231ba731cdea", Identity: "B"},
		{Name: "Propaganda", OracleID: "ea9709b6-4c37-4d5a-b04d-cd4c42e4f9dd", Identity: "U"},
		{Name: "Ghostly Prison", OracleID: "e828b189-0e8f-43b8-b909-4c23e742e028", Identity: "W"},
		{Name: "Loran of the Third Path", OracleID: "b3d81980-76f2-44e2-b1c9-01e30c726312", Identity: "W"},
		{Name: "Darksteel Mutation", OracleID: "05a4f8ff-49da-42af-add5-6248c4b0644b", Identity: "W"},
		{Name: "Sram, Senior Edificer", OracleID: "7e00b0cd-d212-4604-ba07-da21f4fe00b0", Identity: "W"},
		{Name: "Bident of Thassa", OracleID: "e1afaef7-9fa3-4662-a95f-adfb0da9fd11", Identity: "U"},
		{Name: "Necromancy", OracleID: "699b192c-f3f2-4ac5-9ca9-e35bcf08ad8a", Identity: "B"},
		{Name: "Grasp of Fate", OracleID: "1b26a54f-6c27-4940-b77e-2a66175c5eff", Identity: "W"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Dimir Aqueduct", OracleID: "378a1d57-e2f1-4b84-9692-1564602e9e99", Identity: "UB"},
		{Name: "Hall of Heliod's Generosity", OracleID: "2fc070dc-f2f7-4648-8069-31d74790a39c", Identity: "W"},
		{Name: "Tainted Field", OracleID: "439de49b-1091-4688-9ffb-80a025df31c2", Identity: "WB"},
		{Name: "Azorius Chancery", OracleID: "189fc8f4-17ac-4f1d-82c8-8401445bdaf4", Identity: "WU"},
		{Name: "Glacial Fortress", OracleID: "027dd013-baa7-4111-b3c9-f4d1414e9c45", Identity: "WU"},
		{Name: "Sunken Hollow", OracleID: "cd2c90ac-2b04-461c-92f3-939871b6b6a3", Identity: "UB"},
		{Name: "Isolated Chapel", OracleID: "7e5d9efe-48a9-434b-bb09-056e0e09cc9a", Identity: "WB"},
		{Name: "Drowned Catacomb", OracleID: "819fc966-434e-470f-91e9-a38df974ad17", Identity: "UB"},
		{Name: "Prairie Stream", OracleID: "5330e24a-8568-446e-840a-594cd08bd1bc", Identity: "WU"},
		{Name: "Morphic Pool", OracleID: "bd004c9d-771e-4e63-a97d-a2259c096af8", Identity: "UB"},
		{Name: "Sea of Clouds", OracleID: "672e190d-8ea0-4a2e-b74f-5d35304631e4", Identity: "WU"},

		// basics
		{Name: "Plains", Count: 10, Basic: true},
		{Name: "Island", Count: 4, Basic: true},
		{Name: "Swamp", Count: 10, Basic: true},
	},
}
