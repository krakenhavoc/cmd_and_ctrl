package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Grand Larceny (otc-grand-larceny) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Outlaws of Thunder Junction Commander
// (otc) cards in the dump. Theft: Gonti and friends cast the opponents' cards and steal their stuff.

var preconOtcGrandLarceny = decks.Deck{
	ID:        "otc-grand-larceny",
	Name:      "Grand Larceny",
	Archetype: "theft",
	Identity:  "UBG",
	Summary:   "Theft: Gonti and friends cast the opponents' cards and steal their stuff.",
	Commander: decks.Card{Name: "Gonti, Canny Acquisitor", OracleID: "7923ef4a-b1be-4f6a-b17b-4eab101390de", Identity: "UBG"},
	Mainboard: []decks.Card{
		// set
		{Name: "Silent-Blade Oni", OracleID: "4f515250-0f1f-4fb7-aa75-b703b81ccd4a", Identity: "UB"},
		{Name: "Extract Brain", OracleID: "bb0eb9c2-c26d-452d-9e02-fc0bec2655c4", Identity: "UB"},
		{Name: "Nashi, Moon Sage's Scion", OracleID: "d04b6c2c-50fc-464d-9991-230efec70d2b", Identity: "B"},
		{Name: "Thieving Skydiver", OracleID: "f509ac02-f22e-4d1a-9fe1-afa96dd7806d", Identity: "U"},
		{Name: "Genesis Hydra", OracleID: "4345c359-b9d6-43c8-997f-e00746e6e318", Identity: "G"},
		{Name: "Thieving Varmint", OracleID: "b9f3cf9f-24c7-43ed-9ba1-f4570df3d09e", Identity: "B"},
		{Name: "Forger's Foundry", OracleID: "118da256-d1ea-44e8-9026-317e49694d29", Identity: "U"},
		{Name: "Void Attendant", OracleID: "34f3ec68-871f-4b94-b497-04f71aea88c9", Identity: "G"},
		{Name: "Felix Five-Boots", OracleID: "95175d35-c815-47bd-8e69-427972b567b6", Identity: "UBG"},
		{Name: "Fallen Shinobi", OracleID: "4fc5f871-a809-4a4a-adfb-eb4cd52837c8", Identity: "UB"},
		{Name: "Cold-Eyed Selkie", OracleID: "f33cd975-ab70-4209-a6d8-e0d727772bf2", Identity: "UG"},
		{Name: "Shadowmage Infiltrator", OracleID: "3a6f886b-2043-47e9-9c0f-f7913a6fa67d", Identity: "UB"},
		{Name: "Plasm Capture", OracleID: "3673219d-d2b5-43ad-b0c8-58b583491158", Identity: "UG"},
		{Name: "Ukkima, Stalking Shadow", OracleID: "b8c3cb84-0a30-420d-8fc3-bb85ce69b5e8", Identity: "UB"},
		{Name: "Talrand, Sky Summoner", OracleID: "ea1eb902-a23c-44ff-9169-19baf71de238", Identity: "U"},
		{Name: "Ghostly Pilferer", OracleID: "fe168bf1-f626-460c-890b-1ce758af01fc", Identity: "U"},
		{Name: "Baleful Mastery", OracleID: "adfcdadd-ddda-477b-8e72-0cae2430fb63", Identity: "B"},
		{Name: "Slither Blade", OracleID: "5a55641b-0818-4418-a2e5-44157056353c", Identity: "U"},
		{Name: "Nighthawk Scavenger", OracleID: "379ed4ec-8f2e-448b-9ed2-a3181e2f877e", Identity: "B"},
		{Name: "Winged Boots", OracleID: "a178a789-1f5f-46ca-a90b-574bd236a671", Identity: "U"},
		{Name: "Triton Shorestalker", OracleID: "71a60247-17e5-44bd-9fed-f7d550b09ef3", Identity: "U"},
		{Name: "Mari, the Killing Quill", OracleID: "5f1fdc23-9af0-41a1-aeba-7288f9642734", Identity: "B"},
		{Name: "Cunning Rhetoric", OracleID: "e7eb7ac8-08ab-419b-8508-987afd0bb93b", Identity: "B"},
		{Name: "The Mending of Dominaria", OracleID: "9b0b8f00-6367-4dc9-b33e-680470b3a36c", Identity: "G"},
		{Name: "Curtains' Call", OracleID: "cfb1b64b-bf78-4015-ac29-cdcdf2adaa02", Identity: "B"},
		{Name: "Diluvian Primordial", OracleID: "f21ce158-2925-4658-ab7b-b73718d31965", Identity: "U"},
		{Name: "Orochi Soul-Reaver", OracleID: "6d9ab641-ba99-4b27-a84e-8c2ae57a2fc1", Identity: "B"},
		{Name: "Perennial Behemoth", OracleID: "ee4b7aca-31dd-4369-8e85-b300892b9b41", Identity: "G"},
		{Name: "Savvy Trader", OracleID: "c1aba8c7-d940-4d5d-a176-68cc226906de", Identity: "G"},
		{Name: "Tower Winder", OracleID: "c1aecc8a-db3a-4158-b1f1-bfe06d782482", Identity: "G"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Cultivate", OracleID: "8b755881-a72d-4e21-a369-d2924eb4585a", Identity: "G"},
		{Name: "Thought Vessel", OracleID: "9965d9c5-2ebf-4a6c-930e-55c5890979be", Identity: ""},
		{Name: "Rampant Growth", OracleID: "8539f295-5d58-4436-a73a-b9277c4c7795", Identity: "G"},
		{Name: "Kodama's Reach", OracleID: "1593ea18-2f2f-4ab4-83fb-6ccc0bec8a90", Identity: "G"},
		{Name: "Llanowar Elves", OracleID: "68954295-54e3-4303-a6bc-fc4547a4e3a3", Identity: "G"},
		{Name: "Talisman of Dominance", OracleID: "4c0a0448-b9d6-43a0-8549-64066dac63f0", Identity: "UB"},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Arcane Denial", OracleID: "ab1cc360-b9de-48d9-9983-4dfe4a7d2a37", Identity: "U"},
		{Name: "Brainstorm", OracleID: "36cd2364-d113-47d1-b2c4-b088d9eb88dd", Identity: "U"},
		{Name: "Garruk's Uprising", OracleID: "3127ae9b-a7a7-43ec-89d7-688f8445b33d", Identity: "G"},
		{Name: "Frantic Search", OracleID: "16e015b2-f8a3-4b1a-80be-58a8f5fb5e8c", Identity: "U"},

		// removal
		{Name: "Beast Within", OracleID: "7735eeba-693b-47e2-bd51-414379cf1016", Identity: "G"},
		{Name: "Pongify", OracleID: "05849bd6-8f38-4031-be2b-e2aa03beb8cc", Identity: "U"},
		{Name: "Infernal Grasp", OracleID: "94f0a572-e91c-4b56-a5d1-6cbbeabd210d", Identity: "B"},
		{Name: "Withering Torment", OracleID: "ffce81c5-1b58-4882-a4e7-6f8d7cb170de", Identity: "B"},
		{Name: "Reality Shift", OracleID: "70dc830e-d05b-4fc7-88dd-879e140b3fbf", Identity: "U"},
		{Name: "Putrefy", OracleID: "9b271430-f53d-42d6-a547-2f286dd9bcb6", Identity: "BG"},

		// wipe
		{Name: "Toxic Deluge", OracleID: "afaef788-34d1-460b-b884-9d7ae6ddeb18", Identity: "B"},
		{Name: "Bane of Progress", OracleID: "51f9a6cc-8eb2-44ed-a2d9-913ac514ad67", Identity: "G"},

		// theme
		{Name: "Court of Locthwain", OracleID: "6106ba65-f07b-41ec-8b59-e052bbde5529", Identity: "B"},
		{Name: "Aminatou's Augury", OracleID: "c9160997-0305-47f5-9a2f-77588d167da0", Identity: "U"},
		{Name: "Arvinox, the Mind Flail", OracleID: "9abecd23-a2d9-43c7-8d01-f8afdc53026e", Identity: "B"},
		{Name: "Aetherworks Marvel", OracleID: "470ec98e-120c-446d-ade6-7d80aa836b55", Identity: ""},
		{Name: "Sower of Temptation", OracleID: "5881aac2-4f31-45cb-bdb5-64a29ec23316", Identity: "U"},
		{Name: "Keiga, the Tide Star", OracleID: "521b1598-58c6-47a0-a7b3-021d70bf2b05", Identity: "U"},
		{Name: "Midnight Crusader Shuttle", OracleID: "22fa2860-d746-4429-b7e3-3403bef27f7b", Identity: ""},
		{Name: "Raul, Trouble Shooter", OracleID: "d247a86d-917d-4833-82c4-876943d54e2c", Identity: "UB"},
		{Name: "Perception Bobblehead", OracleID: "f0bcdc43-c43d-4ce7-a283-b8dcab4fc497", Identity: ""},
		{Name: "Lobelia, Defender of Bag End", OracleID: "0f2e3e2e-9857-4be5-9bf0-62da1cc147fc", Identity: "B"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Darkslick Shores", OracleID: "a2b48695-f7d7-42ce-a8a0-2a723428542a", Identity: "UB"},
		{Name: "Cactus Preserve", OracleID: "8da29533-f389-4bc2-ab9b-b469f893a362", Identity: ""},
		{Name: "Dunes of the Dead", OracleID: "c761f71c-785c-4533-a2b7-2da3667688b8", Identity: ""},
		{Name: "Sunken Hollow", OracleID: "cd2c90ac-2b04-461c-92f3-939871b6b6a3", Identity: "UB"},
		{Name: "Hinterland Harbor", OracleID: "fb5a3403-7f0b-406c-8c4f-d693be010ca6", Identity: "UG"},
		{Name: "Drowned Catacomb", OracleID: "819fc966-434e-470f-91e9-a38df974ad17", Identity: "UB"},
		{Name: "Woodland Cemetery", OracleID: "c9fe1383-1331-4a58-a45a-3320250221a9", Identity: "BG"},
		{Name: "Morphic Pool", OracleID: "bd004c9d-771e-4e63-a97d-a2259c096af8", Identity: "UB"},
		{Name: "Rejuvenating Springs", OracleID: "d1620449-930a-4895-a143-fd2a0a3c8b17", Identity: "UG"},
		{Name: "Choked Estuary", OracleID: "d473b507-8c33-4118-bc10-b0a268776074", Identity: "UB"},
		{Name: "Simic Growth Chamber", OracleID: "046f5783-cc7b-416a-8cf6-2bcef9c2cc1a", Identity: "UG"},

		// basics
		{Name: "Island", Count: 9, Basic: true},
		{Name: "Swamp", Count: 9, Basic: true},
		{Name: "Forest", Count: 6, Basic: true},
	},
}
