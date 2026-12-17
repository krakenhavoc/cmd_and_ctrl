package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Tricky Terrain (m3c-tricky-terrain) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Modern Horizons 3 Commander
// (m3c) cards in the dump. Lands matter: every land is every type, and landfall pays off.

var preconM3cTrickyTerrain = decks.Deck{
	ID:        "m3c-tricky-terrain",
	Name:      "Tricky Terrain",
	Archetype: "lands",
	Identity:  "UG",
	Summary:   "Lands matter: every land is every type, and landfall pays off.",
	Commander: decks.Card{Name: "Omo, Queen of Vesuva", OracleID: "021b91ea-18d8-4b50-97da-dd003380cd68", Identity: "UG"},
	Mainboard: []decks.Card{
		// set
		{Name: "Nissa, Steward of Elements", OracleID: "fdb96b5c-ecac-4db3-8b9a-24f824149f91", Identity: "UG"},
		{Name: "Ulvenwald Hydra", OracleID: "40b85f70-78b6-427a-9fb9-c3a72b8528ed", Identity: "G"},
		{Name: "Wonderscape Sage", OracleID: "99994c36-21ec-4a28-b850-d3f2ba8b7f19", Identity: "U"},
		{Name: "March from Velis Vel", OracleID: "25ba6f57-3d50-4c3e-ab55-284e91d684a6", Identity: "U"},
		{Name: "Urban Evolution", OracleID: "c715e525-fc3a-4cab-94a0-04e0a22a5013", Identity: "UG"},
		{Name: "Jyoti, Moag Ancient", OracleID: "67f0cef6-8ef4-4c39-b306-2b580036894e", Identity: "UG"},
		{Name: "Apex Devastator", OracleID: "b4d6747c-3516-4e71-be30-af007c6b1dc4", Identity: "G"},
		{Name: "Sylvan Scrying", OracleID: "ee24bf27-484d-4e1c-998e-6a74e3d3f6c4", Identity: "G"},
		{Name: "Brawn", OracleID: "00876e98-d062-4a12-85e6-86a2b20cf867", Identity: "G"},
		{Name: "Hour of Promise", OracleID: "51ff3e53-90bb-41bf-80e4-bb3fd51d574a", Identity: "G"},
		{Name: "Rampant Frogantua", OracleID: "a08393b5-603b-41c4-aa03-2ae9c74884a7", Identity: "G"},
		{Name: "Elvish Rejuvenator", OracleID: "71d14755-b81d-4aec-b94d-1637884a5844", Identity: "G"},
		{Name: "Sage of the Maze", OracleID: "d82618e7-494a-46d0-a19e-9cc647f96cfe", Identity: "G"},
		{Name: "Floriferous Vinewall", OracleID: "26685121-ab1f-4366-840b-c5a80508cde6", Identity: "G"},
		{Name: "Oblivion Sower", OracleID: "d39b9f64-dc9b-413f-8d05-e21ef46d6756", Identity: ""},
		{Name: "Seer's Sundial", OracleID: "9929d7ba-cdc5-4099-a0ee-3a15073336f3", Identity: ""},
		{Name: "Aggressive Biomancy", OracleID: "9080a7bb-2b8b-42af-9f5b-a9f374ecb801", Identity: "UG"},
		{Name: "Eternal Witness", OracleID: "30b24e8e-3b0e-4d8e-90f3-f66eb7c1858c", Identity: "G"},
		{Name: "Mana Reflection", OracleID: "a3a8a044-283d-443e-bc40-c2f826d70c22", Identity: "G"},
		{Name: "Evacuation", OracleID: "fdd94383-b573-439a-8e1c-925af887c5a6", Identity: "U"},
		{Name: "Magus of the Candelabra", OracleID: "30e58e88-ac99-4d32-b2fe-6d6cb6288af3", Identity: "G"},
		{Name: "Benthic Anomaly", OracleID: "c12e2563-4ad4-4637-b9ae-72f23cca31d8", Identity: "U"},
		{Name: "Chittering Dispatcher", OracleID: "c1b276b7-f1b3-4f6f-b6a2-1315d805e0f2", Identity: "G"},
		{Name: "Hydra Broodmaster", OracleID: "9e4fb4b1-9b28-4a49-b4ac-d5549c08594d", Identity: "G"},
		{Name: "Copy Land", OracleID: "caa208bd-92e9-40ec-95c0-86e89d4facbb", Identity: "U"},
		{Name: "Deepfathom Skulker", OracleID: "a09a4556-8913-495c-8768-e05413c48f0b", Identity: "U"},
		{Name: "Polygoyf", OracleID: "6021f2e3-f915-428c-8289-2aa675b5bc78", Identity: "G"},
		{Name: "Aurora Shifter", OracleID: "d499e473-aed8-4c8b-8cf0-a43bcc5f40cf", Identity: "U"},
		{Name: "Desert Warfare", OracleID: "de301ef8-8ba0-423d-9117-a8492a58d01b", Identity: "G"},
		{Name: "Drowner of Hope", OracleID: "2b3f2e85-5ea4-44d6-86e8-e8ce6d4f98c0", Identity: "U"},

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
		{Name: "Sakura-Tribe Elder", OracleID: "e3afc704-220f-498f-9eaa-0821b17dc24c", Identity: "G"},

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
		{Name: "Nature's Lore", OracleID: "78826359-fe63-44ad-adc4-a17ffcd710e4", Identity: "G"},
		{Name: "Three Visits", OracleID: "1b882a0e-0ede-4d1a-bd1a-9b7cffbcde8e", Identity: "G"},
		{Name: "Wayfarer's Bauble", OracleID: "31f15274-301b-47c5-ba19-0ced04520878", Identity: ""},
		{Name: "Avenger of Zendikar", OracleID: "4ba5b3f6-503b-43e6-b66e-4f8c55cffed7", Identity: "G"},
		{Name: "Sword of the Animist", OracleID: "d79cbc61-6c15-48ea-bbba-3cffb819ccba", Identity: ""},
		{Name: "Growth Spiral", OracleID: "34bcc217-dd91-45a0-90d7-a94d02f1f317", Identity: "UG"},
		{Name: "Harrow", OracleID: "705509e9-a034-4a5a-9c65-66f58748b8a2", Identity: "G"},
		{Name: "Exploration", OracleID: "0c2841bb-038c-4fbf-8360-bc0a1522b58d", Identity: "G"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Urza's Tower", OracleID: "32fbb638-ab14-4e8b-a07a-d4c44e3496f2", Identity: ""},
		{Name: "Urza's Mine", OracleID: "33e85a8a-86df-4cdc-a9cc-8cbabe92c3c0", Identity: ""},
		{Name: "Urza's Power Plant", OracleID: "e11966cd-2ee3-4df4-b099-abf42dcdf0db", Identity: ""},
		{Name: "Shrine of the Forsaken Gods", OracleID: "8ea46945-d5ab-4209-b473-4769e7b8b962", Identity: ""},
		{Name: "Hinterland Harbor", OracleID: "fb5a3403-7f0b-406c-8c4f-d693be010ca6", Identity: "UG"},
		{Name: "Rejuvenating Springs", OracleID: "d1620449-930a-4895-a143-fd2a0a3c8b17", Identity: "UG"},
		{Name: "Simic Growth Chamber", OracleID: "046f5783-cc7b-416a-8cf6-2bcef9c2cc1a", Identity: "UG"},
		{Name: "Temple of Mystery", OracleID: "7e26f0b7-20e6-46d5-8130-d98c14d6aa29", Identity: "UG"},

		// basics
		{Name: "Island", Count: 8, Basic: true},
		{Name: "Forest", Count: 19, Basic: true},
	},
}
