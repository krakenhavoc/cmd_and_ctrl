package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// Quick Draw (otc-quick-draw) is one of the precon tables' decks (precondecks.go): an
// evaluation-only list the pickers never offer, dealt from the Outlaws of Thunder Junction Commander
// (otc) cards in the dump. Instants and sorceries: Stella copies the second spell each turn.

var preconOtcQuickDraw = decks.Deck{
	ID:        "otc-quick-draw",
	Name:      "Quick Draw",
	Archetype: "spellslinger",
	Identity:  "UR",
	Summary:   "Instants and sorceries: Stella copies the second spell each turn.",
	Commander: decks.Card{Name: "Stella Lee, Wild Card", OracleID: "8d0da2f9-0e05-4a94-8d42-fd57d06b09ba", Identity: "UR"},
	Mainboard: []decks.Card{
		// set
		{Name: "Eris, Roar of the Storm", OracleID: "918991a6-7321-419d-8f3d-150fe32d02d2", Identity: "UR"},
		{Name: "Arcane Bombardment", OracleID: "1e36a42f-58e2-49bc-8c14-7f75e1d8ef98", Identity: "R"},
		{Name: "Epic Experiment", OracleID: "08bc10fd-8901-4836-ad4d-a867e1bcba77", Identity: "UR"},
		{Name: "Kaza, Roil Chaser", OracleID: "0b8517c0-0441-4fd9-99ec-2274e57c3cb6", Identity: "UR"},
		{Name: "Talrand, Sky Summoner", OracleID: "ea1eb902-a23c-44ff-9169-19baf71de238", Identity: "U"},
		{Name: "Dire Fleet Daredevil", OracleID: "7a3e50a5-c163-4c41-b62d-d52c233c55b7", Identity: "R"},
		{Name: "Diluvian Primordial", OracleID: "f21ce158-2925-4658-ab7b-b73718d31965", Identity: "U"},
		{Name: "Elemental Eruption", OracleID: "8629fdef-dbbe-4a97-a7e1-6b1646f4ca0b", Identity: "R"},
		{Name: "Octavia, Living Thesis", OracleID: "65681a2a-8395-4390-845f-9be974994dcb", Identity: "U"},
		{Name: "Lock and Load", OracleID: "9355db6e-d8eb-43be-9c1d-04f1806dc366", Identity: "U"},
		{Name: "Crackling Spellslinger", OracleID: "ed7ba558-5341-4c7b-a9c5-b382dee88a13", Identity: "R"},
		{Name: "Forger's Foundry", OracleID: "118da256-d1ea-44e8-9026-317e49694d29", Identity: "U"},
		{Name: "Smoldering Stagecoach", OracleID: "83f87884-f0f9-482e-887e-35a8a5c20eb0", Identity: "R"},
		{Name: "Pteramander", OracleID: "00187de2-bc48-4137-97d8-a9a0fafc76c1", Identity: "U"},
		{Name: "Leyline Dowser", OracleID: "2ea2ac09-690d-4cd2-8e3a-fc01ecd7c132", Identity: ""},
		{Name: "Ghostly Pilferer", OracleID: "fe168bf1-f626-460c-890b-1ce758af01fc", Identity: "U"},
		{Name: "Slither Blade", OracleID: "5a55641b-0818-4418-a2e5-44157056353c", Identity: "U"},
		{Name: "Winged Boots", OracleID: "a178a789-1f5f-46ca-a90b-574bd236a671", Identity: "U"},
		{Name: "Triton Shorestalker", OracleID: "71a60247-17e5-44bd-9fed-f7d550b09ef3", Identity: "U"},
		{Name: "Glittering Stockpile", OracleID: "feaf9dcb-d845-4cf9-b35d-cd58175162e7", Identity: "R"},
		{Name: "Thieving Skydiver", OracleID: "f509ac02-f22e-4d1a-9fe1-afa96dd7806d", Identity: "U"},
		{Name: "Angrath's Marauders", OracleID: "2d4976d4-649c-4d42-ac5a-ada4b46a480c", Identity: "R"},
		{Name: "Captivating Crew", OracleID: "1049bc06-83de-4ed6-ae38-f259e5038a95", Identity: "R"},
		{Name: "Finale of Promise", OracleID: "d6fafb50-9531-4fbf-bb1e-ebb4dd39281c", Identity: "R"},
		{Name: "Embrace the Unknown", OracleID: "9f36dd20-350c-4046-b57f-e6b5cc9aa999", Identity: "R"},
		{Name: "Mass Mutiny", OracleID: "d96763a0-6a6e-4520-899a-468b4bb307c8", Identity: "R"},
		{Name: "Smirking Spelljacker", OracleID: "b23c28ec-dc4d-4072-8fd8-6640a104335a", Identity: "U"},
		{Name: "Radical Idea", OracleID: "fd51dce2-8e8a-4686-910e-1bbc2825d190", Identity: "U"},
		{Name: "Stolen Goods", OracleID: "9294d4d3-0df0-4070-9261-06f15b758a0d", Identity: "U"},
		{Name: "Pyretic Charge", OracleID: "01766d9b-b2af-4a27-9e65-08c82e7d7637", Identity: "R"},

		// staple
		{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", Identity: ""},
		{Name: "Arcane Signet", OracleID: "0bc7f093-bef0-4f1a-852c-4b75ebf54838", Identity: ""},
		{Name: "Commander's Sphere", OracleID: "0b67c4e2-f88b-4e01-85a1-9d5f5b8db13b", Identity: ""},
		{Name: "Mind Stone", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2", Identity: ""},

		// ramp
		{Name: "Thought Vessel", OracleID: "9965d9c5-2ebf-4a6c-930e-55c5890979be", Identity: ""},
		{Name: "Talisman of Creativity", OracleID: "14d2979d-5728-42d7-a027-0eb1f754655d", Identity: "UR"},
		{Name: "Wayfarer's Bauble", OracleID: "31f15274-301b-47c5-ba19-0ced04520878", Identity: ""},
		{Name: "Izzet Signet", OracleID: "2fda4fe7-8b0c-489c-a000-6d358e614e34", Identity: "UR"},
		{Name: "Thran Dynamo", OracleID: "a699c663-8131-4045-9265-a83e86609374", Identity: ""},
		{Name: "Professional Face-Breaker", OracleID: "04152e7a-969c-4858-841b-0a569a9fc1bf", Identity: "R"},
		{Name: "Sword of the Animist", OracleID: "d79cbc61-6c15-48ea-bbba-3cffb819ccba", Identity: ""},
		{Name: "Everflowing Chalice", OracleID: "0a79237e-0811-4a8a-bd4d-db3ca91bff22", Identity: ""},

		// draw
		{Name: "Skullclamp", OracleID: "65986c1b-8e51-4604-b685-d82fa7d1263a", Identity: ""},
		{Name: "Arcane Denial", OracleID: "ab1cc360-b9de-48d9-9983-4dfe4a7d2a37", Identity: "U"},
		{Name: "Brainstorm", OracleID: "36cd2364-d113-47d1-b2c4-b088d9eb88dd", Identity: "U"},
		{Name: "Frantic Search", OracleID: "16e015b2-f8a3-4b1a-80be-58a8f5fb5e8c", Identity: "U"},
		{Name: "Ponder", OracleID: "02090581-61aa-4348-ad57-451be8ee91c2", Identity: "U"},

		// removal
		{Name: "Abrade", OracleID: "f9db72dc-9a5b-48a4-a86e-7464d9a2166a", Identity: "R"},
		{Name: "Pongify", OracleID: "05849bd6-8f38-4031-be2b-e2aa03beb8cc", Identity: "U"},
		{Name: "Reality Shift", OracleID: "70dc830e-d05b-4fc7-88dd-879e140b3fbf", Identity: "U"},
		{Name: "Walking Ballista", OracleID: "4b515bb0-f275-4400-8032-3173b799ab40", Identity: ""},
		{Name: "Grapeshot", OracleID: "ebd2d760-5ad8-4027-b124-171822f3edfe", Identity: "R"},
		{Name: "Dragon Tempest", OracleID: "b9bacb46-fd1d-459b-81c2-d7d08fe73848", Identity: "R"},
		{Name: "Resculpt", OracleID: "814e321d-16fd-4f7b-a8d8-2b089be76f2c", Identity: "U"},
		{Name: "Ugin, the Ineffable", OracleID: "18bdc181-9592-4147-81fb-7f83ce137f70", Identity: ""},

		// wipe
		{Name: "Chain Reaction", OracleID: "086b2564-9114-4ba2-94fd-b490f98f38a7", Identity: "R"},
		{Name: "Nevinyrral's Disk", OracleID: "96230edf-568a-47dd-b877-9d92aa58fac8", Identity: ""},

		// theme
		{Name: "Negate", OracleID: "3407fe41-fdd3-4119-8f70-4bc4590a379f", Identity: "U"},
		{Name: "Veyran, Voice of Duality", OracleID: "d57a6b19-bd06-4b07-8ee1-0b45612ba9e4", Identity: "UR"},
		{Name: "Harmonic Prodigy", OracleID: "2e2ace5b-4018-43af-8e72-ebafec1a7739", Identity: "R"},
		{Name: "Shark Typhoon", OracleID: "8c0520fa-276b-4d21-b4a9-dce1fce59f6b", Identity: "U"},
		{Name: "Pollywog Prodigy", OracleID: "99a3cea9-f4ab-4da3-a085-c09dc93fc8cb", Identity: "U"},
		{Name: "Reverberate", OracleID: "a1f55890-31c5-4ed4-a2cd-7a4a9f05f8ca", Identity: "R"},

		// land
		{Name: "Command Tower", OracleID: "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", Identity: ""},
		{Name: "Cactus Preserve", OracleID: "8da29533-f389-4bc2-ab9b-b469f893a362", Identity: ""},
		{Name: "Dunes of the Dead", OracleID: "c761f71c-785c-4533-a2b7-2da3667688b8", Identity: ""},
		{Name: "Sulfur Falls", OracleID: "6a6c5e17-6465-4a1f-9d63-8a3ce2edc522", Identity: "UR"},
		{Name: "Training Center", OracleID: "e3570ac7-c593-40e3-bbd6-ec3da6d8158d", Identity: "UR"},
		{Name: "Temple of Epiphany", OracleID: "79f94050-d850-41ca-b1db-5ae0cf743f0a", Identity: "UR"},
		{Name: "Frostboil Snarl", OracleID: "7137aae6-260d-41de-8b4e-42a8cf752697", Identity: "UR"},
		{Name: "Silverbluff Bridge", OracleID: "081bfd50-a436-463b-9d2c-5bc8a32b387c", Identity: "UR"},
		{Name: "Scorched Geyser", OracleID: "f808b510-907a-4c3c-aea1-efb825c8e13e", Identity: "UR"},

		// basics
		{Name: "Island", Count: 13, Basic: true},
		{Name: "Mountain", Count: 14, Basic: true},
	},
}
