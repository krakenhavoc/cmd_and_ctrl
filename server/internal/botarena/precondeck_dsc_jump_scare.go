package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Jump Scare! (dsc-jump-scare) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Duskmourn: House of Horror Commander
// (dsc) cards in the dump. Manifest dread and face-down creatures that flip at the worst moment.

var preconDscJumpScare = decks.Deck{
	ID:        "dsc-jump-scare",
	Name:      "Jump Scare!",
	Archetype: "manifest",
	Identity:  "UG",
	Summary:   "Manifest dread and face-down creatures that flip at the worst moment.",
	Commander: decks.Card{Name: "Zimone, Mystery Unraveler", OracleID: "75bf0f27-9df1-4ab4-97a8-94bb3223bdf9", Identity: "UG"},
	Mainboard: []decks.Card{
		// set
		{Name: "They Came from the Pipes", OracleID: "1b8870fd-2d8a-42af-8173-b747d8d4c04f", Identity: "U"},
		{Name: "Whisperwood Elemental", OracleID: "8ec7c7ce-23a5-4ba7-8cfd-4caf8601a9c8", Identity: "G"},
		{Name: "Trail of Mystery", OracleID: "0e09aaba-5c32-4a45-8a07-b69e873510ef", Identity: "G"},
		{Name: "Primordial Mist", OracleID: "afc9e1d3-b012-49e9-8d22-89abbee03c22", Identity: "U"},
		{Name: "Deathmist Raptor", OracleID: "a7d4f5aa-26d4-4363-aa5a-a26d6f791b82", Identity: "G"},
		{Name: "Curator Beastie", OracleID: "6cf8a502-6620-460f-8fab-b4ede28beb11", Identity: "G"},
		{Name: "Kheru Spellsnatcher", OracleID: "c01411e0-77b2-4e65-a369-5dbe13745769", Identity: "U"},
		{Name: "Temur War Shaman", OracleID: "fb683e18-50b8-4821-9a1a-86c6dea63ac9", Identity: "G"},
		{Name: "Experimental Lab // Staff Room", OracleID: "8869df0c-fe84-4964-8d38-a8ecefa9c252", Identity: "G"},
		{Name: "Glitch Interpreter", OracleID: "cf2c507a-41b4-457b-bbe8-edcdfcc681ac", Identity: "U"},
		{Name: "Yedora, Grave Gardener", OracleID: "1fa20b05-cc06-4fb7-ae76-677a29e2185a", Identity: "G"},
		{Name: "Scroll of Fate", OracleID: "c15c13d2-8db9-4801-a1f0-f087f2551c92", Identity: ""},
		{Name: "Simic Signet", OracleID: "44503105-3e13-408d-a44f-37d503c61d72", Identity: "UG"},
		{Name: "Arixmethes, Slumbering Isle", OracleID: "caeb39ee-f0bb-4305-9e8b-b30ba0a74c78", Identity: "UG"},
		{Name: "Rashmi, Eternities Crafter", OracleID: "01a79429-7d57-4a51-9815-a20905ed4707", Identity: "UG"},
		{Name: "Kianne, Corrupted Memory", OracleID: "7fc9e800-da66-4dda-a56d-79daec9e943e", Identity: "UG"},
		{Name: "Wilderness Reclamation", OracleID: "6f856f99-4cb4-479d-958d-964220965ed6", Identity: "G"},
		{Name: "Mirrormade", OracleID: "79a71fe5-38ce-4bb5-aea0-c9b9a856d397", Identity: "U"},
		{Name: "Retreat to Coralhelm", OracleID: "c450f6b7-bb2a-4b8c-aec7-d27555137b63", Identity: "U"},
		{Name: "Archetype of Imagination", OracleID: "a5458de0-0f61-49a3-a013-d90f92559809", Identity: "U"},
		{Name: "One with the Multiverse", OracleID: "06bb4272-25d1-46db-8585-15f919267e1e", Identity: "U"},
		{Name: "Body of Knowledge", OracleID: "7fc6a5c1-f0da-42f6-93d0-6d94467e2ac0", Identity: "U"},
		{Name: "Inscription of Abundance", OracleID: "a5e28749-18ea-4a2b-b7d9-905cf2913d4e", Identity: "G"},
		{Name: "Worldspine Wurm", OracleID: "254f87cc-e0c2-484d-b5e8-1ea8c366990c", Identity: "G"},
		{Name: "Aminatou's Augury", OracleID: "c9160997-0305-47f5-9a2f-77588d167da0", Identity: "U"},
		{Name: "Fear of Sleep Paralysis", OracleID: "a3a1f149-febe-4ff6-9e34-8b82ef21c2ee", Identity: "U"},
		{Name: "Hydra Omnivore", OracleID: "8f504855-f3df-4284-a189-e799bcddf620", Identity: "G"},
		{Name: "Titania, Nature's Force", OracleID: "46c3a69a-4984-40b0-905f-4b0762c7ad72", Identity: "G"},
		{Name: "Portent", OracleID: "e744dbb6-2d56-462a-8d49-d79c73944048", Identity: "U"},
		{Name: "Mulch", OracleID: "12c03a03-36bf-487e-b8be-e55399525da5", Identity: "G"},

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
		{Name: "Elvish Mystic", OracleID: "3f3b2c10-21f8-4e13-be83-4ef3fa36e123", Identity: "G"},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Arcane Denial", OracleID: "ab1cc360-b9de-48d9-9983-4dfe4a7d2a37", Identity: "U"},
		{Name: "Brainstorm", OracleID: "36cd2364-d113-47d1-b2c4-b088d9eb88dd", Identity: "U"},
		{Name: "Garruk's Uprising", OracleID: "3127ae9b-a7a7-43ec-89d7-688f8445b33d", Identity: "G"},

		// removal
		{Name: "Beast Within", OracleID: "7735eeba-693b-47e2-bd51-414379cf1016", Identity: "G"},
		{Name: "Pongify", OracleID: "05849bd6-8f38-4031-be2b-e2aa03beb8cc", Identity: "U"},
		{Name: "Reality Shift", OracleID: "70dc830e-d05b-4fc7-88dd-879e140b3fbf", Identity: "U"},
		{Name: "Walking Ballista", OracleID: "4b515bb0-f275-4400-8032-3173b799ab40", Identity: ""},
		{Name: "Resculpt", OracleID: "814e321d-16fd-4f7b-a8d8-2b089be76f2c", Identity: "U"},
		{Name: "Ugin, the Ineffable", OracleID: "18bdc181-9592-4147-81fb-7f83ce137f70", Identity: ""},
		{Name: "Staff of Compleation", OracleID: "11c7662f-e688-40a6-98fd-6ae89d231b44", Identity: ""},
		{Name: "Steelbane Hydra", OracleID: "e38e3723-05f5-4a51-8364-1cda19f9cc49", Identity: "G"},

		// wipe
		{Name: "Bane of Progress", OracleID: "51f9a6cc-8eb2-44ed-a2d9-913ac514ad67", Identity: "G"},
		{Name: "Nevinyrral's Disk", OracleID: "96230edf-568a-47dd-b877-9d92aa58fac8", Identity: ""},

		// theme
		{Name: "Ugin's Mastery", OracleID: "d6158860-ada8-4e39-8156-23dee2f68f79", Identity: ""},
		{Name: "Lifestream's Blessing", OracleID: "7cbdba72-ed33-40c6-a9c0-4d65c280a4d0", Identity: "G"},
		{Name: "Den Protector", OracleID: "59324efc-65b7-4b31-89c5-17aed5c7eeb1", Identity: "G"},
		{Name: "Hooded Hydra", OracleID: "637ddd65-112d-40f7-9bab-a61724d9165c", Identity: "G"},
		{Name: "Ainok Survivalist", OracleID: "7a5dae5f-29ab-4996-b236-c754de8769bc", Identity: "G"},
		{Name: "Fight Rigging", OracleID: "117d89b2-b4c0-4421-a631-37810c0e0969", Identity: "G"},
		{Name: "Thelonite Hermit", OracleID: "69d2e5f3-2f4d-4a36-bcd5-181164ecd894", Identity: "G"},
		{Name: "Experiment Twelve", OracleID: "67a10da3-76f2-4f4a-90d1-e77abb5842fe", Identity: "G"},
		{Name: "Stratus Dancer", OracleID: "5b6a821c-51e4-44dc-8353-f4d10eab7fcb", Identity: "U"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Simic Growth Chamber", OracleID: "046f5783-cc7b-416a-8cf6-2bcef9c2cc1a", Identity: "UG"},
		{Name: "Castle Vantress", OracleID: "cdf41cf4-4e77-453d-be5b-0abbbd358934", Identity: "U"},
		{Name: "Obscura Storefront", OracleID: "dc31a6f8-6228-4a25-b937-5d8d78514333", Identity: ""},
		{Name: "Hinterland Harbor", OracleID: "fb5a3403-7f0b-406c-8c4f-d693be010ca6", Identity: "UG"},
		{Name: "Rejuvenating Springs", OracleID: "d1620449-930a-4895-a143-fd2a0a3c8b17", Identity: "UG"},
		{Name: "Temple of Mystery", OracleID: "7e26f0b7-20e6-46d5-8130-d98c14d6aa29", Identity: "UG"},
		{Name: "Vineglimmer Snarl", OracleID: "33f52df8-4b44-4422-8b0a-37fead9c894b", Identity: "UG"},
		{Name: "Sodden Verdure", OracleID: "0070db93-142b-4d04-afd3-836792dc134b", Identity: "UG"},

		// basics
		{Name: "Island", Count: 10, Basic: true},
		{Name: "Forest", Count: 17, Basic: true},
	},
}
