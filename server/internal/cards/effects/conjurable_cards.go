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
	}
]`
