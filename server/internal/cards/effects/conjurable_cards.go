package effects

// conjurable_cards.go — the printed records conjure builds its cards from
// (conjure.go, ADR 0099 amendment 2026-11-24, #5948).
//
// One trimmed Scryfall record per card some catalog card conjures, in
// the dump's own JSON shape, so each becomes a game.Card through the deck
// importer (deck.ToGameCard): a conjured card is byte-for-byte the object
// a decklist would have seated, with the same oracle ID (so the catalog
// runs it) and a real printing ID (so the client shows its art).
// TestConjurableRecordsMatchTheDump (cards/coverage) holds every field
// here to the dump.
//
// Add a record when a new card conjures a name not listed; the name must
// also be a catalog card, or the conjured card would do nothing. The same
// records are the Oracle card reference a copy of a card defined by name
// is built from (CR 707.13, Garth One-Eye, named_card_copy.go).

const conjurableRecordsJSON = `[
	{
		"id": "9f5a5d37-fbf7-4c3d-b0f2-f6bc139ef2cd",
		"oracle_id": "1c747fe2-289e-492a-a846-aa77707e2dc3",
		"name": "Abrupt Decay",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{B}{G}",
		"cmc": 2.0,
		"colors": [
			"B",
			"G"
		],
		"color_identity": [
			"B",
			"G"
		],
		"oracle_text": "This spell can't be countered.\nDestroy target nonland permanent with mana value 3 or less."
	},
	{
		"id": "38866a48-8ad0-4813-8c53-fbee3ac3bcf9",
		"oracle_id": "a4d751e0-41c1-4e90-853d-512f385acd81",
		"name": "All That Glitters",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nEnchanted creature gets +1/+1 for each artifact and/or enchantment you control."
	},
	{
		"id": "37f9be6b-ae6e-4708-9749-83bebd351102",
		"oracle_id": "8957f7c2-040c-4048-9f21-efa7c97682b7",
		"name": "Ambush Viper",
		"layout": "normal",
		"type_line": "Creature — Snake",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Flash",
			"Deathtouch"
		],
		"oracle_text": "Flash\nDeathtouch",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "5d69f9e2-9673-42bc-b2b5-d1c271212cc7",
		"oracle_id": "550c74d4-1fcb-406a-b02a-639a760a4380",
		"name": "Ancestral Recall",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{U}",
		"cmc": 1.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Target player draws three cards."
	},
	{
		"id": "2b31d323-a715-4085-a711-8f2a3f4d9942",
		"oracle_id": "be2a4bc4-8af6-48c5-9421-32d26272e71a",
		"name": "Arguel's Blood Fast // Temple of Aclazotz",
		"layout": "transform",
		"type_line": "Legendary Enchantment // Legendary Land",
		"cmc": 2.0,
		"color_identity": [
			"B"
		],
		"keywords": [
			"Transform"
		],
		"produced_mana": [
			"B"
		],
		"card_faces": [
			{
				"name": "Arguel's Blood Fast",
				"mana_cost": "{1}{B}",
				"type_line": "Legendary Enchantment",
				"oracle_text": "{1}{B}, Pay 2 life: Draw a card.\nAt the beginning of your upkeep, if you have 5 or less life, you may transform Arguel's Blood Fast.",
				"colors": [
					"B"
				]
			},
			{
				"name": "Temple of Aclazotz",
				"type_line": "Legendary Land",
				"oracle_text": "(Transforms from Arguel's Blood Fast.)\n{T}: Add {B}.\n{T}, Sacrifice a creature: You gain life equal to the sacrificed creature's toughness."
			}
		]
	},
	{
		"id": "95a96eb1-f87c-4b1d-82c7-f239bcbc62b8",
		"oracle_id": "406fad02-e1a6-4c24-b46d-976c548e1c78",
		"name": "Aria of Flame",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{2}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "When this enchantment enters, each opponent gains 10 life.\nWhenever you cast an instant or sorcery spell, put a verse counter on this enchantment, then it deals damage equal to the number of verse counters on it to target player or planeswalker."
	},
	{
		"id": "2f6b9897-a473-4c47-994a-a6d7e9e81ef2",
		"oracle_id": "81728b98-8cf9-4734-a318-69184bb4d15c",
		"name": "Arrest",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Enchant creature\nEnchanted creature can't attack or block, and its activated abilities can't be activated.",
		"keywords": [
			"Enchant"
		]
	},
	{
		"id": "5f27dbf0-6818-40ea-832d-10686b4c2900",
		"oracle_id": "7485cf25-eb41-4397-be13-7f0b8c10c70a",
		"name": "Ball Lightning",
		"layout": "normal",
		"type_line": "Creature — Elemental",
		"mana_cost": "{R}{R}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Haste",
			"Trample"
		],
		"oracle_text": "Trample (This creature can deal excess combat damage to the player or planeswalker it's attacking.)\nHaste (This creature can attack and {T} as soon as it comes under your control.)\nAt the beginning of the end step, sacrifice this creature.",
		"power": "6",
		"toughness": "1"
	},
	{
		"id": "d8662ebb-068b-41d2-b504-4b5854e4d4aa",
		"oracle_id": "ed206651-3d9b-4546-8d45-0682817192fd",
		"name": "Bear Cub",
		"layout": "normal",
		"type_line": "Creature — Bear",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "f5d24a5b-c950-4fd9-99e6-a4b979d915b3",
		"oracle_id": "5089ec1a-f881-4d55-af14-5d996171203b",
		"name": "Black Lotus",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{0}",
		"cmc": 0.0,
		"colors": [],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "{T}, Sacrifice this artifact: Add three mana of any one color."
	},
	{
		"id": "90ceb84e-871e-4dbc-8c84-2acc5369c5f3",
		"oracle_id": "a6496440-dc0c-4d9b-bf37-f537b6f0187b",
		"name": "Blightning",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{1}{B}{R}",
		"cmc": 3.0,
		"colors": [
			"B",
			"R"
		],
		"color_identity": [
			"B",
			"R"
		],
		"oracle_text": "Blightning deals 3 damage to target player or planeswalker. That player or that planeswalker's controller discards two cards."
	},
	{
		"id": "45b6d1f8-a470-4471-bd4f-bed31cb4d344",
		"oracle_id": "310f141c-7f37-4729-aed6-dd9c09db448d",
		"name": "Blood Artist",
		"layout": "normal",
		"type_line": "Creature — Vampire",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Whenever this creature or another creature dies, target player loses 1 life and you gain 1 life.",
		"power": "0",
		"toughness": "1"
	},
	{
		"id": "1b7eb998-3ec0-4cbc-a416-5a1e3e5a7316",
		"oracle_id": "43985bbc-a0f6-4812-984e-392bc8562633",
		"name": "Blood Crypt",
		"layout": "normal",
		"type_line": "Land — Swamp Mountain",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"produced_mana": [
			"B",
			"R"
		],
		"color_identity": [
			"B",
			"R"
		],
		"oracle_text": "({T}: Add {B} or {R}.)\nAs this land enters, you may pay 2 life. If you don't, it enters tapped."
	},
	{
		"id": "bb6a56ec-4b16-46d4-a1fc-4688e7a89574",
		"oracle_id": "3f0c9466-5ab9-4205-a84f-b4b27b5a678e",
		"name": "Bloodbraid Elf",
		"layout": "normal",
		"type_line": "Creature — Elf Berserker",
		"mana_cost": "{2}{R}{G}",
		"cmc": 4.0,
		"colors": [
			"G",
			"R"
		],
		"color_identity": [
			"G",
			"R"
		],
		"keywords": [
			"Haste",
			"Cascade"
		],
		"oracle_text": "Haste (This creature can attack and {T} as soon as it comes under your control.)\nCascade (When you cast this spell, exile cards from the top of your library until you exile a nonland card that costs less. You may cast it without paying its mana cost. Put the exiled cards on the bottom in a random order.)",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "77e5dc0c-f4db-4540-b8d1-a07d7c96a374",
		"oracle_id": "3859873f-2a0f-463b-8ed9-7f2ab5ed393a",
		"name": "Blowfly Infestation",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Whenever a creature dies, if it had a -1/-1 counter on it, put a -1/-1 counter on target creature."
	},
	{
		"id": "90c99876-b325-432d-ae02-cd34320801fc",
		"oracle_id": "9908e597-9470-4c13-8387-39431b380138",
		"name": "Braingeyser",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{X}{U}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Target player draws X cards."
	},
	{
		"id": "da0a017e-eb8e-4f92-91f7-7d980461e284",
		"oracle_id": "9249adf2-8607-424f-a73b-fcddaf124af9",
		"name": "Brawler's Plate",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +2/+2 and has trample. (It can deal excess combat damage to the player or planeswalker it's attacking.)\nEquip {4} ({4}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "638731af-512e-42bd-813a-d540a36c8ead",
		"oracle_id": "20283c4a-f1f0-42f0-bc08-6da87474426b",
		"name": "Breeding Pool",
		"layout": "normal",
		"type_line": "Land — Forest Island",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"produced_mana": [
			"G",
			"U"
		],
		"color_identity": [
			"G",
			"U"
		],
		"oracle_text": "({T}: Add {G} or {U}.)\nAs this land enters, you may pay 2 life. If you don't, it enters tapped."
	},
	{
		"id": "5feaed81-008e-4ec1-852d-907c0897dff6",
		"oracle_id": "0f071f64-b69b-4fa0-999c-5028429e3cfb",
		"name": "Bridge from Below",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{B}{B}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Whenever a nontoken creature is put into your graveyard from the battlefield, if this card is in your graveyard, create a 2/2 black Zombie creature token.\nWhen a creature is put into an opponent's graveyard from the battlefield, if this card is in your graveyard, exile this card."
	},
	{
		"id": "a02c466f-1a85-49a1-9151-aae2b58f699e",
		"oracle_id": "b7a16caa-96e0-40c5-8fcb-81e06d26f92a",
		"name": "Brute Strength",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Target creature gets +3/+1 and gains trample until end of turn. (It can deal excess combat damage to the player or planeswalker it's attacking.)"
	},
	{
		"id": "363cb43a-e358-4380-a42f-9b095ca522c6",
		"oracle_id": "bc64e396-7fa1-4a4e-a528-352737714a9c",
		"name": "Brute Suit",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"oracle_text": "Vigilance\nCrew 1 (Tap any number of creatures you control with total power 1 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "4",
		"toughness": "3",
		"keywords": [
			"Vigilance",
			"Crew"
		]
	},
	{
		"id": "669ffaf7-8b6d-46b4-a790-1715918e6e29",
		"oracle_id": "7021aaad-549d-48be-996a-f3b439f5c10b",
		"name": "Calim, Djinn Emperor",
		"layout": "normal",
		"type_line": "Legendary Creature — Djinn Noble",
		"mana_cost": "{3}{U}{U}{U}",
		"cmc": 6.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Flying, ward {2}\nCalim's Breath — {1}{U}, Discard Calim: Tap up to one target nonland permanent. Draw a card. Then you may exile two other cards named Calim, Djinn Emperor from your graveyard. When you do, return Calim from your graveyard to the battlefield tapped.\nWhen you discard Calim, conjure a card named Calim, Djinn Emperor into your library seventh from the top.",
		"power": "5",
		"toughness": "6",
		"keywords": [
			"Flying",
			"Calim's Breath",
			"Ward",
			"Conjure"
		]
	},
	{
		"id": "06c44fdc-1cd9-4b7d-8f58-8a7b3b61cc35",
		"oracle_id": "567a71f0-2e7c-4f90-b763-d321d04a088c",
		"name": "Cantor of the Refrain",
		"layout": "normal",
		"type_line": "Creature — Human Pilot",
		"mana_cost": "{B}",
		"cmc": 1.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "This creature can't block.\nWhen you cast a spell for its warp cost, return this card from your graveyard to the battlefield under its owner's control. It perpetually gets +1/+0.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "f0b80608-1455-4899-9d19-1b1d2d068744",
		"oracle_id": "4a338863-d599-46e7-9c30-e11b898ae1b0",
		"name": "Chitterspitter",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "At the beginning of your upkeep, you may sacrifice a token. If you do, put an acorn counter on this artifact.\nSquirrels you control get +1/+1 for each acorn counter on this artifact.\n{G}, {T}: Create a 1/1 green Squirrel creature token."
	},
	{
		"id": "5e59184e-3035-4858-93a2-facce6d76069",
		"oracle_id": "08c7db90-c0cf-4482-b7ee-bb033e5996d2",
		"name": "Colossal Dreadmaw",
		"layout": "normal",
		"type_line": "Creature — Dinosaur",
		"mana_cost": "{4}{G}{G}",
		"cmc": 6.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Trample"
		],
		"oracle_text": "Trample (This creature can deal excess combat damage to the player or planeswalker it's attacking.)",
		"power": "6",
		"toughness": "6"
	},
	{
		"id": "2520ab23-a068-4462-b261-2754409b4108",
		"oracle_id": "2068185c-1b50-47d0-aa3f-bf505d199428",
		"name": "Dark Confidant",
		"layout": "normal",
		"type_line": "Creature — Human Wizard",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "At the beginning of your upkeep, reveal the top card of your library and put that card into your hand. You lose life equal to its mana value.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "325c5025-2f18-4085-b25a-52562be8cdae",
		"oracle_id": "a2529491-7389-4cfa-92d2-145eda779603",
		"name": "Darksteel Ingot",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"keywords": [
			"Indestructible"
		],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "Indestructible (Effects that say \"destroy\" don't destroy this artifact.)\n{T}: Add one mana of any color."
	},
	{
		"id": "5898f563-13d8-431d-aac7-19889ed89d89",
		"oracle_id": "b5b4cf54-ed5e-42d0-9d98-5fec76b0b0b8",
		"name": "Darksteel Plate",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"keywords": [
			"Indestructible",
			"Equip"
		],
		"oracle_text": "Indestructible\nEquipped creature has indestructible.\nEquip {2}"
	},
	{
		"id": "a31ca907-a274-436e-8433-7f11b0303f75",
		"oracle_id": "25895c28-23c1-439e-858b-5cb31fdc31de",
		"name": "Death of a Thousand Stings",
		"layout": "normal",
		"type_line": "Instant — Arcane",
		"mana_cost": "{4}{B}",
		"cmc": 5.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Target player loses 1 life and you gain 1 life.\nAt the beginning of your upkeep, if you have more cards in hand than each opponent, you may return this card from your graveyard to your hand."
	},
	{
		"id": "5b0b7242-df91-48cf-bf4e-b68306c9965f",
		"oracle_id": "19a2f0a0-9e68-4982-a5f5-b77d805befd7",
		"name": "Demonic Pact",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{2}{B}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "At the beginning of your upkeep, choose one that hasn't been chosen —\n• This enchantment deals 4 damage to any target and you gain 4 life.\n• Target opponent discards two cards.\n• Draw two cards.\n• You lose the game."
	},
	{
		"id": "902abe4d-5c19-4c96-b825-e6cd4d954a84",
		"oracle_id": "144e3d90-8ed8-4c21-941d-fc59cec042a2",
		"name": "Dig Up the Body",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Casualty",
			"Mill"
		],
		"oracle_text": "Casualty 1 (As you cast this spell, you may sacrifice a creature with power 1 or greater. When you do, copy this spell.)\nMill two cards, then you may return a creature card from your graveyard to your hand. (To mill a card, put the top card of your library into your graveyard.)"
	},
	{
		"id": "d95ce840-b583-4c48-8a58-b85a4e2b9b2f",
		"oracle_id": "a7e97fa9-4b72-4548-b854-5be5f18a6f1a",
		"name": "Disenchant",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Destroy target artifact or enchantment."
	},
	{
		"id": "4900862f-90f4-450b-a775-219da4ce67ef",
		"oracle_id": "f242d66c-011c-4b5b-a7d6-5e0bce257f73",
		"name": "Dragonfly Suit",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying",
			"Crew"
		],
		"oracle_text": "Flying\nCrew 1 (Tap any number of creatures you control with total power 1 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "7f991430-73e2-4da9-b878-10d684dfeafd",
		"oracle_id": "f6de5bd7-7704-4a0c-a27a-9e565e49f5e9",
		"name": "Dragonstorm Globe",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "Each Dragon you control enters with an additional +1/+1 counter on it.\n{T}: Add one mana of any color."
	},
	{
		"id": "40451f7a-692a-422d-99d3-d93a4d9315e0",
		"oracle_id": "0501af1f-c67c-4cb1-aced-4be426c83316",
		"name": "Ebon Praetor",
		"layout": "normal",
		"type_line": "Creature — Avatar Praetor",
		"mana_cost": "{4}{B}{B}",
		"cmc": 6.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"First strike",
			"Trample"
		],
		"oracle_text": "First strike, trample\nAt the beginning of your upkeep, put a -2/-2 counter on this creature.\nSacrifice a creature: Remove a -2/-2 counter from this creature. If the sacrificed creature was a Thrull, put a +1/+0 counter on this creature. Activate only during your upkeep and only once each turn.",
		"power": "5",
		"toughness": "5"
	},
	{
		"id": "08a4d142-b98b-4027-94cb-314f67fb1d4a",
		"oracle_id": "07b222d7-24f2-4994-9004-ff6672ebe161",
		"name": "Electrolyze",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{1}{U}{R}",
		"cmc": 3.0,
		"colors": [
			"R",
			"U"
		],
		"color_identity": [
			"R",
			"U"
		],
		"oracle_text": "Electrolyze deals 2 damage divided as you choose among one or two targets.\nDraw a card."
	},
	{
		"id": "e034a0ae-23ff-4435-8f4f-d3f7d988a49f",
		"oracle_id": "5ade11c0-41dd-4b6a-9f5b-c5903a3a0d7f",
		"name": "Elesh Norn, Mother of Machines",
		"layout": "normal",
		"type_line": "Legendary Creature — Phyrexian Praetor",
		"mana_cost": "{4}{W}",
		"cmc": 5.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Vigilance"
		],
		"oracle_text": "Vigilance\nIf a permanent entering causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time.\nPermanents entering don't cause abilities of permanents your opponents control to trigger.",
		"power": "4",
		"toughness": "7"
	},
	{
		"id": "3183897e-4f86-4020-b149-cc4c2451a6c0",
		"oracle_id": "4e7a8817-1a66-45c3-ade9-eac79b40b89f",
		"name": "Emrakul, the Promised End",
		"layout": "normal",
		"type_line": "Legendary Creature — Eldrazi",
		"mana_cost": "{13}",
		"cmc": 13.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Flying",
			"Protection",
			"Trample"
		],
		"oracle_text": "This spell costs {1} less to cast for each card type among cards in your graveyard.\nWhen you cast this spell, you gain control of target opponent during that player's next turn. After that turn, that player takes an extra turn.\nFlying, trample, protection from instants",
		"power": "13",
		"toughness": "13"
	},
	{
		"id": "597a8a8f-84ff-4041-9c99-938454a47951",
		"oracle_id": "ba5a7ac0-b625-42e9-af05-2680a01a95ed",
		"name": "Fblthp, the Lost",
		"layout": "normal",
		"type_line": "Legendary Creature — Homunculus",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "When Fblthp enters, draw a card. If it entered from your library or was cast from your library, draw two cards instead.\nWhen Fblthp becomes the target of a spell, shuffle Fblthp into its owner's library.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "b8aa428c-5a77-444f-b75e-a113e46fe4e0",
		"oracle_id": "c552bd73-ce75-40fd-9d80-9e90b6f45274",
		"name": "Flamebraider",
		"layout": "normal",
		"type_line": "Creature — Elemental Bard",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "{T}: Add two mana in any combination of colors. Spend this mana only to cast Elemental spells or activate abilities of Elemental sources.",
		"power": "2",
		"toughness": "2",
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		]
	},
	{
		"id": "ec03a66f-2ca0-443a-867f-a4752aa0dd55",
		"oracle_id": "b215196a-3716-451f-bdbd-d16c05ace5b4",
		"name": "Flametongue Kavu",
		"layout": "normal",
		"type_line": "Creature — Kavu",
		"mana_cost": "{3}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "When this creature enters, it deals 4 damage to target creature.",
		"power": "4",
		"toughness": "2"
	},
	{
		"id": "431eca69-ba8c-47c8-a325-22a844f83e80",
		"oracle_id": "f3c7af78-a77d-4134-82a2-a5ce84285a84",
		"name": "Flooded Strand",
		"layout": "normal",
		"type_line": "Land",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"oracle_text": "{T}, Pay 1 life, Sacrifice this land: Search your library for a Plains or Island card, put it onto the battlefield, then shuffle."
	},
	{
		"id": "2e781bfd-f8cb-4d20-b977-4359f3a21311",
		"oracle_id": "b34bb2dc-c1af-4d77-b0b3-a0fb342a5fc6",
		"name": "Forest",
		"layout": "normal",
		"type_line": "Basic Land — Forest",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"G"
		],
		"produced_mana": [
			"G"
		],
		"oracle_text": "({T}: Add {G}.)"
	},
	{
		"id": "6059eebe-7be0-4231-80ae-f4857f8db61f",
		"oracle_id": "7d0c3826-1a54-458f-9665-d34c6e1ed304",
		"name": "Gixian Recycler",
		"layout": "normal",
		"type_line": "Artifact Creature — Phyrexian Horror",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [
			"B"
		],
		"oracle_text": "When Gixian Recycler dies or is put into your graveyard from your hand or library, conjure a card named Gixian Recycler into your graveyard.\nUnearth {1}{B}",
		"power": "3",
		"toughness": "1",
		"keywords": [
			"Unearth",
			"Conjure"
		]
	},
	{
		"id": "3d9714fa-c652-453f-ad65-0730fb17d65e",
		"oracle_id": "87330f08-07a2-4703-9535-f9c1cd546106",
		"name": "Glorifying Verse",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{W/B}",
		"cmc": 1.0,
		"colors": [
			"B",
			"W"
		],
		"color_identity": [
			"B",
			"W"
		],
		"keywords": [
			"Exalted",
			"Conjure",
			"Repartee"
		],
		"oracle_text": "Exalted\nRepartee — Whenever you cast an instant or sorcery spell that targets a creature, conjure a card named Glorifying Verse into your hand."
	},
	{
		"id": "7d8dbec5-ae71-4f82-898a-b930ec677403",
		"oracle_id": "060e7187-0c7d-4022-9a1f-36a6f75314ca",
		"name": "Goatnap",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{2}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Gain control of target creature until end of turn. Untap that creature. It gains haste until end of turn. If that creature is a Goat, it also gets +3/+0 until end of turn."
	},
	{
		"id": "3f44f3ea-504e-4745-9716-cbe28ed7873d",
		"oracle_id": "739621e6-e138-4ef9-87e8-c730b5a7f495",
		"name": "Goblin Gaveleer",
		"layout": "normal",
		"type_line": "Creature — Goblin Warrior",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Trample"
		],
		"oracle_text": "Trample\nThis creature gets +2/+0 for each Equipment attached to it.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "2a540ef6-ba54-4729-9642-fada37843292",
		"oracle_id": "73864fcc-1bde-4bc0-831e-2b93e546e417",
		"name": "Godless Shrine",
		"layout": "normal",
		"type_line": "Land — Plains Swamp",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"produced_mana": [
			"B",
			"W"
		],
		"color_identity": [
			"B",
			"W"
		],
		"oracle_text": "({T}: Add {W} or {B}.)\nAs this land enters, you may pay 2 life. If you don't, it enters tapped."
	},
	{
		"id": "8868a343-2e57-45a8-9e53-971211fe5cc9",
		"oracle_id": "f1750962-a87c-49f6-b731-02ae971ac6ea",
		"name": "Hallowed Fountain",
		"layout": "normal",
		"type_line": "Land — Plains Island",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"produced_mana": [
			"U",
			"W"
		],
		"color_identity": [
			"U",
			"W"
		],
		"oracle_text": "({T}: Add {W} or {U}.)\nAs this land enters, you may pay 2 life. If you don't, it enters tapped."
	},
	{
		"id": "cc387ccf-f746-4855-81e5-64f5a5e0fdda",
		"oracle_id": "dde55256-5259-44e7-a267-fca45a7f0d04",
		"name": "Hangarback Walker",
		"layout": "normal",
		"type_line": "Artifact Creature — Construct",
		"mana_cost": "{X}{X}",
		"cmc": 0.0,
		"colors": [],
		"oracle_text": "This creature enters with X +1/+1 counters on it.\nWhen this creature dies, create a 1/1 colorless Thopter artifact creature token with flying for each +1/+1 counter on this creature.\n{1}, {T}: Put a +1/+1 counter on this creature.",
		"power": "0",
		"toughness": "0"
	},
	{
		"id": "052ab91f-ac01-43f4-9276-9af35dbfbf71",
		"oracle_id": "a13b02c2-7ec1-4032-99cc-c76fe512914e",
		"name": "Hollowhenge Beast",
		"layout": "normal",
		"type_line": "Creature — Beast",
		"mana_cost": "{3}{G}{G}",
		"cmc": 5.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "",
		"power": "5",
		"toughness": "5"
	},
	{
		"id": "6c28687d-b96a-4d3c-a6cb-99fbae6a384b",
		"oracle_id": "78b2b68d-6e27-49f3-8373-6e19faf6f679",
		"name": "Inspiring Statuary",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"oracle_text": "Nonartifact spells you cast have improvise. (Your artifacts can help cast those spells. Each artifact you tap after you're done activating mana abilities pays for {1}.)"
	},
	{
		"id": "98c75555-8fe0-4902-a2c7-b807d95b71ab",
		"oracle_id": "01da67a5-e3dc-44f4-8a93-513bfa4d8fbc",
		"name": "Ionize",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{1}{U}{R}",
		"cmc": 3.0,
		"colors": [
			"R",
			"U"
		],
		"color_identity": [
			"R",
			"U"
		],
		"oracle_text": "Counter target spell. Ionize deals 2 damage to that spell's controller."
	},
	{
		"id": "9131361b-ec1e-4390-82c9-b9b9f77792a8",
		"oracle_id": "bfd2ef5d-618d-4062-9cb2-9dbef5432865",
		"name": "Jace's Sentinel",
		"layout": "normal",
		"type_line": "Creature — Merfolk Warrior",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "As long as you control a Jace planeswalker, this creature gets +1/+0 and can't be blocked.",
		"power": "1",
		"toughness": "3"
	},
	{
		"id": "8c395a69-b60d-4510-b04b-86b59ed2b158",
		"oracle_id": "f5daadc1-98ff-480a-82bb-fe7bfaa7b60e",
		"name": "Jin-Gitaxias, Progress Tyrant",
		"layout": "normal",
		"type_line": "Legendary Creature — Phyrexian Praetor",
		"mana_cost": "{5}{U}{U}",
		"cmc": 7.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Whenever you cast an artifact, instant, or sorcery spell, copy that spell. You may choose new targets for the copy. This ability triggers only once each turn. (A copy of a permanent spell becomes a token.)\nWhenever an opponent casts an artifact, instant, or sorcery spell, counter that spell. This ability triggers only once each turn.",
		"power": "5",
		"toughness": "5"
	},
	{
		"id": "f4468fff-cd6f-428c-b7a0-ff89f5bbea2e",
		"oracle_id": "4ac9116f-36bc-4d71-b696-d6ee064e1d58",
		"name": "Juggernaut",
		"layout": "normal",
		"type_line": "Artifact Creature — Juggernaut",
		"mana_cost": "{4}",
		"cmc": 4.0,
		"colors": [],
		"oracle_text": "This creature attacks each combat if able.\nThis creature can't be blocked by Walls.",
		"power": "5",
		"toughness": "3"
	},
	{
		"id": "e141f975-945e-4e2c-ac04-6083b5bdaf16",
		"oracle_id": "8d11aa49-d4cd-48b1-aa0f-8548fa733416",
		"name": "Kinnan, Bonder Prodigy",
		"layout": "normal",
		"type_line": "Legendary Creature — Human Druid",
		"mana_cost": "{G}{U}",
		"cmc": 2.0,
		"colors": [
			"G",
			"U"
		],
		"color_identity": [
			"G",
			"U"
		],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "Whenever you tap a nonland permanent for mana, add one mana of any type that permanent produced.\n{5}{G}{U}: Look at the top five cards of your library. You may put a non-Human creature card from among them onto the battlefield. Put the rest on the bottom of your library in a random order.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "cc1f65c8-4941-41ac-9340-f741725ec71c",
		"oracle_id": "08e6c786-d553-4c23-9137-cfad84146739",
		"name": "Kraken Hatchling",
		"layout": "normal",
		"type_line": "Creature — Kraken",
		"mana_cost": "{U}",
		"cmc": 1.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "",
		"power": "0",
		"toughness": "4"
	},
	{
		"id": "90db206e-b254-476c-b2f3-1cd56bb5297d",
		"oracle_id": "0a265cb5-47c7-4e06-9030-602e17bedae5",
		"name": "Leeches",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{1}{W}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Target player loses all poison counters. Leeches deals that much damage to that player."
	},
	{
		"id": "bd7a7363-03ba-466e-9d61-2dc5ecdcc630",
		"oracle_id": "464749e1-9df2-47d0-8fcd-516f566022b5",
		"name": "Lethal Sting",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "As an additional cost to cast this spell, put a -1/-1 counter on a creature you control.\nDestroy target creature."
	},
	{
		"id": "35187d28-3d8c-4120-8421-f5b1cb7c76b5",
		"oracle_id": "4457ed35-7c10-48c8-9776-456485fdf070",
		"name": "Lightning Bolt",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Lightning Bolt deals 3 damage to any target."
	},
	{
		"id": "efbb7256-9337-4183-8bda-a419f3f2c501",
		"oracle_id": "0ba134d8-ee7d-48ec-8dc6-57942b8e9261",
		"name": "Liliana of the Veil",
		"layout": "normal",
		"type_line": "Legendary Planeswalker — Liliana",
		"mana_cost": "{1}{B}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "+1: Each player discards a card.\n−2: Target player sacrifices a creature.\n−6: Separate all permanents target player controls into two piles. That player sacrifices all permanents in the pile of their choice.",
		"loyalty": "3"
	},
	{
		"id": "5368ce20-0970-4630-8c46-439db2231a39",
		"oracle_id": "68954295-54e3-4303-a6bc-fc4547a4e3a3",
		"name": "Llanowar Elves",
		"layout": "normal",
		"type_line": "Creature — Elf Druid",
		"mana_cost": "{G}",
		"cmc": 1.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"produced_mana": [
			"G"
		],
		"oracle_text": "{T}: Add {G}.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "8cd64ea6-ac09-4b38-bebf-f67fb16b817d",
		"oracle_id": "5230d0fc-2688-495d-9fd0-0d71ac27c811",
		"name": "Lumbering Lightshield",
		"layout": "normal",
		"type_line": "Creature — Illusion",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "When Lumbering Lightshield enters, target opponent reveals a nonland card at random from their hand. It perpetually gains \"This spell costs {1} more to cast.\"",
		"power": "1",
		"toughness": "4"
	},
	{
		"id": "9b1718d4-c5cd-43ae-af09-d28ff1c9803e",
		"oracle_id": "ee35de1c-aef1-4bd4-85fd-fe77bc927790",
		"name": "Marwyn, the Nurturer",
		"layout": "normal",
		"type_line": "Legendary Creature — Elf Druid",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"produced_mana": [
			"G"
		],
		"oracle_text": "Whenever another Elf you control enters, put a +1/+1 counter on Marwyn.\n{T}: Add an amount of {G} equal to Marwyn's power.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "ed7fd74d-f543-4d9a-9cd8-c84c202bdc1e",
		"oracle_id": "36979d7e-81fd-4e23-ac7f-8411524e417a",
		"name": "Mephidross Slime",
		"layout": "normal",
		"type_line": "Creature — Phyrexian Ooze",
		"mana_cost": "{1}{B}{G}",
		"cmc": 3.0,
		"colors": [
			"B",
			"G"
		],
		"color_identity": [
			"B",
			"G"
		],
		"keywords": [
			"Trample",
			"Double",
			"Conjure"
		],
		"oracle_text": "Trample\nWhen Mephidross Slime dies, conjure a card named Mephidross Slime into your graveyard. Perpetually double the power and toughness of Mephidross Slime and that card, then shuffle them into their owner's library.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "abb424b6-741e-40ef-937f-e01536cf7479",
		"oracle_id": "c68faebc-b2cd-461b-b93e-e1fcd4816810",
		"name": "Midnight Clock",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"produced_mana": [
			"U"
		],
		"oracle_text": "{T}: Add {U}.\n{2}{U}: Put an hour counter on this artifact.\nAt the beginning of each upkeep, put an hour counter on this artifact.\nWhen the twelfth hour counter is put on this artifact, shuffle your hand and graveyard into your library, then draw seven cards. Exile this artifact."
	},
	{
		"id": "509bf254-8a2b-4dfa-9ae5-386321b35e8b",
		"oracle_id": "19b5c94b-b4fa-41a9-b649-51c4e6f03602",
		"name": "Might of the Meek",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Target creature gains trample until end of turn. It also gets +1/+0 until end of turn if you control a Mouse.\nDraw a card."
	},
	{
		"id": "091600ae-6578-4353-8e0f-d170f555bcd0",
		"oracle_id": "c97361b5-af16-4a7b-af85-a429dbaf4ad2",
		"name": "Mind Stone",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}.\n{1}, {T}, Sacrifice this artifact: Draw a card."
	},
	{
		"id": "0aa43289-c8a4-45d9-b461-255f89200879",
		"oracle_id": "b43e9772-6ad4-49c7-9557-b18ee1e4587d",
		"name": "Mishra's Foundry",
		"layout": "normal",
		"type_line": "Land",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}.\n{2}: This land becomes a 2/2 Assembly-Worker artifact creature until end of turn. It's still a land.\n{1}, {T}: Target attacking Assembly-Worker gets +2/+2 until end of turn."
	},
	{
		"id": "883840b7-32db-4bda-8e02-0f6ba844fd34",
		"oracle_id": "1162c7ff-c0cb-469a-ad3c-322b0981ae1d",
		"name": "Mitotic Slime",
		"layout": "normal",
		"type_line": "Creature — Ooze",
		"mana_cost": "{4}{G}",
		"cmc": 5.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "When this creature dies, create two 2/2 green Ooze creature tokens. They have \"When this token dies, create two 1/1 green Ooze creature tokens.\"",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "2343e69d-f30e-4826-953c-fbf31c6079e6",
		"oracle_id": "3979067a-9c68-443d-a85f-d9f07be880b9",
		"name": "Monastery Mentor",
		"layout": "normal",
		"type_line": "Creature — Human Monk",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Prowess"
		],
		"oracle_text": "Prowess (Whenever you cast a noncreature spell, this creature gets +1/+1 until end of turn.)\nWhenever you cast a noncreature spell, create a 1/1 white Monk creature token with prowess.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "2698f14a-fbf6-4dd8-bc5b-eedf69a98d84",
		"oracle_id": "46f646ad-1d61-4cd5-b06d-0c0f7d608a5f",
		"name": "Mothlight Processionist",
		"layout": "normal",
		"type_line": "Creature — Human Cleric",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Enchantment spells you cast have convoke.\nEerie — Whenever an enchantment you control enters and whenever you fully unlock a Room, conjure a card named Mothlight Processionist into your hand. Discard that card at the beginning of the next end step.",
		"power": "2",
		"toughness": "2",
		"keywords": [
			"Conjure",
			"Eerie"
		]
	},
	{
		"id": "2e8455b3-a5e8-438f-aacb-79d2719636e3",
		"oracle_id": "376ee366-e082-402f-b4db-6592fcfcacd2",
		"name": "Mox Emerald",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{0}",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"G"
		],
		"produced_mana": [
			"G"
		],
		"oracle_text": "{T}: Add {G}."
	},
	{
		"id": "0015d273-5f49-4154-9bd1-d3aef62d1c73",
		"oracle_id": "0677f49e-f8bf-4349-af52-2ccde9287c2e",
		"name": "Mox Jet",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{0}",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"B"
		],
		"produced_mana": [
			"B"
		],
		"oracle_text": "{T}: Add {B}."
	},
	{
		"id": "6a2dbb1a-4b83-47b6-92ca-145fa5c9c16b",
		"oracle_id": "de2440de-e948-4811-903c-0bbe376ff64d",
		"name": "Mox Opal",
		"layout": "normal",
		"type_line": "Legendary Artifact",
		"mana_cost": "{0}",
		"cmc": 0.0,
		"keywords": [
			"Metalcraft"
		],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "Metalcraft — {T}: Add one mana of any color. Activate only if you control three or more artifacts."
	},
	{
		"id": "b3020358-9c59-45fb-bf74-9c69bc47580b",
		"oracle_id": "824597b8-c89a-47ec-8526-7efc6e24ef0e",
		"name": "Mox Pearl",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{0}",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"W"
		],
		"produced_mana": [
			"W"
		],
		"oracle_text": "{T}: Add {W}."
	},
	{
		"id": "1abdfbaa-5bd7-4732-b62b-ab27581bc6bb",
		"oracle_id": "ed85fa82-e4fa-434b-92a8-36b6075708d1",
		"name": "Mox Ruby",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{0}",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"R"
		],
		"produced_mana": [
			"R"
		],
		"oracle_text": "{T}: Add {R}."
	},
	{
		"id": "b1bd8899-c5dc-40a7-a417-0a27e81f4458",
		"oracle_id": "d5ed1233-df87-4b90-8918-13922ec95249",
		"name": "Mox Sapphire",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{0}",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"U"
		],
		"produced_mana": [
			"U"
		],
		"oracle_text": "{T}: Add {U}."
	},
	{
		"id": "6b7e945f-5f0b-47c9-9a91-9e93ca58b7be",
		"oracle_id": "e6eff050-f1f6-49ce-a92e-1d1e13e51084",
		"name": "Muraganda Petroglyphs",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{3}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "Creatures with no abilities get +2/+2."
	},
	{
		"id": "717a07df-2259-4bbe-8e6a-04de1ca7bcdc",
		"oracle_id": "bdb3ca68-ec1f-4e16-81cc-d23f8f52c728",
		"name": "Naturalize",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "Destroy target artifact or enchantment."
	},
	{
		"id": "91ef92af-de6b-4dc4-81ab-8e527cb96fdd",
		"oracle_id": "04c7f4fe-2098-4311-866d-6733c08d5178",
		"name": "Nettlecyst",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"keywords": [
			"Equip",
			"Living weapon"
		],
		"oracle_text": "Living weapon (When this Equipment enters, create a 0/0 black Phyrexian Germ creature token, then attach this to it.)\nEquipped creature gets +1/+1 for each artifact and/or enchantment you control.\nEquip {2}"
	},
	{
		"id": "073438f2-0897-4226-b42a-4fd26d8f4e71",
		"oracle_id": "1c6d4322-1588-4fc2-a60a-5b5e724638c5",
		"name": "Numot, the Devastator",
		"layout": "normal",
		"type_line": "Legendary Creature — Dragon",
		"mana_cost": "{3}{U}{R}{W}",
		"cmc": 6.0,
		"colors": [
			"R",
			"U",
			"W"
		],
		"color_identity": [
			"R",
			"U",
			"W"
		],
		"oracle_text": "Flying\nWhenever Numot deals combat damage to a player, you may pay {2}{R}. If you do, destroy up to two target lands.",
		"power": "6",
		"toughness": "6",
		"keywords": [
			"Flying"
		]
	},
	{
		"id": "1be3000a-cad9-4173-8802-041f3fe5d38b",
		"oracle_id": "3c8580b0-d0b2-478e-b4fa-3203c4579d23",
		"name": "Nylea's Oracle",
		"layout": "normal",
		"type_line": "Creature — Centaur Druid",
		"mana_cost": "{G}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Conjure"
		],
		"oracle_text": "When this creature enters, conjure X cards named Nylea's Oracle into your library, where X is your devotion to green, then shuffle. Then if there are more cards in your library than your starting deck, creatures you control get +X/+X and gain haste until end of turn.",
		"power": "3",
		"toughness": "1"
	},
	{
		"id": "0196e010-71e1-4066-bec8-194830961916",
		"oracle_id": "a3a98bc9-caa0-49b7-951c-fe4e4f54e4ba",
		"name": "Ornithopter",
		"layout": "normal",
		"type_line": "Artifact Creature — Thopter",
		"mana_cost": "{0}",
		"cmc": 0.0,
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying",
		"power": "0",
		"toughness": "2"
	},
	{
		"id": "732fe13b-eddc-4e75-88f8-e079e30a7dc4",
		"oracle_id": "975ec9a3-6f20-4177-8211-82526e092538",
		"name": "Overgrown Tomb",
		"layout": "normal",
		"type_line": "Land — Swamp Forest",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"produced_mana": [
			"B",
			"G"
		],
		"color_identity": [
			"B",
			"G"
		],
		"oracle_text": "({T}: Add {B} or {G}.)\nAs this land enters, you may pay 2 life. If you don't, it enters tapped."
	},
	{
		"id": "433eed50-81af-4a59-b624-57b6f5f1bb0f",
		"oracle_id": "5f5e0b10-c8cf-450c-bfd3-bcb0528ec330",
		"name": "Pacifism",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nEnchanted creature can't attack or block."
	},
	{
		"id": "9da3f953-c7c3-4856-8aec-f6a927637df5",
		"oracle_id": "99b7f9d0-02fd-4391-8ef9-89179bff9ef6",
		"name": "Phyrexian Scrapyard",
		"layout": "normal",
		"type_line": "Land",
		"cmc": 0.0,
		"keywords": [
			"Conjure"
		],
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}.\n{1}, {T}, Discard a card: Conjure a card named Phyrexian Scrapyard into your hand.\n{2}, {T}, Sacrifice three lands named Phyrexian Scrapyard: Conjure a card named Soul of New Phyrexia onto the battlefield. Activate only as a sorcery."
	},
	{
		"id": "09ac862f-0a51-44dd-b86f-9412b8218b13",
		"oracle_id": "bc71ebf6-2056-41f7-be35-b2e5c34afa99",
		"name": "Plains",
		"layout": "normal",
		"type_line": "Basic Land — Plains",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"W"
		],
		"produced_mana": [
			"W"
		],
		"oracle_text": "({T}: Add {W}.)"
	},
	{
		"id": "0343ff6c-e50c-45d9-b78c-9d8bc7f2bafd",
		"oracle_id": "85bde6ac-3dd4-4946-8b57-24f57e3eae2b",
		"name": "Plummet",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "Destroy target creature with flying."
	},
	{
		"id": "0cb673af-dae0-478c-a5d3-b697338f6c0e",
		"oracle_id": "02090581-61aa-4348-ad57-451be8ee91c2",
		"name": "Ponder",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{U}",
		"cmc": 1.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Look at the top three cards of your library, then put them back in any order. You may shuffle.\nDraw a card."
	},
	{
		"id": "8f8d4b80-3a89-4e69-b883-8562d370e685",
		"oracle_id": "6c95edf1-4afe-4573-909b-b6154e66b985",
		"name": "Predatory Sludge",
		"layout": "normal",
		"type_line": "Creature — Ooze",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Menace",
			"Conjure"
		],
		"oracle_text": "Menace\nAs Predatory Sludge enters the battlefield, choose a permanent you don't control. When the chosen permanent is put into a graveyard from the battlefield, conjure a card named Predatory Sludge into your hand.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "9cf45750-eee5-4cc9-896b-c31ada496668",
		"oracle_id": "ba399fe7-3597-49e2-a291-6051e52d27aa",
		"name": "Propagator Primordium",
		"layout": "normal",
		"type_line": "Creature — Fungus",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Conjure"
		],
		"oracle_text": "When Propagator Primordium enters, conjure two cards named Propagator Primordium into your graveyard.\nAt the beginning of your upkeep, put a spore counter on Propagator Primordium.\nRemove three spore counters from Propagator Primordium: Return target Fungus creature card from your graveyard to the battlefield.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "a71d1ec3-2d7a-4749-8936-8bf7a8b83d84",
		"oracle_id": "37108cd4-bbab-4ce3-9ed6-f60e8422e703",
		"name": "Ragavan, Nimble Pilferer",
		"layout": "normal",
		"type_line": "Legendary Creature — Monkey Pirate",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Whenever Ragavan deals combat damage to a player, create a Treasure token and exile the top card of that player's library. Until end of turn, you may cast that card.\nDash {1}{R} (You may cast this spell for its dash cost. If you do, it gains haste, and it's returned from the battlefield to its owner's hand at the beginning of the next end step.)",
		"power": "2",
		"toughness": "1",
		"keywords": [
			"Treasure",
			"Dash"
		]
	},
	{
		"id": "4d431445-d7db-4ce1-b422-41494d9be1b4",
		"oracle_id": "9dbc3530-b278-4c8d-b2cc-a09dfac9d5e5",
		"name": "Reassembling Skeleton",
		"layout": "normal",
		"type_line": "Creature — Skeleton Warrior",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "{1}{B}: Return this card from your graveyard to the battlefield tapped.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "3dc95149-971f-4f36-b572-0463b49bf617",
		"oracle_id": "e264ffe3-0252-49d6-b990-dbb3654325a5",
		"name": "Regal Force",
		"layout": "normal",
		"type_line": "Creature — Elemental",
		"mana_cost": "{4}{G}{G}{G}",
		"cmc": 7.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "When this creature enters, draw a card for each green creature you control.",
		"power": "5",
		"toughness": "5"
	},
	{
		"id": "ace2d2c9-6af0-4728-9265-36730df50e83",
		"oracle_id": "e6e4a8bd-5c40-4654-8de1-0da9afed90fd",
		"name": "Regrowth",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "Return target card from your graveyard to your hand."
	},
	{
		"id": "67dd3d5d-b200-4228-b72b-285b74eda569",
		"oracle_id": "8a2e53f9-8100-488f-8504-b59e9bd1cc29",
		"name": "Rite of Flame",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"produced_mana": [
			"R"
		],
		"oracle_text": "Add {R}{R}, then add {R} for each card named Rite of Flame in each graveyard."
	},
	{
		"id": "1ff8510e-bec2-401b-8e6e-cc350f805574",
		"oracle_id": "45181cb8-2090-4471-ba90-e5a8f04d525f",
		"name": "Sacred Foundry",
		"layout": "normal",
		"type_line": "Land — Mountain Plains",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"produced_mana": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"oracle_text": "({T}: Add {R} or {W}.)\nAs this land enters, you may pay 2 life. If you don't, it enters tapped."
	},
	{
		"id": "48a3356c-738e-4dd9-b25a-3f10f923d0df",
		"oracle_id": "73089a39-a2f6-4aa2-a058-e6551475153d",
		"name": "Sanguine Bond",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{3}{B}{B}",
		"cmc": 5.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Whenever you gain life, target opponent loses that much life."
	},
	{
		"id": "541dc998-abdd-42dc-8dc5-a373e500961c",
		"oracle_id": "2ecda58d-9aa9-4857-bdc5-b6b7b70a79c0",
		"name": "Savage Stomp",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Fight"
		],
		"oracle_text": "This spell costs {2} less to cast if it targets a Dinosaur you control.\nPut a +1/+1 counter on target creature you control. Then that creature fights target creature you don't control. (Each deals damage equal to its power to the other.)"
	},
	{
		"id": "084a8b94-0c5d-41e0-88e4-fe91ab92c09d",
		"oracle_id": "863d6607-912b-4186-9874-87d5473ec481",
		"name": "Seed of Hope",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{G}",
		"cmc": 1.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Mill"
		],
		"oracle_text": "Mill two cards. You may put a permanent card from among the milled cards into your hand. You gain 2 life. (To mill two cards, put the top two cards of your library into your graveyard.)"
	},
	{
		"id": "c7195bb7-cd4a-4e05-935c-8f9094c67bfa",
		"oracle_id": "526ca4a9-3f50-4f7a-8169-2bda95792401",
		"name": "Seven Dwarves",
		"layout": "normal",
		"type_line": "Creature — Dwarf",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "This creature gets +1/+1 for each other creature named Seven Dwarves you control.\nA deck can have up to seven cards named Seven Dwarves.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "c68629ff-72b3-40a2-b578-cddb6ddb4ccf",
		"oracle_id": "34f34409-326d-4994-a0ea-1a69aa278f03",
		"name": "Sheoldred, the Apocalypse",
		"layout": "normal",
		"type_line": "Legendary Creature — Phyrexian Praetor",
		"mana_cost": "{2}{B}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Deathtouch"
		],
		"oracle_text": "Deathtouch\nWhenever you draw a card, you gain 2 life.\nWhenever an opponent draws a card, they lose 2 life.",
		"power": "4",
		"toughness": "5"
	},
	{
		"id": "760d746c-fe1b-4a75-8c71-4fe9966ec9ea",
		"oracle_id": "711eea87-0fa3-46e0-a42b-fa5a86455f04",
		"name": "Shivan Dragon",
		"layout": "normal",
		"type_line": "Creature — Dragon",
		"mana_cost": "{4}{R}{R}",
		"cmc": 6.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\n{R}: This creature gets +1/+0 until end of turn.",
		"power": "5",
		"toughness": "5"
	},
	{
		"id": "305fd0ae-c89c-4935-a072-a85928f497e3",
		"oracle_id": "e1087ce2-e3c2-4ab1-bd08-1dc9ab70f12f",
		"name": "Siege Rhino",
		"layout": "normal",
		"type_line": "Creature — Rhino",
		"mana_cost": "{1}{W}{B}{G}",
		"cmc": 4.0,
		"colors": [
			"B",
			"G",
			"W"
		],
		"color_identity": [
			"B",
			"G",
			"W"
		],
		"keywords": [
			"Trample"
		],
		"oracle_text": "Trample\nWhen this creature enters, each opponent loses 3 life and you gain 3 life.",
		"power": "4",
		"toughness": "5"
	},
	{
		"id": "a396551e-882d-48ef-807a-81e5f2dfe517",
		"oracle_id": "a5550795-8cd3-4f29-a9df-02c48b124dbc",
		"name": "Sigardian Evangel",
		"layout": "normal",
		"type_line": "Creature — Human Cleric",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Conjure"
		],
		"oracle_text": "When Sigardian Evangel enters the battlefield, conjure a card named Sigardian Evangel into your hand. Discard that card at the beginning of the next end step.\nWhen Sigardian Evangel enters the battlefield, tap target permanent you don't control.",
		"power": "3",
		"toughness": "1"
	},
	{
		"id": "4bc803ad-f8a2-4198-a8a6-8d987b3d00fb",
		"oracle_id": "ccb1b532-92b8-4ebf-b3c2-fb5924b116f5",
		"name": "Slimy Dualleech",
		"layout": "normal",
		"type_line": "Creature — Leech",
		"mana_cost": "{3}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "At the beginning of combat on your turn, target creature you control with power 2 or less gets +1/+0 and gains deathtouch until end of turn.",
		"power": "2",
		"toughness": "4"
	},
	{
		"id": "e228fc29-fb05-46a3-83dd-5046f2cf3357",
		"oracle_id": "84d5269b-6d5d-4d0d-bd12-207f359fe48c",
		"name": "Soldiers of the Watch",
		"layout": "normal",
		"type_line": "Creature — Human Soldier",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Double team",
			"Conjure"
		],
		"oracle_text": "Double team (When this creature attacks, conjure a duplicate into your hand, then both of them perpetually lose double team.)",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "c3b6480a-9b25-42a2-b62c-1f375216b211",
		"oracle_id": "add500e1-8eeb-45d7-a10d-2fae2cc69233",
		"name": "Soul of New Phyrexia",
		"layout": "normal",
		"type_line": "Artifact Creature — Phyrexian Avatar",
		"mana_cost": "{6}",
		"cmc": 6.0,
		"keywords": [
			"Trample"
		],
		"oracle_text": "Trample\n{5}: Permanents you control gain indestructible until end of turn.\n{5}, Exile this card from your graveyard: Permanents you control gain indestructible until end of turn.",
		"power": "6",
		"toughness": "6"
	},
	{
		"id": "0331d326-36b3-47fd-b6bd-c87a241f1995",
		"oracle_id": "da42a37f-a930-4139-8dc2-2516308b1cad",
		"name": "Spotlight Falcon",
		"layout": "normal",
		"type_line": "Artifact Creature — Bird",
		"mana_cost": "{2}{W}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying",
			"Collect evidence",
			"Conjure"
		],
		"oracle_text": "As an additional cost to cast this spell, you may collect evidence 5.\nFlying\nWhen Spotlight Falcon enters, if evidence was collected, conjure a card named Spotlight Falcon into your hand.",
		"power": "4",
		"toughness": "3"
	},
	{
		"id": "cbe656e7-ae71-45c2-a263-588b73f70d73",
		"oracle_id": "aad212b2-57ba-4e70-869b-636842eb7a88",
		"name": "Stab Wound",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nEnchanted creature gets -2/-2.\nAt the beginning of the upkeep of enchanted creature's controller, that player loses 2 life."
	},
	{
		"id": "1e571246-aadc-4d1f-a284-9a529e150fe0",
		"oracle_id": "fd6afb5e-d99a-44a7-9af4-9f064da95d63",
		"name": "Starfighter Pilot",
		"layout": "normal",
		"type_line": "Creature — Human Pilot",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Whenever this creature becomes tapped, surveil 1. (Look at the top card of your library. You may put it into your graveyard.)",
		"power": "2",
		"toughness": "2",
		"keywords": [
			"Surveil"
		]
	},
	{
		"id": "a3f14044-9835-4d78-8c1a-adf6e2c67d85",
		"oracle_id": "17039058-822d-409f-938c-b727a366ba63",
		"name": "Steam Vents",
		"layout": "normal",
		"type_line": "Land — Island Mountain",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"produced_mana": [
			"R",
			"U"
		],
		"color_identity": [
			"R",
			"U"
		],
		"oracle_text": "({T}: Add {U} or {R}.)\nAs this land enters, you may pay 2 life. If you don't, it enters tapped."
	},
	{
		"id": "cafcf909-d726-4bc2-adf6-c12ca242f0c1",
		"oracle_id": "bfe06fb5-83b5-4212-86f8-947dfba15b26",
		"name": "Steelclaw Lance",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{B}{R}",
		"cmc": 2.0,
		"colors": [
			"B",
			"R"
		],
		"color_identity": [
			"B",
			"R"
		],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +2/+2.\nEquip Knight {1}\nEquip {3}"
	},
	{
		"id": "2e5aa787-0d7f-4347-9276-c66be3d8ed3b",
		"oracle_id": "7fd7d20d-d44c-443c-a2cf-320f39a3bec4",
		"name": "Stinging Shot",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{G}",
		"cmc": 1.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Cycling"
		],
		"oracle_text": "Put three -1/-1 counters on target creature with flying.\nCycling {2} ({2}, Discard this card: Draw a card.)"
	},
	{
		"id": "1ee8255a-44f6-4faa-9843-15432bf751ea",
		"oracle_id": "16052b52-ade1-406f-a06b-ce7ea607fb63",
		"name": "Stomping Ground",
		"layout": "normal",
		"type_line": "Land — Mountain Forest",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"produced_mana": [
			"G",
			"R"
		],
		"color_identity": [
			"G",
			"R"
		],
		"oracle_text": "({T}: Add {R} or {G}.)\nAs this land enters, you may pay 2 life. If you don't, it enters tapped."
	},
	{
		"id": "16f83052-78d4-46d2-a0fa-72c198f9aa0b",
		"oracle_id": "7ef67bae-4af3-47b9-95d2-08f3c5a0b39d",
		"name": "Stonybrook Schoolmaster",
		"layout": "normal",
		"type_line": "Creature — Merfolk Wizard",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Whenever this creature becomes tapped, you may create a 1/1 blue Merfolk Wizard creature token.",
		"power": "1",
		"toughness": "2"
	},
	{
		"id": "a26a6daa-499d-4f3e-a75a-2fe4dcf3b629",
		"oracle_id": "000d5588-5a4c-434e-988d-396632ade42c",
		"name": "Storm Crow",
		"layout": "normal",
		"type_line": "Creature — Bird",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying (This creature can't be blocked except by creatures with flying or reach.)",
		"power": "1",
		"toughness": "2"
	},
	{
		"id": "c2e03297-3124-4f83-98ef-772fa213a422",
		"oracle_id": "b35c1b30-c1dc-489f-bd79-ad6566fb9389",
		"name": "Stormfront Pegasus",
		"layout": "normal",
		"type_line": "Creature — Pegasus",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Flying",
		"power": "2",
		"toughness": "1",
		"keywords": [
			"Flying"
		]
	},
	{
		"id": "405434c7-9206-45b7-af0f-d59aae294d39",
		"oracle_id": "256b8c23-589e-429d-9e6e-433d55079eb4",
		"name": "Sunscorched Desert",
		"layout": "normal",
		"type_line": "Land — Desert",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"produced_mana": [
			"C"
		],
		"oracle_text": "When this land enters, it deals 1 damage to target player or planeswalker.\n{T}: Add {C}."
	},
	{
		"id": "28a1f83c-a9ef-463e-97b5-2ca3b7232f82",
		"oracle_id": "a8d31e2f-7b2e-4135-8074-9e6ef778bd80",
		"name": "Suntail Hawk",
		"layout": "normal",
		"type_line": "Creature — Bird",
		"mana_cost": "{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "a3584150-4f09-4c15-b13e-707bd91b3004",
		"oracle_id": "925b3d1b-98cd-44f5-8aa0-e2b17df2808a",
		"name": "Take Inventory",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Draw a card, then draw cards equal to the number of cards named Take Inventory in your graveyard."
	},
	{
		"id": "1b09f45d-5224-4b2b-83ce-4f1de6357fd8",
		"oracle_id": "45900b2f-f6a9-4c42-9642-008f3c1cf6dd",
		"name": "Tarmogoyf",
		"layout": "normal",
		"type_line": "Creature — Lhurgoyf",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "Tarmogoyf's power is equal to the number of card types among cards in all graveyards and its toughness is equal to that number plus 1.",
		"power": "*",
		"toughness": "1+*"
	},
	{
		"id": "eaa358ac-761d-4507-aa15-3d4684027207",
		"oracle_id": "12397dbf-99a9-40c3-aa7c-76d09baad008",
		"name": "Teacher's Pest",
		"layout": "normal",
		"type_line": "Creature — Skeleton Pest",
		"mana_cost": "{B}{G}",
		"cmc": 2.0,
		"colors": [
			"B",
			"G"
		],
		"color_identity": [
			"B",
			"G"
		],
		"keywords": [
			"Menace"
		],
		"oracle_text": "Menace (This creature can't be blocked except by two or more creatures.)\nWhenever this creature attacks, you gain 1 life.\n{B}{G}: Return this card from your graveyard to the battlefield tapped.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "81d14558-71ff-4945-84e5-e13e04e365ac",
		"oracle_id": "e220138c-5fc6-487d-9fa9-f21b2fb1f12c",
		"name": "Tempered Steel",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{1}{W}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Artifact creatures you control get +2/+2."
	},
	{
		"id": "8d003daf-df0b-41d3-bbd1-70b73431bf77",
		"oracle_id": "f413a83d-a40d-434c-b20a-4c707c0527fa",
		"name": "Temple Garden",
		"layout": "normal",
		"type_line": "Land — Forest Plains",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"produced_mana": [
			"G",
			"W"
		],
		"color_identity": [
			"G",
			"W"
		],
		"oracle_text": "({T}: Add {G} or {W}.)\nAs this land enters, you may pay 2 life. If you don't, it enters tapped."
	},
	{
		"id": "f8c2f285-141b-479b-aca6-ceacf60e3f6a",
		"oracle_id": "b81f041d-98db-4408-9472-c483e4a502bc",
		"name": "Terror",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Destroy target nonartifact, nonblack creature. It can't be regenerated."
	},
	{
		"id": "d3ded8fa-facf-4196-8964-56ebc6424be1",
		"oracle_id": "99587b7a-cbd0-4ade-b517-50aaf0635fb1",
		"name": "The Brute",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Enchant creature\nEnchanted creature gets +1/+0.\n{R}{R}{R}: Regenerate enchanted creature.",
		"keywords": [
			"Regenerate",
			"Enchant"
		]
	},
	{
		"id": "1f9a1760-d681-471d-b3a2-ca5051b8bed3",
		"oracle_id": "2f074636-6a36-46a3-b872-add79e19aa8b",
		"name": "Thieving Magpie",
		"layout": "normal",
		"type_line": "Creature — Bird",
		"mana_cost": "{2}{U}{U}",
		"cmc": 4.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying (This creature can't be blocked except by creatures with flying or reach.)\nWhenever this creature deals damage to an opponent, draw a card.",
		"power": "1",
		"toughness": "3"
	},
	{
		"id": "85835de4-66ea-4ba1-87ca-6bcec2a8660a",
		"oracle_id": "fa85c5a2-8e83-4624-a35a-a0bbf17ecbb4",
		"name": "Think Twice",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Draw a card.\nFlashback {2}{U} (You may cast this card from your graveyard for its flashback cost. Then exile it.)",
		"keywords": [
			"Flashback"
		]
	},
	{
		"id": "a1e6beeb-a72a-48fa-9c69-75510773f446",
		"oracle_id": "edd8d1e8-be43-4c38-bb3a-83081fbaf0b5",
		"name": "Thoughtseize",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{B}",
		"cmc": 1.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Target player reveals their hand. You choose a nonland card from it. That player discards that card. You lose 2 life."
	},
	{
		"id": "8e9ab027-120f-4bf3-a281-51d7cbb23604",
		"oracle_id": "d0209d3f-3f7e-4fd5-bce5-10bce6f29c86",
		"name": "Time Walk",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Take an extra turn after this one."
	},
	{
		"id": "d3c0c1da-e14f-4ce5-a639-c9bb8af0baab",
		"oracle_id": "c823e687-6311-4c99-974b-fd77d204141a",
		"name": "Timetwister",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{2}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Each player shuffles their hand and graveyard into their library, then draws seven cards. (Then put Timetwister into its owner's graveyard.)"
	},
	{
		"id": "e61fb833-8cf4-49cf-b6b7-cdaf3143ab3c",
		"oracle_id": "8de3eabe-9a8f-4865-beef-a4888c081d39",
		"name": "Training Grounds",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{U}",
		"cmc": 1.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Activated abilities of creatures you control cost {2} less to activate. This effect can't reduce the mana in that cost to less than one mana."
	},
	{
		"id": "2d9d4f2e-5a41-410d-b1c3-47e4aca07177",
		"oracle_id": "74b7fe23-5d3a-4092-8d78-7c0eba8f6f73",
		"name": "Tropical Island",
		"layout": "normal",
		"type_line": "Land — Forest Island",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"G",
			"U"
		],
		"produced_mana": [
			"G",
			"U"
		],
		"oracle_text": "({T}: Add {G} or {U}.)"
	},
	{
		"id": "ad0e4dae-1be7-430c-81a3-d1f9137a81e0",
		"oracle_id": "3fe61a65-b1c0-4d15-b379-e4ce22c96941",
		"name": "Urabrask, Heretic Praetor",
		"layout": "normal",
		"type_line": "Legendary Creature — Phyrexian Praetor",
		"mana_cost": "{3}{R}{R}",
		"cmc": 5.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Haste"
		],
		"oracle_text": "Haste\nAt the beginning of your upkeep, exile the top card of your library. You may play it this turn.\nAt the beginning of each opponent's upkeep, the next time they would draw a card this turn, instead they exile the top card of their library. They may play it this turn.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "32dbc719-d8aa-47ff-b7ea-20adadc99ec7",
		"oracle_id": "33e85a8a-86df-4cdc-a9cc-8cbabe92c3c0",
		"name": "Urza's Mine",
		"layout": "normal",
		"type_line": "Land — Urza's Mine",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}. If you control an Urza's Power-Plant and an Urza's Tower, add {C}{C} instead."
	},
	{
		"id": "5e5786d5-355d-454c-b09b-e307a7a324d4",
		"oracle_id": "e11966cd-2ee3-4df4-b099-abf42dcdf0db",
		"name": "Urza's Power Plant",
		"layout": "normal",
		"type_line": "Land — Urza's Power-Plant",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}. If you control an Urza's Mine and an Urza's Tower, add {C}{C} instead."
	},
	{
		"id": "7693a698-65be-4d85-8b9d-c02c1596b99d",
		"oracle_id": "32fbb638-ab14-4e8b-a07a-d4c44e3496f2",
		"name": "Urza's Tower",
		"layout": "normal",
		"type_line": "Land — Urza's Tower",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}. If you control an Urza's Mine and an Urza's Power-Plant, add {C}{C}{C} instead."
	},
	{
		"id": "1e5c781d-cd89-4671-8fbe-fae82c33357b",
		"oracle_id": "b546c78c-5180-46c3-8594-b9d5ad9c3988",
		"name": "Utility Knife",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{1}",
		"cmc": 1.0,
		"keywords": [
			"Equip"
		],
		"oracle_text": "When this Equipment enters, attach it to target creature you control.\nEquipped creature gets +1/+1.\nEquip {3} ({3}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "ace1acd8-acd0-434b-9724-488622822310",
		"oracle_id": "6fb3d9a8-40f7-439b-82ae-c74e146979ae",
		"name": "Verdant Dread",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "Whenever Verdant Dread or another permanent you control named Verdant Dread enters, manifest dread.\n{3}{G}{G}: Conjure a card named Verdant Dread onto the battlefield. Activate only as a sorcery.",
		"keywords": [
			"Manifest",
			"Manifest dread",
			"Conjure"
		]
	},
	{
		"id": "e96c986c-684c-4546-a9c9-b6b903bda101",
		"oracle_id": "e1e489f6-37e5-469e-bca3-0e9d3fc3fa95",
		"name": "Virus Beetle",
		"layout": "normal",
		"type_line": "Artifact Creature — Insect",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "When this creature enters, each opponent discards a card.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "5c0cc69f-af4c-4080-ab7c-230e2dd3a175",
		"oracle_id": "846a4f9c-d955-403f-8a08-5c7c3d32e180",
		"name": "Volcanic Geyser",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{X}{R}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Volcanic Geyser deals X damage to any target."
	},
	{
		"id": "b7412d90-b864-4a9c-9f8b-a28e86b9a03d",
		"oracle_id": "5a3fdf5a-bff8-4896-b288-3f43f9a72d9b",
		"name": "Vorinclex, Monstrous Raider",
		"layout": "normal",
		"type_line": "Legendary Creature — Phyrexian Praetor",
		"mana_cost": "{4}{G}{G}",
		"cmc": 6.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Haste",
			"Trample"
		],
		"oracle_text": "Trample, haste\nIf you would put one or more counters on a permanent or player, put twice that many of each of those kinds of counters on that permanent or player instead.\nIf an opponent would put one or more counters on a permanent or player, they put half that many of each of those kinds of counters on that permanent or player instead, rounded down.",
		"power": "6",
		"toughness": "6"
	},
	{
		"id": "6f514fff-594e-4577-973b-adc53e5ea045",
		"oracle_id": "05d24b0c-904a-46b6-b42a-96a4d91a0dd4",
		"name": "Wastes",
		"layout": "normal",
		"type_line": "Basic Land",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}."
	},
	{
		"id": "5525d6a6-e532-4047-9da4-bfae7927fecc",
		"oracle_id": "fc9ec820-4245-4a96-b009-5308a818ca58",
		"name": "Watery Grave",
		"layout": "normal",
		"type_line": "Land — Island Swamp",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"produced_mana": [
			"B",
			"U"
		],
		"color_identity": [
			"B",
			"U"
		],
		"oracle_text": "({T}: Add {U} or {B}.)\nAs this land enters, you may pay 2 life. If you don't, it enters tapped."
	}
]`
