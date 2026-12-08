package effects

// spellbook_cards.go — the printed records of the spellbook cards
// (spellbooks.go, S7-18, #6479) that conjurable_cards.go does not already
// hold, in the same trimmed Scryfall shape, so drafting one builds the
// object a decklist would have seated. ConjurableRecords reads both
// lists; TestConjurableRecordsMatchTheDump holds every field to the dump.
// Generated from the Scryfall dump; a name already in
// conjurable_cards.go is not repeated here.

const spellbookRecordsJSON = `[
	{
		"id": "847b4081-25c9-4a9a-a2f3-d5fdadbfe81b",
		"oracle_id": "f9db72dc-9a5b-48a4-a86e-7464d9a2166a",
		"name": "Abrade",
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
		"keywords": [],
		"oracle_text": "Choose one —\n• Abrade deals 3 damage to target creature.\n• Destroy target artifact."
	},
	{
		"id": "a508ffbe-aa58-4dae-b366-fea688b60755",
		"oracle_id": "35df179a-c0e6-4ac1-a861-e6e9b4d1614d",
		"name": "Acclaimed Contender",
		"layout": "normal",
		"type_line": "Creature — Human Knight",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [],
		"oracle_text": "When this creature enters, if you control another Knight, look at the top five cards of your library. You may reveal a Knight, Aura, Equipment, or legendary artifact card from among them and put it into your hand. Put the rest on the bottom of your library in a random order.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "f7fb03f9-c24c-4ee3-a7c5-5872a99e17d4",
		"oracle_id": "6891c8b7-7112-40dc-8b94-b84ad1885e5e",
		"name": "Accorder Paladin",
		"layout": "normal",
		"type_line": "Creature — Human Knight",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Battle Cry"
		],
		"oracle_text": "Battle cry (Whenever this creature attacks, each other attacking creature gets +1/+0 until end of turn.)",
		"power": "3",
		"toughness": "1"
	},
	{
		"id": "281336c7-ca7c-4c91-bdfb-d253a965cb7c",
		"oracle_id": "07e5f59e-3a98-4e01-a368-0be60e0463ba",
		"name": "Acquisitions Expert",
		"layout": "normal",
		"type_line": "Creature — Human Rogue",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "When this creature enters, target opponent reveals a number of cards from their hand equal to the number of creatures in your party. You choose one of those cards. That player discards that card. (Your party consists of up to one each of Cleric, Rogue, Warrior, and Wizard.)",
		"power": "1",
		"toughness": "2"
	},
	{
		"id": "763fb195-6fd1-428a-b129-ec688f7b0066",
		"oracle_id": "981b0e21-e5e6-4a1e-bfde-679d56623f7f",
		"name": "Ad Nauseam",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{3}{B}{B}",
		"cmc": 5.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Reveal the top card of your library and put that card into your hand. You lose life equal to its mana value. You may repeat this process any number of times."
	},
	{
		"id": "4d6901e7-d519-4dfc-a74d-63fff5e4ffae",
		"oracle_id": "70d35dbd-1d91-4a2a-a643-6870d168f4f5",
		"name": "Adagia, Windswept Bastion",
		"layout": "normal",
		"type_line": "Land — Planet",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Station"
		],
		"produced_mana": [
			"W"
		],
		"oracle_text": "This land enters tapped.\n{T}: Add {W}.\nStation (Tap another creature you control: Put charge counters equal to its power on this Planet. Station only as a sorcery.)\n12+ | {3}{W}, {T}: Create a token that's a copy of target artifact or enchantment you control, except it's legendary. Activate only as a sorcery."
	},
	{
		"id": "1fd2c9ab-b3dd-4f68-b91f-0f075a045757",
		"oracle_id": "467e22c3-6107-40ff-afc7-5960710c970b",
		"name": "Adamant Will",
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
		"oracle_text": "Target creature gets +2/+2 and gains indestructible until end of turn. (Damage and effects that say \"destroy\" don't destroy it.)"
	},
	{
		"id": "22d69040-2065-4975-88d3-60bd32731771",
		"oracle_id": "43b5e462-d860-473d-828f-6c513fc7768a",
		"name": "Admiral Beckett Brass",
		"layout": "normal",
		"type_line": "Legendary Creature — Human Pirate",
		"mana_cost": "{1}{U}{B}{R}",
		"cmc": 4.0,
		"colors": [
			"B",
			"R",
			"U"
		],
		"color_identity": [
			"B",
			"R",
			"U"
		],
		"oracle_text": "Other Pirates you control get +1/+1.\nAt the beginning of your end step, gain control of target nonland permanent controlled by a player who was dealt combat damage by three or more Pirates this turn.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "5d6178ed-6353-4733-81e1-7b3dc592c3bd",
		"oracle_id": "0a90d1fb-7a76-4b62-b001-4a539a8e5df1",
		"name": "Aether Tunnel",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nEnchanted creature gets +1/+0 and can't be blocked."
	},
	{
		"id": "40a3e817-0533-43b9-9350-2872e029ec50",
		"oracle_id": "7b3e74ad-0179-480b-871c-9e3bc30a43ff",
		"name": "Aethersphere Harvester",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Flying",
			"Crew"
		],
		"oracle_text": "Flying\nWhen this Vehicle enters, you get {E}{E} (two energy counters).\nPay {E}: This Vehicle gains lifelink until end of turn.\nCrew 1 (Tap any number of creatures you control with total power 1 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "3",
		"toughness": "5"
	},
	{
		"id": "89e66d63-56be-46f5-b0df-e1350106ba45",
		"oracle_id": "18a22d9f-81bc-4ed5-bd83-e3f8ec5e38c8",
		"name": "Air Response Unit",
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
			"Vigilance",
			"Crew"
		],
		"oracle_text": "Flying, vigilance\nCrew 1 (Tap any number of creatures you control with total power 1 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "96f15754-1ca6-45b0-a7de-2fe507df2a1a",
		"oracle_id": "4b4c76e1-c480-4d10-93d4-483ef2debc4b",
		"name": "Akki Ronin",
		"layout": "normal",
		"type_line": "Creature — Goblin Samurai",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Whenever a Samurai or Warrior you control attacks alone, you may discard a card. If you do, draw a card.",
		"power": "1",
		"toughness": "3"
	},
	{
		"id": "71f2b7ac-8742-468d-b6a3-87881cb522ff",
		"oracle_id": "d8a3a89d-9d27-40ae-a1aa-d55cc6a79b0b",
		"name": "Almighty Brushwagg",
		"layout": "normal",
		"type_line": "Creature — Brushwagg",
		"mana_cost": "{G}",
		"cmc": 1.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Trample"
		],
		"oracle_text": "Trample\n{3}{G}: This creature gets +3/+3 until end of turn.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "2de53345-5809-4704-bd60-682b0c3c3999",
		"oracle_id": "fe340efa-6b69-4ccc-a13c-3688f1c44c29",
		"name": "Amorphous Axe",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +3/+0 and is every creature type.\nEquip {3} ({3}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "d9b1ed43-ee6c-43a2-ba94-5bf71c63e070",
		"oracle_id": "13a9b9fd-20fa-4734-9d95-3ab41ab9c7a0",
		"name": "Ancestral Katana",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Whenever a Samurai or Warrior you control attacks alone, you may pay {1}. When you do, attach this Equipment to it.\nEquipped creature gets +2/+1.\nEquip {3} ({3}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "605375e5-3356-428a-86f3-cc5af58244a2",
		"oracle_id": "3fe95820-cd7f-4f28-82bf-eb4350ea4179",
		"name": "Ancient Imperiosaur",
		"layout": "normal",
		"type_line": "Creature — Dinosaur",
		"mana_cost": "{5}{G}{G}",
		"cmc": 7.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Trample",
			"Ward",
			"Convoke"
		],
		"oracle_text": "Convoke (Your creatures can help cast this spell. Each creature you tap while casting this spell pays for {1} or one mana of that creature's color.)\nTrample, ward {2}\nThis creature enters with two +1/+1 counters on it for each creature that convoked it.",
		"power": "6",
		"toughness": "6"
	},
	{
		"id": "74c6f0ea-689c-4fa7-a350-f5527b4ee2f5",
		"oracle_id": "02f46271-c90d-4318-9004-74e7bee64a89",
		"name": "Angel of Destiny",
		"layout": "normal",
		"type_line": "Creature — Angel Cleric",
		"mana_cost": "{3}{W}{W}",
		"cmc": 5.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying",
			"Double strike"
		],
		"oracle_text": "Flying, double strike\nWhenever a creature you control deals combat damage to a player, you and that player each gain that much life.\nAt the beginning of your end step, if you have at least 15 life more than your starting life total, each player this creature attacked this turn loses the game.",
		"power": "2",
		"toughness": "6"
	},
	{
		"id": "98c42f02-6eda-4ef7-929f-b3a2ece9f650",
		"oracle_id": "28c7f2b6-ba67-4ccf-9e1b-99c89a9d1f72",
		"name": "Angel of Invention",
		"layout": "normal",
		"type_line": "Creature — Angel",
		"mana_cost": "{3}{W}{W}",
		"cmc": 5.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying",
			"Lifelink",
			"Vigilance",
			"Fabricate"
		],
		"oracle_text": "Flying, vigilance, lifelink\nFabricate 2 (When this creature enters, put two +1/+1 counters on it or create two 1/1 colorless Servo artifact creature tokens.)\nOther creatures you control get +1/+1.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "546b6ffc-44e3-4994-b84b-6282c6474a1a",
		"oracle_id": "3c49e98d-d33b-47fa-8b07-b38b367de2c7",
		"name": "Angel of Sanctions",
		"layout": "normal",
		"type_line": "Creature — Angel",
		"mana_cost": "{3}{W}{W}",
		"cmc": 5.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying",
			"Embalm"
		],
		"oracle_text": "Flying\nWhen this creature enters, you may exile target nonland permanent an opponent controls until this creature leaves the battlefield.\nEmbalm {5}{W} ({5}{W}, Exile this card from your graveyard: Create a token that's a copy of it, except it's a white Zombie Angel with no mana cost. Embalm only as a sorcery.)",
		"power": "3",
		"toughness": "4"
	},
	{
		"id": "8bd5c6ae-af36-406f-bb65-3c4a56600980",
		"oracle_id": "92380c57-0a92-48eb-b562-2be149b5792a",
		"name": "Angel of Suffering",
		"layout": "normal",
		"type_line": "Creature — Nightmare Angel",
		"mana_cost": "{3}{B}{B}",
		"cmc": 5.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Flying",
			"Mill"
		],
		"oracle_text": "Flying\nIf damage would be dealt to you, prevent that damage and mill twice that many cards.",
		"power": "5",
		"toughness": "3"
	},
	{
		"id": "dbb38f33-9f51-48cb-9f69-9a62f2c4b907",
		"oracle_id": "635fe908-6f58-4c9e-ac55-0775a7c6f278",
		"name": "Angel of Vitality",
		"layout": "normal",
		"type_line": "Creature — Angel",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nIf you would gain life, you gain that much life plus 1 instead.\nThis creature gets +2/+2 as long as you have 25 or more life.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "84ec79d8-c8de-46be-9d82-5e6bd5de9cad",
		"oracle_id": "29e1c6e3-d76e-4388-b4e9-f732fdec4338",
		"name": "Angelfire Ignition",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{1}{R}{W}",
		"cmc": 3.0,
		"colors": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"keywords": [
			"Flashback"
		],
		"oracle_text": "Put two +1/+1 counters on target creature. It gains vigilance, trample, lifelink, indestructible, and haste until end of turn.\nFlashback {2}{R}{W} (You may cast this card from your graveyard for its flashback cost. Then exile it.)"
	},
	{
		"id": "41cc6256-c7df-4507-8712-cfd53d61b069",
		"oracle_id": "507d2f27-08a9-4938-b191-5734cda42ef2",
		"name": "Angelic Exaltation",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{3}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Whenever a creature you control attacks alone, it gets +X/+X until end of turn, where X is the number of creatures you control."
	},
	{
		"id": "84d56684-644f-443b-937d-356d6c648644",
		"oracle_id": "e5e04968-d9b7-4bd5-b826-be9502360cd3",
		"name": "Angelic Gift",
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
		"oracle_text": "Enchant creature\nWhen this Aura enters, draw a card.\nEnchanted creature has flying."
	},
	{
		"oracle_id": "7246d45b-2185-4cdd-981b-5419b7d52bce",
		"name": "Anointed Procession",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{3}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "If an effect would create one or more tokens under your control, it creates twice that many of those tokens instead."
	},
	{
		"id": "245def62-e8f4-4db9-9b0a-c50979c41348",
		"oracle_id": "e4125377-34c0-4b54-bdf8-4e88f5d24565",
		"name": "Approach of the Second Sun",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{6}{W}",
		"cmc": 7.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "If this spell was cast from your hand and you've cast another spell named Approach of the Second Sun this game, you win the game. Otherwise, put Approach of the Second Sun into its owner's library seventh from the top and you gain 7 life."
	},
	{
		"id": "acbe560b-f7b5-4614-91f1-b669a39abc16",
		"oracle_id": "2e41ae94-db31-4060-881b-a2f6d834c1ee",
		"name": "Arachnoform",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nEnchanted creature gets +2/+2, has reach, and is every creature type."
	},
	{
		"id": "00ff4cb8-a0e0-4527-a77d-03394065ffe0",
		"oracle_id": "d91ea728-2d69-42cb-bb5d-e2b058f0d7b1",
		"name": "Arcane Encyclopedia",
		"layout": "normal",
		"type_line": "Artifact — Book",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"oracle_text": "{3}, {T}: Draw a card."
	},
	{
		"id": "01d02c56-bf38-4bd8-9e0b-c1e2cc2e5dfe",
		"oracle_id": "9188031e-1c24-4981-a3d2-461a2bf917b6",
		"name": "Archfiend of the Dross",
		"layout": "normal",
		"type_line": "Creature — Phyrexian Demon",
		"mana_cost": "{2}{B}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nThis creature enters with four oil counters on it.\nAt the beginning of your upkeep, remove an oil counter from this creature. Then if it has no oil counters on it, you lose the game.\nWhenever a creature an opponent controls dies, its controller loses 2 life.",
		"power": "6",
		"toughness": "6"
	},
	{
		"id": "01cda84f-7bd8-4166-b496-a04a4baa9b62",
		"oracle_id": "ae1df2ad-f34c-4569-92f2-98be776c612d",
		"name": "Archipelagore",
		"layout": "mutate",
		"type_line": "Creature — Leviathan",
		"mana_cost": "{5}{U}{U}",
		"cmc": 7.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Mutate"
		],
		"oracle_text": "Mutate {5}{U} (If you cast this spell for its mutate cost, put it over or under target non-Human creature you own. They mutate into the creature on top plus all abilities from under it.)\nWhenever this creature mutates, tap up to X target creatures, where X is the number of times this creature has mutated. Those creatures don't untap during their controller's next untap step.",
		"power": "7",
		"toughness": "7"
	},
	{
		"id": "69c42dac-f0b3-41aa-b3b2-f203e265131d",
		"oracle_id": "9275108c-7eaf-4edd-aa6d-e5263d5ac7fd",
		"name": "Ardent Recruit",
		"layout": "normal",
		"type_line": "Creature — Human Soldier",
		"mana_cost": "{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Metalcraft"
		],
		"oracle_text": "Metalcraft — This creature gets +2/+2 as long as you control three or more artifacts.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "41954132-2c71-4b3a-8893-20e0df68a848",
		"oracle_id": "c9ed8b01-959a-47d6-891e-0abbdccf6e4f",
		"name": "Armageddon",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{3}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Destroy all lands."
	},
	{
		"id": "834b4e6a-1812-4399-8fe4-bb1686ba49ef",
		"oracle_id": "32e7385e-525e-4925-8cfd-bfea21fcd1bf",
		"name": "Asari Captain",
		"layout": "normal",
		"type_line": "Creature — Human Samurai",
		"mana_cost": "{3}{R}{W}",
		"cmc": 5.0,
		"colors": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"keywords": [
			"Haste"
		],
		"oracle_text": "Haste\nWhenever a Samurai or Warrior you control attacks alone, it gets +1/+0 until end of turn for each Samurai or Warrior you control.",
		"power": "4",
		"toughness": "3"
	},
	{
		"id": "9b505c78-5dbd-483d-92bb-5144060e962f",
		"oracle_id": "9bf4ee0f-6e28-4793-b251-f81ee444a119",
		"name": "Assault Strobe",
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
		"keywords": [],
		"oracle_text": "Target creature gains double strike until end of turn. (It deals both first-strike and regular combat damage.)"
	},
	{
		"id": "02046824-6c48-40bb-9f0b-4fd280c6ed85",
		"oracle_id": "870deab4-8570-40e9-aeda-ac3726cebb84",
		"name": "Asylum Visitor",
		"layout": "normal",
		"type_line": "Creature — Vampire Wizard",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Madness"
		],
		"oracle_text": "At the beginning of each player's upkeep, if that player has no cards in hand, you draw a card and you lose 1 life.\nMadness {1}{B} (If you discard this card, discard it into exile. When you do, cast it for its madness cost or put it into your graveyard.)",
		"power": "3",
		"toughness": "1"
	},
	{
		"id": "1c5598d3-b66b-42a2-aa43-d2785c1bfe36",
		"oracle_id": "2a800427-ff8c-4b3c-baee-85211b70656d",
		"name": "Aurelia, the Law Above",
		"layout": "normal",
		"type_line": "Legendary Creature — Angel",
		"mana_cost": "{3}{R}{W}",
		"cmc": 5.0,
		"colors": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"keywords": [
			"Flying",
			"Vigilance",
			"Haste"
		],
		"oracle_text": "Flying, vigilance, haste\nWhenever a player attacks with three or more creatures, you draw a card.\nWhenever a player attacks with five or more creatures, Aurelia deals 3 damage to each of your opponents and you gain 3 life.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "e274a8b3-2d92-43d9-a436-d3f6f619ca95",
		"oracle_id": "5e07d314-119f-4918-9105-77543ccae7e6",
		"name": "Auriok Sunchaser",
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
			"Metalcraft"
		],
		"oracle_text": "Metalcraft — As long as you control three or more artifacts, this creature gets +2/+2 and has flying.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "b908bd6c-401b-419d-a26e-8db4421f809b",
		"oracle_id": "55f3c721-e13a-406e-bc8e-d6cdc91ac477",
		"name": "Authority of the Consuls",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Creatures your opponents control enter tapped.\nWhenever a creature an opponent controls enters, you gain 1 life."
	},
	{
		"id": "af690536-b0bc-4d85-8bb8-f6856b9f927b",
		"oracle_id": "e018773f-95b3-49a3-9674-6f04ddef2092",
		"name": "Azorius Signet",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"color_identity": [
			"U",
			"W"
		],
		"produced_mana": [
			"U",
			"W"
		],
		"oracle_text": "{1}, {T}: Add {W}{U}."
	},
	{
		"id": "f0621b32-95c5-4f70-96cf-d46d20efc85d",
		"oracle_id": "a511772c-3739-469d-a5a2-5827b7ce9b5c",
		"name": "Balemurk Leech",
		"layout": "normal",
		"type_line": "Creature — Leech",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Eerie"
		],
		"oracle_text": "Eerie — Whenever an enchantment you control enters and whenever you fully unlock a Room, each opponent loses 1 life.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "7688ad33-62b2-46ab-b15b-2e20c28710de",
		"oracle_id": "5eff8a06-e0d6-435a-a7c0-db9f9d98636a",
		"name": "Banefire",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{X}{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "Banefire deals X damage to any target.\nIf X is 5 or more, this spell can't be countered and the damage can't be prevented."
	},
	{
		"id": "d53c7e49-745d-48ba-bc50-240472a4f039",
		"oracle_id": "f28b21a6-f7ce-437a-8c5b-0423cb55cefb",
		"name": "Banishing Light",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "When this enchantment enters, exile target nonland permanent an opponent controls until this enchantment leaves the battlefield."
	},
	{
		"id": "85e160f7-a641-4d39-8b47-7e27478d9e84",
		"oracle_id": "93c2b91d-7d4e-483c-a11f-4a525f881503",
		"name": "Barbed Batterfist",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"For Mirrodin!",
			"Equip"
		],
		"oracle_text": "For Mirrodin! (When this Equipment enters, create a 2/2 red Rebel creature token, then attach this to it.)\nEquipped creature gets +1/-1.\nEquip {1} ({1}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "9bfe337c-4b8c-42ce-8c43-4c95051d09ac",
		"oracle_id": "32eb5d30-f4e7-48ef-b5f6-051ddddd4175",
		"name": "Barge In",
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
		"keywords": [],
		"oracle_text": "Target attacking creature gets +2/+2 until end of turn. Each attacking non-Human creature gains trample until end of turn."
	},
	{
		"id": "0cfd2e76-ad64-42ff-a6a2-c4cf1bec5932",
		"oracle_id": "b7d231eb-255d-4505-89a9-0c6824622209",
		"name": "Barkhide Troll",
		"layout": "normal",
		"type_line": "Creature — Troll",
		"mana_cost": "{G}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "This creature enters with a +1/+1 counter on it.\n{1}, Remove a +1/+1 counter from this creature: This creature gains hexproof until end of turn. (It can't be the target of spells or abilities your opponents control.)",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "ba41ec1b-e631-4882-b897-df26e26ada04",
		"oracle_id": "e74c4001-d958-4d2b-b57d-c3601f01580c",
		"name": "Battle Cry Goblin",
		"layout": "normal",
		"type_line": "Creature — Goblin",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Pack tactics"
		],
		"oracle_text": "{1}{R}: Goblins you control get +1/+0 and gain haste until end of turn.\nPack tactics — Whenever this creature attacks, if you attacked with creatures with total power 6 or greater this combat, create a 1/1 red Goblin creature token that's tapped and attacking.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "a154dadc-be5b-4ad6-9946-bdc54c251bff",
		"oracle_id": "789e034c-7f4a-4fd5-9dd8-48313742126e",
		"name": "Become Brutes",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Role token"
		],
		"oracle_text": "One or two target creatures each gain haste until end of turn. For each of those creatures, create a Monster Role token attached to it. (If you control another Role on it, put that one into the graveyard. Enchanted creature gets +1/+1 and has trample.)"
	},
	{
		"id": "9eb27caf-57e4-4fca-a734-148195dcad1b",
		"oracle_id": "f5c5f64c-6911-430c-a825-b32b96d39c7d",
		"name": "Beetleback Chief",
		"layout": "normal",
		"type_line": "Creature — Goblin Warrior",
		"mana_cost": "{2}{R}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "When this creature enters, create two 1/1 red Goblin creature tokens.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "94c1f80e-65b7-4534-bfd4-1ae88274945b",
		"oracle_id": "664c1219-acfa-41da-b811-503a63fc8d84",
		"name": "Befuddle",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{2}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [],
		"oracle_text": "Target creature gets -4/-0 until end of turn.\nDraw a card."
	},
	{
		"id": "03fcb1c5-7fad-43df-901f-6389ee886340",
		"oracle_id": "7d54a535-e924-47c7-81db-e04df1c3f44e",
		"name": "Belligerent Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{2}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Sliver creatures you control have menace. (They can't be blocked except by two or more creatures.)",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "fc395215-a2ec-49e1-9b1b-f8fcfe73e361",
		"oracle_id": "2cc439e8-d112-44e6-bc5a-6e99333c519a",
		"name": "Benalish Marshal",
		"layout": "normal",
		"type_line": "Creature — Human Knight",
		"mana_cost": "{W}{W}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [],
		"oracle_text": "Other creatures you control get +1/+1.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "0fe6e7d3-7e33-4e6b-91c8-47fd4ba3cb5b",
		"oracle_id": "8b67d192-9a05-4a47-82ae-5fc4b7834d88",
		"name": "Berserk",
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
		"oracle_text": "Cast this spell only before the combat damage step.\nTarget creature gains trample and gets +X/+0 until end of turn, where X is its power. At the beginning of the next end step, destroy that creature if it attacked this turn."
	},
	{
		"id": "843795d1-8f12-43af-bac6-319fbdaa0b18",
		"oracle_id": "a5cbd257-c836-493e-bb1a-76242619dea2",
		"name": "Big Score",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{3}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Treasure"
		],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "As an additional cost to cast this spell, discard a card.\nDraw two cards and create two Treasure tokens. (They're artifacts with \"{T}, Sacrifice this token: Add one mana of any color.\")"
	},
	{
		"id": "dfb81cb1-ac56-4803-a962-359854a447df",
		"oracle_id": "83bf5610-a798-4508-88d2-c60d96f60d23",
		"name": "Bilious Skulldweller",
		"layout": "normal",
		"type_line": "Creature — Phyrexian Insect",
		"mana_cost": "{B}",
		"cmc": 1.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Toxic",
			"Deathtouch"
		],
		"oracle_text": "Deathtouch\nToxic 1 (Players dealt combat damage by this creature also get a poison counter.)",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "4c2fd7bd-6528-453b-b55d-a708967b14e8",
		"oracle_id": "fb868840-09fa-49b1-85cb-b08ad065e972",
		"name": "Bitterblossom",
		"layout": "normal",
		"type_line": "Kindred Enchantment — Faerie",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "At the beginning of your upkeep, you lose 1 life and create a 1/1 black Faerie Rogue creature token with flying."
	},
	{
		"id": "84ede129-83fc-42b7-8941-fa649d3329e5",
		"oracle_id": "10edf7e0-d6be-4510-819f-8834bedfba41",
		"name": "Black Cat",
		"layout": "normal",
		"type_line": "Creature — Zombie Cat",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "When this creature dies, target opponent discards a card at random.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "aaca283a-39f1-4ae7-98fb-7821a927ef86",
		"oracle_id": "ad804712-18ba-49d7-9af2-4361edaa6cf8",
		"name": "Black Dragon",
		"layout": "normal",
		"type_line": "Creature — Dragon",
		"mana_cost": "{5}{B}{B}",
		"cmc": 7.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nAcid Breath — When this creature enters, target creature an opponent controls gets -3/-3 until end of turn.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "a547f55f-7576-4344-9378-a7230f15213b",
		"oracle_id": "258a78cc-a9f3-459a-9837-93a9856f72db",
		"name": "Blacklance Paragon",
		"layout": "normal",
		"type_line": "Creature — Human Knight",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Flash"
		],
		"oracle_text": "Flash\nWhen this creature enters, target Knight gains deathtouch and lifelink until end of turn.",
		"power": "3",
		"toughness": "1"
	},
	{
		"id": "0577994e-b43b-4f16-aa9f-fac0ebc4d617",
		"oracle_id": "314f0a96-5e91-42a3-9d75-3f641f22a9ee",
		"name": "Blade Historian",
		"layout": "normal",
		"type_line": "Creature — Human Cleric",
		"mana_cost": "{R/W}{R/W}{R/W}{R/W}",
		"cmc": 4.0,
		"colors": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"keywords": [],
		"oracle_text": "Attacking creatures you control have double strike.",
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "42665f2d-0815-44d9-a5a9-c7ec4226bcf0",
		"oracle_id": "34400cf5-b8c4-4cf2-9186-51f12037cc51",
		"name": "Blade Juggler",
		"layout": "normal",
		"type_line": "Creature — Human Rogue",
		"mana_cost": "{4}{B}",
		"cmc": 5.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Spectacle"
		],
		"oracle_text": "Spectacle {2}{B} (You may cast this spell for its spectacle cost rather than its mana cost if an opponent lost life this turn.)\nWhen this creature enters, it deals 1 damage to you and you draw a card.",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "acd124bb-1ed1-469c-8527-d7261ea720b9",
		"oracle_id": "655847c6-7c5e-4659-870e-825d0cf5e90c",
		"name": "Blade-Tribe Berserkers",
		"layout": "normal",
		"type_line": "Creature — Human Berserker",
		"mana_cost": "{3}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Metalcraft"
		],
		"oracle_text": "Metalcraft — When this creature enters, if you control three or more artifacts, this creature gets +3/+3 and gains haste until end of turn.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "7066c9ab-9420-46f9-a6c7-ce4d5273e2fa",
		"oracle_id": "a64656b2-0f0c-4239-9dfe-a9ddc7ada733",
		"name": "Bladeback Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Hellbent"
		],
		"oracle_text": "Hellbent — As long as you have no cards in hand, Sliver creatures you control have \"{T}: This creature deals 1 damage to target player or planeswalker.\"",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "563e9ba5-e0ec-4fb3-8301-689aa145cc19",
		"oracle_id": "d3142c6b-86e9-42b7-916c-ce7c34e7bd53",
		"name": "Bladehold War-Whip",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{1}{R}{W}",
		"cmc": 3.0,
		"colors": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"keywords": [
			"For Mirrodin!",
			"Equip"
		],
		"oracle_text": "For Mirrodin! (When this Equipment enters, create a 2/2 red Rebel creature token, then attach this to it.)\nEquip abilities you activate of other Equipment cost {1} less to activate.\nEquipped creature has double strike.\nEquip {3}{R}{W}"
	},
	{
		"id": "68a19f91-82b2-4f60-94a1-911d817125a1",
		"oracle_id": "393a254f-be31-431a-9341-a51286f8cbce",
		"name": "Blast Zone",
		"layout": "normal",
		"type_line": "Land",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"C"
		],
		"oracle_text": "This land enters with a charge counter on it.\n{T}: Add {C}.\n{X}{X}, {T}: Put X charge counters on this land.\n{3}, {T}, Sacrifice this land: Destroy each nonland permanent with mana value equal to the number of charge counters on this land."
	},
	{
		"id": "f30237cc-27c8-4075-acbd-d75a16588a68",
		"oracle_id": "10ea73c8-7cf8-4a48-a0cc-072bb541880f",
		"name": "Blood Age General",
		"layout": "normal",
		"type_line": "Creature — Spirit Warrior",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "{T}: Attacking Spirits get +1/+0 until end of turn.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "99a14228-3716-4448-a8c3-93928b9b85d6",
		"oracle_id": "7e3e09a2-b45c-4897-ba10-02628cca3f4c",
		"name": "Bloodhunter Bat",
		"layout": "normal",
		"type_line": "Creature — Bat",
		"mana_cost": "{3}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhen this creature enters, target player loses 2 life and you gain 2 life.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "156fce8f-1a7e-49eb-a9dd-6402373ab63e",
		"oracle_id": "ae78b6f9-8334-479e-8111-8e3acb2b7ca7",
		"name": "Bloodthirsty Aerialist",
		"layout": "normal",
		"type_line": "Creature — Vampire Rogue",
		"mana_cost": "{1}{B}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhenever you gain life, put a +1/+1 counter on this creature.",
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "6a14fc22-2c70-454b-b8ef-0e41f0e21ada",
		"oracle_id": "c99896a8-8b58-4946-8f2d-b4e2562f278a",
		"name": "Bloom Hulk",
		"layout": "normal",
		"type_line": "Creature — Plant Elemental",
		"mana_cost": "{3}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Proliferate"
		],
		"oracle_text": "When this creature enters, proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "d44db4fa-8b13-4eb2-a66e-a55b2e0c0fb3",
		"oracle_id": "e0f05979-daba-43eb-b356-24284e7ca99c",
		"name": "Blur Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{2}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Sliver creatures you control have haste. (They can attack and {T} as soon as they come under your control.)",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "024bf289-2802-4f11-aebf-9373ffbd9c46",
		"oracle_id": "9041338d-b660-4fc2-922f-cdf9d1a25993",
		"name": "Body Count",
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
			"Spectacle"
		],
		"oracle_text": "Spectacle {B} (You may cast this spell for its spectacle cost rather than its mana cost if an opponent lost life this turn.)\nDraw a card for each creature that died under your control this turn."
	},
	{
		"id": "4ed1c3c9-9471-423d-aff8-051cb2587b7b",
		"oracle_id": "1a0162b9-7a7a-4ed9-9a70-189433932449",
		"name": "Boltwing Marauder",
		"layout": "normal",
		"type_line": "Creature — Dragon",
		"mana_cost": "{3}{B}{R}",
		"cmc": 5.0,
		"colors": [
			"B",
			"R"
		],
		"color_identity": [
			"B",
			"R"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhenever another creature you control enters, target creature gets +2/+0 until end of turn.",
		"power": "5",
		"toughness": "4"
	},
	{
		"id": "b0b14b51-a125-4359-a271-7c75d9b17fe8",
		"oracle_id": "c46a7dc0-88d7-4fbe-8d63-a40688bb5861",
		"name": "Bomat Bazaar Barge",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{4}",
		"cmc": 4.0,
		"keywords": [
			"Crew"
		],
		"oracle_text": "When this Vehicle enters, draw a card.\nCrew 3 (Tap any number of creatures you control with total power 3 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "5",
		"toughness": "5"
	},
	{
		"id": "7cfeb33d-65c7-4aa2-a1d8-964e6cd73b82",
		"oracle_id": "f33ce38a-34ec-4b65-a0fc-160484a02007",
		"name": "Bonders' Enclave",
		"layout": "normal",
		"type_line": "Land",
		"mana_cost": "",
		"cmc": 0.0,
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}.\n{3}, {T}: Draw a card. Activate only if you control a creature with power 4 or greater."
	},
	{
		"id": "004b44af-9b27-4689-a6b6-bcd3ad0aca7e",
		"oracle_id": "51926430-b98a-424d-9347-c36938132825",
		"name": "Bone Dragon",
		"layout": "normal",
		"type_line": "Creature — Dragon Skeleton",
		"mana_cost": "{3}{B}{B}",
		"cmc": 5.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\n{3}{B}{B}, Exile seven other cards from your graveyard: Return this card from your graveyard to the battlefield tapped.",
		"power": "5",
		"toughness": "4"
	},
	{
		"id": "39f8e986-30a5-4184-a717-e30b0bc2a419",
		"oracle_id": "6494e3c4-5489-44a5-94b6-4ee2d7830896",
		"name": "Boneclad Necromancer",
		"layout": "normal",
		"type_line": "Creature — Human Wizard",
		"mana_cost": "{3}{B}{B}",
		"cmc": 5.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "When this creature enters, you may exile target creature card from a graveyard. If you do, create a 2/2 black Zombie creature token.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "7ae24f37-0788-4f53-af5a-c6c1f2b64894",
		"oracle_id": "1d95ad32-768f-40a1-a461-e0562326b2b7",
		"name": "Bonescythe Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{3}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Sliver creatures you control have double strike. (They deal both first-strike and regular combat damage.)",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "2069310a-9fb6-41b7-bbd5-849e3df05632",
		"oracle_id": "34f0beae-a8e2-4474-9f7f-4735d3f26863",
		"name": "Boon of Safety",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Scry"
		],
		"oracle_text": "Put a shield counter on target creature. (If it would be dealt damage or destroyed, remove a shield counter from it instead.)\nScry 1."
	},
	{
		"id": "8467a75f-5013-47c4-ba53-967cb1a593b4",
		"oracle_id": "6f6601bc-cb12-4054-9027-e4a0ebdae1a3",
		"name": "Boots of Speed",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +1/+0 and has haste.\nEquip {1} ({1}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "5af01330-05c2-4c5b-9830-2886711b2b5d",
		"oracle_id": "00abb43b-550f-42d2-9049-61ac56ff5d8d",
		"name": "Boros Recruit",
		"layout": "normal",
		"type_line": "Creature — Goblin Soldier",
		"mana_cost": "{R/W}",
		"cmc": 1.0,
		"colors": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"keywords": [
			"First strike"
		],
		"oracle_text": "({R/W} can be paid with either {R} or {W}.)\nFirst strike",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "49c37c0e-d363-4033-a069-710241cd9923",
		"oracle_id": "41c84665-1f99-40ab-aaca-1188649eb263",
		"name": "Boros Signet",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"color_identity": [
			"R",
			"W"
		],
		"produced_mana": [
			"R",
			"W"
		],
		"oracle_text": "{1}, {T}: Add {R}{W}."
	},
	{
		"id": "0055ea30-20fb-4324-a632-8fed87628f05",
		"oracle_id": "bf1341dd-41a3-49f6-87ec-63170dde4324",
		"name": "Boseiju, Who Endures",
		"layout": "normal",
		"type_line": "Legendary Land",
		"mana_cost": "",
		"cmc": 0.0,
		"color_identity": [
			"G"
		],
		"keywords": [
			"Channel"
		],
		"produced_mana": [
			"G"
		],
		"oracle_text": "{T}: Add {G}.\nChannel — {1}{G}, Discard this card: Destroy target artifact, enchantment, or nonbasic land an opponent controls. That player may search their library for a land card with a basic land type, put it onto the battlefield, then shuffle. This ability costs {1} less to activate for each legendary creature you control."
	},
	{
		"id": "074d526a-1eef-4045-bd38-f6d68c4bc4b9",
		"oracle_id": "ca597a0d-b510-4b25-9a83-4d4e613546f5",
		"name": "Bound in Gold",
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
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant permanent\nEnchanted permanent can't attack, block, or crew Vehicles, and its activated abilities can't be activated unless they're mana abilities."
	},
	{
		"id": "1542ad81-169e-4ac8-bd85-038494489594",
		"oracle_id": "056b5d53-f2fd-4e83-9fd3-d8f0d0be64b9",
		"name": "Bounty Agent",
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
			"Vigilance"
		],
		"oracle_text": "Vigilance\n{T}, Sacrifice this creature: Destroy target legendary permanent that's an artifact, creature, or enchantment.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "1ede3080-8c47-48a0-b757-92c3fa91fac0",
		"oracle_id": "36cd2364-d113-47d1-b2c4-b088d9eb88dd",
		"name": "Brainstorm",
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
		"keywords": [],
		"oracle_text": "Draw three cards, then put two cards from your hand on top of your library in any order."
	},
	{
		"id": "275f8721-a6e5-489b-851f-1676aad5ec39",
		"oracle_id": "3e41648f-c5a9-4b26-b97e-8176fe5e9c85",
		"name": "Brash Taunter",
		"layout": "normal",
		"type_line": "Creature — Goblin",
		"mana_cost": "{4}{R}",
		"cmc": 5.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Indestructible",
			"Fight"
		],
		"oracle_text": "Indestructible\nWhenever this creature is dealt damage, it deals that much damage to target opponent.\n{2}{R}, {T}: This creature fights another target creature.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "25d309d6-9e56-441e-bd29-5c903d5221bf",
		"oracle_id": "c7b044c3-3cfa-407e-bf20-2875e8e04b7b",
		"name": "Brazen Borrower // Petty Theft",
		"layout": "adventure",
		"type_line": "Creature — Faerie Rogue // Instant — Adventure",
		"mana_cost": "{1}{U}{U} // {1}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Flying",
			"Flash"
		],
		"power": "3",
		"toughness": "1",
		"card_faces": [
			{
				"name": "Brazen Borrower",
				"mana_cost": "{1}{U}{U}",
				"type_line": "Creature — Faerie Rogue",
				"oracle_text": "Flash\nFlying\nThis creature can block only creatures with flying.",
				"power": "3",
				"toughness": "1"
			},
			{
				"name": "Petty Theft",
				"mana_cost": "{1}{U}",
				"type_line": "Instant — Adventure",
				"oracle_text": "Return target nonland permanent an opponent controls to its owner's hand."
			}
		]
	},
	{
		"id": "c666c29a-2410-4556-97fe-ea2ab0904a70",
		"oracle_id": "7af23925-6d32-407d-9a99-a57b2ebb63ac",
		"name": "Brimstone Vandal",
		"layout": "normal",
		"type_line": "Creature — Devil",
		"mana_cost": "{2}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Menace"
		],
		"oracle_text": "Menace (This creature can't be blocked except by two or more creatures.)\nIf it's neither day nor night, it becomes day as this creature enters.\nWhenever day becomes night or night becomes day, this creature deals 1 damage to each opponent.",
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "444d7e10-0d5b-47f4-b29c-730d1d08a59a",
		"oracle_id": "968b6277-584c-4947-98ac-4d6e5f8d6754",
		"name": "Bring to Trial",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Exile target creature with power 4 or greater."
	},
	{
		"id": "27591452-2750-4eed-bded-832bdee79e00",
		"oracle_id": "f4aed3d2-04f5-49a4-a6be-d3cf097903f8",
		"name": "Bristling Boar",
		"layout": "normal",
		"type_line": "Creature — Boar",
		"mana_cost": "{3}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "This creature can't be blocked by more than one creature.",
		"power": "4",
		"toughness": "3"
	},
	{
		"id": "2ec08f5a-0dcc-426b-94d9-cf8877071d6a",
		"oracle_id": "f0a7ef59-7897-4e84-a85e-1fcbe3dc9f6a",
		"name": "Brood Weaver",
		"layout": "normal",
		"type_line": "Creature — Spider",
		"mana_cost": "{3}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Reach"
		],
		"oracle_text": "Reach\nWhen this creature dies, create a 1/2 green Spider creature token with reach.",
		"power": "2",
		"toughness": "4"
	},
	{
		"id": "41a230ed-7e2a-44a7-b7ee-802462c0851d",
		"oracle_id": "6dfcc4bb-7cd5-4b3e-ad79-3c246a3af2a8",
		"name": "Brushstrider",
		"layout": "normal",
		"type_line": "Creature — Beast",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Vigilance"
		],
		"oracle_text": "Vigilance (Attacking doesn't cause this creature to tap.)",
		"power": "3",
		"toughness": "1"
	},
	{
		"id": "c86134b1-fb66-437e-a10c-6b97d0c9c80a",
		"oracle_id": "fade8af0-5fdb-4237-9dd6-48bfd1d62767",
		"name": "Bulk Up",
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
		"keywords": [
			"Flashback",
			"Double"
		],
		"oracle_text": "Double target creature's power until end of turn.\nFlashback {4}{R}{R} (You may cast this card from your graveyard for its flashback cost. Then exile it.)"
	},
	{
		"id": "146c0cab-5f6b-425d-9f50-33d8da266235",
		"oracle_id": "248d7759-aa73-4430-aa86-d45dc607944b",
		"name": "Burning Sun's Avatar",
		"layout": "normal",
		"type_line": "Creature — Dinosaur Avatar",
		"mana_cost": "{3}{R}{R}{R}",
		"cmc": 6.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "When this creature enters, it deals 3 damage to target opponent or planeswalker and 3 damage to up to one target creature.",
		"power": "6",
		"toughness": "6"
	},
	{
		"id": "1da963ab-cb71-4769-be9f-8168b82901ef",
		"oracle_id": "d5e67016-1740-42f8-8be2-9eb9d4adb142",
		"name": "Bury in Books",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{4}{U}",
		"cmc": 5.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [],
		"oracle_text": "This spell costs {2} less to cast if it targets an attacking creature.\nPut target creature into its owner's library second from the top."
	},
	{
		"id": "ec76d618-9e92-438c-9fbc-16994b805511",
		"oracle_id": "3eb5ae68-7f76-4874-80a4-80058b10fc7a",
		"name": "Caldera Pyremaw",
		"layout": "normal",
		"type_line": "Creature — Dragon",
		"mana_cost": "{3}{R}{R}",
		"cmc": 5.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhenever you cast an instant or sorcery spell, put a +1/+1 counter on this creature. Then this creature deals damage equal to its power to target opponent.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "667c68ab-be1c-4172-b1e0-a6cf040259ae",
		"oracle_id": "d5b80895-621a-40df-bf48-6c7295658f21",
		"name": "Cankerbloom",
		"layout": "normal",
		"type_line": "Creature — Phyrexian Fungus",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Proliferate"
		],
		"oracle_text": "{1}, Sacrifice this creature: Choose one —\n• Destroy target artifact.\n• Destroy target enchantment.\n• Proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "13710c49-496d-41f9-87a4-5794dea9145d",
		"oracle_id": "1049bc06-83de-4ed6-ae38-f259e5038a95",
		"name": "Captivating Crew",
		"layout": "normal",
		"type_line": "Creature — Human Pirate",
		"mana_cost": "{3}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "{3}{R}: Gain control of target creature an opponent controls until end of turn. Untap that creature. It gains haste until end of turn. Activate only as a sorcery.",
		"power": "4",
		"toughness": "3"
	},
	{
		"id": "fb56d3be-40e8-42fc-9d07-c3effe757052",
		"oracle_id": "8c411f4e-a091-447c-9450-d895b10b4985",
		"name": "Carnage Tyrant",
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
			"Hexproof",
			"Trample"
		],
		"oracle_text": "This spell can't be countered.\nTrample, hexproof",
		"power": "7",
		"toughness": "6"
	},
	{
		"id": "016a3d0d-08f5-4352-97a2-262b802c46e2",
		"oracle_id": "d98b4250-3492-4864-9c4c-42db09b3ccd4",
		"name": "Cascading Cataracts",
		"layout": "normal",
		"type_line": "Land",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Indestructible"
		],
		"produced_mana": [
			"B",
			"C",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "Indestructible\n{T}: Add {C}.\n{5}, {T}: Add five mana in any combination of colors."
	},
	{
		"id": "3ebdc35c-019d-41d9-aff7-b317246aefb1",
		"oracle_id": "cc65ac73-5bef-4ecb-ad8e-39199084c027",
		"name": "Cathars' Crusade",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{3}{W}{W}",
		"cmc": 5.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Whenever a creature you control enters, put a +1/+1 counter on each creature you control."
	},
	{
		"id": "47ea7405-d0ec-4a80-8d68-bcf48af97557",
		"oracle_id": "a7dc2e62-1c50-4ed7-b71f-2d782a447a5e",
		"name": "Cauldron Familiar",
		"layout": "normal",
		"type_line": "Creature — Cat",
		"mana_cost": "{B}",
		"cmc": 1.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "When this creature enters, each opponent loses 1 life and you gain 1 life.\nSacrifice a Food: Return this card from your graveyard to the battlefield.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "0d650ea3-2e80-4bcf-b800-7f2063d2acd9",
		"oracle_id": "7c520355-1ab8-4d6d-9a29-0f63d6b60024",
		"name": "Cavalier of Dawn",
		"layout": "normal",
		"type_line": "Creature — Elemental Knight",
		"mana_cost": "{2}{W}{W}{W}",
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
		"oracle_text": "Vigilance\nWhen this creature enters, destroy up to one target nonland permanent. Its controller creates a 3/3 colorless Golem artifact creature token.\nWhen this creature dies, return target artifact or enchantment card from your graveyard to your hand.",
		"power": "4",
		"toughness": "6"
	},
	{
		"id": "a1f0a051-325f-4853-9529-7206f02787e3",
		"oracle_id": "27c2b8ce-17b9-4f6c-8444-3bdc636dd413",
		"name": "Cavalier of Night",
		"layout": "normal",
		"type_line": "Creature — Elemental Knight",
		"mana_cost": "{2}{B}{B}{B}",
		"cmc": 5.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Lifelink"
		],
		"oracle_text": "Lifelink\nWhen this creature enters, you may sacrifice another creature. When you do, destroy target creature an opponent controls.\nWhen this creature dies, return target creature card with mana value 3 or less from your graveyard to the battlefield.",
		"power": "4",
		"toughness": "5"
	},
	{
		"id": "136dfcf5-130a-4d75-9785-a090215a29b1",
		"oracle_id": "7417bc73-a75a-4c3a-88d2-17b43e225c2c",
		"name": "Celestial Mantle",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{3}{W}{W}{W}",
		"cmc": 6.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Enchant",
			"Double"
		],
		"oracle_text": "Enchant creature\nEnchanted creature gets +3/+3.\nWhenever enchanted creature deals combat damage to a player, double its controller's life total."
	},
	{
		"id": "779fa44a-444b-47fc-882b-d9da7714bd02",
		"oracle_id": "db221948-fcb9-4ef9-ae69-70266235dd04",
		"name": "Ceremonial Knife",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{1}",
		"cmc": 1.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +1/+0 and has \"Whenever this creature deals combat damage, create a Blood token.\" (It's an artifact with \"{1}, {T}, Discard a card, Sacrifice this token: Draw a card.\")\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "1d4e5c23-3a7f-4a6b-99c4-6a1487a9b097",
		"oracle_id": "3835cb81-b6e4-4be8-9d49-8307ddc2e1a2",
		"name": "Chained Brute",
		"layout": "normal",
		"type_line": "Creature — Devil",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "This creature doesn't untap during your untap step.\n{1}, Sacrifice another creature: Untap this creature. Activate only during your turn.",
		"power": "4",
		"toughness": "3"
	},
	{
		"id": "0b0a1005-0ba0-4903-b9a8-e9d7e4aa830a",
		"oracle_id": "c01aafb8-3da5-4eb1-8731-2a223e747d63",
		"name": "Champion's Helm",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +2/+2.\nAs long as equipped creature is legendary, it has hexproof. (It can't be the target of spells or abilities your opponents control.)\nEquip {1}"
	},
	{
		"id": "98a55e1c-ec67-4300-9820-e5812438ad18",
		"oracle_id": "21dd60d5-76c8-469e-8c4e-112e377d2d59",
		"name": "Charging Monstrosaur",
		"layout": "normal",
		"type_line": "Creature — Dinosaur",
		"mana_cost": "{4}{R}",
		"cmc": 5.0,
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
		"oracle_text": "Trample, haste",
		"power": "5",
		"toughness": "5"
	},
	{
		"id": "9940d992-1ba1-40ec-9b93-17d773452c4b",
		"oracle_id": "b0b9a7c1-f515-4627-a050-b595d6641611",
		"name": "Charging Strifeknight",
		"layout": "normal",
		"type_line": "Creature — Spirit Knight",
		"mana_cost": "{2}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Haste"
		],
		"oracle_text": "Haste\n{T}, Discard a card: Draw a card.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "179eb5aa-3882-4dea-9ddf-beb09f4b7d97",
		"oracle_id": "1b9df437-6988-4ddc-80c4-893e11076067",
		"name": "Charmbreaker Devils",
		"layout": "normal",
		"type_line": "Creature — Devil",
		"mana_cost": "{5}{R}",
		"cmc": 6.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "At the beginning of your upkeep, return an instant or sorcery card at random from your graveyard to your hand.\nWhenever you cast an instant or sorcery spell, this creature gets +4/+0 until end of turn.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "1f3013bf-9647-4bdb-a638-d299ae00f88e",
		"oracle_id": "db70ddae-0ac1-47f2-9158-8448e337a08f",
		"name": "Cheeky House-Mouse // Squeak By",
		"layout": "adventure",
		"type_line": "Creature — Mouse // Sorcery — Adventure",
		"mana_cost": "{W} // {W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [],
		"power": "2",
		"toughness": "1",
		"card_faces": [
			{
				"name": "Cheeky House-Mouse",
				"mana_cost": "{W}",
				"type_line": "Creature — Mouse",
				"oracle_text": "",
				"power": "2",
				"toughness": "1"
			},
			{
				"name": "Squeak By",
				"mana_cost": "{W}",
				"type_line": "Sorcery — Adventure",
				"oracle_text": "Target creature you control gets +1/+1 until end of turn. It can't be blocked by creatures with power 3 or greater this turn."
			}
		]
	},
	{
		"id": "373d607c-b804-48f9-bbed-31ef363acdd0",
		"oracle_id": "aa1d3608-675b-459b-a21b-7dd66ca13beb",
		"name": "Chitinous Crawler",
		"layout": "normal",
		"type_line": "Creature — Insect Horror",
		"mana_cost": "{2}{B}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Descend",
			"Conjure"
		],
		"oracle_text": "At the beginning of combat on your turn, choose target creature card in your graveyard. Conjure a duplicate of it into your graveyard.\nDescend 8 — Exile a permanent card from your graveyard: You may play it. Activate only as a sorcery and only if there are eight or more permanent cards in your graveyard.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "36921141-85d5-4f74-849f-b018b1a2645e",
		"oracle_id": "a60348fa-b182-4667-9e38-15bdf3511f82",
		"name": "Choking Tethers",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{3}{U}",
		"cmc": 4.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Cycling"
		],
		"oracle_text": "Tap up to four target creatures.\nCycling {1}{U} ({1}{U}, Discard this card: Draw a card.)\nWhen you cycle this card, you may tap target creature."
	},
	{
		"id": "b68896f5-1e13-400a-a327-b6c6f00858b7",
		"oracle_id": "64c7e03d-ba38-4979-8889-9bf0e7b8c66e",
		"name": "Citizen's Crowbar",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Equip"
		],
		"oracle_text": "When this Equipment enters, create a 1/1 green and white Citizen creature token, then attach this Equipment to it.\nEquipped creature gets +1/+1 and has \"{W}, {T}, Sacrifice Citizen's Crowbar: Destroy target artifact or enchantment.\"\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "40be25fe-0b66-4b1e-ade0-8283f633fa8e",
		"oracle_id": "9bb82829-05e8-4cdd-91e4-b837a620bfc8",
		"name": "Claim the Firstborn",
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
		"oracle_text": "Gain control of target creature with mana value 3 or less until end of turn. Untap that creature. It gains haste until end of turn."
	},
	{
		"id": "492d77e5-acc6-41b8-8930-f39d69234919",
		"oracle_id": "993b92f4-4160-4171-9e67-90dc935030fe",
		"name": "Cleansing Wildfire",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "Destroy target land. Its controller may search their library for a basic land card, put it onto the battlefield tapped, then shuffle.\nDraw a card."
	},
	{
		"id": "023dd90c-eb55-4876-94c9-b8058c80e82d",
		"oracle_id": "9b33059c-c862-4452-8609-14a0e2551fb3",
		"name": "Cleaving Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{3}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Sliver creatures you control get +2/+0.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "48e8de7c-3e9a-4569-8968-c4a5fc81acaa",
		"oracle_id": "f0ead7f5-5c82-40fd-8e89-3e3c5d31fbad",
		"name": "Cleric Class",
		"layout": "class",
		"type_line": "Enchantment — Class",
		"mana_cost": "{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "(Gain the next level as a sorcery to add its ability.)\nIf you would gain life, you gain that much life plus 1 instead.\n{3}{W}: Level 2\nWhenever you gain life, put a +1/+1 counter on target creature you control.\n{4}{W}: Level 3\nWhen this Class becomes level 3, return target creature card from your graveyard to the battlefield. You gain life equal to that creature's toughness."
	},
	{
		"id": "6b21b1dc-a0a7-44c6-8412-4a9330fb3de8",
		"oracle_id": "68fb8f21-4403-4829-8826-f2418664197e",
		"name": "Cliffhaven Kitesail",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{1}",
		"cmc": 1.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "When this Equipment enters, attach it to target creature you control.\nEquipped creature has flying.\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "82008a62-5d70-4e7d-8891-34c5b9c2ef59",
		"oracle_id": "f943c005-9b77-411a-b522-1182e22724e1",
		"name": "Cloudshredder Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{R}{W}",
		"cmc": 2.0,
		"colors": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"oracle_text": "Sliver creatures you control have flying and haste.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "1eaf44b4-871c-4b16-8e01-cebeb319fd1d",
		"oracle_id": "a34a71eb-26a4-4e37-8d3c-a0352bea491b",
		"name": "Cloudsteel Kirin",
		"layout": "normal",
		"type_line": "Artifact Creature — Equipment Kirin",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Reconfigure",
			"Flying"
		],
		"oracle_text": "Flying\nEquipped creature has flying and \"You can't lose the game and your opponents can't win the game.\"\nReconfigure {5} ({5}: Attach to target creature you control; or unattach from a creature. Reconfigure only as a sorcery. While attached, this isn't a creature.)",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "545f38df-88c3-4472-afc9-ee5f67542cb8",
		"oracle_id": "adc03c37-33c7-4b92-b9fd-4608e6c372c4",
		"name": "Collar the Culprit",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{3}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Destroy target creature with toughness 4 or greater."
	},
	{
		"id": "53b1bbce-db5b-41a5-ab0a-22c3cd4cfd8e",
		"oracle_id": "4cdf524a-1a99-4143-823b-d3c5c867c580",
		"name": "Colossal Plow",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Crew"
		],
		"produced_mana": [
			"W"
		],
		"oracle_text": "Whenever this Vehicle attacks, add {W}{W}{W} and you gain 3 life. Until end of turn, you don't lose this mana as steps and phases end.\nCrew 6 (Tap any number of creatures you control with total power 6 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "6",
		"toughness": "3"
	},
	{
		"id": "f50acbb6-b295-4aaa-bd75-7a94b704b945",
		"oracle_id": "8ec03b88-8d3a-4a32-8b7c-7da59b0c03d0",
		"name": "Colossus Hammer",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{1}",
		"cmc": 1.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +10/+10 and loses flying.\nEquip {8} ({8}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "11cb3a5b-beee-4f53-a6b5-e9b5603546fa",
		"oracle_id": "020225db-5623-49c2-8cdf-1ec2a05b8b0a",
		"name": "Compulsory Rest",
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
		"oracle_text": "Enchant creature\nEnchanted creature can't attack or block.\nEnchanted creature has \"{2}, Sacrifice this creature: You gain 2 life.\""
	},
	{
		"id": "d6684f9a-c97b-4f1c-887d-6e5824c40916",
		"oracle_id": "e938ee4c-d5df-4d93-bd61-9e518fb1dc30",
		"name": "Conclave Tribunal",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{3}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Convoke"
		],
		"oracle_text": "Convoke (Your creatures can help cast this spell. Each creature you tap while casting this spell pays for {1} or one mana of that creature's color.)\nWhen this enchantment enters, exile target nonland permanent an opponent controls until this enchantment leaves the battlefield."
	},
	{
		"id": "24db0362-fb1a-4ab4-9922-c4db4b0ca6e1",
		"oracle_id": "9aace0d3-89e6-4254-b96f-ee3a878f2f91",
		"name": "Conqueror's Flail",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +1/+1 for each color among permanents you control.\nAs long as this Equipment is attached to a creature, your opponents can't cast spells during your turn.\nEquip {2}"
	},
	{
		"id": "8fcce60c-6baa-4f55-907a-4acc2a597030",
		"oracle_id": "4c9bcba6-87b5-4fb3-97ee-6fe5b739337d",
		"name": "Consider",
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
		"keywords": [
			"Surveil"
		],
		"oracle_text": "Surveil 1. (Look at the top card of your library. You may put it into your graveyard.)\nDraw a card."
	},
	{
		"id": "edd7f08a-3baf-4fb0-921e-b0e7b4a1a545",
		"oracle_id": "43f2d81e-aa01-4fa9-9046-6a27a05dbd2d",
		"name": "Contagion Clasp",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"keywords": [
			"Proliferate"
		],
		"oracle_text": "When this artifact enters, put a -1/-1 counter on target creature.\n{4}, {T}: Proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)"
	},
	{
		"id": "e8125bcb-b110-4705-b77d-0548aaac4c91",
		"oracle_id": "482bd55a-ba73-4722-8643-94fa12818515",
		"name": "Contagion Engine",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{6}",
		"cmc": 6.0,
		"keywords": [
			"Proliferate"
		],
		"oracle_text": "When this artifact enters, put a -1/-1 counter on each creature target player controls.\n{4}, {T}: Proliferate twice. (Choose any number of permanents and/or players, then give each another counter of each kind already there. Then do it again.)"
	},
	{
		"id": "4f514443-0f72-48de-bfa3-682befdbbcb9",
		"oracle_id": "2fc6de19-9d04-422b-90bc-eee2f9f8c84c",
		"name": "Contentious Plan",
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
		"keywords": [
			"Proliferate"
		],
		"oracle_text": "Proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)\nDraw a card."
	},
	{
		"id": "1617ef81-5815-47e1-9532-2af791bbd5b3",
		"oracle_id": "ed73de2b-d7f4-48d9-9be2-aa9d111b7aa7",
		"name": "Contested War Zone",
		"layout": "normal",
		"type_line": "Land",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"C"
		],
		"oracle_text": "Whenever a creature deals combat damage to you, that creature's controller gains control of this land.\n{T}: Add {C}.\n{1}, {T}: Attacking creatures get +1/+0 until end of turn."
	},
	{
		"id": "d5017dbc-07fd-45ea-9629-7c584144e8be",
		"oracle_id": "a7ec13c6-7ade-433a-b5a2-047854eef486",
		"name": "Corsair Captain",
		"layout": "normal",
		"type_line": "Creature — Human Pirate",
		"mana_cost": "{2}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Treasure"
		],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "When this creature enters, create a Treasure token. (It's an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")\nOther Pirates you control get +1/+1.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "83390164-f00b-4be1-9cec-5de088c9debc",
		"oracle_id": "cc187110-1148-4090-bbb8-e205694a39f5",
		"name": "Counterspell",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{U}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Counter target spell."
	},
	{
		"id": "50032873-9afe-4240-bf9f-e37cb452fd84",
		"oracle_id": "273f5483-b67e-4dd6-bba8-c0a047fa34d7",
		"name": "Crackle with Power",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{X}{X}{X}{R}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "Crackle with Power deals five times X damage to each of up to X targets."
	},
	{
		"id": "1fc0f15b-97c4-45ba-8bbf-de54b331b45a",
		"oracle_id": "2e3cc9b6-7849-4385-a487-c8f5364174e7",
		"name": "Cruel Reality",
		"layout": "normal",
		"type_line": "Enchantment — Aura Curse",
		"mana_cost": "{5}{B}{B}",
		"cmc": 7.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant player\nAt the beginning of enchanted player's upkeep, that player sacrifices a creature or planeswalker of their choice. If the player can't, they lose 5 life."
	},
	{
		"id": "3c7b3b25-d4b3-4451-9f5c-6eb369541175",
		"oracle_id": "93596258-bb44-4aa3-833d-9a0ab16b5ec1",
		"name": "Crumb and Get It",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Gift",
			"Food"
		],
		"oracle_text": "Gift a Food (You may promise an opponent a gift as you cast this spell. If you do, they create a Food token before its other effects. It's an artifact with \"{2}, {T}, Sacrifice this token: You gain 3 life.\")\nTarget creature you control gets +2/+2 until end of turn. If the gift was promised, that creature also gains indestructible until end of turn."
	},
	{
		"id": "225d7654-72ff-46e6-8fe4-5bd775f72f17",
		"oracle_id": "c1eb530c-dd36-40ae-8617-6bb6969565e1",
		"name": "Cultivator's Caravan",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"keywords": [
			"Crew"
		],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "{T}: Add one mana of any color.\nCrew 3 (Tap any number of creatures you control with total power 3 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "5",
		"toughness": "5"
	},
	{
		"id": "10cc417f-0ea7-47a8-b7d0-aa8d20168faf",
		"oracle_id": "a89ad91e-2bc2-45f4-b32c-fb2b67a2019e",
		"name": "Curator's Ward",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{2}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant permanent\nEnchanted permanent has hexproof.\nWhen enchanted permanent leaves the battlefield, if it was historic, draw two cards. (Artifacts, legendaries, and Sagas are historic.)"
	},
	{
		"id": "1558852b-c4e7-454b-8d9f-7b64aac38f40",
		"oracle_id": "223fa044-d387-4884-bf4e-75f1b61c6a46",
		"name": "Curiosity",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{U}",
		"cmc": 1.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nWhenever enchanted creature deals damage to an opponent, you may draw a card."
	},
	{
		"id": "3327a287-a6db-49a4-9d25-315f3c93a930",
		"oracle_id": "44eb0caa-ba16-49e4-915c-bd5e1ce770e6",
		"name": "Curse of Leeches // Leeching Lurker",
		"layout": "transform",
		"type_line": "Enchantment — Aura Curse // Creature — Leech Horror",
		"cmc": 3.0,
		"color_identity": [
			"B"
		],
		"keywords": [
			"Lifelink",
			"Transform",
			"Daybound",
			"Enchant",
			"Nightbound"
		],
		"card_faces": [
			{
				"name": "Curse of Leeches",
				"mana_cost": "{2}{B}",
				"type_line": "Enchantment — Aura Curse",
				"oracle_text": "Enchant player\nAs this permanent transforms into Curse of Leeches, attach it to a player.\nAt the beginning of enchanted player's upkeep, they lose 1 life and you gain 1 life.\nDaybound (If a player casts no spells during their own turn, it becomes night next turn.)",
				"colors": [
					"B"
				]
			},
			{
				"name": "Leeching Lurker",
				"mana_cost": "",
				"type_line": "Creature — Leech Horror",
				"oracle_text": "Lifelink\nNightbound (If a player casts at least two spells during their own turn, it becomes day next turn.)",
				"colors": [
					"B"
				],
				"color_indicator": [
					"B"
				],
				"power": "4",
				"toughness": "4"
			}
		]
	},
	{
		"id": "19bbbc98-0806-4226-8fd1-16b812334cee",
		"oracle_id": "6aa96a6e-9a88-4662-aa26-b4c16c0ef650",
		"name": "Daredevil Dragster",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"keywords": [
			"Crew"
		],
		"oracle_text": "At end of combat, if this Vehicle attacked or blocked this combat, put a velocity counter on it. Then if it has two or more velocity counters on it, sacrifice it and draw two cards.\nCrew 2 (Tap any number of creatures you control with total power 2 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "055d3a93-6c9a-4c03-a2f4-17a41fa8f0b1",
		"oracle_id": "53f7c868-b03e-4fc2-8dcf-a75bbfa3272b",
		"name": "Dark Ritual",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{B}",
		"cmc": 1.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"produced_mana": [
			"B"
		],
		"oracle_text": "Add {B}{B}{B}."
	},
	{
		"id": "28aff771-bcdb-428b-882c-9f2376ed337b",
		"oracle_id": "70973a2d-66e6-4662-ab10-99678775dda1",
		"name": "Dauntless Bodyguard",
		"layout": "normal",
		"type_line": "Creature — Human Knight",
		"mana_cost": "{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [],
		"oracle_text": "As this creature enters, choose another creature you control.\nSacrifice this creature: The chosen creature gains indestructible until end of turn.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "336d3fb6-7bd3-42eb-b3a8-f80908cab810",
		"oracle_id": "de6d0248-79f6-48df-bdca-8ce207b2ec08",
		"name": "Dawntreader Elk",
		"layout": "normal",
		"type_line": "Creature — Elk",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "{G}, Sacrifice this creature: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "3b3307b6-e597-4f2c-8ad8-f8602e0ac461",
		"oracle_id": "d057289d-5e28-43d5-8ff3-4a1bc723477d",
		"name": "Day of Judgment",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{2}{W}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Destroy all creatures."
	},
	{
		"id": "f5b2c21a-419d-4896-82e3-1b5cb32b158e",
		"oracle_id": "4354eb0a-28c5-4f3f-8e78-fd7eec230c7b",
		"name": "Dead Revels",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{3}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Spectacle"
		],
		"oracle_text": "Spectacle {1}{B} (You may cast this spell for its spectacle cost rather than its mana cost if an opponent lost life this turn.)\nReturn up to two target creature cards from your graveyard to your hand."
	},
	{
		"id": "bbe74b50-a2a9-4ace-95ed-4ad5d12e3f2e",
		"oracle_id": "ce873790-de4d-4ba3-8023-c44306ba3ff8",
		"name": "Deathbloom Thallid",
		"layout": "normal",
		"type_line": "Creature — Fungus",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "When this creature dies, create a 1/1 green Saproling creature token.",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "9ccabbd8-a776-46e8-9e0e-6f917c123037",
		"oracle_id": "c92d6f26-5856-42dc-9ee5-21292d78a1fb",
		"name": "Deathbonnet Sprout // Deathbonnet Hulk",
		"layout": "transform",
		"type_line": "Creature — Fungus // Creature — Fungus Horror",
		"cmc": 1.0,
		"color_identity": [
			"G"
		],
		"keywords": [
			"Transform",
			"Mill"
		],
		"card_faces": [
			{
				"name": "Deathbonnet Sprout",
				"mana_cost": "{G}",
				"type_line": "Creature — Fungus",
				"oracle_text": "At the beginning of your upkeep, mill a card. Then if there are three or more creature cards in your graveyard, transform this creature. (To mill a card, put the top card of your library into your graveyard.)",
				"colors": [
					"G"
				],
				"power": "1",
				"toughness": "1"
			},
			{
				"name": "Deathbonnet Hulk",
				"mana_cost": "",
				"type_line": "Creature — Fungus Horror",
				"oracle_text": "At the beginning of your upkeep, you may exile a card from a graveyard. If a creature card was exiled this way, put a +1/+1 counter on this creature.",
				"colors": [
					"G"
				],
				"color_indicator": [
					"G"
				],
				"power": "3",
				"toughness": "3"
			}
		]
	},
	{
		"id": "6040e27f-ed10-410c-8ae5-cfcba35c0d4c",
		"oracle_id": "f4c57454-d36f-4f38-b7ac-76477a516c3e",
		"name": "Decorum Dissertation",
		"layout": "normal",
		"type_line": "Sorcery — Lesson",
		"mana_cost": "{3}{B}{B}",
		"cmc": 5.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Paradigm"
		],
		"oracle_text": "Target player draws two cards and loses 2 life.\nParadigm (Then exile this spell. After you first resolve a spell with this name, you may cast a copy of it from exile without paying its mana cost at the beginning of each of your first main phases.)"
	},
	{
		"id": "a6813cd2-7151-459a-a2f1-52808584de53",
		"oracle_id": "eeae4161-9f35-45df-8b3c-c55e37f49cd1",
		"name": "Deduce",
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
		"keywords": [
			"Investigate"
		],
		"oracle_text": "Draw a card. Investigate. (Create a Clue token. It's an artifact with \"{2}, Sacrifice this token: Draw a card.\")"
	},
	{
		"id": "9473c9bc-458e-4879-8abb-9b43be85e4be",
		"oracle_id": "f8c2d9c5-6fe6-4698-9972-83cdd625d94b",
		"name": "Defiant Strike",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [],
		"oracle_text": "Target creature gets +1/+0 until end of turn.\nDraw a card."
	},
	{
		"id": "2c27d94e-7dc8-45b4-aac6-b30a677b8ad5",
		"oracle_id": "3ad002de-8be3-48d2-a0e0-865538144789",
		"name": "Defiler of Flesh",
		"layout": "normal",
		"type_line": "Creature — Phyrexian Horror",
		"mana_cost": "{2}{B}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Menace"
		],
		"oracle_text": "Menace\nAs an additional cost to cast black permanent spells, you may pay 2 life. Those spells cost {B} less to cast if you paid life this way. This effect reduces only the amount of black mana you pay.\nWhenever you cast a black permanent spell, target creature you control gets +1/+1 and gains menace until end of turn.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "35f32486-8292-4372-a898-a38c92262a5d",
		"oracle_id": "c8f1e3bd-bbf0-4750-b054-03553fc61850",
		"name": "Demanding Dragon",
		"layout": "normal",
		"type_line": "Creature — Dragon",
		"mana_cost": "{3}{R}{R}",
		"cmc": 5.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhen this creature enters, it deals 5 damage to target opponent unless that player sacrifices a creature of their choice.",
		"power": "5",
		"toughness": "5"
	},
	{
		"id": "e9af13a0-a9c1-454c-992d-ce79ff161187",
		"oracle_id": "282e5e5f-365a-4e11-aeac-ead71d1cf68a",
		"name": "Demolition Stomper",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{6}",
		"cmc": 6.0,
		"keywords": [
			"Crew"
		],
		"oracle_text": "This Vehicle can't be blocked by creatures with power 2 or less.\nCrew 5 (Tap any number of creatures you control with total power 5 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "10",
		"toughness": "7"
	},
	{
		"id": "b69d1f27-ade0-4789-9c49-ede929a9062f",
		"oracle_id": "ae18580a-1753-4dc8-b437-8a779b1a6e4d",
		"name": "Demonic Bargain",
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
		"keywords": [],
		"oracle_text": "Exile the top thirteen cards of your library, then search your library for a card. Put that card into your hand, then shuffle."
	},
	{
		"id": "9ab384fe-1935-4e6e-a3a2-aed932ed6643",
		"oracle_id": "82004860-e589-4e38-8d61-8c0210e4ea39",
		"name": "Demonic Tutor",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Search your library for a card, put that card into your hand, then shuffle."
	},
	{
		"id": "463d8132-fe98-4b71-b6a8-0feb4d40a391",
		"oracle_id": "9f12bf9a-6e1a-4377-b4af-e8cabd3ee58a",
		"name": "Deserted Temple",
		"layout": "normal",
		"type_line": "Land",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}.\n{1}, {T}: Untap target land."
	},
	{
		"id": "2c09f45f-54a5-47b5-afd7-9ac7c05438e7",
		"oracle_id": "bd16434d-55ea-4c5a-a9ef-752971a4af16",
		"name": "Despark",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{W}{B}",
		"cmc": 2.0,
		"colors": [
			"B",
			"W"
		],
		"color_identity": [
			"B",
			"W"
		],
		"oracle_text": "Exile target permanent with mana value 4 or greater."
	},
	{
		"id": "d46473a7-69f5-492b-845d-c8862a1fec85",
		"oracle_id": "ee9f0b29-8a54-4cb8-8e2c-7bd67c2184ba",
		"name": "Devil's Play",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{X}{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Flashback"
		],
		"oracle_text": "Devil's Play deals X damage to any target.\nFlashback {X}{R}{R}{R} (You may cast this card from your graveyard for its flashback cost. Then exile it.)"
	},
	{
		"id": "3c39b0ce-db4c-472c-b68e-07e6ba3a4588",
		"oracle_id": "9a440122-a015-4af2-b270-37f019884458",
		"name": "Diamond Mare",
		"layout": "normal",
		"type_line": "Artifact Creature — Horse",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"oracle_text": "As this creature enters, choose a color.\nWhenever you cast a spell of the chosen color, you gain 1 life.",
		"power": "1",
		"toughness": "3"
	},
	{
		"id": "f5994259-8d16-4f12-b528-1821005f79af",
		"oracle_id": "458ca9f4-4622-48e1-9ca1-6a8117188973",
		"name": "Diffusion Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Whenever a Sliver creature you control becomes the target of a spell or ability an opponent controls, counter that spell or ability unless its controller pays {2}.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "7f6ef60c-19c4-4981-8997-2d6af96ea21c",
		"oracle_id": "d8ef2c24-1620-42a4-a2ba-884623e089a4",
		"name": "Diminished Returner",
		"layout": "normal",
		"type_line": "Creature — Phyrexian Skeleton",
		"mana_cost": "{1}{B}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Diminished Returner enters tapped.\n{B}{B}: Diminished Returner perpetually gets -1/-1, then return it to the battlefield. Activate only if Diminished Returner is in your graveyard and its toughness is 2 or greater.",
		"power": "4",
		"toughness": "3"
	},
	{
		"id": "0862060d-3198-4eeb-af8c-efeb27f42a99",
		"oracle_id": "7d881c57-0bd9-4c57-aa4a-b10808b86143",
		"name": "Dimir Signet",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"color_identity": [
			"B",
			"U"
		],
		"produced_mana": [
			"B",
			"U"
		],
		"oracle_text": "{1}, {T}: Add {U}{B}."
	},
	{
		"id": "bf3919bb-f44a-44fb-a0cb-46f207ed7b5a",
		"oracle_id": "d558b465-75c6-450e-b1f2-5843ad67de71",
		"name": "Dire Wolf Prowler",
		"layout": "normal",
		"type_line": "Creature — Wolf",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "{1}{G}: This creature gets +2/+2 and gains haste until end of turn. Activate only once each turn.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "3a057032-6ece-4aa7-8e99-df2a07359b2b",
		"oracle_id": "11e02134-7b1a-46a4-a89e-7539dd1efada",
		"name": "Disdainful Stroke",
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
		"oracle_text": "Counter target spell with mana value 4 or greater."
	},
	{
		"id": "72adc822-38d5-4a46-ad47-090fa8ea40c7",
		"oracle_id": "ec74ae5d-1284-443c-9842-18954f8cf5a8",
		"name": "Disruptive Stormbrood // Petty Revenge",
		"layout": "adventure",
		"type_line": "Creature — Dragon // Sorcery — Omen",
		"mana_cost": "{4}{G} // {1}{B}",
		"cmc": 5.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"B",
			"G"
		],
		"keywords": [
			"Flying"
		],
		"power": "3",
		"toughness": "3",
		"card_faces": [
			{
				"name": "Disruptive Stormbrood",
				"type_line": "Creature — Dragon",
				"mana_cost": "{4}{G}",
				"oracle_text": "Flying\nWhen this creature enters, destroy up to one target artifact or enchantment.",
				"power": "3",
				"toughness": "3"
			},
			{
				"name": "Petty Revenge",
				"type_line": "Sorcery — Omen",
				"mana_cost": "{1}{B}",
				"oracle_text": "Destroy target creature with power 3 or less. (Then shuffle this card into its owner's library.)"
			}
		]
	},
	{
		"id": "aff6a7f9-9258-4247-9d17-09c9c2cf0c2e",
		"oracle_id": "5917216f-5b42-41fa-8976-401bdbeb782e",
		"name": "Divine Visitation",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{3}{W}{W}",
		"cmc": 5.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "If one or more creature tokens would be created under your control, that many 4/4 white Angel creature tokens with flying and vigilance are created instead."
	},
	{
		"id": "5dcd0c4e-4047-47a2-8969-c62616d457c2",
		"oracle_id": "59e7f2ae-4535-4191-98be-3e65b6b2befa",
		"name": "Doom Blade",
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
		"oracle_text": "Destroy target nonblack creature."
	},
	{
		"id": "5456b036-231e-4a64-b060-0709f5254664",
		"oracle_id": "4cd4c6da-a84e-4cba-893b-799a7cb5c411",
		"name": "Dragonwing Glider",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{3}{R}{R}",
		"cmc": 5.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"For Mirrodin!",
			"Equip"
		],
		"oracle_text": "For Mirrodin! (When this Equipment enters, create a 2/2 red Rebel creature token, then attach this to it.)\nEquipped creature gets +2/+2 and has flying and haste.\nEquip {3}{R}{R}"
	},
	{
		"id": "cf8c12ff-036e-4eeb-95fb-7564ae728936",
		"oracle_id": "d1678eed-a335-454c-9fa1-749317500a36",
		"name": "Dregscape Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Unearth"
		],
		"oracle_text": "Each Sliver creature card in your graveyard has unearth {2}.\nUnearth {2} ({2}: Return this card from your graveyard to the battlefield. It gains haste. Exile it at the beginning of the next end step or if it would leave the battlefield. Unearth only as a sorcery.)",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "bbc06a88-1eb6-4edb-8f03-d8274560cc41",
		"oracle_id": "1db76752-31ed-4a16-986a-d0852ba7d812",
		"name": "Drider",
		"layout": "normal",
		"type_line": "Creature — Elf Spider",
		"mana_cost": "{4}{B}",
		"cmc": 5.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Reach"
		],
		"oracle_text": "Reach\nWhenever this creature deals combat damage to a player, create a 2/1 black Spider creature token with reach and menace.",
		"power": "4",
		"toughness": "3"
	},
	{
		"id": "73f8710c-9c5e-4d11-b45f-0728c54bd631",
		"oracle_id": "0dbd6e47-a8b4-4268-ba44-8924cd4963a6",
		"name": "Drill Bit",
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
		"keywords": [
			"Spectacle"
		],
		"oracle_text": "Spectacle {B} (You may cast this spell for its spectacle cost rather than its mana cost if an opponent lost life this turn.)\nTarget player reveals their hand. You choose a nonland card from it. That player discards that card."
	},
	{
		"id": "ea11f546-4f7c-4649-9e6e-65d0a3ef3912",
		"oracle_id": "8eb7c0a5-6190-40de-b473-2d1daa3bbe28",
		"name": "Dualcaster Mage",
		"layout": "normal",
		"type_line": "Creature — Human Wizard",
		"mana_cost": "{1}{R}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Flash"
		],
		"oracle_text": "Flash\nWhen this creature enters, copy target instant or sorcery spell. You may choose new targets for the copy.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "888ad98c-179d-425c-abd3-5a5acb545bbb",
		"oracle_id": "81713b4d-85df-4b2c-9673-4f5162590149",
		"name": "Duelcraft Trainer",
		"layout": "normal",
		"type_line": "Creature — Human Soldier",
		"mana_cost": "{3}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"First strike",
			"Coven"
		],
		"oracle_text": "First strike\nCoven — At the beginning of combat on your turn, if you control three or more creatures with different powers, target creature you control gains double strike until end of turn.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "c304118a-c83b-490a-b0e2-721734a996ee",
		"oracle_id": "7ceec1fd-4af5-40d4-9d17-424e21889d64",
		"name": "Dueling Rapier",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Equip",
			"Flash"
		],
		"oracle_text": "Flash\nWhen this Equipment enters, attach it to target creature you control.\nEquipped creature gets +2/+0.\nEquip {4} ({4}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "166411ca-cbfb-4636-a422-27b53c1faa76",
		"oracle_id": "5cdc4654-b8c5-4599-a1d2-9e9d5f6509cb",
		"name": "Duelist's Heritage",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Whenever one or more creatures attack, you may have target attacking creature gain double strike until end of turn."
	},
	{
		"id": "249f7f17-1fd6-417f-9500-1835af61bdac",
		"oracle_id": "33d405ea-7a9a-4970-b70f-9c05d90dd6f0",
		"name": "Duress",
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
		"keywords": [],
		"oracle_text": "Target opponent reveals their hand. You choose a noncreature, nonland card from it. That player discards that card."
	},
	{
		"id": "0c0b83b9-f6fd-4236-b96f-54c46b76be26",
		"oracle_id": "d3df7128-31dd-4d71-90be-87e2e9ff51b4",
		"name": "Dust Bowl",
		"layout": "normal",
		"type_line": "Land",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}.\n{3}, {T}, Sacrifice a land: Destroy target nonbasic land."
	},
	{
		"id": "1aea79de-164e-4ea7-9e6a-aac2974a5efe",
		"oracle_id": "b6f8cc3b-b8f1-4b1a-8768-eddcb0631d80",
		"name": "Eater of Virtue",
		"layout": "normal",
		"type_line": "Legendary Artifact — Equipment",
		"mana_cost": "{1}",
		"cmc": 1.0,
		"keywords": [
			"Equip"
		],
		"oracle_text": "Whenever equipped creature dies, exile it.\nEquipped creature gets +2/+0.\nAs long as a card exiled with Eater of Virtue has flying, equipped creature has flying. The same is true for first strike, double strike, deathtouch, haste, hexproof, indestructible, lifelink, menace, protection, reach, trample, and vigilance.\nEquip {1}"
	},
	{
		"id": "5d7086a7-dc42-468a-a2cf-a6f89030f947",
		"oracle_id": "d88c3554-18db-4e5e-a979-2402990a0311",
		"name": "Echocasting Symposium",
		"layout": "normal",
		"type_line": "Sorcery — Lesson",
		"mana_cost": "{4}{U}{U}",
		"cmc": 6.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Paradigm"
		],
		"oracle_text": "Target player creates a token that's a copy of target creature you control.\nParadigm (Then exile this spell. After you first resolve a spell with this name, you may cast a copy of it from exile without paying its mana cost at the beginning of each of your first main phases.)"
	},
	{
		"id": "3b0a9cc0-bb6d-47f7-b0d5-3956c46a1b3a",
		"oracle_id": "8e0f4e22-0677-4246-a4c5-6fcc74cb54a3",
		"name": "Eiganjo Exemplar",
		"layout": "normal",
		"type_line": "Enchantment Creature — Human Samurai",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Whenever a Samurai or Warrior you control attacks alone, it gets +1/+1 until end of turn.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "05c409b9-4160-44ba-9434-95766e77c6da",
		"oracle_id": "fe2fe9f2-908b-49a9-9648-b01e0417a364",
		"name": "Eiganjo Uprising",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{X}{R}{W}",
		"cmc": 2.0,
		"colors": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"oracle_text": "Create X 2/2 white Samurai creature tokens with vigilance. They gain menace and haste until end of turn.\nEach opponent creates X minus one 2/2 white Samurai creature tokens with vigilance."
	},
	{
		"id": "85e29bdc-938e-4132-813e-70c5e922efaf",
		"oracle_id": "4a59d86e-405d-4c70-b2a5-c64f5cecfd9e",
		"name": "Electrodominance",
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
		"keywords": [],
		"oracle_text": "Electrodominance deals X damage to any target. You may cast a spell with mana value X or less from your hand without paying its mana cost."
	},
	{
		"id": "2d5927be-dd6b-4ebb-a7f9-affd66d78b3a",
		"oracle_id": "3834d3b0-9b66-465a-a8dc-22875a819fd9",
		"name": "Emancipation Angel",
		"layout": "normal",
		"type_line": "Creature — Angel",
		"mana_cost": "{1}{W}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhen this creature enters, return a permanent you control to its owner's hand.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "159d476e-2f20-4f9b-adfd-9c541dc3e199",
		"oracle_id": "7d313958-49ca-4592-97c7-20f12c8468a8",
		"name": "Ember Hauler",
		"layout": "normal",
		"type_line": "Creature — Goblin",
		"mana_cost": "{R}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "{1}, Sacrifice this creature: It deals 2 damage to any target.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "32bee083-859e-407c-99ad-3fb74b1d4233",
		"oracle_id": "4d6120d6-fcce-40bc-9fc6-e1f5beb6c728",
		"name": "Embercleave",
		"layout": "normal",
		"type_line": "Legendary Artifact — Equipment",
		"mana_cost": "{4}{R}{R}",
		"cmc": 6.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Equip",
			"Flash"
		],
		"oracle_text": "Flash\nThis spell costs {1} less to cast for each attacking creature you control.\nWhen Embercleave enters, attach it to target creature you control.\nEquipped creature gets +1/+1 and has double strike and trample.\nEquip {3}"
	},
	{
		"id": "ab95f6e7-b806-47fe-a071-6c38b3176d94",
		"oracle_id": "7536eb66-959d-4dca-9b75-895572ef733c",
		"name": "Emergence Zone",
		"layout": "normal",
		"type_line": "Land",
		"mana_cost": "",
		"cmc": 0.0,
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}.\n{1}, {T}, Sacrifice this land: You may cast spells this turn as though they had flash."
	},
	{
		"id": "e9116aa0-1993-4f4a-9a1d-0561d0fbcba9",
		"oracle_id": "3a59c882-8bb8-49ba-862f-125020dd5bec",
		"name": "Empty the Warrens",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{3}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Storm"
		],
		"oracle_text": "Create two 1/1 red Goblin creature tokens.\nStorm (When you cast this spell, copy it for each spell cast before it this turn.)"
	},
	{
		"id": "97a12555-b587-4028-ae23-8085052f0aeb",
		"oracle_id": "93d1e21b-7326-4aad-9f6e-e0e391845a18",
		"name": "Enduring Angel // Angelic Enforcer",
		"layout": "transform",
		"type_line": "Creature — Angel // Creature — Angel",
		"cmc": 5.0,
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying",
			"Transform",
			"Double strike",
			"Double"
		],
		"card_faces": [
			{
				"name": "Enduring Angel",
				"type_line": "Creature — Angel",
				"mana_cost": "{2}{W}{W}{W}",
				"oracle_text": "Flying, double strike\nYou have hexproof.\nIf your life total would be reduced to 0 or less, instead transform this creature and your life total becomes 3. Then if this creature didn't transform this way, you lose the game.",
				"power": "3",
				"toughness": "3",
				"colors": [
					"W"
				]
			},
			{
				"name": "Angelic Enforcer",
				"type_line": "Creature — Angel",
				"oracle_text": "Flying\nYou have hexproof.\nAngelic Enforcer's power and toughness are each equal to your life total.\nWhenever this creature attacks, double your life total.",
				"power": "*",
				"toughness": "*",
				"colors": [
					"W"
				],
				"color_indicator": [
					"W"
				]
			}
		]
	},
	{
		"id": "6ed0f6a5-ed40-44fc-a5e1-3f8bb968d1d9",
		"oracle_id": "f9726123-f87b-41bb-9b6f-6d2fbcf0eae2",
		"name": "Enduring Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Outlast"
		],
		"oracle_text": "Outlast {2} ({2}, {T}: Put a +1/+1 counter on this creature. Outlast only as a sorcery.)\nOther Sliver creatures you control have outlast {2}.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "bcab8f40-aa49-47c0-a065-2e09286adfef",
		"oracle_id": "e1f3f377-c7b1-474c-aed6-78b061d138c1",
		"name": "Enraged Ceratok",
		"layout": "normal",
		"type_line": "Creature — Rhino",
		"mana_cost": "{2}{G}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "This creature can't be blocked by creatures with power 2 or less.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "06004227-b532-4e22-84f9-2511a6718af3",
		"oracle_id": "e820296a-81b0-401f-959c-7aed8abefce1",
		"name": "Entomber Exarch",
		"layout": "normal",
		"type_line": "Creature — Phyrexian Cleric",
		"mana_cost": "{2}{B}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "When this creature enters, choose one —\n• Return target creature card from your graveyard to your hand.\n• Target opponent reveals their hand. You choose a noncreature card from it. That player discards that card.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "3e97c609-3932-4428-96d4-1c97e61f0abb",
		"oracle_id": "7514e401-7aa1-405d-9f7a-312b4e630cc2",
		"name": "Etali, Primal Conqueror // Etali, Primal Sickness",
		"layout": "transform",
		"type_line": "Legendary Creature — Elder Dinosaur // Legendary Creature — Phyrexian Elder Dinosaur",
		"cmc": 7.0,
		"color_identity": [
			"G",
			"R"
		],
		"keywords": [
			"Indestructible",
			"Transform",
			"Trample"
		],
		"card_faces": [
			{
				"name": "Etali, Primal Conqueror",
				"type_line": "Legendary Creature — Elder Dinosaur",
				"mana_cost": "{5}{R}{R}",
				"oracle_text": "Trample\nWhen Etali enters, each player exiles cards from the top of their library until they exile a nonland card. You may cast any number of spells from among the nonland cards exiled this way without paying their mana costs.\n{9}{G/P}: Transform Etali. Activate only as a sorcery.",
				"power": "7",
				"toughness": "7",
				"colors": [
					"R"
				]
			},
			{
				"name": "Etali, Primal Sickness",
				"type_line": "Legendary Creature — Phyrexian Elder Dinosaur",
				"oracle_text": "Trample, indestructible\nWhenever Etali deals combat damage to a player, they get that many poison counters. (A player with ten or more poison counters loses the game.)",
				"power": "11",
				"toughness": "11",
				"colors": [
					"G",
					"R"
				],
				"color_indicator": [
					"G",
					"R"
				]
			}
		]
	},
	{
		"id": "fd0e8a82-0201-483e-a976-5f29764b35a4",
		"oracle_id": "dbba75f5-2404-4bd5-982b-f6c4effa5316",
		"name": "Ethereal Armor",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nEnchanted creature gets +1/+1 for each enchantment you control and has first strike."
	},
	{
		"id": "064255cc-445f-4794-aa64-3aee34e11181",
		"oracle_id": "83161d59-2520-4741-9328-e2a4a8b5d5bc",
		"name": "Evendo, Waking Haven",
		"layout": "normal",
		"type_line": "Land — Planet",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Station"
		],
		"produced_mana": [
			"G"
		],
		"oracle_text": "This land enters tapped.\n{T}: Add {G}.\nStation (Tap another creature you control: Put charge counters equal to its power on this Planet. Station only as a sorcery.)\n12+ | {G}, {T}: Add {G} for each creature you control."
	},
	{
		"id": "a4e6a08b-e0d6-4d41-b143-e09ac53b6249",
		"oracle_id": "86be501c-6f05-4ce0-adb0-7adb135bfb93",
		"name": "Ever After",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{4}{B}{B}",
		"cmc": 6.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "Return up to two target creature cards from your graveyard to the battlefield. Each of those creatures is a black Zombie in addition to its other colors and types. Put Ever After on the bottom of its owner's library."
	},
	{
		"id": "1d58d08d-cd62-416d-8d8e-7d9c56d5c4da",
		"oracle_id": "b45fdeab-00cc-4422-af9f-66f30a880a7c",
		"name": "Evolution Sage",
		"layout": "normal",
		"type_line": "Creature — Elf Druid",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Proliferate",
			"Landfall"
		],
		"oracle_text": "Landfall — Whenever a land you control enters, proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "c5642b9d-0daa-4e6b-ad48-f88dd37d6574",
		"oracle_id": "6bc5dfbb-98ec-4ff1-8ba2-e2594c53e6d9",
		"name": "Expanded Anatomy",
		"layout": "normal",
		"type_line": "Sorcery — Lesson",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"oracle_text": "Put two +1/+1 counters on target creature. It gains vigilance until end of turn."
	},
	{
		"id": "be517a58-b7ee-4213-98a5-8c19e1b2def6",
		"oracle_id": "58776b25-794e-4a87-bc71-a77c025b9b03",
		"name": "Expel",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Exile target tapped creature."
	},
	{
		"id": "0a96cd29-b1d4-45e0-9473-d36536f80bdb",
		"oracle_id": "30d79f61-f9d9-441a-b600-83721af8553b",
		"name": "Explosive Singularity",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{8}{R}{R}",
		"cmc": 10.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "As an additional cost to cast this spell, you may tap any number of untapped creatures you control. This spell costs {1} less to cast for each creature tapped this way.\nExplosive Singularity deals 10 damage to any target."
	},
	{
		"id": "08a02f87-73b3-4b02-8eb0-119704a84844",
		"oracle_id": "40f5f8b9-5c2c-41d4-8b83-55a2e51ced64",
		"name": "Exuberant Wolfbear",
		"layout": "normal",
		"type_line": "Creature — Wolf Bear",
		"mana_cost": "{3}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "Whenever this creature attacks, you may have the base power and toughness of target Human you control become equal to this creature's power and toughness until end of turn.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "207b7c60-ecf0-4661-8022-1e1714237e9f",
		"oracle_id": "90b5ed05-7a67-4bd3-a8c4-2a4565d084fc",
		"name": "Face of Divinity",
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
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nEnchanted creature gets +2/+2.\nAs long as another Aura is attached to enchanted creature, it has first strike and lifelink."
	},
	{
		"id": "0c3bee8f-f5be-4404-a696-c902637799c3",
		"oracle_id": "903d114b-1899-4e67-bee3-af0673850388",
		"name": "Faebloom Trick",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{2}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [],
		"oracle_text": "Create two 1/1 blue Faerie creature tokens with flying. When you do, tap target creature an opponent controls."
	},
	{
		"id": "6bdcaf24-4352-47cf-a043-899be47ab1bb",
		"oracle_id": "450a9b73-9024-4103-b9f9-216a2f395cff",
		"name": "Faerie Fencing",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{X}{B}",
		"cmc": 1.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "Target creature gets -X/-X until end of turn. That creature gets an additional -3/-3 until end of turn if you controlled a Faerie as you cast this spell."
	},
	{
		"id": "bc9a7599-3c7d-4b83-bff3-e3d1f20f1b0f",
		"oracle_id": "a984db23-40ea-428d-829f-e944267280f8",
		"name": "Faerie Mastermind",
		"layout": "normal",
		"type_line": "Creature — Faerie Rogue",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Flying",
			"Flash"
		],
		"oracle_text": "Flash\nFlying\nWhenever an opponent draws their second card each turn, you draw a card.\n{3}{U}: Each player draws a card.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "737a4c9c-babf-4484-a85c-f892c4a20f69",
		"oracle_id": "388b7b0f-b26d-4de9-bfa6-8c3cbcc2e284",
		"name": "Fairgrounds Warden",
		"layout": "normal",
		"type_line": "Creature — Dwarf Soldier",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "When this creature enters, exile target creature an opponent controls until this creature leaves the battlefield.",
		"power": "1",
		"toughness": "3"
	},
	{
		"id": "4c943591-3674-444d-bec1-1d7b0dde6077",
		"oracle_id": "2b2d76f5-4c9b-49dc-b202-68095e2d9b29",
		"name": "Faith's Fetters",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{3}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant permanent\nWhen this Aura enters, you gain 4 life.\nEnchanted permanent can't attack or block, and its activated abilities can't be activated unless they're mana abilities."
	},
	{
		"id": "fb4733e6-6fe2-4460-ac9f-82feb583d790",
		"oracle_id": "e2106eba-15f5-42b5-b797-6582ae94f3de",
		"name": "Falconer Adept",
		"layout": "normal",
		"type_line": "Creature — Human Soldier",
		"mana_cost": "{3}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [],
		"oracle_text": "Whenever this creature attacks, create a 1/1 white Bird creature token with flying that's tapped and attacking.",
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "1a29a1a5-f006-4d6c-af0c-d7b20a84f455",
		"oracle_id": "d36e11f1-6ab3-4273-8114-a8fbbe21c1c3",
		"name": "Fanatical Firebrand",
		"layout": "normal",
		"type_line": "Creature — Goblin Pirate",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Haste"
		],
		"oracle_text": "Haste (This creature can attack and {T} as soon as it comes under your control.)\n{T}, Sacrifice this creature: It deals 1 damage to any target.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "9fb41503-8632-4bf1-9bfe-6d9b9993c337",
		"oracle_id": "c61b05b8-00f1-4371-9856-c65852b4ca02",
		"name": "Feather of Flight",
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
			"Enchant",
			"Flash"
		],
		"oracle_text": "Flash\nEnchant creature\nWhen this Aura enters, draw a card.\nEnchanted creature gets +1/+0 and has flying."
	},
	{
		"id": "eee53763-7344-4627-93c3-b4a5b26b1f16",
		"oracle_id": "a1112750-8d38-49e0-ab1c-77110b2bbc4d",
		"name": "Ferocious Pup",
		"layout": "normal",
		"type_line": "Creature — Wolf",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "When this creature enters, create a 2/2 green Wolf creature token.",
		"power": "0",
		"toughness": "1"
	},
	{
		"id": "d8d050c1-ae0c-46c1-8aa7-7cde4606105b",
		"oracle_id": "e6ddea98-b23f-44de-a63d-5d5dfad60e71",
		"name": "Festival Crasher",
		"layout": "normal",
		"type_line": "Creature — Devil",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Whenever you cast an instant or sorcery spell, this creature gets +2/+0 until end of turn.",
		"power": "1",
		"toughness": "3"
	},
	{
		"id": "8d9d6a9d-18a3-4cc8-8276-29fb826ed1fa",
		"oracle_id": "f825c98f-a327-440b-8c0d-ebe02e23bfb7",
		"name": "Field of Ruin",
		"layout": "normal",
		"type_line": "Land",
		"mana_cost": "",
		"cmc": 0.0,
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}.\n{2}, {T}, Sacrifice this land: Destroy target nonbasic land an opponent controls. Each player searches their library for a basic land card, puts it onto the battlefield, then shuffles."
	},
	{
		"id": "1d241b67-c094-429a-8f78-a13ebec6bd5d",
		"oracle_id": "66aa6905-86f9-4800-988d-ffebafd4a9dc",
		"name": "Fifty Feet of Rope",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{1}",
		"cmc": 1.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Venture into the dungeon"
		],
		"oracle_text": "Climb Over — {T}: Target Wall can't block this turn.\nTie Up — {3}, {T}: Target creature doesn't untap during its controller's next untap step.\nRappel Down — {4}, {T}: Venture into the dungeon. Activate only as a sorcery. (Enter the first room or advance to the next room.)"
	},
	{
		"id": "875df3ef-fab4-455f-bfdb-8f6361b27bf6",
		"oracle_id": "b544f690-e4bf-4a5b-984d-9256518fd574",
		"name": "Filigree Familiar",
		"layout": "normal",
		"type_line": "Artifact Creature — Fox",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"oracle_text": "When this creature enters, you gain 2 life.\nWhen this creature dies, draw a card.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "484fbce6-71bd-40eb-a71b-86958a094708",
		"oracle_id": "a02e1ca7-23c5-41e3-a744-72fc9e9dd8ba",
		"name": "Fireshrieker",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature has double strike. (It deals both first-strike and regular combat damage.)\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "edefa124-d1ad-42ae-b173-4802a09e0aec",
		"oracle_id": "ab711f51-71a8-4607-9e9b-aba2cb5d72b7",
		"name": "First Little Pig",
		"layout": "normal",
		"type_line": "Creature — Boar",
		"mana_cost": "{1}{G/W}",
		"cmc": 2.0,
		"colors": [
			"G",
			"W"
		],
		"color_identity": [
			"G",
			"W"
		],
		"keywords": [],
		"oracle_text": "{1}{G/W}: Exile target artifact or enchantment. Activate only once.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "7f5c4368-4f2e-4f5f-8944-8b0d49ab3e38",
		"oracle_id": "f664596a-9ad1-4db3-95b0-457698ad2f66",
		"name": "First Sliver's Chosen",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{4}{W}",
		"cmc": 5.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Sliver creatures you control have exalted. (Whenever a creature you control attacks alone, it gets +1/+1 until end of turn for each instance of exalted among permanents you control.)",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "c95ab836-3277-4223-9aaa-ef2c77256b65",
		"oracle_id": "2c1d3e9e-213e-492a-ad5a-91139d70bc0f",
		"name": "Fishing Pole",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{1}",
		"cmc": 1.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature has \"{1}, {T}, Tap Fishing Pole: Put a bait counter on Fishing Pole.\"\nWhenever equipped creature becomes untapped, remove a bait counter from this Equipment. If you do, create a 1/1 blue Fish creature token.\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "fd334816-f058-4296-b1c3-924f22e91820",
		"oracle_id": "52d349e7-4bd2-468a-ab26-df8cd262f6f6",
		"name": "Fleet Swallower",
		"layout": "normal",
		"type_line": "Creature — Fish",
		"mana_cost": "{5}{U}{U}",
		"cmc": 7.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Mill"
		],
		"oracle_text": "Whenever this creature attacks, target player mills half their library, rounded up.",
		"power": "6",
		"toughness": "6"
	},
	{
		"id": "7ecc95a7-51c8-45a1-bebf-9dfa053f7403",
		"oracle_id": "9148f2cb-5594-463c-a21b-a67706ec46d1",
		"name": "Flitterwing Nuisance",
		"layout": "normal",
		"type_line": "Creature — Faerie Rogue",
		"mana_cost": "{U}",
		"cmc": 1.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nThis creature enters with a -1/-1 counter on it.\n{2}{U}, Remove a counter from this creature: Whenever a creature you control deals combat damage to a player or planeswalker this turn, draw a card.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "c14a5b69-ce04-40fc-9933-20b16537de24",
		"oracle_id": "02393093-e970-40a0-848b-9cd758450cbb",
		"name": "Flood of Recollection",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{U}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [],
		"oracle_text": "Return target instant or sorcery card from your graveyard to your hand. Exile Flood of Recollection."
	},
	{
		"id": "26a679fa-cefc-4222-a12c-3ab886940956",
		"oracle_id": "83874e60-291b-47a7-ba9f-69437fa7e3c7",
		"name": "Flux Channeler",
		"layout": "normal",
		"type_line": "Creature — Human Wizard",
		"mana_cost": "{2}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Proliferate"
		],
		"oracle_text": "Whenever you cast a noncreature spell, proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "92bfd2c6-2226-4f92-bb77-e614ad096996",
		"oracle_id": "27e9db49-7af7-4bef-ad4c-bf5dfb92030d",
		"name": "Fog",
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
		"keywords": [],
		"oracle_text": "Prevent all combat damage that would be dealt this turn."
	},
	{
		"id": "03f6e465-8cfd-4eb6-a32e-76fc47934100",
		"oracle_id": "896ea218-3019-47e4-b0a0-2487335872bb",
		"name": "Force Spike",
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
		"keywords": [],
		"oracle_text": "Counter target spell unless its controller pays {1}."
	},
	{
		"id": "7a87f8bc-1b3e-4cb2-9343-5f008e942411",
		"oracle_id": "956381ba-6d37-4a8a-846c-bad79222dbee",
		"name": "Force of Will",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{3}{U}{U}",
		"cmc": 5.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "You may pay 1 life and exile a blue card from your hand rather than pay this spell's mana cost.\nCounter target spell."
	},
	{
		"id": "bd7308e6-4303-4f01-928b-f154b376e1a5",
		"oracle_id": "be7a38a3-c27f-4917-a59c-763d0b36e427",
		"name": "Forge Devil",
		"layout": "normal",
		"type_line": "Creature — Devil",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "When this creature enters, it deals 1 damage to target creature and 1 damage to you.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "6f730cc5-828a-4015-a33b-a6c86a50e477",
		"oracle_id": "df024c55-c008-48ec-a1a5-02ce336e3de6",
		"name": "Fountain of Renewal",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{1}",
		"cmc": 1.0,
		"colors": [],
		"color_identity": [],
		"oracle_text": "At the beginning of your upkeep, you gain 1 life.\n{3}, Sacrifice this artifact: Draw a card."
	},
	{
		"id": "88d78649-c893-42db-96e2-2ecc63b7305e",
		"oracle_id": "4c912e9a-21f9-4058-b28c-43f319e35d09",
		"name": "Frenzied Devils",
		"layout": "normal",
		"type_line": "Creature — Devil",
		"mana_cost": "{4}{R}",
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
		"oracle_text": "Haste\nWhenever you cast a noncreature spell, this creature gets +2/+2 until end of turn.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "73c755ff-3fbb-4128-9357-0874eb61ff4c",
		"oracle_id": "3315aa42-d3ae-425e-9c12-191d26e67a0a",
		"name": "Frilled Sandwalla",
		"layout": "normal",
		"type_line": "Creature — Lizard",
		"mana_cost": "{G}",
		"cmc": 1.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "{1}{G}: This creature gets +2/+2 until end of turn. Activate only once each turn.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "7ce76a38-fc5f-4e29-ba24-4a877179a62c",
		"oracle_id": "37d48f9b-0286-4c5b-b549-baccb473aea3",
		"name": "Fuming Effigy",
		"layout": "normal",
		"type_line": "Creature — Spirit",
		"mana_cost": "{3}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Whenever one or more cards leave your graveyard, this creature deals 1 damage to each opponent.",
		"power": "4",
		"toughness": "3"
	},
	{
		"id": "cc306b05-d991-4048-8390-6f404268d249",
		"oracle_id": "0a85402a-e3be-4ebb-8001-9d9a20dde7e8",
		"name": "Fungal Plots",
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
		"keywords": [],
		"oracle_text": "{1}{G}, Exile a creature card from your graveyard: Create a 1/1 green Saproling creature token.\nSacrifice two Saprolings: You gain 2 life and draw a card."
	},
	{
		"id": "8672f626-3e46-447b-841f-6a04cd380653",
		"oracle_id": "78d9faff-2ad9-4cf9-a239-27c50435d007",
		"name": "Futurist Sentinel",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{3}{U}",
		"cmc": 4.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Crew"
		],
		"oracle_text": "Crew 3 (Tap any number of creatures you control with total power 3 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "6",
		"toughness": "6"
	},
	{
		"id": "0b1b335f-16f3-474e-8bdc-7453b2fc62bc",
		"oracle_id": "d91d5d22-9f94-4a41-9970-0a8ddd2f7711",
		"name": "Gaea's Protector",
		"layout": "normal",
		"type_line": "Creature — Elemental Warrior",
		"mana_cost": "{3}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "This creature must be blocked if able.",
		"power": "4",
		"toughness": "2"
	},
	{
		"id": "06373318-e548-4664-b227-17e3b6fd0a88",
		"oracle_id": "973c684c-a396-4e40-8aaa-365bc64a6f9a",
		"name": "Galvanic Relay",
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
		"keywords": [
			"Storm"
		],
		"oracle_text": "Exile the top card of your library. During your next turn, you may play that card.\nStorm (When you cast this spell, copy it for each spell cast before it this turn.)"
	},
	{
		"id": "90183d4d-c231-4e45-b1fc-2699b33a3733",
		"oracle_id": "0c4f9284-8b68-46c1-913c-9bd5b2653d06",
		"name": "Gate of the Black Dragon",
		"layout": "normal",
		"type_line": "Land — Swamp Gate",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Seek"
		],
		"produced_mana": [
			"B"
		],
		"oracle_text": "({T}: Add {B}.)\nGate of the Black Dragon enters the battlefield tapped.\n{3}{B}, {T}: Seek a nonland card. Activate only once."
	},
	{
		"id": "a902d474-0d02-449e-ab6c-8c2f32c99384",
		"oracle_id": "eb64ece7-e75f-4812-89cc-9522beb5219e",
		"name": "Gate to Manorborn",
		"layout": "normal",
		"type_line": "Land — Forest Gate",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Seek"
		],
		"produced_mana": [
			"G"
		],
		"oracle_text": "({T}: Add {G}.)\nGate to Manorborn enters the battlefield tapped.\n{3}{G}, {T}: Seek a nonland card. Activate only once."
	},
	{
		"id": "86382685-e54c-4152-a500-2148a2d6b5a4",
		"oracle_id": "357132e0-1d8d-4d2d-a73d-b3e0f4196310",
		"name": "Gate to Seatower",
		"layout": "normal",
		"type_line": "Land — Island Gate",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Seek"
		],
		"produced_mana": [
			"U"
		],
		"oracle_text": "({T}: Add {U}.)\nGate to Seatower enters the battlefield tapped.\n{3}{U}, {T}: Seek a nonland card. Activate only once."
	},
	{
		"id": "f8532b98-b69e-4d43-9ec8-0587572a0dff",
		"oracle_id": "d95a2bc0-011a-4506-88ce-d950585f44e2",
		"name": "Gate to Tumbledown",
		"layout": "normal",
		"type_line": "Land — Mountain Gate",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Seek"
		],
		"produced_mana": [
			"R"
		],
		"oracle_text": "({T}: Add {R}.)\nGate to Tumbledown enters the battlefield tapped.\n{3}{R}, {T}: Seek a nonland card. Activate only once."
	},
	{
		"id": "985d1b57-42e0-41a2-a9c6-2f5427c0c1c9",
		"oracle_id": "ee6fe023-5917-4055-b379-0d3958b40ce7",
		"name": "Gate to the Citadel",
		"layout": "normal",
		"type_line": "Land — Plains Gate",
		"mana_cost": "",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Seek"
		],
		"produced_mana": [
			"W"
		],
		"oracle_text": "({T}: Add {W}.)\nGate to the Citadel enters the battlefield tapped.\n{3}{W}, {T}: Seek a nonland card. Activate only once."
	},
	{
		"id": "da0d5436-b881-45ac-b8ec-248d88714021",
		"oracle_id": "e5741c85-cd09-4ccb-ab39-3f3a62f98939",
		"name": "Gauntlets of Light",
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
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nEnchanted creature gets +0/+2 and assigns combat damage equal to its toughness rather than its power.\nEnchanted creature has \"{2}{W}: Untap this creature.\""
	},
	{
		"id": "9a1d12c2-6eff-482d-abc2-859009e33da4",
		"oracle_id": "c8d22139-7b25-4bb1-b0d9-d4c622401edf",
		"name": "Germination Practicum",
		"layout": "normal",
		"type_line": "Sorcery — Lesson",
		"mana_cost": "{3}{G}{G}",
		"cmc": 5.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Paradigm"
		],
		"oracle_text": "Put two +1/+1 counters on each creature you control.\nParadigm (Then exile this spell. After you first resolve a spell with this name, you may cast a copy of it from exile without paying its mana cost at the beginning of each of your first main phases.)"
	},
	{
		"id": "5d9951d1-3228-4d69-8e63-6e6f0a893a86",
		"oracle_id": "b0b6be0c-41cf-4757-9f0e-87227b6ba6b3",
		"name": "Ghalta, Primal Hunger",
		"layout": "normal",
		"type_line": "Legendary Creature — Elder Dinosaur",
		"mana_cost": "{10}{G}{G}",
		"cmc": 12.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Trample"
		],
		"oracle_text": "This spell costs {X} less to cast, where X is the total power of creatures you control.\nTrample (This creature can deal excess combat damage to the player or planeswalker it's attacking.)",
		"power": "12",
		"toughness": "12"
	},
	{
		"id": "347760a1-03f5-4cc9-87ad-e08986b1ea21",
		"oracle_id": "8d813b72-8ead-4a61-88ff-e93c8d843196",
		"name": "Ghostform",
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
		"keywords": [],
		"oracle_text": "Up to two target creatures can't be blocked this turn."
	},
	{
		"id": "fd1f95bf-48ea-455a-8a6c-0249b11c8900",
		"oracle_id": "5748ebf1-24e3-499d-ab7c-c2cebd462a24",
		"name": "Giant Growth",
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
		"keywords": [],
		"oracle_text": "Target creature gets +3/+3 until end of turn."
	},
	{
		"id": "5ea59511-24b1-4925-9948-9d4c0d27d1c5",
		"oracle_id": "f2f09757-1931-47c0-a5f0-39280445489d",
		"name": "Gilded Goose",
		"layout": "normal",
		"type_line": "Creature — Bird",
		"mana_cost": "{G}",
		"cmc": 1.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Flying",
			"Food"
		],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "Flying\nWhen this creature enters, create a Food token. (It's an artifact with \"{2}, {T}, Sacrifice this token: You gain 3 life.\")\n{1}{G}, {T}: Create a Food token.\n{T}, Sacrifice a Food: Add one mana of any color.",
		"power": "0",
		"toughness": "2"
	},
	{
		"id": "28e619e6-ecc1-49c3-8fa9-ce42becdb9ba",
		"oracle_id": "9a02a9a7-39d9-4763-85d3-747a0540b60b",
		"name": "Gilded Lotus",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{5}",
		"cmc": 5.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "{T}: Add three mana of any one color."
	},
	{
		"id": "3b583cc8-95e6-4772-afe3-d405b65836e0",
		"oracle_id": "fa98c367-0312-49c6-abef-72e5ead4cc7d",
		"name": "Gingerbread Cabin",
		"layout": "normal",
		"type_line": "Land — Forest",
		"mana_cost": "",
		"cmc": 0.0,
		"color_identity": [
			"G"
		],
		"keywords": [
			"Food"
		],
		"produced_mana": [
			"G"
		],
		"oracle_text": "({T}: Add {G}.)\nThis land enters tapped unless you control three or more other Forests.\nWhen this land enters untapped, create a Food token. (It's an artifact with \"{2}, {T}, Sacrifice this token: You gain 3 life.\")"
	},
	{
		"id": "81ff4bca-f552-4e89-affe-31d6c91c82fc",
		"oracle_id": "10b8d4c7-7553-4d76-b643-d98b80701e13",
		"name": "Gingerbrute",
		"layout": "normal",
		"type_line": "Artifact Creature — Food Golem",
		"mana_cost": "{1}",
		"cmc": 1.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Haste"
		],
		"oracle_text": "Haste (This creature can attack and {T} as soon as it comes under your control.)\n{1}: This creature can't be blocked this turn except by creatures with haste.\n{2}, {T}, Sacrifice this creature: You gain 3 life.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "6ec9fce0-aa23-4c77-a2fb-c74b31d36f92",
		"oracle_id": "a311daab-40dc-4433-9ed8-feab7c558bbf",
		"name": "Gishath, Sun's Avatar",
		"layout": "normal",
		"type_line": "Legendary Creature — Dinosaur Avatar",
		"mana_cost": "{5}{R}{G}{W}",
		"cmc": 8.0,
		"colors": [
			"G",
			"R",
			"W"
		],
		"color_identity": [
			"G",
			"R",
			"W"
		],
		"keywords": [
			"Vigilance",
			"Haste",
			"Trample"
		],
		"oracle_text": "Vigilance, trample, haste\nWhenever Gishath deals combat damage to a player, reveal that many cards from the top of your library. Put any number of Dinosaur creature cards from among them onto the battlefield and the rest on the bottom of your library in a random order.",
		"power": "7",
		"toughness": "6"
	},
	{
		"id": "02c5c395-ee8b-47fd-ac52-256354c19cdf",
		"oracle_id": "d9167046-7908-4d16-8cc1-3eb02d1ba547",
		"name": "Glass Casket",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "When this artifact enters, exile target creature an opponent controls with mana value 3 or less until this artifact leaves the battlefield."
	},
	{
		"id": "388d2e4a-0aa5-4b82-a86c-4777ca60161c",
		"oracle_id": "97febf6b-302c-4c41-8838-eef7c7353bdc",
		"name": "Glen Elendra Guardian",
		"layout": "normal",
		"type_line": "Creature — Faerie Wizard",
		"mana_cost": "{2}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Flying",
			"Flash"
		],
		"oracle_text": "Flash\nFlying\nThis creature enters with a -1/-1 counter on it.\n{1}{U}, Remove a counter from this creature: Counter target noncreature spell. Its controller draws a card.",
		"power": "3",
		"toughness": "4"
	},
	{
		"id": "17d154d3-7ae5-43ff-9978-d974285e2c89",
		"oracle_id": "e3886fe8-9b76-4613-8891-4ec74657c087",
		"name": "Glorious Anthem",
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
		"oracle_text": "Creatures you control get +1/+1."
	},
	{
		"id": "06a9698d-400c-4c31-82cd-28d0897fe28c",
		"oracle_id": "b2b76070-f103-4f83-ad21-119e6352f2cd",
		"name": "Glowstone Recluse",
		"layout": "mutate",
		"type_line": "Creature — Spider",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Reach",
			"Mutate"
		],
		"oracle_text": "Mutate {3}{G} (If you cast this spell for its mutate cost, put it over or under target non-Human creature you own. They mutate into the creature on top plus all abilities from under it.)\nReach\nWhenever this creature mutates, put two +1/+1 counters on it.",
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "af46c8c8-5dfa-4ebb-b0b9-cd25d01dd432",
		"oracle_id": "e7e65cc5-9ceb-43b6-acde-ae492b71daf6",
		"name": "Gnottvold Recluse",
		"layout": "normal",
		"type_line": "Creature — Spider",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Reach"
		],
		"oracle_text": "Reach",
		"power": "4",
		"toughness": "2"
	},
	{
		"id": "d933bd6f-4fe6-4f05-b907-b3c950dbd257",
		"oracle_id": "c1177f22-a1cf-4da3-a68d-ff954e878403",
		"name": "Goblin Arsonist",
		"layout": "normal",
		"type_line": "Creature — Goblin Shaman",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "When this creature dies, you may have it deal 1 damage to any target.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "0f1bd405-54f6-4e99-8fdb-7924438d699f",
		"oracle_id": "368b4052-174e-4458-a6e6-eaf8093aa0fe",
		"name": "Goblin Chieftain",
		"layout": "normal",
		"type_line": "Creature — Goblin",
		"mana_cost": "{1}{R}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Haste"
		],
		"oracle_text": "Haste (This creature can attack and {T} as soon as it comes under your control.)\nOther Goblin creatures you control get +1/+1 and have haste.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "71c818eb-3846-471f-967a-76e1cb809b9f",
		"oracle_id": "8b022754-6d16-470e-b754-4df6e4f4709e",
		"name": "Goblin Instigator",
		"layout": "normal",
		"type_line": "Creature — Goblin Rogue",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "When this creature enters, create a 1/1 red Goblin creature token.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "b77a6286-a8a8-4762-ab62-99eb2088bda3",
		"oracle_id": "0283bf5e-ddf2-4a4a-a7cf-d3e27eed7e7d",
		"name": "Goblin Trashmaster",
		"layout": "normal",
		"type_line": "Creature — Goblin Warrior",
		"mana_cost": "{2}{R}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "Other Goblins you control get +1/+1.\nSacrifice a Goblin: Destroy target artifact.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "3766428a-5206-4faf-aaee-f01b7a1998a3",
		"oracle_id": "39882df0-c20f-469d-94ba-1617224e71a1",
		"name": "Goblin Warchief",
		"layout": "normal",
		"type_line": "Creature — Goblin Warrior",
		"mana_cost": "{1}{R}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "Goblin spells you cast cost {1} less to cast.\nGoblins you control have haste.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "525142c3-f17c-4e02-a02d-fa385215aa12",
		"oracle_id": "25977c02-e2d4-4afd-b12d-37ce4d58f453",
		"name": "Golden Egg",
		"layout": "normal",
		"type_line": "Artifact — Food",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "When this artifact enters, draw a card.\n{1}, {T}, Sacrifice this artifact: Add one mana of any color.\n{2}, {T}, Sacrifice this artifact: You gain 3 life."
	},
	{
		"id": "a241317d-2277-467e-a8f9-aa71c944e244",
		"oracle_id": "c1624d10-8838-4af8-aea1-a96c0fe6fd6b",
		"name": "Goldvein Pick",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Treasure",
			"Equip"
		],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "Equipped creature gets +1/+1.\nWhenever equipped creature deals combat damage to a player, create a Treasure token. (It's an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")\nEquip {1} ({1}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "95103b4c-d0c0-40fa-9ddd-c7416455ca0c",
		"oracle_id": "1cf51f50-24e4-48d0-95b3-1dad3ffa4bf5",
		"name": "Golgari Signet",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"color_identity": [
			"B",
			"G"
		],
		"produced_mana": [
			"B",
			"G"
		],
		"oracle_text": "{1}, {T}: Add {B}{G}."
	},
	{
		"id": "e3e2d90a-3557-49d5-9986-cb50fd31f396",
		"oracle_id": "ebd2d760-5ad8-4027-b124-171822f3edfe",
		"name": "Grapeshot",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Storm"
		],
		"oracle_text": "Grapeshot deals 1 damage to any target.\nStorm (When you cast this spell, copy it for each spell cast before it this turn. You may choose new targets for the copies.)"
	},
	{
		"id": "814dd29f-439b-4e0b-94a8-b57a1f9ef251",
		"oracle_id": "2c1d288a-22ea-482c-947e-f3ab04172da0",
		"name": "Gravebreaker Lamia",
		"layout": "normal",
		"type_line": "Enchantment Creature — Snake Lamia",
		"mana_cost": "{4}{B}",
		"cmc": 5.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Lifelink"
		],
		"oracle_text": "Lifelink\nWhen this creature enters, search your library for a card, put it into your graveyard, then shuffle.\nSpells you cast from your graveyard cost {1} less to cast.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "4e518ba7-371d-4996-bebb-9f618e02db63",
		"oracle_id": "34bcc217-dd91-45a0-90d7-a94d02f1f317",
		"name": "Growth Spiral",
		"layout": "normal",
		"type_line": "Instant",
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
		"oracle_text": "Draw a card. You may put a land card from your hand onto the battlefield."
	},
	{
		"id": "1e71ad66-28ae-4cd6-ac71-d8710e9ea9cd",
		"oracle_id": "d36e0c9f-c025-4dfe-9644-9cad2461ce38",
		"name": "Gruul Signet",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"color_identity": [
			"G",
			"R"
		],
		"produced_mana": [
			"G",
			"R"
		],
		"oracle_text": "{1}, {T}: Add {R}{G}."
	},
	{
		"id": "93e2bb74-22f8-4fd1-b5cc-21bdaf744e68",
		"oracle_id": "8e04a5e0-e22c-430b-a39a-c9f38e16ea86",
		"name": "Guardian of Faith",
		"layout": "normal",
		"type_line": "Creature — Spirit Knight",
		"mana_cost": "{1}{W}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Vigilance",
			"Flash"
		],
		"oracle_text": "Flash\nVigilance\nWhen this creature enters, any number of other target creatures you control phase out. (Treat them and anything attached to them as though they don't exist until their controller's next turn.)",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "a7faf99e-f61f-46cb-a275-2e12c41f1e31",
		"oracle_id": "a7e7cacf-cc2f-45ce-abb1-7b66d1e2fabc",
		"name": "Guild Globe",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "When this artifact enters, draw a card.\n{2}, {T}, Sacrifice this artifact: Add two mana of different colors."
	},
	{
		"id": "44c581ec-3277-4557-bd47-df3d7d3a9cef",
		"oracle_id": "c6bdaf76-6a03-4695-9c4b-f040e73435af",
		"name": "Guttersnipe",
		"layout": "normal",
		"type_line": "Creature — Goblin Shaman",
		"mana_cost": "{2}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "Whenever you cast an instant or sorcery spell, this creature deals 2 damage to each opponent.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "a41335c2-3d11-4f95-8d9f-66b04398c10b",
		"oracle_id": "65ce903f-8c3e-4283-9b6e-ee9b3176f059",
		"name": "Hackrobat",
		"layout": "normal",
		"type_line": "Creature — Human Rogue",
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
		"keywords": [
			"Spectacle"
		],
		"oracle_text": "Spectacle {B}{R} (You may cast this spell for its spectacle cost rather than its mana cost if an opponent lost life this turn.)\n{B}: This creature gains deathtouch until end of turn.\n{R}: This creature gets +2/-2 until end of turn.",
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "cb0e3fc0-2eac-4a44-bbe2-f31c8c3eb43e",
		"oracle_id": "0c595dc4-3692-424e-8699-9e8e663b32cc",
		"name": "Hag of Ceaseless Torment",
		"layout": "normal",
		"type_line": "Creature — Hag Warlock",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "At the beginning of your upkeep, each opponent loses 3 life unless that player sacrifices a nonland permanent or discards a card.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "dd83d03a-4741-49d6-94be-64ed516679ec",
		"oracle_id": "484e8e49-e604-4721-95a4-dd69eb11d4c6",
		"name": "Hag of Dark Duress",
		"layout": "normal",
		"type_line": "Creature — Hag Warlock",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "At the beginning of your upkeep, each opponent discards a card.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "9079b01a-d595-4085-9e75-59e31827efeb",
		"oracle_id": "040cbd08-7c8c-46c4-9ab6-d7ec0c43f9d2",
		"name": "Hag of Death's Legion",
		"layout": "normal",
		"type_line": "Creature — Hag Warlock",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "At the beginning of your upkeep, create a 1/1 black Skeleton creature token.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "6238ccbc-056b-4d0f-b9bb-2ae6d0fe1d9d",
		"oracle_id": "051333e4-a826-46e8-a46e-1571078112fc",
		"name": "Hag of Inner Weakness",
		"layout": "normal",
		"type_line": "Creature — Hag Warlock",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "At the beginning of your upkeep, target creature an opponent controls gets -2/-1 until your next turn.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "f0cf77ca-4d3f-48d0-ace5-171c6205b874",
		"oracle_id": "0a0ea69d-6753-4222-8eee-d2bd73c7ff87",
		"name": "Hag of Mage's Doom",
		"layout": "normal",
		"type_line": "Creature — Hag Warlock",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "Warlocks you control have \"Ward—Pay 2 life.\"",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "dec01518-b7c8-424f-97d6-455775204fb8",
		"oracle_id": "4ddb6c2c-876e-4e7c-b97d-90dd3c52930f",
		"name": "Hag of Noxious Nightmares",
		"layout": "normal",
		"type_line": "Creature — Hag Warlock",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "Warlocks you control have menace.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "840adce7-db06-4647-8f7a-a37d6ffdf3c7",
		"oracle_id": "e6b3028c-5ad6-4802-a414-3084ec02786e",
		"name": "Hag of Scoured Thoughts",
		"layout": "normal",
		"type_line": "Creature — Hag Warlock",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Mill"
		],
		"oracle_text": "At the beginning of your upkeep, each opponent mills five cards. Then exile each opponent's graveyard.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "8ce4b91a-ed06-4eeb-b225-7d87d798cddc",
		"oracle_id": "32a9dac0-247e-42d5-bfd3-465043515e12",
		"name": "Hag of Syphoned Breath",
		"layout": "normal",
		"type_line": "Creature — Hag Warlock",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "At the beginning of your upkeep, each opponent loses 2 life and you gain 2 life.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "cc6b624f-50ba-4d8f-a518-8ec940cdea40",
		"oracle_id": "c28fcb1c-3234-4a2a-b43c-737b81219dc8",
		"name": "Hag of Twisted Visions",
		"layout": "normal",
		"type_line": "Creature — Hag Warlock",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Scry"
		],
		"oracle_text": "At the beginning of your upkeep, scry 2.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "c29b896e-eee0-4f40-89b8-89262dae44e1",
		"oracle_id": "0bb896ba-e15e-43a9-9120-e674d7ba003c",
		"name": "Hall of Oracles",
		"layout": "normal",
		"type_line": "Land",
		"mana_cost": "",
		"cmc": 0.0,
		"produced_mana": [
			"B",
			"C",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "{T}: Add {C}.\n{1}, {T}: Add one mana of any color.\n{T}: Put a +1/+1 counter on target creature. Activate only as a sorcery and only if you've cast an instant or sorcery spell this turn."
	},
	{
		"id": "5f7b331a-bd21-429b-a49f-88da9a31c98e",
		"oracle_id": "4fd3dafe-e6a4-49d5-950a-e2fcc77eda98",
		"name": "Hampering Snare",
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
		"keywords": [
			"Cycling"
		],
		"oracle_text": "Creatures your opponents control get -2/-0 until end of turn.\nCycling {2} ({2}, Discard this card: Draw a card.)"
	},
	{
		"id": "c55901dc-3f5a-490d-8496-5b844530d410",
		"oracle_id": "0728b195-2dfe-4d73-91ae-e658a97b0b9a",
		"name": "Hard Evidence",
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
		"keywords": [
			"Investigate"
		],
		"oracle_text": "Create a 0/3 blue Crab creature token.\nInvestigate. (Create a Clue token. It's an artifact with \"{2}, Sacrifice this token: Draw a card.\")"
	},
	{
		"id": "0b841904-202c-4b42-869a-e345112ab1c8",
		"oracle_id": "d1950094-2cc9-48ce-ae1a-0ae78ba252c1",
		"name": "Hatchery Spider",
		"layout": "normal",
		"type_line": "Creature — Spider",
		"mana_cost": "{5}{G}{G}",
		"cmc": 7.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Reach",
			"Undergrowth"
		],
		"oracle_text": "Reach\nUndergrowth — When you cast this spell, reveal the top X cards of your library, where X is the number of creature cards in your graveyard. You may put a green permanent card with mana value X or less from among them onto the battlefield. Put the rest on the bottom of your library in a random order.",
		"power": "5",
		"toughness": "7"
	},
	{
		"id": "8b3a1a92-4a63-4b60-bb3c-03c04620f366",
		"oracle_id": "58f5bbd2-b876-4eb9-aa79-f4d3511961e0",
		"name": "Havoc Jester",
		"layout": "normal",
		"type_line": "Creature — Devil",
		"mana_cost": "{4}{R}",
		"cmc": 5.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Whenever you sacrifice a permanent, this creature deals 1 damage to any target.",
		"power": "5",
		"toughness": "5"
	},
	{
		"id": "5e847c44-1849-4251-9075-88ed5c7792a6",
		"oracle_id": "e2ee410f-2467-4f1f-84a0-8a79faedc0b3",
		"name": "Heart of Kiran",
		"layout": "normal",
		"type_line": "Legendary Artifact — Vehicle",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Flying",
			"Vigilance",
			"Crew"
		],
		"oracle_text": "Flying, vigilance\nCrew 3 (Tap any number of creatures you control with total power 3 or more: This Vehicle becomes an artifact creature until end of turn.)\nYou may remove a loyalty counter from a planeswalker you control rather than pay Heart of Kiran's crew cost.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "9ea5e61c-d903-410b-9acf-96a917ce05cc",
		"oracle_id": "a4d67f2d-6b0f-4feb-bf7d-90ab4f2e46ab",
		"name": "Heiko Yamazaki, the General",
		"layout": "normal",
		"type_line": "Legendary Creature — Human Samurai",
		"mana_cost": "{3}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Trample"
		],
		"oracle_text": "Trample\nWhenever a Samurai or Warrior you control attacks alone, you may cast target artifact card from your graveyard this turn.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "7bbfd905-8c71-4389-9174-6e84bcbcf05c",
		"oracle_id": "f02557b0-f422-48cb-875e-2c814c39967d",
		"name": "Hellrider",
		"layout": "normal",
		"type_line": "Creature — Devil",
		"mana_cost": "{2}{R}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Haste"
		],
		"oracle_text": "Haste\nWhenever a creature you control attacks, this creature deals 1 damage to the player or planeswalker it's attacking.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "eb25d007-aeff-4282-9623-621302b99bfe",
		"oracle_id": "3525e263-e29a-49bf-a29f-fb3ce43bbd33",
		"name": "Heraldic Banner",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "As this artifact enters, choose a color.\nCreatures you control of the chosen color get +1/+0.\n{T}: Add one mana of the chosen color."
	},
	{
		"id": "8ca58965-1dfa-40ac-b6c8-f957167ff066",
		"oracle_id": "454a8902-8120-4373-96ee-bbf352b04e8d",
		"name": "Hero of Bladehold",
		"layout": "normal",
		"type_line": "Creature — Human Knight",
		"mana_cost": "{2}{W}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Battle Cry"
		],
		"oracle_text": "Battle cry (Whenever this creature attacks, each other attacking creature gets +1/+0 until end of turn.)\nWhenever this creature attacks, create two 1/1 white Soldier creature tokens that are tapped and attacking.",
		"power": "3",
		"toughness": "4"
	},
	{
		"id": "1a516bce-3d2d-4e0f-afc7-27be3d88848c",
		"oracle_id": "f18799c4-ec54-4435-be51-03ea25809289",
		"name": "Hero of Oxid Ridge",
		"layout": "normal",
		"type_line": "Creature — Human Knight",
		"mana_cost": "{2}{R}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Battle Cry",
			"Haste"
		],
		"oracle_text": "Haste\nBattle cry (Whenever this creature attacks, each other attacking creature gets +1/+0 until end of turn.)\nWhenever this creature attacks, creatures with power 1 or less can't block this turn.",
		"power": "4",
		"toughness": "2"
	},
	{
		"id": "d89be725-d8fb-4524-8211-721628992187",
		"oracle_id": "06a76355-ed01-4dba-97fd-26451aae78b6",
		"name": "High Fae Prankster",
		"layout": "normal",
		"type_line": "Creature — Faerie Rogue",
		"mana_cost": "{2}{U}{B}",
		"cmc": 4.0,
		"colors": [
			"B",
			"U"
		],
		"color_identity": [
			"B",
			"U"
		],
		"keywords": [
			"Deathtouch",
			"Flying"
		],
		"oracle_text": "Flying, deathtouch\nWhen High Fae Prankster enters, choose up to one —\n• Perpetually exchange target creature's base power with another target creature's base power.\n• High Fae Prankster perpetually has base power and toughness 4/1.",
		"power": "1",
		"toughness": "4"
	},
	{
		"id": "7c619116-1eae-439d-9b1f-639643458a23",
		"oracle_id": "9bf2f0d9-57fb-4e44-90a5-260d735076a0",
		"name": "High-Speed Hoverbike",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"keywords": [
			"Flying",
			"Crew",
			"Flash"
		],
		"oracle_text": "Flash\nFlying\nWhen this Vehicle enters, tap up to one target creature.\nCrew 1 (Tap any number of creatures you control with total power 1 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "4ec59964-42c1-4c29-8c60-37b7f376c347",
		"oracle_id": "0e0d40a6-e0a4-4fb2-be72-314f7d66b7eb",
		"name": "Highland Game",
		"layout": "normal",
		"type_line": "Creature — Elk",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "When this creature dies, you gain 2 life.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "d2df1477-d865-4f2d-806f-ed7e319c84c7",
		"oracle_id": "c15bb7eb-aaaa-4468-9641-8f706d6137e8",
		"name": "History of Benalia",
		"layout": "saga",
		"type_line": "Enchantment — Saga",
		"mana_cost": "{1}{W}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [],
		"oracle_text": "(As this Saga enters and after your draw step, add a lore counter. Sacrifice after III.)\nI, II — Create a 2/2 white Knight creature token with vigilance.\nIII — Knights you control get +2/+1 until end of turn."
	},
	{
		"id": "b723d9cd-05f5-4894-9f2b-52a434a3019c",
		"oracle_id": "1a04f70c-288d-4010-a6d5-24e9778b9b45",
		"name": "Hoard Robber",
		"layout": "normal",
		"type_line": "Creature — Tiefling Rogue",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Treasure"
		],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "Whenever this creature deals combat damage to a player, create a Treasure token. (It's an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")",
		"power": "1",
		"toughness": "3"
	},
	{
		"id": "4bfffc18-b36a-4dd5-909e-60ea9f8eb60b",
		"oracle_id": "f2b284cd-fa12-4ba1-b297-80105bb48fde",
		"name": "Hobblefiend",
		"layout": "normal",
		"type_line": "Creature — Devil",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Trample"
		],
		"oracle_text": "Trample (This creature can deal excess combat damage to the player or planeswalker it's attacking.)\n{1}, Sacrifice another creature: Put a +1/+1 counter on this creature.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "c444a566-bcb1-424b-b66b-55ce87e4d98f",
		"oracle_id": "739ad367-a4ff-4779-8888-3c27f0f60253",
		"name": "Hollowhead Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{2}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Sliver creatures you control have \"{T}, Discard a card: Draw a card.\"",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "0364dedb-bdad-405f-b4f1-0a94af79824c",
		"oracle_id": "4bf0427e-5e87-4d32-ad34-1d8946ab96fd",
		"name": "Honored Heirloom",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "{T}: Add one mana of any color.\n{2}, {T}: Exile target card from a graveyard."
	},
	{
		"id": "16fabbbf-e35b-468c-9aea-09aa6a388dee",
		"oracle_id": "e8a9350a-07c1-47ed-8c4f-88e4b3b17545",
		"name": "Hop to It",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Create three 1/1 white Rabbit creature tokens."
	},
	{
		"id": "0279171d-1623-438c-b796-d294c6675604",
		"oracle_id": "a0a7319d-9441-4aed-a351-9ff3fb3b1d9e",
		"name": "Hulldrifter",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{3}{U}{U}",
		"cmc": 5.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Flying",
			"Crew"
		],
		"oracle_text": "Flying\nWhen this Vehicle enters, draw two cards.\nCrew 3 (Tap any number of creatures you control with total power 3 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "4358fcf2-e07c-4a0f-8f69-5d0f83adeb20",
		"oracle_id": "1f9efad1-9f51-47aa-a5a7-9c8103435a01",
		"name": "Hypnotic Sprite // Mesmeric Glare",
		"layout": "adventure",
		"type_line": "Creature — Faerie // Instant — Adventure",
		"mana_cost": "{U}{U} // {2}{U}",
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
		"power": "2",
		"toughness": "1",
		"card_faces": [
			{
				"name": "Hypnotic Sprite",
				"mana_cost": "{U}{U}",
				"type_line": "Creature — Faerie",
				"oracle_text": "Flying",
				"power": "2",
				"toughness": "1"
			},
			{
				"name": "Mesmeric Glare",
				"mana_cost": "{2}{U}",
				"type_line": "Instant — Adventure",
				"oracle_text": "Counter target spell with mana value 3 or less. (Then exile this card. You may cast the creature later from exile.)"
			}
		]
	},
	{
		"id": "52dfc234-e87a-4594-8dcf-0a2f95eedc97",
		"oracle_id": "fcb6c6d4-ea8d-49cf-b6df-377084bdb757",
		"name": "Immersturm Predator",
		"layout": "normal",
		"type_line": "Creature — Vampire Dragon",
		"mana_cost": "{2}{B}{R}",
		"cmc": 4.0,
		"colors": [
			"B",
			"R"
		],
		"color_identity": [
			"B",
			"R"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhenever this creature becomes tapped, exile up to one target card from a graveyard and put a +1/+1 counter on this creature.\nSacrifice another creature: This creature gains indestructible until end of turn. Tap it.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "13246172-7554-4edc-b6db-23dc91e4290a",
		"oracle_id": "bedf1dd5-b133-455b-bc3d-c7b1f469d91f",
		"name": "Imperial Subduer",
		"layout": "normal",
		"type_line": "Creature — Human Samurai",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Whenever a Samurai or Warrior you control attacks alone, tap target creature you don't control.",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "36985a8e-dcc0-4349-93d7-071370a75615",
		"oracle_id": "fd4f0315-567a-4cc5-bc7e-88a9d2cee910",
		"name": "Improvisation Capstone",
		"layout": "normal",
		"type_line": "Sorcery — Lesson",
		"mana_cost": "{5}{R}{R}",
		"cmc": 7.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Paradigm"
		],
		"oracle_text": "Exile cards from the top of your library until you exile cards with total mana value 4 or greater. You may cast any number of spells from among them without paying their mana costs.\nParadigm (Then exile this spell. After you first resolve a spell with this name, you may cast a copy of it from exile without paying its mana cost at the beginning of each of your first main phases.)"
	},
	{
		"id": "a992fad9-1dd1-47fe-b315-a62f7875f3be",
		"oracle_id": "40ec0a47-badf-4074-b0a8-749bb7c17b95",
		"name": "Inexorable Tide",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{3}{U}{U}",
		"cmc": 5.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Proliferate"
		],
		"oracle_text": "Whenever you cast a spell, proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)"
	},
	{
		"id": "adc56f47-ae0a-498b-8730-2096937887e5",
		"oracle_id": "65e19aec-e8ea-412f-a239-bd8d1b78249c",
		"name": "Inspiring Cleric",
		"layout": "normal",
		"type_line": "Creature — Vampire Cleric",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "When this creature enters, you gain 4 life.",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "2d9d2b52-8f33-4936-927a-4c71ddd8acb8",
		"oracle_id": "87bd0fdb-c5b9-46ea-9858-1a870960351f",
		"name": "Invoke the Divine",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Destroy target artifact or enchantment. You gain 4 life."
	},
	{
		"id": "2fb38f5b-a2c2-4b06-8c9c-9615475a43e7",
		"oracle_id": "70528ca9-195c-49a5-9d83-d51df3b0591f",
		"name": "Iron Verdict",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Foretell"
		],
		"oracle_text": "Iron Verdict deals 5 damage to target tapped creature.\nForetell {W} (During your turn, you may pay {2} and exile this card from your hand face down. Cast it on a later turn for its foretell cost.)"
	},
	{
		"id": "99ffe5ca-9b60-4882-ad17-5657bff0ae20",
		"oracle_id": "693ca077-2b91-4de1-8136-8fe45f8ea5a7",
		"name": "Ironshell Beetle",
		"layout": "normal",
		"type_line": "Creature — Insect",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "When this creature enters, put a +1/+1 counter on target creature.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "d5e141ad-5cb8-416b-9acf-bce1baeb6b6b",
		"oracle_id": "2fda4fe7-8b0c-489c-a000-6d358e614e34",
		"name": "Izzet Signet",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"color_identity": [
			"R",
			"U"
		],
		"produced_mana": [
			"R",
			"U"
		],
		"oracle_text": "{1}, {T}: Add {U}{R}."
	},
	{
		"id": "b849e6a2-bb0b-48c9-8118-51d304275d59",
		"oracle_id": "7c4dbaa8-e24f-4126-81fe-3f218f520d8c",
		"name": "Jor Kadeen, the Prevailer",
		"layout": "normal",
		"type_line": "Legendary Creature — Human Warrior",
		"mana_cost": "{3}{R}{W}",
		"cmc": 5.0,
		"colors": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"keywords": [
			"Metalcraft",
			"First strike"
		],
		"oracle_text": "First strike\nMetalcraft — Creatures you control get +3/+0 as long as you control three or more artifacts.",
		"power": "5",
		"toughness": "4"
	},
	{
		"id": "060518c9-a76c-410e-8a90-fc1d24747f74",
		"oracle_id": "ab747483-2aa1-4b25-b2fa-cf7372a1b1dc",
		"name": "Jousting Lance",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +2/+0.\nDuring your turn, equipped creature has first strike.\nEquip {3} ({3}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "0ee1b75a-18e3-43ce-a1db-b27fd1771279",
		"oracle_id": "5b677e88-bcc9-4a55-9c89-8bbd0e2344dc",
		"name": "Junk Winder",
		"layout": "normal",
		"type_line": "Creature — Serpent",
		"mana_cost": "{5}{U}{U}",
		"cmc": 7.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Affinity"
		],
		"oracle_text": "Affinity for tokens (This spell costs {1} less to cast for each token you control.)\nWhenever a token you control enters, tap target nonland permanent an opponent controls. It doesn't untap during its controller's next untap step.",
		"power": "5",
		"toughness": "6"
	},
	{
		"id": "0f03d025-3ec8-4ae4-93e3-0fb96e105b7f",
		"oracle_id": "4fa826ca-d361-4391-ad0d-989ebcfa4a91",
		"name": "Kavaron, Memorial World",
		"layout": "normal",
		"type_line": "Land — Planet",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Station"
		],
		"produced_mana": [
			"R"
		],
		"oracle_text": "This land enters tapped.\n{T}: Add {R}.\nStation (Tap another creature you control: Put charge counters equal to its power on this Planet. Station only as a sorcery.)\n12+ | {1}{R}, {T}, Sacrifice a land: Create a 2/2 colorless Robot artifact creature token, then creatures you control get +1/+0 and gain haste until end of turn."
	},
	{
		"id": "e8cbfe30-cc77-4d50-a012-55159d114ab5",
		"oracle_id": "263b526c-8b81-44ee-a7c4-5c24bf9b42a4",
		"name": "Kazandu Nectarpot",
		"layout": "normal",
		"type_line": "Creature — Insect",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Landfall"
		],
		"oracle_text": "Landfall — Whenever a land you control enters, you gain 1 life.",
		"power": "1",
		"toughness": "3"
	},
	{
		"id": "febfa682-76ae-4979-a40c-c1eae1121f3c",
		"oracle_id": "5602c14d-cc22-47d7-a1b0-6491749f00dd",
		"name": "Keep Safe",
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
		"keywords": [],
		"oracle_text": "Counter target spell that targets a permanent you control.\nDraw a card."
	},
	{
		"id": "df087751-b8bf-4db0-a571-fb32f596fc2e",
		"oracle_id": "a242c9bf-dab6-4996-bb3a-b4356f9ed0c9",
		"name": "Key to the City",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"oracle_text": "{T}, Discard a card: Up to one target creature can't be blocked this turn.\nWhenever this artifact becomes untapped, you may pay {2}. If you do, draw a card."
	},
	{
		"id": "ec359d58-72af-4de7-b62a-69c48a914a68",
		"oracle_id": "b2d5ba45-8674-4428-89db-c2bbbf0bf5c5",
		"name": "Khalni Garden",
		"layout": "normal",
		"type_line": "Land",
		"mana_cost": "",
		"cmc": 0.0,
		"color_identity": [
			"G"
		],
		"produced_mana": [
			"G"
		],
		"oracle_text": "This land enters tapped.\nWhen this land enters, create a 0/1 green Plant creature token.\n{T}: Add {G}."
	},
	{
		"id": "29425426-7bf2-4872-aa35-c12c22801edd",
		"oracle_id": "3b4eaa50-dff6-4825-97da-42b2f5554218",
		"name": "Knight of the Ebon Legion",
		"layout": "normal",
		"type_line": "Creature — Vampire Knight",
		"mana_cost": "{B}",
		"cmc": 1.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "{2}{B}: This creature gets +3/+3 and gains deathtouch until end of turn.\nAt the beginning of your end step, if a player lost 4 or more life this turn, put a +1/+1 counter on this creature. (Damage causes loss of life.)",
		"power": "1",
		"toughness": "2"
	},
	{
		"id": "0e10463a-d63c-43c3-97af-1d7ca672d782",
		"oracle_id": "4bd20d79-0861-494a-a8f2-f6ddb5088004",
		"name": "Knight-Errant of Eos",
		"layout": "normal",
		"type_line": "Creature — Human Knight",
		"mana_cost": "{4}{W}",
		"cmc": 5.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Convoke"
		],
		"oracle_text": "Convoke\nWhen this creature enters, look at the top six cards of your library. You may reveal up to two creature cards with mana value X or less from among them, where X is the number of creatures that convoked this creature. Put the revealed cards into your hand, then shuffle.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "5ca1bf37-b372-400d-ba2d-3d456bcec393",
		"oracle_id": "9ba6cec6-97bf-4a83-9ffa-77e187d0945b",
		"name": "Knightly Valor",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{4}{W}",
		"cmc": 5.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nWhen this Aura enters, create a 2/2 white Knight creature token with vigilance. (Attacking doesn't cause it to tap.)\nEnchanted creature gets +2/+2 and has vigilance."
	},
	{
		"id": "42d90959-b88c-4321-b2af-78ac7aab9909",
		"oracle_id": "7e4931f4-f518-4200-aad4-4ac8acf202e5",
		"name": "Knockout Maneuver",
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
		"oracle_text": "Put a +1/+1 counter on target creature you control, then it deals damage equal to its power to target creature an opponent controls."
	},
	{
		"id": "4a8b631f-7b03-441a-b551-59236d79804c",
		"oracle_id": "3e39224c-72ce-4ecc-aa17-12c071ea1f3e",
		"name": "Krosan Grip",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Split second"
		],
		"oracle_text": "Split second (As long as this spell is on the stack, players can't cast spells or activate abilities that aren't mana abilities.)\nDestroy target artifact or enchantment."
	},
	{
		"id": "f663cd86-39e6-467b-85b7-dd27536251a6",
		"oracle_id": "85fdfa3c-4912-496a-bbcb-1ae13a34e917",
		"name": "Krovod Haunch",
		"layout": "normal",
		"type_line": "Artifact — Food Equipment",
		"mana_cost": "{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +2/+0.\n{2}, {T}, Sacrifice this Equipment: You gain 3 life.\nWhen this Equipment is put into a graveyard from the battlefield, you may pay {1}{W}. If you do, create two 1/1 white Dog creature tokens.\nEquip {2}"
	},
	{
		"id": "9a4f8d9a-3760-449e-b8a6-72b2a641ff23",
		"oracle_id": "8ca33b31-4707-40d0-b4ed-cbe625793122",
		"name": "Lancer Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Sliver creatures you control have first strike.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "e0de3c85-0662-4374-bd21-65d3a34f2263",
		"oracle_id": "334f673e-7cfa-432c-93aa-41adfbb99113",
		"name": "Lavabelly Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{1}{R}{W}",
		"cmc": 3.0,
		"colors": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"oracle_text": "Sliver creatures you control have \"When this creature enters, it deals 1 damage to target player or planeswalker and you gain 1 life.\"",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "b4a498d1-b260-4a85-b3de-5d6907af9a11",
		"oracle_id": "7a6ce270-c261-422f-845f-11c22602a274",
		"name": "Leather Armor",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{1}",
		"cmc": 1.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +0/+1 and has ward {1}. (Whenever equipped creature becomes the target of a spell or ability an opponent controls, counter it unless that player pays {1}.)\nEquip {0}. Activate only once each turn."
	},
	{
		"id": "97986b67-5ae4-492f-a9e0-81f57a829d86",
		"oracle_id": "1aaddaeb-baab-42b6-a442-d97339da54db",
		"name": "Leech Gauntlet",
		"layout": "normal",
		"type_line": "Artifact Creature — Equipment Leech",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Lifelink",
			"Reconfigure"
		],
		"oracle_text": "Lifelink\nEquipped creature has lifelink.\nReconfigure {4} ({4}: Attach to target creature you control; or unattach from a creature. Reconfigure only as a sorcery. While attached, this isn't a creature.)",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "971f81ce-8731-4ff7-9bd8-8d108217fad2",
		"oracle_id": "f104b361-8000-4eda-b530-1502528e09f9",
		"name": "Leeching Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Whenever a Sliver you control attacks, defending player loses 1 life.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "3d726dff-2904-4a82-adaa-29c57a5c2aed",
		"oracle_id": "0ccb9af3-6902-4130-a59c-4c882dc3a2fd",
		"name": "Legion Warboss",
		"layout": "normal",
		"type_line": "Creature — Goblin Soldier",
		"mana_cost": "{2}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Mentor"
		],
		"oracle_text": "Mentor (Whenever this creature attacks, put a +1/+1 counter on target attacking creature with lesser power.)\nAt the beginning of combat on your turn, create a 1/1 red Goblin creature token. That token gains haste until end of turn and attacks this combat if able.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "79fb848f-e21a-45f7-93d0-f9abdecf2498",
		"oracle_id": "f92aaa00-6ece-4033-b3df-b2fc2c4718d9",
		"name": "Leyline Tyrant",
		"layout": "normal",
		"type_line": "Creature — Dragon",
		"mana_cost": "{2}{R}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nYou don't lose unspent red mana as steps and phases end.\nWhen this creature dies, you may pay any amount of {R}. When you do, it deals that much damage to any target.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "21775491-53e7-4654-8d23-54d0acd89299",
		"oracle_id": "8d286376-f386-43ab-a9bd-8478fb9e2497",
		"name": "Light Up the Stage",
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
		"keywords": [
			"Spectacle"
		],
		"oracle_text": "Spectacle {R} (You may cast this spell for its spectacle cost rather than its mana cost if an opponent lost life this turn.)\nExile the top two cards of your library. Until the end of your next turn, you may play those cards."
	},
	{
		"id": "5607e6b2-ae16-4783-9054-71adcde71e2e",
		"oracle_id": "5b6f655b-1518-4ab1-8765-3f549819ef3b",
		"name": "Light of Hope",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [],
		"oracle_text": "Choose one —\n• You gain 4 life.\n• Destroy target enchantment.\n• Put a +1/+1 counter on target creature."
	},
	{
		"id": "659ef698-96ea-4fa9-b63c-0da93a2d1e78",
		"oracle_id": "ca204b66-8d0c-431a-8d34-282f7c2d17da",
		"name": "Lightning Greaves",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature has haste and shroud. (It can't be the target of spells or abilities.)\nEquip {0}"
	},
	{
		"id": "4101e3fe-b0e7-4f0f-b9ac-9b61a4d628b3",
		"oracle_id": "800c258a-cfc4-4a54-a667-065ea8dea69e",
		"name": "Lightning Helix",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{R}{W}",
		"cmc": 2.0,
		"colors": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"oracle_text": "Lightning Helix deals 3 damage to any target and you gain 3 life."
	},
	{
		"id": "2371ee15-117f-48f2-a469-40e89e035fdf",
		"oracle_id": "e04560ea-f2bd-4cb7-8f65-3aa0dd58fbdf",
		"name": "Likeness Looter",
		"layout": "normal",
		"type_line": "Creature — Faerie Shapeshifter",
		"mana_cost": "{U}{B}",
		"cmc": 2.0,
		"colors": [
			"B",
			"U"
		],
		"color_identity": [
			"B",
			"U"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\n{T}: Draw a card, then discard a card.\n{X}: This creature becomes a copy of target creature card in your graveyard with mana value X, except it has flying and this ability. Activate only as a sorcery.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "ac406a70-f0d1-413d-86dd-060523cc80c4",
		"oracle_id": "50330e48-db74-4c5f-a0bc-f9a8607e8f31",
		"name": "Lion Sash",
		"layout": "normal",
		"type_line": "Artifact Creature — Equipment Cat",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Reconfigure"
		],
		"oracle_text": "{W}: Exile target card from a graveyard. If it was a permanent card, put a +1/+1 counter on this permanent.\nEquipped creature gets +1/+1 for each +1/+1 counter on this Equipment.\nReconfigure {2} ({2}: Attach to target creature you control; or unattach from a creature. Reconfigure only as a sorcery. While attached, this isn't a creature.)",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "b1b30129-70d9-40f2-94c1-536bf7b8012c",
		"oracle_id": "8ad91f64-ccab-4edc-bd54-b2ee9267d614",
		"name": "Lotus Cobra",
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
			"Landfall"
		],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "Landfall — Whenever a land you control enters, add one mana of any color.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "1ead2166-a7ca-49cb-bf93-2f59c37b4cb9",
		"oracle_id": "77eb2374-44a0-4383-b229-edc116c7d835",
		"name": "Loxodon Restorer",
		"layout": "normal",
		"type_line": "Creature — Elephant Cleric",
		"mana_cost": "{4}{W}{W}",
		"cmc": 6.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Convoke"
		],
		"oracle_text": "Convoke (Your creatures can help cast this spell. Each creature you tap while casting this spell pays for {1} or one mana of that creature's color.)\nWhen this creature enters, you gain 4 life.",
		"power": "3",
		"toughness": "4"
	},
	{
		"id": "5d471de4-a7b2-4e13-9492-3fa94f5867ac",
		"oracle_id": "2c006a63-0550-4a87-a5fe-f4247857271c",
		"name": "Luminous Bonds",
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
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nEnchanted creature can't attack or block."
	},
	{
		"id": "5cfcf83f-089c-4e35-855e-b61b98bb1cd8",
		"oracle_id": "c657626f-7444-4c26-842c-dda9b9656fa3",
		"name": "Mabel's Mettle",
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
		"keywords": [],
		"oracle_text": "Target creature gets +2/+2 until end of turn. Up to one other target creature gets +1/+1 until end of turn."
	},
	{
		"id": "01f9de40-af40-4b94-8517-da9f12fb61c4",
		"oracle_id": "881c3dd4-49df-48c3-b514-509990332e25",
		"name": "Mace of the Valiant",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +1/+1 for each charge counter on this Equipment and has vigilance. (Attacking doesn't cause it to tap.)\nWhenever a creature you control enters, put a charge counter on this Equipment.\nEquip {3}"
	},
	{
		"id": "ecf1f24f-d910-4ec6-95d2-0ecaf9f051aa",
		"oracle_id": "487485a6-cf79-48c0-bea9-0ec6b3ee253c",
		"name": "Magistrate's Scepter",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"oracle_text": "{4}, {T}: Put a charge counter on this artifact.\n{T}, Remove three charge counters from this artifact: Take an extra turn after this one."
	},
	{
		"id": "4981dc79-4efd-40e1-9fc1-c08e284aff22",
		"oracle_id": "2a3b29c3-f69d-4671-8907-600d21528153",
		"name": "Magmatic Hellkite",
		"layout": "normal",
		"type_line": "Creature — Dragon",
		"mana_cost": "{2}{R}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhen this creature enters, destroy target nonbasic land an opponent controls. Its controller searches their library for a basic land card, puts it onto the battlefield tapped with a stun counter on it, then shuffles. (If a permanent with a stun counter would become untapped, remove one from it instead.)",
		"power": "4",
		"toughness": "5"
	},
	{
		"id": "f77e5423-5e90-4617-96cc-96ed7e98e522",
		"oracle_id": "5779d9b2-4de1-4aa4-a56d-0da05146743a",
		"name": "Majestic Metamorphosis",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{2}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [],
		"oracle_text": "Until end of turn, target artifact or creature becomes a 4/4 Angel artifact creature and gains flying.\nDraw a card."
	},
	{
		"id": "bbbd64da-6071-49f4-87aa-066209ec1ae9",
		"oracle_id": "3a3cb6fe-24ef-4c09-8ff8-f303fc472a8b",
		"name": "Malakir Blood-Priest",
		"layout": "normal",
		"type_line": "Creature — Vampire Cleric",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "When this creature enters, each opponent loses X life and you gain X life, where X is the number of creatures in your party. (Your party consists of up to one each of Cleric, Rogue, Warrior, and Wizard.)",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "70861692-1eb2-4cb1-8d7f-b881386c37d1",
		"oracle_id": "4fbaf052-a8c3-4395-8f40-0cb3a10d5ccd",
		"name": "Malakir Cullblade",
		"layout": "normal",
		"type_line": "Creature — Vampire Warrior",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Whenever a creature an opponent controls dies, put a +1/+1 counter on this creature.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "aac46277-1980-40aa-8356-dd283bda297b",
		"oracle_id": "df77cb98-e3c6-4927-99d5-c3380641f356",
		"name": "Mammoth Spider",
		"layout": "normal",
		"type_line": "Creature — Spider",
		"mana_cost": "{4}{G}",
		"cmc": 5.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Reach"
		],
		"oracle_text": "Reach (This creature can block creatures with flying.)",
		"power": "3",
		"toughness": "5"
	},
	{
		"id": "0a559655-0967-41b9-8248-170f95c05f84",
		"oracle_id": "f426aa1a-e1dc-4563-b450-2e23d6bd980b",
		"name": "Manaform Hellkite",
		"layout": "normal",
		"type_line": "Creature — Dragon",
		"mana_cost": "{2}{R}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhenever you cast a noncreature spell, create an X/X red Dragon Illusion creature token with flying and haste, where X is the amount of mana spent to cast that spell. Exile that token at the beginning of the next end step.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "f84667e2-7d9e-478c-826c-9701ad02b594",
		"oracle_id": "bd47398d-da35-4a09-8754-771af91b14f4",
		"name": "Manaweft Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "Sliver creatures you control have \"{T}: Add one mana of any color.\"",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "8ccfeffc-dc19-404a-81ef-1cd13a1ad50d",
		"oracle_id": "0c26ab0d-80f6-4e5b-9d0e-af17c1519583",
		"name": "March of the Multitudes",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{X}{G}{W}{W}",
		"cmc": 3.0,
		"colors": [
			"G",
			"W"
		],
		"color_identity": [
			"G",
			"W"
		],
		"keywords": [
			"Convoke"
		],
		"oracle_text": "Convoke (Your creatures can help cast this spell. Each creature you tap while casting this spell pays for {1} or one mana of that creature's color.)\nCreate X 1/1 white Soldier creature tokens with lifelink."
	},
	{
		"id": "be2f4165-f87f-454b-b955-e4477c864e95",
		"oracle_id": "dd86d11f-0bd8-49a9-936d-e407ea2c1818",
		"name": "Mask of Immolation",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Equip"
		],
		"oracle_text": "When this Equipment enters, create a 1/1 red Elemental creature token, then attach this Equipment to it.\nEquipped creature has \"Sacrifice this creature: It deals 1 damage to any target.\"\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "255cdc39-6ad8-4831-9718-6712cb17654c",
		"oracle_id": "ffce416c-90c6-43ed-9019-e5a32accad6d",
		"name": "Master Symmetrist",
		"layout": "normal",
		"type_line": "Creature — Rhino Druid",
		"mana_cost": "{2}{G}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Reach"
		],
		"oracle_text": "Reach\nWhenever a creature you control with power equal to its toughness attacks, it gains trample until end of turn.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "213dd8d4-4be1-40ce-88a2-962056903282",
		"oracle_id": "088a1f56-198c-41a1-b244-ec1c7a771041",
		"name": "Maul of the Skyclaves",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Equip"
		],
		"oracle_text": "When this Equipment enters, attach it to target creature you control.\nEquipped creature gets +2/+2 and has flying and first strike.(It deals combat damage before creatures without first strike.)\nEquip {2}{W}{W}"
	},
	{
		"id": "508b7411-09e5-4990-88ca-649321dd62b5",
		"oracle_id": "f1eb489d-104c-4801-b6d2-3f1a7ee73a75",
		"name": "Mechtitan Core",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"keywords": [
			"Crew"
		],
		"oracle_text": "{5}, Exile this Vehicle and four other artifact creatures and/or Vehicles you control: Create Mechtitan, a legendary 10/10 Construct artifact creature token with flying, vigilance, trample, lifelink, and haste that's all colors. When that token leaves the battlefield, return all cards exiled with this Vehicle except this card to the battlefield tapped under their owners' control.\nCrew 2",
		"power": "2",
		"toughness": "4"
	},
	{
		"id": "994d903b-0d54-4af4-898f-213e716e9ed4",
		"oracle_id": "a74494ef-aa35-4830-9b4c-47bff5270efc",
		"name": "Memorial to Unity",
		"layout": "normal",
		"type_line": "Land",
		"mana_cost": "",
		"cmc": 0.0,
		"color_identity": [
			"G"
		],
		"produced_mana": [
			"G"
		],
		"oracle_text": "This land enters tapped.\n{T}: Add {G}.\n{2}{G}, {T}, Sacrifice this land: Look at the top five cards of your library. You may reveal a creature card from among them and put it into your hand. Then put the rest on the bottom of your library in a random order."
	},
	{
		"id": "bb8fcaa7-3430-4de1-854a-77b7bef59864",
		"oracle_id": "5d2ccaa4-4815-4987-889f-d08c4d1e7a8e",
		"name": "Merfolk Skydiver",
		"layout": "normal",
		"type_line": "Creature — Merfolk Mutant",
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
		"keywords": [
			"Flying",
			"Proliferate"
		],
		"oracle_text": "Flying\nWhen this creature enters, put a +1/+1 counter on target creature you control.\n{3}{G}{U}: Proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "e3e2218b-7472-49fa-8b85-590586f293bf",
		"oracle_id": "2518a4f2-607f-41bb-9389-2009138d6b09",
		"name": "Metamorphic Alteration",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nAs this Aura enters, choose a creature.\nEnchanted creature is a copy of the chosen creature."
	},
	{
		"id": "95bea61d-986c-4e01-a82d-25e47986375e",
		"oracle_id": "e8c7566d-7cc0-48af-a986-83223ec7e06c",
		"name": "Midnight Reaper",
		"layout": "normal",
		"type_line": "Creature — Zombie Knight",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "Whenever a nontoken creature you control dies, this creature deals 1 damage to you and you draw a card.",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "7e955e57-0389-41eb-8cba-4b5f45a914a6",
		"oracle_id": "3212e47a-5492-4c50-9d4a-6ea562f1a6e1",
		"name": "Millstone",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Mill"
		],
		"oracle_text": "{2}, {T}: Target player mills two cards."
	},
	{
		"id": "1a11d307-2b4a-413d-802b-77926f71bfc0",
		"oracle_id": "009a4073-5946-4131-928c-c5c373745344",
		"name": "Mindlink Mech",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{2}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Flying",
			"Crew"
		],
		"oracle_text": "Flying\nWhenever this Vehicle becomes crewed for the first time each turn, until end of turn, this Vehicle becomes a copy of target nonlegendary creature that crewed it this turn, except it's 4/3, it's a Vehicle artifact in addition to its other types, and it has flying.\nCrew 1",
		"power": "4",
		"toughness": "3"
	},
	{
		"id": "1a89e0cb-8021-4fe7-80a3-1773d3b2e50b",
		"oracle_id": "f20f27d1-2c50-41d5-b1af-44a0e7ca2e00",
		"name": "Mindwrack Harpy",
		"layout": "normal",
		"type_line": "Enchantment Creature — Harpy",
		"mana_cost": "{3}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Flying",
			"Mill"
		],
		"oracle_text": "Flying\nAt the beginning of combat on your turn, each player mills three cards.",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "56086ccd-a628-435b-a7af-ca28d89276da",
		"oracle_id": "fe69d9bd-2a60-4b33-a0d8-1ca18c2b6705",
		"name": "Mirran Crusader",
		"layout": "normal",
		"type_line": "Creature — Human Knight",
		"mana_cost": "{1}{W}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Protection",
			"Double strike"
		],
		"oracle_text": "Double strike, protection from black and from green",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "e7624e84-93ce-4983-8624-ebc934cab67f",
		"oracle_id": "57f2858e-5793-41fc-9bbb-1fdd3b99fe79",
		"name": "Mirror Shield",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +0/+2 and has hexproof and \"Whenever a creature with deathtouch blocks or becomes blocked by this creature, destroy that creature.\"\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "543b3f69-19be-494b-928f-e16b92560e35",
		"oracle_id": "40057917-4a88-4316-bc5b-efc0ada1ddff",
		"name": "Moat Piranhas",
		"layout": "normal",
		"type_line": "Creature — Fish",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Defender"
		],
		"oracle_text": "Defender (This creature can't attack.)",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "da443378-f5cb-4240-9524-2c40ec17c933",
		"oracle_id": "14ef5aa4-5f61-4fbd-9a8d-35920c40ec25",
		"name": "Mobile Garrison",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"keywords": [
			"Crew"
		],
		"oracle_text": "Whenever this Vehicle attacks, untap another target artifact or creature you control.\nCrew 2 (Tap any number of creatures you control with total power 2 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "3",
		"toughness": "4"
	},
	{
		"id": "c7921b97-083b-480a-a7df-f2ab82e6f8fb",
		"oracle_id": "eb2094cf-b4be-4f52-8615-e179ef7c741d",
		"name": "Mobilized District",
		"layout": "normal",
		"type_line": "Land",
		"mana_cost": "",
		"cmc": 0.0,
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}.\n{4}: This land becomes a 3/3 Citizen creature with vigilance until end of turn. It's still a land. This ability costs {1} less to activate for each legendary creature and planeswalker you control."
	},
	{
		"id": "3a163ec7-4c9a-4d45-965c-e5ddeb07a3e0",
		"oracle_id": "48edac92-0dd8-4274-bf1b-122243770540",
		"name": "Moldgraf Millipede",
		"layout": "normal",
		"type_line": "Creature — Insect Horror",
		"mana_cost": "{4}{G}",
		"cmc": 5.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Mill"
		],
		"oracle_text": "When this creature enters, mill three cards, then put a +1/+1 counter on this creature for each creature card in your graveyard. (To mill three cards, put the top three cards of your library into your graveyard.)",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "0bc29ce4-1741-477b-8c25-040e30e5dd24",
		"oracle_id": "a167d593-cded-43e1-b9bb-2287dbd0cbec",
		"name": "Moment of Heroism",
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
		"keywords": [],
		"oracle_text": "Target creature gets +2/+2 and gains lifelink until end of turn. (Damage dealt by the creature also causes its controller to gain that much life.)"
	},
	{
		"id": "91653edc-9895-461a-a155-13c15b7a7e90",
		"oracle_id": "61c2a2cb-6424-4a20-81fb-f8e15a8f95ce",
		"name": "Moonveil Regent",
		"layout": "normal",
		"type_line": "Creature — Dragon",
		"mana_cost": "{3}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhenever you cast a spell, you may discard your hand. If you do, draw a card for each of that spell's colors.\nWhen this creature dies, it deals X damage to any target, where X is the number of colors among permanents you control.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "08838865-a9b6-4323-96a2-0d3a7aba9d3d",
		"oracle_id": "322f44f0-e6da-4ee0-b474-e7d5e9a461c5",
		"name": "Morbid Opportunist",
		"layout": "normal",
		"type_line": "Creature — Human Rogue",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Whenever one or more other creatures die, draw a card. This ability triggers only once each turn.",
		"power": "1",
		"toughness": "3"
	},
	{
		"id": "a4d35ec4-0e0d-4611-8ad9-39d2c8a2ad6e",
		"oracle_id": "7d6f6ee4-77c2-4986-91c7-7dee962fc1a7",
		"name": "Moss Viper",
		"layout": "normal",
		"type_line": "Creature — Snake",
		"mana_cost": "{G}",
		"cmc": 1.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Deathtouch"
		],
		"oracle_text": "Deathtouch",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "c23139d4-0db5-4683-8d49-f4600fbe29e2",
		"oracle_id": "28cc015f-1f3e-417a-9762-de25109fee5c",
		"name": "Mosscoat Goriak",
		"layout": "normal",
		"type_line": "Creature — Beast",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Vigilance"
		],
		"oracle_text": "Vigilance",
		"power": "2",
		"toughness": "4"
	},
	{
		"id": "e70b3b78-9bdc-449b-82a9-c2fc3dd7f120",
		"oracle_id": "ca7964a1-b4ce-412b-bcae-e0dfbb95389a",
		"name": "Murasa Rootgrazer",
		"layout": "normal",
		"type_line": "Creature — Beast",
		"mana_cost": "{G}{W}",
		"cmc": 2.0,
		"colors": [
			"G",
			"W"
		],
		"color_identity": [
			"G",
			"W"
		],
		"keywords": [
			"Vigilance"
		],
		"oracle_text": "Vigilance\n{T}: You may put a basic land card from your hand onto the battlefield.\n{T}: Return target basic land you control to its owner's hand.",
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "dd239710-62ef-43b5-aea2-e82bb385744d",
		"oracle_id": "1080c5b5-6651-4c6a-93e6-099fbe389e26",
		"name": "Murderous Rider // Swift End",
		"layout": "adventure",
		"type_line": "Creature — Zombie Knight // Instant — Adventure",
		"mana_cost": "{1}{B}{B} // {1}{B}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Lifelink"
		],
		"power": "2",
		"toughness": "3",
		"card_faces": [
			{
				"name": "Murderous Rider",
				"mana_cost": "{1}{B}{B}",
				"type_line": "Creature — Zombie Knight",
				"oracle_text": "Lifelink\nWhen this creature dies, put it on the bottom of its owner's library.",
				"power": "2",
				"toughness": "3"
			},
			{
				"name": "Swift End",
				"mana_cost": "{1}{B}{B}",
				"type_line": "Instant — Adventure",
				"oracle_text": "Destroy target creature or planeswalker. You lose 2 life. (Then exile this card. You may cast the creature later from exile.)"
			}
		]
	},
	{
		"id": "064a2fe8-0867-420f-b35c-71c3231a73ed",
		"oracle_id": "6b3cc59a-7ea5-4eb5-9bf9-5a9c07f80e2b",
		"name": "Mutavault",
		"layout": "normal",
		"type_line": "Land",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}.\n{1}: This land becomes a 2/2 creature with all creature types until end of turn. It's still a land."
	},
	{
		"id": "19c7d89a-2b02-4faa-83cf-7dcf7faf6c4a",
		"oracle_id": "6abf433e-27da-4abb-b262-3af792a1db23",
		"name": "Myr Convert",
		"layout": "normal",
		"type_line": "Artifact Creature — Phyrexian Myr",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"keywords": [
			"Toxic"
		],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "Toxic 1 (Players dealt combat damage by this creature also get a poison counter.)\n{T}, Pay 2 life: Add one mana of any color.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "304e1f3d-d2a3-4e50-91a6-29fc4c6d478e",
		"oracle_id": "645b5784-a6f7-4cf3-966a-e1a51420b96b",
		"name": "Mystic Skyfish",
		"layout": "normal",
		"type_line": "Creature — Fish",
		"mana_cost": "{2}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Whenever you draw your second card each turn, this creature gains flying until end of turn.",
		"power": "3",
		"toughness": "1"
	},
	{
		"id": "81690a2f-29a7-4476-a245-e6c8a9d19757",
		"oracle_id": "5a73d439-bd78-42e1-90ae-eedd30536881",
		"name": "Nadir Kraken",
		"layout": "normal",
		"type_line": "Creature — Kraken",
		"mana_cost": "{1}{U}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Whenever you draw a card, you may pay {1}. If you do, put a +1/+1 counter on this creature and create a 1/1 blue Tentacle creature token.",
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "9dc53504-0eab-4ed2-b498-d8a5267bd40f",
		"oracle_id": "66290104-ac65-4eb5-bf00-89b944249e07",
		"name": "Neriv, Heart of the Storm",
		"layout": "normal",
		"type_line": "Legendary Creature — Spirit Dragon",
		"mana_cost": "{1}{R}{W}{B}",
		"cmc": 4.0,
		"colors": [
			"B",
			"R",
			"W"
		],
		"color_identity": [
			"B",
			"R",
			"W"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nIf a creature you control that entered this turn would deal damage, it deals twice that much damage instead.",
		"power": "4",
		"toughness": "5"
	},
	{
		"id": "3d4d93de-85c6-4653-8ddd-d8bf21516d44",
		"oracle_id": "ab097f46-a7bf-4cf1-a96c-36b681fe79da",
		"name": "Nessian Hornbeetle",
		"layout": "normal",
		"type_line": "Creature — Insect",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "At the beginning of combat on your turn, if you control another creature with power 4 or greater, put a +1/+1 counter on this creature.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "c25ad164-4076-496d-833c-d607391b1ac8",
		"oracle_id": "d27bb97d-286b-4947-8d7b-443e4df93319",
		"name": "Nesting Grounds",
		"layout": "normal",
		"type_line": "Land",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}.\n{1}, {T}: Move a counter from target permanent you control onto a second target permanent. Activate only as a sorcery."
	},
	{
		"id": "07c95074-32c8-426e-b615-8ad5427c6c1c",
		"oracle_id": "0ddb3fa0-447c-40c5-928a-541f3d543014",
		"name": "Netcaster Spider",
		"layout": "normal",
		"type_line": "Creature — Spider",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Reach"
		],
		"oracle_text": "Reach (This creature can block creatures with flying.)\nWhenever this creature blocks a creature with flying, this creature gets +2/+0 until end of turn.",
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "83731072-3c9f-4e47-802c-b54a59b865f8",
		"oracle_id": "c45e96cb-2539-4e00-9fff-782a182c2f4b",
		"name": "Nezahal, Primal Tide",
		"layout": "normal",
		"type_line": "Legendary Creature — Elder Dinosaur",
		"mana_cost": "{5}{U}{U}",
		"cmc": 7.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [],
		"oracle_text": "This spell can't be countered.\nYou have no maximum hand size.\nWhenever an opponent casts a noncreature spell, draw a card.\nDiscard three cards: Exile Nezahal. Return it to the battlefield tapped under its owner's control at the beginning of the next end step.",
		"power": "7",
		"toughness": "7"
	},
	{
		"id": "b0c175f4-7a4e-4530-b129-62d4b5899695",
		"oracle_id": "653010bc-45af-427e-a294-e0cc28d31821",
		"name": "Nissa's Expedition",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{4}{G}",
		"cmc": 5.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Convoke"
		],
		"oracle_text": "Convoke (Your creatures can help cast this spell. Each creature you tap while casting this spell pays for {1} or one mana of that creature's color.)\nSearch your library for up to two basic land cards, put them onto the battlefield tapped, then shuffle."
	},
	{
		"id": "09cb553c-58c1-4cfd-b441-297b5f09b263",
		"oracle_id": "6f143c8f-cb5c-4abc-a01b-b6813f5a524c",
		"name": "Norika Yamazaki, the Poet",
		"layout": "normal",
		"type_line": "Legendary Creature — Human Samurai",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Vigilance"
		],
		"oracle_text": "Vigilance\nWhenever a Samurai or Warrior you control attacks alone, you may cast target enchantment card from your graveyard this turn.",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "1d97436e-329a-49a4-a7c9-671ec9ba90cc",
		"oracle_id": "116ee88e-9e13-4f21-bc6a-efa994b5bf75",
		"name": "Obsessive Search",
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
		"keywords": [
			"Madness"
		],
		"oracle_text": "Draw a card.\nMadness {U} (If you discard this card, discard it into exile. When you do, cast it for its madness cost or put it into your graveyard.)"
	},
	{
		"id": "49998b89-61ae-4b10-903b-9eb24ce50d4b",
		"oracle_id": "c834c4b5-c122-4c63-81c7-884ca4c0dc3b",
		"name": "Ogre Battledriver",
		"layout": "normal",
		"type_line": "Creature — Ogre Warrior",
		"mana_cost": "{2}{R}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "Whenever another creature you control enters, that creature gets +2/+0 and gains haste until end of turn. (It can attack and {T} this turn.)",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "41c2a75f-29bc-4ffd-a2db-d13f1d020a04",
		"oracle_id": "f43584de-4f60-46e6-9e6b-e704bc3ecd59",
		"name": "On Serra's Wings",
		"layout": "normal",
		"type_line": "Legendary Enchantment — Aura",
		"mana_cost": "{3}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nEnchanted creature is legendary, gets +1/+1, and has flying, vigilance, and lifelink."
	},
	{
		"id": "f1de6f4a-ec3f-4bdb-902f-2e04f36ad7f4",
		"oracle_id": "713332c1-5bd8-400f-bfff-c1ca0697a043",
		"name": "Opt",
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
		"keywords": [
			"Scry"
		],
		"oracle_text": "Scry 1. (Look at the top card of your library. You may put that card on the bottom.)\nDraw a card."
	},
	{
		"id": "fd9e5b05-11b5-46fc-a1c8-484f41a0cee6",
		"oracle_id": "48b84b58-1a06-4bb4-be1f-ad3ca69e66dc",
		"name": "Orazca Relic",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Ascend"
		],
		"produced_mana": [
			"C"
		],
		"oracle_text": "Ascend (If you control ten or more permanents, you get the city's blessing for the rest of the game.)\n{T}: Add {C}.\n{T}, Sacrifice this artifact: You gain 3 life and draw a card. Activate only if you have the city's blessing."
	},
	{
		"id": "8cbcebc2-e0f7-452a-9698-73e651095256",
		"oracle_id": "2db17cfc-0947-407f-bd53-d64a48eec314",
		"name": "Order of Midnight // Alter Fate",
		"layout": "adventure",
		"type_line": "Creature — Human Knight // Sorcery — Adventure",
		"mana_cost": "{1}{B} // {1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Flying"
		],
		"power": "2",
		"toughness": "2",
		"card_faces": [
			{
				"name": "Order of Midnight",
				"mana_cost": "{1}{B}",
				"type_line": "Creature — Human Knight",
				"oracle_text": "Flying\nThis creature can't block.",
				"power": "2",
				"toughness": "2"
			},
			{
				"name": "Alter Fate",
				"mana_cost": "{1}{B}",
				"type_line": "Sorcery — Adventure",
				"oracle_text": "Return target creature card from your graveyard to your hand. (Then exile this card. You may cast the creature later from exile.)"
			}
		]
	},
	{
		"id": "2ac24ccd-8db0-4c93-9542-0eac3b369d61",
		"oracle_id": "8291bc2e-ef58-4bd4-b261-b587142bbb1c",
		"name": "Ornery Dilophosaur",
		"layout": "normal",
		"type_line": "Creature — Dinosaur",
		"mana_cost": "{3}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Deathtouch"
		],
		"oracle_text": "Deathtouch (Any amount of damage this deals to a creature is enough to destroy it.)\nWhenever this creature attacks, if you control a creature with power 4 or greater, this creature gets +2/+2 until end of turn.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "90894726-1940-4291-a05c-b85cefbfa344",
		"oracle_id": "de3dcb5d-775a-479f-99f5-d1883ed9b1b5",
		"name": "Orzhov Signet",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"color_identity": [
			"B",
			"W"
		],
		"produced_mana": [
			"B",
			"W"
		],
		"oracle_text": "{1}, {T}: Add {W}{B}."
	},
	{
		"id": "fef1803f-1a14-407c-9bb4-bfb9493d114f",
		"oracle_id": "c3436d70-230c-4bda-b7da-935a270f135f",
		"name": "Outflank",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Outflank deals damage to target attacking or blocking creature equal to the number of creatures you control."
	},
	{
		"id": "20411aa0-f87b-49dd-b943-ca82d59db185",
		"oracle_id": "345de988-4d26-4400-8202-225968db370f",
		"name": "Ovalchase Dragster",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{4}",
		"cmc": 4.0,
		"keywords": [
			"Haste",
			"Crew",
			"Trample"
		],
		"oracle_text": "Trample, haste\nCrew 1 (Tap any number of creatures you control with total power 1 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "6",
		"toughness": "1"
	},
	{
		"id": "cec16eaa-ae9c-4301-a813-3db0328ca270",
		"oracle_id": "9e104718-1f74-4414-977a-82def93b5a8e",
		"name": "Overgrown Armasaur",
		"layout": "normal",
		"type_line": "Creature — Dinosaur",
		"mana_cost": "{3}{G}{G}",
		"cmc": 5.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Enrage"
		],
		"oracle_text": "Enrage — Whenever this creature is dealt damage, create a 1/1 green Saproling creature token.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "e1aaf8b5-a857-454a-a666-44b845e9b7e5",
		"oracle_id": "caeaad5e-2d68-481c-9a35-c2c3b345963d",
		"name": "Overwhelm",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{5}{G}{G}",
		"cmc": 7.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Convoke"
		],
		"oracle_text": "Convoke (Your creatures can help cast this spell. Each creature you tap while casting this spell pays for {1} or one mana of that creature's color.)\nCreatures you control get +3/+3 until end of turn."
	},
	{
		"id": "7177431e-5cc4-4ecd-8848-f51903289072",
		"oracle_id": "f308a1de-94a6-4f9f-8f46-6f2018959b40",
		"name": "Oxidda Finisher",
		"layout": "normal",
		"type_line": "Creature — Ogre Rebel",
		"mana_cost": "{5}{R}{R}",
		"cmc": 7.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Affinity",
			"Trample"
		],
		"oracle_text": "Affinity for Equipment (This spell costs {1} less to cast for each Equipment you control.)\nTrample",
		"power": "7",
		"toughness": "5"
	},
	{
		"id": "c64fe85b-e471-489a-8c38-2357da1c7969",
		"oracle_id": "cef64ec6-cdfb-42a4-9a4a-3ef5448e93fc",
		"name": "Oxidda Scrapmelter",
		"layout": "normal",
		"type_line": "Creature — Beast",
		"mana_cost": "{3}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "When this creature enters, destroy target artifact.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "f252e55c-03ee-44f7-ae07-067ace8e49ed",
		"oracle_id": "873abbf4-c9b5-4b8f-8cd0-613cf3b9b1d5",
		"name": "Peek",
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
		"keywords": [],
		"oracle_text": "Look at target player's hand.\nDraw a card."
	},
	{
		"id": "247c362c-bf21-4bca-89d4-54eb60806f10",
		"oracle_id": "fe3b0393-dc50-4fa6-9b3f-1175a6a825e4",
		"name": "Peerless Samurai",
		"layout": "normal",
		"type_line": "Creature — Human Samurai",
		"mana_cost": "{2}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Menace"
		],
		"oracle_text": "Menace (This creature can't be blocked except by two or more creatures.)\nWhenever a Samurai or Warrior you control attacks alone, the next spell you cast this turn costs {1} less to cast.",
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "4c8b4f64-244c-4944-b23f-c383039d9767",
		"oracle_id": "83cf4235-eb4e-4c55-839a-f2740d41ed5e",
		"name": "Pestermite",
		"layout": "normal",
		"type_line": "Creature — Faerie Rogue",
		"mana_cost": "{2}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Flying",
			"Flash"
		],
		"oracle_text": "Flash\nFlying\nWhen this creature enters, you may tap or untap target permanent.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "ed46aa9c-bcf1-4853-abbe-8bae3499aa2d",
		"oracle_id": "39940633-ef64-408e-ae8f-ade201fe7f06",
		"name": "Pestilent Wolf",
		"layout": "normal",
		"type_line": "Creature — Wolf",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "{2}{G}: This creature gains deathtouch until end of turn.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "37dc4676-5e8e-4ce8-a7f7-8cb956bd5a10",
		"oracle_id": "d3a5a830-cd14-49da-9412-c50049c74c92",
		"name": "Phyrexian Fleshgorger",
		"layout": "prototype",
		"type_line": "Artifact Creature — Phyrexian Wurm",
		"mana_cost": "{7}",
		"cmc": 7.0,
		"color_identity": [
			"B"
		],
		"keywords": [
			"Lifelink",
			"Menace",
			"Ward",
			"Prototype"
		],
		"oracle_text": "Prototype {1}{B}{B} — 3/3 (You may cast this spell with different mana cost, color, and size. It keeps its abilities and types.)\nMenace, lifelink\nWard—Pay life equal to this creature's power.",
		"power": "7",
		"toughness": "5"
	},
	{
		"id": "81472abd-8a5e-4184-8aa2-6d860fa40af4",
		"oracle_id": "a3925dfd-62b0-44ef-8545-7bee92cad5a2",
		"name": "Phyrexian Gargantua",
		"layout": "normal",
		"type_line": "Creature — Phyrexian Horror",
		"mana_cost": "{4}{B}{B}",
		"cmc": 6.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "When this creature enters, you draw two cards and you lose 2 life.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "67a9c38b-6b3a-4056-a87c-fc48446f854f",
		"oracle_id": "41820f91-27cf-41c0-bb5e-9adf6845a6a4",
		"name": "Phyrexian Obliterator",
		"layout": "normal",
		"type_line": "Creature — Phyrexian Horror",
		"mana_cost": "{B}{B}{B}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Trample"
		],
		"oracle_text": "Trample\nWhenever a source deals damage to this creature, that source's controller sacrifices that many permanents of their choice.",
		"power": "5",
		"toughness": "5"
	},
	{
		"id": "a9861fb3-6722-43b8-bf0a-af6dd166e59d",
		"oracle_id": "e409c9be-0c9a-43c3-adb4-8c47afc1d551",
		"name": "Phyrexian Rager",
		"layout": "normal",
		"type_line": "Creature — Phyrexian Horror",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "When this creature enters, you draw a card and you lose 1 life.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "28f4e755-7448-4a06-b76f-d4a03e06ccbc",
		"oracle_id": "786b3657-b595-4b38-83f2-d40915e51e2b",
		"name": "Phyrexian Revoker",
		"layout": "normal",
		"type_line": "Artifact Creature — Phyrexian Horror",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"oracle_text": "As this creature enters, choose a nonland card name.\nActivated abilities of sources with the chosen name can't be activated.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "0261b9b1-c6a9-4dcb-af87-8e948e686e23",
		"oracle_id": "9af4a832-d634-47aa-91ed-79d44fe08864",
		"name": "Pick Your Poison",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{G}",
		"cmc": 1.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "Choose one —\n• Each opponent sacrifices an artifact of their choice.\n• Each opponent sacrifices an enchantment of their choice.\n• Each opponent sacrifices a creature with flying of their choice."
	},
	{
		"id": "5ebac73a-1ecf-4e6d-87b1-ea560bfeb064",
		"oracle_id": "22d82f4c-2896-477e-8d20-8fe43acd4ba2",
		"name": "Picklock Prankster // Free the Fae",
		"layout": "adventure",
		"type_line": "Creature — Faerie Rogue // Instant — Adventure",
		"mana_cost": "{1}{U} // {1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Flying",
			"Vigilance",
			"Mill"
		],
		"power": "1",
		"toughness": "3",
		"card_faces": [
			{
				"name": "Picklock Prankster",
				"mana_cost": "{1}{U}",
				"type_line": "Creature — Faerie Rogue",
				"oracle_text": "Flying, vigilance",
				"power": "1",
				"toughness": "3"
			},
			{
				"name": "Free the Fae",
				"mana_cost": "{1}{U}",
				"type_line": "Instant — Adventure",
				"oracle_text": "Mill four cards. Then put an instant, sorcery, or Faerie card from among the milled cards into your hand."
			}
		]
	},
	{
		"id": "7292b7cd-78bf-4566-aeb1-3d36b37dfe19",
		"oracle_id": "bdf4c82b-b3bd-4d57-8c2c-c99f1270577a",
		"name": "Piece It Together",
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
		"keywords": [
			"Intensity"
		],
		"oracle_text": "Starting intensity 1\nDraw a card. If Piece It Together's intensity is 4, instead take an extra turn after this one.\nCards you own named Piece It Together intensify by 1."
	},
	{
		"id": "7d509f73-cd62-4116-9652-0ed801ed8b36",
		"oracle_id": "6ee2a7ba-a676-4d05-b214-7db52e41afe7",
		"name": "Pillardrop Warden",
		"layout": "normal",
		"type_line": "Creature — Spirit Dwarf",
		"mana_cost": "{3}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Reach"
		],
		"oracle_text": "Reach\n{2}, {T}, Sacrifice this creature: Return target instant or sorcery card from your graveyard to your hand. Activate only as a sorcery.",
		"power": "1",
		"toughness": "5"
	},
	{
		"id": "fbd306cf-6625-4414-b9e5-4b909bb1bb13",
		"oracle_id": "86e2bbdd-a788-4f76-9ebb-ef48d9bc9dcf",
		"name": "Pitchburn Devils",
		"layout": "normal",
		"type_line": "Creature — Devil",
		"mana_cost": "{4}{R}",
		"cmc": 5.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "When this creature dies, it deals 3 damage to any target.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "2375d88b-b49f-43b2-a4cd-bfa2c9faa879",
		"oracle_id": "9c58d241-4d9f-4b46-b8ee-f4587f9acfd6",
		"name": "Plaza of Heroes",
		"layout": "normal",
		"type_line": "Land",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"B",
			"C",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "{T}: Add {C}.\n{T}: Add one mana of any color. Spend this mana only to cast a legendary spell.\n{T}: Add one mana of any color among legendary permanents you control.\n{3}, {T}, Exile this land: Target legendary creature gains hexproof and indestructible until end of turn."
	},
	{
		"id": "f07a1ddf-1240-4226-8a39-4c6fc6046f7e",
		"oracle_id": "828fe0c0-e280-4a8b-9e49-68cb34c2da97",
		"name": "Pollenbright Druid",
		"layout": "normal",
		"type_line": "Creature — Elf Druid",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Proliferate"
		],
		"oracle_text": "When this creature enters, choose one —\n• Put a +1/+1 counter on target creature.\n• Proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "299aa687-97a4-4fdd-8e73-2069e20fae43",
		"oracle_id": "05849bd6-8f38-4031-be2b-e2aa03beb8cc",
		"name": "Pongify",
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
		"oracle_text": "Destroy target creature. It can't be regenerated. Its controller creates a 3/3 green Ape creature token."
	},
	{
		"id": "876b7a46-02ca-4c67-90d6-96b2de5e26b4",
		"oracle_id": "38630f89-bc22-49b2-b97e-d31a5169decc",
		"name": "Pouncing Shoreshark",
		"layout": "mutate",
		"type_line": "Creature — Shark Beast",
		"mana_cost": "{4}{U}",
		"cmc": 5.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Mutate",
			"Flash"
		],
		"oracle_text": "Mutate {3}{U} (If you cast this spell for its mutate cost, put it over or under target non-Human creature you own. They mutate into the creature on top plus all abilities from under it.)\nFlash\nWhenever this creature mutates, you may return target creature an opponent controls to its owner's hand.",
		"power": "4",
		"toughness": "3"
	},
	{
		"id": "06206a5b-ea4b-4b15-b61f-e0543077d4fb",
		"oracle_id": "6b589e70-9c1d-48dd-a597-479959e692bf",
		"name": "Predatory Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "Sliver creatures you control get +1/+1.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "4073cbc6-11de-4d4a-bcd7-792f9b7c5219",
		"oracle_id": "99ed6e18-7f14-4ea8-baee-ad6c081388ff",
		"name": "Predatory Wurm",
		"layout": "normal",
		"type_line": "Creature — Wurm",
		"mana_cost": "{3}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Vigilance"
		],
		"oracle_text": "Vigilance (Attacking doesn't cause this creature to tap.)\nThis creature gets +2/+2 as long as you control a Garruk planeswalker.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "86318db6-0d57-4cab-8a53-14ce519c1b1d",
		"oracle_id": "ac641490-ca14-48d7-8cc4-b69ce984befa",
		"name": "Preordain",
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
		"keywords": [
			"Scry"
		],
		"oracle_text": "Scry 2, then draw a card. (To scry 2, look at the top two cards of your library, then put any number of them on the bottom and the rest on top in any order.)"
	},
	{
		"id": "3c8c721f-93b8-4c43-9054-2168f66726db",
		"oracle_id": "b3c12848-528d-4005-878f-4f950a07240a",
		"name": "Prey Upon",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{G}",
		"cmc": 1.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Fight"
		],
		"oracle_text": "Target creature you control fights target creature you don't control. (Each deals damage equal to its power to the other.)"
	},
	{
		"id": "8d047ce8-1efd-462a-88c3-db761fef7e16",
		"oracle_id": "2cb98ca9-d7bb-416b-a17e-ee5f8e4d78f2",
		"name": "Prismatic Ending",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{X}{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Converge"
		],
		"oracle_text": "Converge — Exile target nonland permanent if its mana value is less than or equal to the number of colors of mana spent to cast this spell."
	},
	{
		"id": "baac1604-379f-4f03-97ae-9ec10921167c",
		"oracle_id": "766787ef-654a-4544-b5d7-d2f96949edf1",
		"name": "Prized Unicorn",
		"layout": "normal",
		"type_line": "Creature — Unicorn",
		"mana_cost": "{3}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "All creatures able to block this creature do so.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "261d621b-4dc3-49a0-a08b-40618270bec6",
		"oracle_id": "134a9877-5cfb-4a2a-a0f0-930dce45f58b",
		"name": "Prophetic Prism",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "When this artifact enters, draw a card.\n{1}, {T}: Add one mana of any color."
	},
	{
		"id": "562c63c7-a21e-4afb-a74c-1e4b84d03c1f",
		"oracle_id": "e15e9024-0f84-4200-8105-c0863b2bfd45",
		"name": "Puppet Raiser",
		"layout": "normal",
		"type_line": "Creature — Zombie Wizard",
		"mana_cost": "{3}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Seek"
		],
		"oracle_text": "At the beginning of your end step, exile up to one target creature card from your graveyard. If you do, seek a creature card with mana value equal to the mana value of that card plus one. That card perpetually gains menace.",
		"power": "3",
		"toughness": "4"
	},
	{
		"id": "3988dc76-072c-4f43-849d-2e73c6f6ff58",
		"oracle_id": "5e8086d5-ea48-4555-b65a-a33d08ba4afd",
		"name": "Purging Stormbrood // Absorb Essence",
		"layout": "adventure",
		"type_line": "Creature — Dragon // Instant — Omen",
		"mana_cost": "{4}{B} // {1}{W}",
		"cmc": 5.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B",
			"W"
		],
		"keywords": [
			"Flying",
			"Ward"
		],
		"power": "4",
		"toughness": "4",
		"card_faces": [
			{
				"name": "Purging Stormbrood",
				"type_line": "Creature — Dragon",
				"mana_cost": "{4}{B}",
				"oracle_text": "Flying\nWard—Pay 2 life.\nWhen this creature enters, remove all counters from up to one target creature.",
				"power": "4",
				"toughness": "4"
			},
			{
				"name": "Absorb Essence",
				"type_line": "Instant — Omen",
				"mana_cost": "{1}{W}",
				"oracle_text": "Target creature gets +2/+2 and gains lifelink and hexproof until end of turn. (Then shuffle this card into its owner's library.)"
			}
		]
	},
	{
		"id": "f1ba925b-9216-4e37-814d-b061950b3998",
		"oracle_id": "6de2d53c-06e3-4c56-a5cf-c9cb2db42527",
		"name": "Pursued Whale",
		"layout": "normal",
		"type_line": "Creature — Whale",
		"mana_cost": "{5}{U}{U}",
		"cmc": 7.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [],
		"oracle_text": "When this creature enters, each opponent creates a 1/1 red Pirate creature token with \"This token can't block\" and \"Creatures you control attack each combat if able.\"\nSpells your opponents cast that target this creature cost {3} more to cast.",
		"power": "8",
		"toughness": "8"
	},
	{
		"id": "ad6ed9f1-2014-49e2-91c6-2b55c8d60cdc",
		"oracle_id": "9b271430-f53d-42d6-a547-2f286dd9bcb6",
		"name": "Putrefy",
		"layout": "normal",
		"type_line": "Instant",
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
		"oracle_text": "Destroy target artifact or creature. It can't be regenerated."
	},
	{
		"id": "ae9a8e44-f5de-497d-be48-adf1bcbaec97",
		"oracle_id": "691ba449-40e1-4976-8dab-9b1741ea37b8",
		"name": "Pyre of Heroes",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"oracle_text": "{2}, {T}, Sacrifice a creature: Search your library for a creature card that shares a creature type with the sacrificed creature and has mana value equal to 1 plus that creature's mana value. Put that card onto the battlefield, then shuffle. Activate only as a sorcery."
	},
	{
		"id": "d39e00aa-9af9-4e53-8540-3fb56009c9b4",
		"oracle_id": "178a79e2-64fd-4777-95fe-98b7834a642a",
		"name": "Quartzwood Crasher",
		"layout": "normal",
		"type_line": "Creature — Dinosaur Beast",
		"mana_cost": "{2}{R}{R}{G}",
		"cmc": 5.0,
		"colors": [
			"G",
			"R"
		],
		"color_identity": [
			"G",
			"R"
		],
		"keywords": [
			"Trample"
		],
		"oracle_text": "Trample\nWhenever one or more creatures you control with trample deal combat damage to a player, create an X/X green Dinosaur Beast creature token with trample, where X is the amount of damage those creatures dealt to that player.",
		"power": "6",
		"toughness": "6"
	},
	{
		"id": "67751745-61c9-488f-b5b3-310c0bafdda7",
		"oracle_id": "cf188dd3-1927-481b-b8c0-93b1222dbf53",
		"name": "Quicken",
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
		"keywords": [],
		"oracle_text": "The next sorcery spell you cast this turn can be cast as though it had flash. (It can be cast any time you could cast an instant.)\nDraw a card."
	},
	{
		"id": "9ab17fb1-98ed-4c8e-985d-a453d236095d",
		"oracle_id": "6db442e5-fbcc-4456-a4c5-bea1aee3fc8e",
		"name": "Radiant Fountain",
		"layout": "normal",
		"type_line": "Land",
		"mana_cost": "",
		"cmc": 0.0,
		"produced_mana": [
			"C"
		],
		"oracle_text": "When this land enters, you gain 2 life.\n{T}: Add {C}."
	},
	{
		"id": "bf8dad4d-bc4f-46fb-892c-dbf6481cdc46",
		"oracle_id": "2e7a03ac-44bb-45f1-b209-85fc3b6e90d3",
		"name": "Rafter Demon",
		"layout": "normal",
		"type_line": "Creature — Demon",
		"mana_cost": "{2}{B}{R}",
		"cmc": 4.0,
		"colors": [
			"B",
			"R"
		],
		"color_identity": [
			"B",
			"R"
		],
		"keywords": [
			"Spectacle"
		],
		"oracle_text": "Spectacle {3}{B}{R} (You may cast this spell for its spectacle cost rather than its mana cost if an opponent lost life this turn.)\nWhen this creature enters, if its spectacle cost was paid, each opponent discards a card.",
		"power": "4",
		"toughness": "2"
	},
	{
		"id": "dd47aa1a-d398-460e-b95c-b903297468d6",
		"oracle_id": "1e9b3c9e-07ae-4de5-8607-93773825f655",
		"name": "Raiders' Karve",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"keywords": [
			"Crew"
		],
		"oracle_text": "Whenever this Vehicle attacks, look at the top card of your library. If it's a land card, you may put it onto the battlefield tapped.\nCrew 3 (Tap any number of creatures you control with total power 3 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "81d3e5c5-6531-48e7-9dd6-2db519dd61b1",
		"oracle_id": "5b2364d7-a811-4595-a1b4-224c70555ffa",
		"name": "Raise the Alarm",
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
		"oracle_text": "Create two 1/1 white Soldier creature tokens."
	},
	{
		"id": "a263e71d-953f-4648-b326-33133cfa7e00",
		"oracle_id": "3adb7681-977f-4a32-9ec8-51481b958268",
		"name": "Rakdos Signet",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"color_identity": [
			"B",
			"R"
		],
		"produced_mana": [
			"B",
			"R"
		],
		"oracle_text": "{1}, {T}: Add {B}{R}."
	},
	{
		"id": "dd2202a0-9c79-4ddb-b33e-a4aa01ab022b",
		"oracle_id": "bc9cb8d1-9bbb-4b3f-82ef-ea0cd7e44e35",
		"name": "Reckless Ringleader",
		"layout": "normal",
		"type_line": "Creature — Goblin Rogue",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Haste"
		],
		"oracle_text": "Haste\nWhen Reckless Ringleader enters the battlefield, choose a creature card in your hand. It perpetually gains haste.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "279acd17-6c17-427b-a69d-fc02442ff4a3",
		"oracle_id": "b6be94dc-7162-4887-b959-3bda709724eb",
		"name": "Reckoner Bankbuster",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"keywords": [
			"Treasure",
			"Crew"
		],
		"oracle_text": "This Vehicle enters with three charge counters on it.\n{2}, {T}, Remove a charge counter from this Vehicle: Draw a card. Then if there are no charge counters on this Vehicle, create a Treasure token and a 1/1 colorless Pilot creature token with \"This token crews Vehicles as though its power were 2 greater.\"\nCrew 3",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "53ffffa9-c6ca-4752-bb56-3cedeadaabba",
		"oracle_id": "ff6e4346-463c-445d-8f72-11cb35dd99ee",
		"name": "Red Dragon",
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
		"oracle_text": "Flying\nFire Breath — When this creature enters, it deals 4 damage to each opponent.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "38a51e82-cbfc-4487-9a81-6e793e93f545",
		"oracle_id": "0673f4e0-66ff-458c-b4ba-eb067e560cce",
		"name": "Regisaur Alpha",
		"layout": "normal",
		"type_line": "Creature — Dinosaur",
		"mana_cost": "{3}{R}{G}",
		"cmc": 5.0,
		"colors": [
			"G",
			"R"
		],
		"color_identity": [
			"G",
			"R"
		],
		"oracle_text": "Other Dinosaurs you control have haste.\nWhen this creature enters, create a 3/3 green Dinosaur creature token with trample.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "89a18961-8f0b-4e98-9de4-aba97e91ad9a",
		"oracle_id": "5e891927-b6cb-40ae-8270-0e72820fd7f5",
		"name": "Reinforced Ronin",
		"layout": "normal",
		"type_line": "Artifact Creature — Human Samurai",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Haste",
			"Channel"
		],
		"oracle_text": "Haste\nAt the beginning of your end step, return this creature to its owner's hand.\nChannel — {1}{R}, Discard this card: Draw a card.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "0ab97a84-fe8c-4986-afd8-3abdcc029f7f",
		"oracle_id": "b3998d9c-56b1-486c-818c-a6882e999d54",
		"name": "Relic Amulet",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"oracle_text": "Whenever you cast an instant, sorcery, or Wizard spell, put a charge counter on this artifact.\n{2}, {T}, Remove all charge counters from this artifact: It deals that much damage to target creature."
	},
	{
		"id": "c5101637-3232-43d8-86c2-1d9641463612",
		"oracle_id": "d851312f-8b4e-4d8e-bfee-c470853be930",
		"name": "Relic Axe",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "When this Equipment enters, attach it to target creature you control.\nEquipped creature gets +1/+1. If it's a Warrior, it gets +2/+1 instead.\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "2fe374c9-a721-4de0-8b07-65e3e90dc871",
		"oracle_id": "85eafa00-51df-4070-9b2d-247457ba3364",
		"name": "Relic Robber",
		"layout": "normal",
		"type_line": "Creature — Goblin Rogue",
		"mana_cost": "{2}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Haste"
		],
		"oracle_text": "Haste\nWhenever this creature deals combat damage to a player, that player creates a 0/1 colorless Goblin Construct artifact creature token with \"This token can't block\" and \"At the beginning of your upkeep, this token deals 1 damage to you.\"",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "041cb2b9-4435-426c-a639-f1e81fab5180",
		"oracle_id": "1ff00f5b-4bf9-4724-8bb5-6b9a9eb0ec7f",
		"name": "Replicating Ring",
		"layout": "normal",
		"type_line": "Snow Artifact",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "{T}: Add one mana of any color.\nAt the beginning of your upkeep, put a night counter on this artifact. Then if it has eight or more night counters on it, remove all of them and create eight colorless snow artifact tokens named Replicated Ring with \"{T}: Add one mana of any color.\""
	},
	{
		"id": "d2afc2b0-bd68-494b-9952-1fe53213552f",
		"oracle_id": "f0449cbd-855c-4c20-a1f5-f76a395d8d39",
		"name": "Reprieve",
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
		"oracle_text": "Return target spell to its owner's hand.\nDraw a card."
	},
	{
		"id": "b1b59747-e168-4ae7-aa3b-f532b9617b94",
		"oracle_id": "445dfef5-358e-49b1-880c-b30fc45f0a9a",
		"name": "Reprobation",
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
		"oracle_text": "Enchant creature\nEnchanted creature loses all abilities and is a Coward creature with base power and toughness 0/1. (It keeps all supertypes but loses all other types and creature types.)"
	},
	{
		"id": "951a32b0-f4a6-4942-bad3-e4708e976de6",
		"oracle_id": "09669283-eb14-46a2-b37a-51d7a52da891",
		"name": "Requisition Raid",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Spree"
		],
		"oracle_text": "Spree (Choose one or more additional costs.)\n+ {1} — Destroy target artifact.\n+ {1} — Destroy target enchantment.\n+ {1} — Put a +1/+1 counter on each creature target player controls."
	},
	{
		"id": "1740ef90-42a6-454d-bb85-b495bb149ca6",
		"oracle_id": "2ac93092-1a57-4cf7-8f03-1dca86d5c476",
		"name": "Resplendent Angel",
		"layout": "normal",
		"type_line": "Creature — Angel",
		"mana_cost": "{1}{W}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nAt the beginning of each end step, if you gained 5 or more life this turn, create a 4/4 white Angel creature token with flying and vigilance.\n{3}{W}{W}{W}: Until end of turn, this creature gets +2/+2 and gains lifelink.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "39906ca0-0f52-42fa-8266-add1860c7a4d",
		"oracle_id": "1fb4c1c1-b10c-463f-a97d-eca9f978e371",
		"name": "Resplendent Marshal",
		"layout": "normal",
		"type_line": "Creature — Angel Warrior",
		"mana_cost": "{1}{W}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhen this creature enters or dies, you may exile another creature card from your graveyard. When you do, put a +1/+1 counter on each creature you control other than this creature that shares a creature type with the exiled card.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "048a44ee-8568-4b6a-867b-15a882b3aa34",
		"oracle_id": "fd0a27a9-7d7e-4a16-9dd0-0715e6c97b36",
		"name": "Restoration Seminar",
		"layout": "normal",
		"type_line": "Sorcery — Lesson",
		"mana_cost": "{5}{W}{W}",
		"cmc": 7.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Paradigm"
		],
		"oracle_text": "Return target nonland permanent card from your graveyard to the battlefield.\nParadigm (Then exile this spell. After you first resolve a spell with this name, you may cast a copy of it from exile without paying its mana cost at the beginning of each of your first main phases.)"
	},
	{
		"id": "db9ce92b-79cc-4e26-b511-30ae8ea6a2a1",
		"oracle_id": "85e18895-d1d2-46c7-afd0-31da410c0438",
		"name": "Rhizome Lurcher",
		"layout": "normal",
		"type_line": "Creature — Fungus Zombie",
		"mana_cost": "{2}{B}{G}",
		"cmc": 4.0,
		"colors": [
			"B",
			"G"
		],
		"color_identity": [
			"B",
			"G"
		],
		"keywords": [
			"Undergrowth"
		],
		"oracle_text": "Undergrowth — This creature enters with a number of +1/+1 counters on it equal to the number of creature cards in your graveyard.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "c43a1592-2d28-4244-a579-4deab02e92b5",
		"oracle_id": "891d2690-7144-4f87-b6ef-96f2469780a9",
		"name": "Righteous Valkyrie",
		"layout": "normal",
		"type_line": "Creature — Angel Cleric",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhenever another Angel or Cleric you control enters, you gain life equal to that creature's toughness.\nAs long as you have at least 7 life more than your starting life total, creatures you control get +2/+2.",
		"power": "2",
		"toughness": "4"
	},
	{
		"id": "0b384383-c069-40ab-b078-04d00c103963",
		"oracle_id": "80bb9ce4-1f3c-42ca-b75f-9a6b2f42073b",
		"name": "Ripjaw Raptor",
		"layout": "normal",
		"type_line": "Creature — Dinosaur",
		"mana_cost": "{2}{G}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Enrage"
		],
		"oracle_text": "Enrage — Whenever this creature is dealt damage, draw a card.",
		"power": "4",
		"toughness": "5"
	},
	{
		"id": "cc4ba296-950c-4e39-ab5e-06be07e4a190",
		"oracle_id": "cb7e076c-a695-4c79-9f20-498370c81380",
		"name": "Riptide Turtle",
		"layout": "normal",
		"type_line": "Creature — Turtle",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Flash",
			"Defender"
		],
		"oracle_text": "Flash\nDefender",
		"power": "0",
		"toughness": "5"
	},
	{
		"id": "691c0acb-1882-482f-9513-e7d010cc1d15",
		"oracle_id": "7c9d8065-9ab0-4468-a11c-383bd036029f",
		"name": "Ritual of Rejuvenation",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "You gain 4 life.\nDraw a card."
	},
	{
		"id": "49aa1d61-0292-4056-b797-9d4d4286d7b1",
		"oracle_id": "bad5b8d4-9089-4ebd-8eaa-07552737c527",
		"name": "Rix Maadi Reveler",
		"layout": "normal",
		"type_line": "Creature — Human Shaman",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"B",
			"R"
		],
		"keywords": [
			"Spectacle"
		],
		"oracle_text": "Spectacle {2}{B}{R} (You may cast this spell for its spectacle cost rather than its mana cost if an opponent lost life this turn.)\nWhen this creature enters, discard a card, then draw a card. If this creature's spectacle cost was paid, instead discard your hand, then draw three cards.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "deca57c8-ac90-4fce-83b5-74adf45622e5",
		"oracle_id": "2fb13687-0518-4ba0-a5ae-dd609464b026",
		"name": "Roadside Reliquary",
		"layout": "normal",
		"type_line": "Land",
		"mana_cost": "",
		"cmc": 0.0,
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}.\n{2}, {T}, Sacrifice this land: Draw a card if you control an artifact. Draw a card if you control an enchantment."
	},
	{
		"id": "a52a5f4b-d2e1-405e-82b4-ea35ab851c42",
		"oracle_id": "ca4936cf-48d4-4469-9243-8dbf8ec4cdca",
		"name": "Roalesk, Apex Hybrid",
		"layout": "normal",
		"type_line": "Legendary Creature — Human Mutant",
		"mana_cost": "{2}{G}{G}{U}",
		"cmc": 5.0,
		"colors": [
			"G",
			"U"
		],
		"color_identity": [
			"G",
			"U"
		],
		"keywords": [
			"Flying",
			"Trample",
			"Proliferate"
		],
		"oracle_text": "Flying, trample\nWhen Roalesk enters, put two +1/+1 counters on another target creature you control.\nWhen Roalesk dies, proliferate, then proliferate again. (Choose any number of permanents and/or players, then give each another counter of each kind already there. Then do it again.)",
		"power": "4",
		"toughness": "5"
	},
	{
		"id": "9e09a78c-a213-48bb-ad64-1ae578859ea0",
		"oracle_id": "308d7868-49f9-47a3-a7b1-4b0332d610f1",
		"name": "Rogue's Gloves",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Whenever equipped creature deals combat damage to a player, you may draw a card.\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "c82be2ca-8350-4cf5-83b6-e8b60a9e21c6",
		"oracle_id": "306549ad-84c7-4983-840b-9663799e9f40",
		"name": "Rousing Read",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{2}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nWhen this Aura enters, draw two cards, then discard a card.\nEnchanted creature gets +1/+1 and has flying."
	},
	{
		"id": "f754499b-8b56-4be7-aecd-fdebde81fb41",
		"oracle_id": "8afc00d4-a1c6-4329-af2c-a7f58a0c33e7",
		"name": "Ruin Crab",
		"layout": "normal",
		"type_line": "Creature — Crab",
		"mana_cost": "{U}",
		"cmc": 1.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Mill",
			"Landfall"
		],
		"oracle_text": "Landfall — Whenever a land you control enters, each opponent mills three cards. (To mill a card, a player puts the top card of their library into their graveyard.)",
		"power": "0",
		"toughness": "3"
	},
	{
		"id": "317744d1-ed78-4b53-a4d8-8c7ecfd9c4ae",
		"oracle_id": "af7db15c-93af-4c7e-a028-42181d91a923",
		"name": "Runescale Stormbrood // Chilling Screech",
		"layout": "adventure",
		"type_line": "Creature — Dragon // Instant — Omen",
		"mana_cost": "{3}{R} // {1}{U}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R",
			"U"
		],
		"keywords": [
			"Flying"
		],
		"power": "2",
		"toughness": "4",
		"card_faces": [
			{
				"name": "Runescale Stormbrood",
				"type_line": "Creature — Dragon",
				"mana_cost": "{3}{R}",
				"oracle_text": "Flying\nWhenever you cast a noncreature spell or a Dragon spell, this creature gets +2/+0 until end of turn.",
				"power": "2",
				"toughness": "4"
			},
			{
				"name": "Chilling Screech",
				"type_line": "Instant — Omen",
				"mana_cost": "{1}{U}",
				"oracle_text": "Counter target spell with mana value 2 or less. (Then shuffle this card into its owner's library.)"
			}
		]
	},
	{
		"id": "fe39e38e-76e5-4883-b530-d3e30e88ccad",
		"oracle_id": "da4f4094-b0ce-4b5b-8ac3-8c0a5159220f",
		"name": "Sabertooth Mauler",
		"layout": "normal",
		"type_line": "Creature — Cat",
		"mana_cost": "{3}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "At the beginning of your end step, if a creature died this turn, put a +1/+1 counter on this creature and untap it.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "52589a1d-bb98-4af2-8813-8598fb20b4f2",
		"oracle_id": "bbbb80bd-76fa-4155-929b-4a3565d1cb35",
		"name": "Saproling Migration",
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
		"keywords": [
			"Kicker"
		],
		"oracle_text": "Kicker {4} (You may pay an additional {4} as you cast this spell.)\nCreate two 1/1 green Saproling creature tokens. If this spell was kicked, create four of those tokens instead."
	},
	{
		"id": "6d414410-b97a-4d7e-b177-300bc673c560",
		"oracle_id": "2e7b4df3-7c36-469f-8db8-b3081a2c5691",
		"name": "Scavenged Blade",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Equip"
		],
		"oracle_text": "When this Equipment enters, attach it to target creature you control.\nEquipped creature gets +2/+0.\nEquip {2}{R} ({2}{R}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "3ebd02f0-d5f6-413b-bd20-7b070b10618a",
		"oracle_id": "5ece7d03-9ee7-4953-a06e-9d8e41874903",
		"name": "Scavenger Grounds",
		"layout": "normal",
		"type_line": "Land — Desert",
		"mana_cost": "",
		"cmc": 0.0,
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}.\n{2}, {T}, Sacrifice a Desert: Exile all graveyards."
	},
	{
		"id": "9d1f2544-bb56-44a8-af25-ae0e6bc69abb",
		"oracle_id": "552867ec-5741-4e34-813f-4aaf185661f7",
		"name": "Scrapwork Rager",
		"layout": "normal",
		"type_line": "Artifact Creature — Phyrexian Horror",
		"mana_cost": "{4}",
		"cmc": 4.0,
		"color_identity": [
			"B"
		],
		"keywords": [
			"Unearth"
		],
		"oracle_text": "When this creature enters, you draw a card and you lose 1 life.\nUnearth {3}{B} ({3}{B}: Return this card from your graveyard to the battlefield. It gains haste. Exile it at the beginning of the next end step or if it would leave the battlefield. Unearth only as a sorcery.)",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "c9c0a096-870d-443c-92d3-f7ec1f362616",
		"oracle_id": "7dd68fd9-f5a7-49ee-aa36-93d646254335",
		"name": "Scurrid Colony",
		"layout": "normal",
		"type_line": "Creature — Squirrel",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Reach"
		],
		"oracle_text": "Reach\nThis creature gets +2/+2 as long as you control eight or more lands.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "9bb0d1e8-fc95-4698-9df7-a09f790c490c",
		"oracle_id": "7c3dcfea-f42c-4515-9b7d-6e9d8cb4d7f9",
		"name": "Scuttling Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver Trilobite",
		"mana_cost": "{2}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Sliver creatures you control have \"{2}: Untap this creature.\"",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "7a7d21ec-7566-4821-a1db-d91bc7e8fccc",
		"oracle_id": "0b718d21-6873-4613-ad15-660d30527fcd",
		"name": "Sea-Dasher Octopus",
		"layout": "mutate",
		"type_line": "Creature — Octopus",
		"mana_cost": "{1}{U}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Mutate",
			"Flash"
		],
		"oracle_text": "Mutate {1}{U} (If you cast this spell for its mutate cost, put it over or under target non-Human creature you own. They mutate into the creature on top plus all abilities from under it.)\nFlash\nWhenever this creature deals combat damage to a player, draw a card.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "8f8d6588-671d-4eb3-874f-f7139da2e05a",
		"oracle_id": "c8909015-ea49-47cb-8d37-653904f965bb",
		"name": "Seal Away",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flash"
		],
		"oracle_text": "Flash\nWhen this enchantment enters, exile target tapped creature an opponent controls until this enchantment leaves the battlefield."
	},
	{
		"id": "1dab4acc-1aa4-4497-99d0-551c6206a4e6",
		"oracle_id": "02238355-9c84-4ae0-b850-269f460144a8",
		"name": "Seasoned Pyromancer",
		"layout": "normal",
		"type_line": "Creature — Human Shaman",
		"mana_cost": "{1}{R}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "When this creature enters, discard two cards, then draw two cards. For each nonland card discarded this way, create a 1/1 red Elemental creature token.\n{3}{R}{R}, Exile this card from your graveyard: Create two 1/1 red Elemental creature tokens.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "c0d17d04-cf0b-4918-bfec-b34b0d98a602",
		"oracle_id": "79ba18fd-f184-43c1-86df-56ee18ce806c",
		"name": "Secluded Courtyard",
		"layout": "normal",
		"type_line": "Land",
		"mana_cost": "",
		"cmc": 0.0,
		"produced_mana": [
			"B",
			"C",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "As this land enters, choose a creature type.\n{T}: Add {C}.\n{T}: Add one mana of any color. Spend this mana only to cast a creature spell of the chosen type or activate an ability of a creature source of the chosen type."
	},
	{
		"id": "083f26be-0043-4e32-9f34-13a6afdd897b",
		"oracle_id": "680cb2f5-8c1f-4129-a10d-4fcac83ca38c",
		"name": "Second Little Pig",
		"layout": "normal",
		"type_line": "Creature — Boar",
		"mana_cost": "{1}{W/B}",
		"cmc": 2.0,
		"colors": [
			"B",
			"W"
		],
		"color_identity": [
			"B",
			"W"
		],
		"keywords": [],
		"oracle_text": "{2}{W/B}{W/B}: Second Little Pig perpetually becomes a Boar Spirit with base power and toughness 4/4 and gains flying. Activate only if Second Little Pig isn't a Spirit.",
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "24bad175-0d22-476e-a2e8-c3b7173cad2c",
		"oracle_id": "b23c1f40-291d-43b3-971d-97ded8b367cb",
		"name": "See the Truth",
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
		"keywords": [],
		"oracle_text": "Look at the top three cards of your library. Put one of those cards into your hand and the rest on the bottom of your library in any order. If this spell was cast from anywhere other than your hand, put each of those cards into your hand instead."
	},
	{
		"id": "675c227e-3da0-452c-aea2-5c9a7c55f5ca",
		"oracle_id": "50372c54-359c-4ee6-9e21-1e40ba53652d",
		"name": "Segovian Angel",
		"layout": "normal",
		"type_line": "Creature — Angel",
		"mana_cost": "{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying",
			"Vigilance"
		],
		"oracle_text": "Flying, vigilance",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "43b5b24f-316a-406d-b30a-0f6252f6590d",
		"oracle_id": "1436dd81-496e-42a5-b210-fb5b9cdf073f",
		"name": "Selesnya Signet",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"color_identity": [
			"G",
			"W"
		],
		"produced_mana": [
			"G",
			"W"
		],
		"oracle_text": "{1}, {T}: Add {G}{W}."
	},
	{
		"id": "76c27ec5-5a9b-4080-9a53-00630335a915",
		"oracle_id": "20c9fb06-3941-456f-ba02-4fbde9deb1e2",
		"name": "Selfless Samurai",
		"layout": "normal",
		"type_line": "Creature — Fox Samurai",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Whenever a Samurai or Warrior you control attacks alone, it gains lifelink until end of turn.\nSacrifice this creature: Another target creature you control gains indestructible until end of turn. (Damage and effects that say \"destroy\" don't destroy it.)",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "75abe731-5b63-4142-a366-129f3104c94c",
		"oracle_id": "1d0f1186-be6c-45c3-9703-f0c1e13892fb",
		"name": "Sentinel Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Sliver creatures you control have vigilance. (Attacking doesn't cause them to tap.)",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "067f3e83-53c0-40f4-a745-dee354be7af1",
		"oracle_id": "a37c9b13-dc45-4b55-a63d-5314abde7aab",
		"name": "Sentinel Spider",
		"layout": "normal",
		"type_line": "Creature — Spider",
		"mana_cost": "{3}{G}{G}",
		"cmc": 5.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Reach",
			"Vigilance"
		],
		"oracle_text": "Reach, vigilance",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "2b43e25b-0ead-4410-88b7-720313c4fd8b",
		"oracle_id": "38c588ae-7254-4fae-aa9a-03e2a5524492",
		"name": "Seraph of Dawn",
		"layout": "normal",
		"type_line": "Creature — Angel",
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
			"Lifelink"
		],
		"oracle_text": "Flying, lifelink",
		"power": "2",
		"toughness": "4"
	},
	{
		"id": "ad89f6d0-e965-49b8-adeb-ad07e40f00f0",
		"oracle_id": "d31c6043-e005-4efe-9aa7-d82cb122eebe",
		"name": "Serpent of Yawning Depths",
		"layout": "normal",
		"type_line": "Enchantment Creature — Serpent",
		"mana_cost": "{4}{U}{U}",
		"cmc": 6.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Krakens, Leviathans, Octopuses, and Serpents you control can't be blocked except by Krakens, Leviathans, Octopuses, and Serpents.",
		"power": "6",
		"toughness": "6"
	},
	{
		"id": "1a57a11f-80ed-46b8-96ce-c8b18cc728b6",
		"oracle_id": "4b7ac066-e5c7-43e6-9e7e-2739b24a905d",
		"name": "Serra Angel",
		"layout": "normal",
		"type_line": "Creature — Angel",
		"mana_cost": "{3}{W}{W}",
		"cmc": 5.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying",
			"Vigilance"
		],
		"oracle_text": "Flying\nVigilance (Attacking doesn't cause this creature to tap.)",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "8e77a410-a053-4349-950c-d59e76b17923",
		"oracle_id": "ecd8d7f4-7b11-4097-afc0-ef3c81edd90c",
		"name": "Serra Paragon",
		"layout": "normal",
		"type_line": "Creature — Angel",
		"mana_cost": "{2}{W}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nOnce during each of your turns, you may play a land from your graveyard or cast a permanent spell with mana value 3 or less from your graveyard. If you do, it gains \"When this permanent is put into a graveyard from the battlefield, exile it and you gain 2 life.\"",
		"power": "3",
		"toughness": "4"
	},
	{
		"id": "9a55b4e9-bbe7-4f12-909e-77082f54c1bb",
		"oracle_id": "56956afd-db53-4542-816b-490c8b0bbcf7",
		"name": "Serum Visions",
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
		"keywords": [
			"Scry"
		],
		"oracle_text": "Draw a card. Scry 2."
	},
	{
		"id": "db3b5708-9f41-48f7-99b5-cb30b191ee71",
		"oracle_id": "d1d171de-1c6d-4fb9-817a-9c689c709f3d",
		"name": "Shamanic Revelation",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{3}{G}{G}",
		"cmc": 5.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Ferocious"
		],
		"oracle_text": "Draw a card for each creature you control.\nFerocious — You gain 4 life for each creature you control with power 4 or greater."
	},
	{
		"id": "dca66a1b-0acd-4b79-b5fe-16f2930f9c1b",
		"oracle_id": "217062f5-96f1-454c-9507-17f34ef37070",
		"name": "Sheoldred's Edict",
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
		"oracle_text": "Choose one —\n• Each opponent sacrifices a nontoken creature of their choice.\n• Each opponent sacrifices a creature token of their choice.\n• Each opponent sacrifices a planeswalker of their choice."
	},
	{
		"id": "7207edf8-8534-4982-969f-df97febcb9fc",
		"oracle_id": "d669ed30-efe9-4455-813a-c747b123333f",
		"name": "Shield of the Realm",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "If a source would deal damage to equipped creature, prevent 2 of that damage.\nEquip {1}"
	},
	{
		"id": "8be37115-b4aa-437a-9b72-01af0cf0a0cd",
		"oracle_id": "6cac6f76-f3c6-4b00-a468-166b07853401",
		"name": "Shifting Ceratops",
		"layout": "normal",
		"type_line": "Creature — Dinosaur",
		"mana_cost": "{2}{G}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Protection"
		],
		"oracle_text": "This spell can't be countered.\nProtection from blue (This creature can't be blocked, targeted, dealt damage, enchanted, or equipped by anything blue.)\n{G}: This creature gains your choice of reach, trample, or haste until end of turn.",
		"power": "5",
		"toughness": "4"
	},
	{
		"id": "7d67e614-03d2-4034-b82f-25962fc378d4",
		"oracle_id": "ddc7f59a-bbb1-4ba1-82c8-6813fd191940",
		"name": "Siege-Gang Commander",
		"layout": "normal",
		"type_line": "Creature — Goblin",
		"mana_cost": "{3}{R}{R}",
		"cmc": 5.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "When this creature enters, create three 1/1 red Goblin creature tokens.\n{1}{R}, Sacrifice a Goblin: This creature deals 2 damage to any target.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "45b763f8-da38-4cef-933a-d8541745aec5",
		"oracle_id": "14bc9e20-a6ad-4eca-8c5c-5459ce078d9a",
		"name": "Sigardian Savior",
		"layout": "normal",
		"type_line": "Creature — Angel",
		"mana_cost": "{3}{W}{W}",
		"cmc": 5.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhen this creature enters, if you cast it, return up to two target creature cards with mana value 2 or less from your graveyard to the battlefield.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "6875be24-1515-488f-a899-929c8e480dfd",
		"oracle_id": "3b9b5b22-5a7d-4e37-a870-ca0f0efa4f36",
		"name": "Sigil of the Empty Throne",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{3}{W}{W}",
		"cmc": 5.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Whenever you cast an enchantment spell, create a 4/4 white Angel creature token with flying."
	},
	{
		"id": "97de7445-1790-4a6c-95ec-889c80e92701",
		"oracle_id": "94a4f70a-8aac-412a-99f0-933e3ff87fe0",
		"name": "Sigiled Starfish",
		"layout": "normal",
		"type_line": "Creature — Starfish",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Scry"
		],
		"oracle_text": "{T}: Scry 1. (Look at the top card of your library. You may put that card on the bottom.)",
		"power": "0",
		"toughness": "3"
	},
	{
		"id": "4ce8022a-40f7-4f9d-8d2f-057e21798114",
		"oracle_id": "f1c4269a-1d99-4f3b-8107-a005df3468d5",
		"name": "Sigiled Sword of Valeron",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +2/+0, has vigilance, and is a Knight in addition to its other types.\nWhenever equipped creature attacks, create a 2/2 white Knight creature token with vigilance that's attacking.\nEquip {3}"
	},
	{
		"id": "ae2f3dee-1768-4562-9333-a50b9ee7570f",
		"oracle_id": "43257a85-2cbe-4931-9755-106808ab124a",
		"name": "Silent Submersible",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{U}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Crew"
		],
		"oracle_text": "Whenever this Vehicle deals combat damage to a player or planeswalker, draw a card.\nCrew 2 (Tap any number of creatures you control with total power 2 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "bf222c78-f12e-4857-93da-fade99c740b8",
		"oracle_id": "44503105-3e13-408d-a44f-37d503c61d72",
		"name": "Simic Signet",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"color_identity": [
			"G",
			"U"
		],
		"produced_mana": [
			"G",
			"U"
		],
		"oracle_text": "{1}, {T}: Add {G}{U}."
	},
	{
		"id": "db89172e-0542-4858-9e65-38b1bac8cdeb",
		"oracle_id": "745efa76-7063-4971-9d1b-b2b4cb336a57",
		"name": "Sin Prodder",
		"layout": "normal",
		"type_line": "Creature — Devil",
		"mana_cost": "{2}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Menace"
		],
		"oracle_text": "Menace\nAt the beginning of your upkeep, reveal the top card of your library. Any opponent may have you put that card into your graveyard. If a player does, this creature deals damage to that player equal to that card's mana value. Otherwise, put that card into your hand.",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "a373c35e-a54a-4dae-a527-e94dfb10230a",
		"oracle_id": "bfbe28a2-b656-4575-8b7e-9dbc22f8d4bc",
		"name": "Skarrgan Hellkite",
		"layout": "normal",
		"type_line": "Creature — Dragon",
		"mana_cost": "{3}{R}{R}",
		"cmc": 5.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Flying",
			"Riot"
		],
		"oracle_text": "Riot (This creature enters with your choice of a +1/+1 counter or haste.)\nFlying\n{3}{R}: This creature deals 2 damage divided as you choose among one or two targets. Activate only if this creature has a +1/+1 counter on it.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "23051bcf-2326-4527-bdab-032915ff271a",
		"oracle_id": "c43b616e-ef87-4c12-810b-a1a3260168fa",
		"name": "Skewer the Critics",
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
		"keywords": [
			"Spectacle"
		],
		"oracle_text": "Spectacle {R} (You may cast this spell for its spectacle cost rather than its mana cost if an opponent lost life this turn.)\nSkewer the Critics deals 3 damage to any target."
	},
	{
		"id": "33e25cf3-07b5-4aa8-9ead-decd14071813",
		"oracle_id": "c18013e4-0b99-44e3-a2b2-027ace68723a",
		"name": "Skirk Prospector",
		"layout": "normal",
		"type_line": "Creature — Goblin",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"produced_mana": [
			"R"
		],
		"oracle_text": "Sacrifice a Goblin: Add {R}.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "cf4a4939-130b-40d7-8a0f-e31eb931d2d5",
		"oracle_id": "f2c43b85-8c42-4b23-84c2-bec8d6230039",
		"name": "Sky Skiff",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Flying",
			"Crew"
		],
		"oracle_text": "Flying\nCrew 1 (Tap any number of creatures you control with total power 1 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "e22b3239-0f4f-4628-b8fb-0bdeb9b744b1",
		"oracle_id": "61178a6c-70b7-447d-87ee-a8d9369c3d15",
		"name": "Skyknight Legionnaire",
		"layout": "normal",
		"type_line": "Creature — Human Knight",
		"mana_cost": "{1}{R}{W}",
		"cmc": 3.0,
		"colors": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"keywords": [
			"Flying",
			"Haste"
		],
		"oracle_text": "Flying, haste",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "6ea1dbf2-f3fb-40c4-86df-cd2511d27088",
		"oracle_id": "bece52d6-fc25-486a-9811-cfc3aeca285b",
		"name": "Skyship Stalker",
		"layout": "normal",
		"type_line": "Creature — Cat Dragon",
		"mana_cost": "{2}{R}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\n{R}: This creature gets +1/+0 until end of turn.\n{R}: This creature gains first strike until end of turn.\n{R}: This creature gains haste until end of turn.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "0c254f4d-31ed-436a-92cb-85bb3709743e",
		"oracle_id": "50b14338-9318-4327-a1dd-c0ef38903cc4",
		"name": "Skysovereign, Consul Flagship",
		"layout": "normal",
		"type_line": "Legendary Artifact — Vehicle",
		"mana_cost": "{5}",
		"cmc": 5.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Flying",
			"Crew"
		],
		"oracle_text": "Flying\nWhenever Skysovereign enters or attacks, it deals 3 damage to target creature or planeswalker an opponent controls.\nCrew 3 (Tap any number of creatures you control with total power 3 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "6",
		"toughness": "5"
	},
	{
		"id": "18386c30-b2c1-41b4-a3a6-90493d1c9c2d",
		"oracle_id": "ab431f93-73bb-49d9-9321-a0712f096ed7",
		"name": "Slaughter Specialist",
		"layout": "normal",
		"type_line": "Creature — Vampire Warrior",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "When this creature enters, each opponent creates a 1/1 white Human creature token.\nWhenever a creature an opponent controls dies, put a +1/+1 counter on this creature.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "c837c418-2fe9-4ce8-b76d-c37241579a93",
		"oracle_id": "05a039ad-1689-4d13-b393-6c1219583b5d",
		"name": "Sleight of Hand",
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
		"keywords": [],
		"oracle_text": "Look at the top two cards of your library. Put one of them into your hand and the other on the bottom of your library."
	},
	{
		"id": "2b902f64-7795-4f1f-81e6-26db7c78a10c",
		"oracle_id": "e4fe33e7-b952-4152-8c83-81d948756d2f",
		"name": "Sliver Hivelord",
		"layout": "normal",
		"type_line": "Legendary Creature — Sliver",
		"mana_cost": "{W}{U}{B}{R}{G}",
		"cmc": 5.0,
		"colors": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"color_identity": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "Sliver creatures you control have indestructible. (Damage and effects that say \"destroy\" don't destroy them.)",
		"power": "5",
		"toughness": "5"
	},
	{
		"id": "0f6f64b9-145c-4ed2-b90c-cbcf021b353d",
		"oracle_id": "7bd22c98-0782-447f-a5fa-4281585a3eab",
		"name": "Smallpox",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{B}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Each player loses 1 life, discards a card, sacrifices a creature of their choice, then sacrifices a land of their choice."
	},
	{
		"id": "956a2a42-6a91-45b5-99f1-87c2cf1dd608",
		"oracle_id": "c9739382-9fe0-4d24-b58e-1e45a88491b6",
		"name": "Smell Fear",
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
		"keywords": [
			"Fight",
			"Proliferate"
		],
		"oracle_text": "Proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)\nTarget creature you control fights up to one target creature you don't control."
	},
	{
		"id": "1cd477f5-53e9-446a-b717-5796d87672ba",
		"oracle_id": "11ad6e75-9bbd-40ea-b04a-e6a61db3bcda",
		"name": "Smitten Swordmaster // Curry Favor",
		"layout": "adventure",
		"type_line": "Creature — Human Knight // Sorcery — Adventure",
		"mana_cost": "{1}{B} // {B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Lifelink"
		],
		"power": "2",
		"toughness": "1",
		"card_faces": [
			{
				"name": "Smitten Swordmaster",
				"mana_cost": "{1}{B}",
				"type_line": "Creature — Human Knight",
				"oracle_text": "Lifelink",
				"power": "2",
				"toughness": "1"
			},
			{
				"name": "Curry Favor",
				"mana_cost": "{B}",
				"type_line": "Sorcery — Adventure",
				"oracle_text": "You gain X life and each opponent loses X life, where X is the number of Knights you control."
			}
		]
	},
	{
		"id": "d0e53c71-6a58-4ea1-a550-f3cbd749eafd",
		"oracle_id": "49136bdc-bc50-49a2-999a-1ef9c16ea130",
		"name": "Smuggler's Copter",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Flying",
			"Crew"
		],
		"oracle_text": "Flying\nWhenever this Vehicle attacks or blocks, you may draw a card. If you do, discard a card.\nCrew 1 (Tap any number of creatures you control with total power 1 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "0b51c3b5-db70-4976-986d-ed3fc8584d1a",
		"oracle_id": "0f63de7b-03f2-49ad-b217-88fe9c50d68a",
		"name": "Snarespinner",
		"layout": "normal",
		"type_line": "Creature — Spider",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Reach"
		],
		"oracle_text": "Reach\nWhenever this creature blocks a creature with flying, this creature gets +2/+0 until end of turn.",
		"power": "1",
		"toughness": "3"
	},
	{
		"id": "e1be69d1-48f3-41ef-bebb-472ad5b6f983",
		"oracle_id": "e73efb04-30ac-4484-b11b-e98f0353b9b6",
		"name": "Sorcerer's Broom",
		"layout": "normal",
		"type_line": "Artifact Creature — Spirit",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"oracle_text": "Whenever you sacrifice another permanent, you may pay {3}. If you do, create a token that's a copy of this creature.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "186f6703-e2af-4b44-b69f-5074fcada685",
		"oracle_id": "7866ab01-22f3-4d87-bdb0-c0ae0e91ffc9",
		"name": "Soulless Jailer",
		"layout": "normal",
		"type_line": "Artifact Creature — Phyrexian Golem",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"oracle_text": "Permanent cards in graveyards can't enter the battlefield.\nPlayers can't cast noncreature spells from graveyards or exile.",
		"power": "0",
		"toughness": "4"
	},
	{
		"id": "ab6b0291-00f8-45bf-9f3a-ee43739c2b77",
		"oracle_id": "d895df97-e7e7-4f15-a79b-0ce8f1a252d3",
		"name": "Spare Dagger",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{1}",
		"cmc": 1.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +1/+0 and has \"Whenever this creature attacks, you may sacrifice Spare Dagger. When you do, this creature deals 1 damage to any target.\"\nEquip {1} ({1}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "b76e1858-e7f2-4183-9b62-23d6705f3ca7",
		"oracle_id": "3c82389c-7442-4599-89a0-fb2482e727a3",
		"name": "Spark Trooper",
		"layout": "normal",
		"type_line": "Creature — Elemental Soldier",
		"mana_cost": "{1}{R}{R}{W}",
		"cmc": 4.0,
		"colors": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"keywords": [
			"Lifelink",
			"Haste",
			"Trample"
		],
		"oracle_text": "Trample, lifelink, haste\nAt the beginning of the end step, sacrifice this creature.",
		"power": "6",
		"toughness": "1"
	},
	{
		"id": "c78aa786-a6ea-429f-a9e1-48f848578af3",
		"oracle_id": "6a290adf-7b75-451e-bb79-9c13e10b38aa",
		"name": "Spawn of Mayhem",
		"layout": "normal",
		"type_line": "Creature — Demon",
		"mana_cost": "{2}{B}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Flying",
			"Spectacle",
			"Trample"
		],
		"oracle_text": "Spectacle {1}{B}{B} (You may cast this spell for its spectacle cost rather than its mana cost if an opponent lost life this turn.)\nFlying, trample\nAt the beginning of your upkeep, this creature deals 1 damage to each player. Then if you have 10 or less life, put a +1/+1 counter on this creature.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "923ccb8e-5793-44fe-b15c-b218a8d84cfa",
		"oracle_id": "95f74c0d-3f89-4944-997e-1bdc408bae71",
		"name": "Spectral Steel",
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
		"oracle_text": "Enchant creature\nEnchanted creature gets +2/+2.\n{1}{W}, Exile this card from your graveyard: Return another target Aura or Equipment card from your graveyard to your hand."
	},
	{
		"id": "24447e36-a42f-40a9-ad44-e904b6f9b276",
		"oracle_id": "f9bf996e-ae14-40a3-a8d8-f5725ddaa270",
		"name": "Spell Stutter",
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
		"keywords": [],
		"oracle_text": "Counter target spell unless its controller pays {2} plus an additional {1} for each Faerie you control."
	},
	{
		"id": "5ac28be3-d8a6-40ba-b84c-a3aa220446d8",
		"oracle_id": "da113cc9-bb2b-4af4-9c43-32c165b87363",
		"name": "Spider Spawning",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{4}{G}",
		"cmc": 5.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"B",
			"G"
		],
		"keywords": [
			"Flashback"
		],
		"oracle_text": "Create a 1/2 green Spider creature token with reach for each creature card in your graveyard.\nFlashback {6}{B} (You may cast this card from your graveyard for its flashback cost. Then exile it.)"
	},
	{
		"id": "1dc24c93-2670-47c0-bb15-d1fff0fd19eb",
		"oracle_id": "021ce403-cbfa-4d69-a6e9-473d58bd477a",
		"name": "Spidery Grasp",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "Untap target creature. It gets +2/+4 and gains reach until end of turn. (It can block creatures with flying.)"
	},
	{
		"id": "41a3b5f2-0b0b-42e0-a15b-4bb2fce05927",
		"oracle_id": "399ea8a4-55f5-4f14-ad7a-7af306959496",
		"name": "Spike-Tailed Ceratops",
		"layout": "normal",
		"type_line": "Creature — Dinosaur",
		"mana_cost": "{4}{G}",
		"cmc": 5.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "This creature can block an additional creature each combat.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "59fbf45a-23b4-4d06-abd9-4cc3895cb29d",
		"oracle_id": "a0aa1aa1-f011-4c65-9886-95521947beef",
		"name": "Spiked Pit Trap",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{1}",
		"cmc": 1.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Treasure",
			"Flash"
		],
		"oracle_text": "Flash\n{5}, {T}, Sacrifice this artifact: Choose target creature, then roll a d20.\n1—9 | This artifact deals 5 damage to that creature.\n10—20 | This artifact deals 5 damage to that creature. Create a Treasure token."
	},
	{
		"id": "58f70b8a-62ec-4ae6-97d2-3c6ae86a3602",
		"oracle_id": "e9b403db-8981-440f-a451-aa77ae3cf006",
		"name": "Spikewheel Acrobat",
		"layout": "normal",
		"type_line": "Creature — Human Rogue",
		"mana_cost": "{3}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Spectacle"
		],
		"oracle_text": "Spectacle {2}{R} (You may cast this spell for its spectacle cost rather than its mana cost if an opponent lost life this turn.)",
		"power": "5",
		"toughness": "2"
	},
	{
		"id": "05c7f0d9-be74-411e-92cc-5a5e3009f921",
		"oracle_id": "3a124fe5-f525-43e5-9746-501c68a98330",
		"name": "Spined Megalodon",
		"layout": "normal",
		"type_line": "Creature — Shark",
		"mana_cost": "{5}{U}{U}",
		"cmc": 7.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Hexproof",
			"Scry"
		],
		"oracle_text": "Hexproof (This creature can't be the target of spells or abilities your opponents control.)\nWhenever this creature attacks, scry 1. (Look at the top card of your library. You may put that card on the bottom.)",
		"power": "5",
		"toughness": "7"
	},
	{
		"id": "123f1fde-d8de-4640-baa1-bb3781713168",
		"oracle_id": "34c572b2-dccf-43d9-a9c4-846653ad22da",
		"name": "Spirit Mascot",
		"layout": "normal",
		"type_line": "Creature — Spirit Ox",
		"mana_cost": "{R}{W}",
		"cmc": 2.0,
		"colors": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"oracle_text": "Whenever one or more cards leave your graveyard, put a +1/+1 counter on this creature.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "e5c22150-c980-497d-b1a2-faadcae6bf8f",
		"oracle_id": "58cbac5c-d58e-4794-87f3-9563fce1b53f",
		"name": "Spiteful Prankster",
		"layout": "normal",
		"type_line": "Creature — Devil",
		"mana_cost": "{2}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "During your turn, this creature has first strike.\nWhenever another creature dies, this creature deals 1 damage to target player or planeswalker.",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "01fb60c9-d10d-4966-b9bd-788fabc182d2",
		"oracle_id": "c4d2c804-1448-4639-b41b-0a86bac083b9",
		"name": "Spiteful Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{2}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Sliver creatures you control have \"Whenever this creature is dealt damage, it deals that much damage to target player or planeswalker.\"",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "a2a37c40-6d33-4e32-ab7b-4a7c2d10b757",
		"oracle_id": "fa7c13c0-350b-4ed6-8c16-590d2b988184",
		"name": "Spore Crawler",
		"layout": "normal",
		"type_line": "Creature — Fungus",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [],
		"oracle_text": "When this creature dies, draw a card.",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "f5a9ab6c-d4e6-461b-b760-037b7c2b7f42",
		"oracle_id": "8fb599a7-2c61-446b-a7a7-cd5367f9b796",
		"name": "Spore Swarm",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{3}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [],
		"oracle_text": "Create three 1/1 green Saproling creature tokens."
	},
	{
		"id": "7bc33252-145f-45c0-bb70-23183c698f66",
		"oracle_id": "e9b5d4f3-b98a-463a-b628-289c2df81204",
		"name": "Sporecap Spider",
		"layout": "normal",
		"type_line": "Creature — Spider",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Reach"
		],
		"oracle_text": "Reach",
		"power": "1",
		"toughness": "5"
	},
	{
		"id": "c777a938-c413-4eb5-a5fe-c1710dc18ab0",
		"oracle_id": "d0c2ca8a-c5d4-4684-bacb-46c04f47c276",
		"name": "Sporecrown Thallid",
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
		"keywords": [],
		"oracle_text": "Each other creature you control that's a Fungus or Saproling gets +1/+1.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "90594c9c-95a5-4d3c-9005-863fa710cdbd",
		"oracle_id": "1be56a3d-a6c0-4b65-ae71-3d90ceefc6c0",
		"name": "Sporemound",
		"layout": "normal",
		"type_line": "Creature — Fungus",
		"mana_cost": "{3}{G}{G}",
		"cmc": 5.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Landfall"
		],
		"oracle_text": "Landfall — Whenever a land you control enters, create a 1/1 green Saproling creature token.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "d051f427-77a9-4217-bf4b-c77f05fb2498",
		"oracle_id": "4ec9d9eb-14e2-47ea-88a2-d2394e363784",
		"name": "Spyglass Siren",
		"layout": "normal",
		"type_line": "Creature — Siren Pirate",
		"mana_cost": "{U}",
		"cmc": 1.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Flying",
			"Explore"
		],
		"oracle_text": "Flying\nWhen this creature enters, create a Map token. (It's an artifact with \"{1}, {T}, Sacrifice this token: Target creature you control explores. Activate only as a sorcery.\")",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "fe50be3b-7d22-49c1-a2f1-b2c5786090be",
		"oracle_id": "09071f5f-c9cb-43a9-b41d-faf6caf3beff",
		"name": "Staggering Insight",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{W}{U}",
		"cmc": 2.0,
		"colors": [
			"U",
			"W"
		],
		"color_identity": [
			"U",
			"W"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nEnchanted creature gets +1/+1 and has lifelink and \"Whenever this creature deals combat damage to a player, draw a card.\""
	},
	{
		"id": "0af326f4-2eaa-44d1-b8d6-2e835f3850b7",
		"oracle_id": "b6b4c459-9c8b-4b95-8706-05d972b8daea",
		"name": "Stalwart Valkyrie",
		"layout": "normal",
		"type_line": "Creature — Angel Warrior",
		"mana_cost": "{3}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "You may pay {1}{W} and exile a creature card from your graveyard rather than pay this spell's mana cost.\nFlying",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "2707adf1-2eea-4822-bd62-79105c963af2",
		"oracle_id": "a375b739-6a6c-4e07-9b1c-a304f84ea2cc",
		"name": "Star-Crowned Stag",
		"layout": "normal",
		"type_line": "Creature — Elk",
		"mana_cost": "{3}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [],
		"oracle_text": "Whenever this creature attacks, tap target creature defending player controls.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "5c9caa7b-0268-4606-a71d-82dff16e6418",
		"oracle_id": "db8b4869-f898-40ad-bbad-62390a02d1b1",
		"name": "Stargaze",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{X}{B}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Look at twice X cards from the top of your library. Put X cards from among them into your hand and the rest into your graveyard. You lose X life."
	},
	{
		"id": "81a06f1c-3c81-412d-bb80-dafae71a359d",
		"oracle_id": "7996222e-68c8-4a5c-9531-c60cdd88ae05",
		"name": "Startle",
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
		"keywords": [],
		"oracle_text": "Target creature gets -2/-0 until end of turn. Create a 2/2 black Zombie creature token with decayed. (It can't block. When it attacks, sacrifice it at end of combat.)\nDraw a card."
	},
	{
		"id": "3e6ff99a-9ecc-4f1b-9c85-e0820f3a5729",
		"oracle_id": "2ca969eb-3d79-4d1f-8d9d-7b8204ad166a",
		"name": "Starving Revenant",
		"layout": "normal",
		"type_line": "Creature — Spirit Horror",
		"mana_cost": "{2}{B}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Surveil",
			"Descend"
		],
		"oracle_text": "When this creature enters, surveil 2. Then for each card you put on top of your library, you draw a card and you lose 3 life.\nDescend 8 — Whenever you draw a card, if there are eight or more permanent cards in your graveyard, target opponent loses 1 life and you gain 1 life.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "143e9845-8a11-4fc4-b116-29a929985146",
		"oracle_id": "8ab49974-3f06-4b6b-a416-d6f872b3887f",
		"name": "Staunch Crewmate",
		"layout": "normal",
		"type_line": "Creature — Human Pirate",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "When this creature enters, look at the top four cards of your library. You may reveal an artifact or Pirate card from among them and put it into your hand. Put the rest on the bottom of your library in a random order.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "d35353c1-65a9-4ddc-b7c7-f15b93a7f21c",
		"oracle_id": "e7ed9c56-c388-4188-98e2-307d35ca3088",
		"name": "Steel-Plume Marshal",
		"layout": "normal",
		"type_line": "Creature — Bird Soldier",
		"mana_cost": "{3}{W}{W}",
		"cmc": 5.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhenever this creature attacks, other attacking creatures you control with flying get +2/+2 until end of turn.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "c15d6329-ffb1-43fd-8558-60c8315f5b91",
		"oracle_id": "ae58e71c-b617-404f-a5dc-5e6a487f2675",
		"name": "Steelform Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Sliver creatures you control get +0/+1.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "6f141feb-f6c3-4232-9a11-43d81cc8076f",
		"oracle_id": "b3b00911-ece7-4484-bc36-f211ce72b6cc",
		"name": "Stifle",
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
		"keywords": [],
		"oracle_text": "Counter target activated or triggered ability. (Mana abilities can't be targeted.)"
	},
	{
		"id": "cd8f628e-d49e-4ea8-824b-9b79282e04a8",
		"oracle_id": "ffd6c4b8-928d-40f1-9549-d13fa0b3af82",
		"name": "Stinging Lionfish",
		"layout": "normal",
		"type_line": "Enchantment Creature — Fish",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Whenever you cast your first spell during each opponent's turn, you may tap or untap target nonland permanent.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "1d956ce6-740c-4a43-852e-a70a3c5b8a35",
		"oracle_id": "2251e34e-4ce8-4452-9dc6-d8cce8583996",
		"name": "Stock Up",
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
		"oracle_text": "Look at the top five cards of your library. Put two of them into your hand and the rest on the bottom of your library in any order."
	},
	{
		"id": "c2abfffb-bf36-44af-9a27-6e109e4d77dd",
		"oracle_id": "dbb1690a-f6f5-459c-9d7f-cb6541fb6688",
		"name": "Stone Docent",
		"layout": "normal",
		"type_line": "Creature — Spirit Chimera",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Surveil"
		],
		"oracle_text": "{W}, Exile this card from your graveyard: You gain 2 life. Surveil 1. Activate only as a sorcery. (Look at the top card of your library. You may put it into your graveyard.)",
		"power": "3",
		"toughness": "1"
	},
	{
		"id": "21de4a01-98d3-4af3-9c6e-29e16d2c1767",
		"oracle_id": "87266dec-ac03-4f21-b235-67c14c3024db",
		"name": "Stonebinder's Familiar",
		"layout": "normal",
		"type_line": "Creature — Spirit Dog",
		"mana_cost": "{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "Whenever one or more cards are put into exile during your turn, put a +1/+1 counter on this creature. This ability triggers only once each turn.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "9c64e954-adfc-40a2-a3b2-85f1b4626976",
		"oracle_id": "7c4b4dd4-4a80-436a-8526-5c58c1751ccd",
		"name": "Stonebound Mentor",
		"layout": "normal",
		"type_line": "Creature — Spirit Advisor",
		"mana_cost": "{1}{R}{W}",
		"cmc": 3.0,
		"colors": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"keywords": [
			"Scry"
		],
		"oracle_text": "Whenever one or more cards leave your graveyard, scry 1.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "388f2e45-570f-4a35-b205-37e1345b5d06",
		"oracle_id": "9fbab5bc-c651-46dc-89b6-0bcfeadb3891",
		"name": "Stonerise Spirit",
		"layout": "normal",
		"type_line": "Creature — Spirit Bird",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\n{4}, Exile a card from your graveyard: Target creature gains flying until end of turn.",
		"power": "1",
		"toughness": "2"
	},
	{
		"id": "0ac43386-bd32-425c-8776-cec00b064cbc",
		"oracle_id": "cf37426d-b0ad-42c3-81be-79701aa4e0cf",
		"name": "Stormscale Scion",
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
			"Flying",
			"Storm"
		],
		"oracle_text": "Flying\nOther Dragons you control get +1/+1.\nStorm (When you cast this spell, copy it for each spell cast before it this turn. Copies become tokens.)",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "d4652793-6f02-4bb6-8f71-eef302a001c6",
		"oracle_id": "6a15599d-8b00-4e0f-ac0c-d05f07c1e50d",
		"name": "Striking Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Sliver creatures you control have first strike. (They deal combat damage before creatures without first strike.)",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "d47544c3-6f49-446c-8e1d-b2969e3b6ece",
		"oracle_id": "1402c116-194e-49ca-a8c1-09ca659c220c",
		"name": "Stuffed Bear",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"oracle_text": "{2}: This artifact becomes a 4/4 green Bear artifact creature until end of turn."
	},
	{
		"id": "703c3e11-605c-427c-8d88-9a66ff190e86",
		"oracle_id": "29bbbbfe-77cb-411f-9c1b-f7e4724685c6",
		"name": "Suit Up",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{2}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [],
		"oracle_text": "Until end of turn, target creature or Vehicle becomes an artifact creature with base power and toughness 4/5.\nDraw a card."
	},
	{
		"id": "84628a1e-17d4-4037-9b53-6ac123746ed7",
		"oracle_id": "ae198ce9-097b-4204-b599-12bdb36f5195",
		"name": "Summary Judgment",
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
		"keywords": [
			"Addendum"
		],
		"oracle_text": "Summary Judgment deals 3 damage to target tapped creature.\nAddendum — If you cast this spell during your main phase, it deals 5 damage instead."
	},
	{
		"id": "44d0277c-ca82-4334-a15a-cd67a9db0d02",
		"oracle_id": "697b14c6-fe6a-4880-9cf2-b6602a52ca0b",
		"name": "Summoned Dromedary",
		"layout": "normal",
		"type_line": "Creature — Spirit Camel",
		"mana_cost": "{3}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Vigilance"
		],
		"oracle_text": "Vigilance\n{1}{W}: Return this card from your graveyard to your hand. Activate only as a sorcery.",
		"power": "4",
		"toughness": "3"
	},
	{
		"id": "9f1a7077-ea1f-4b8a-970a-027daf09e0bc",
		"oracle_id": "b767bd0a-a8fe-49d7-a3e7-4f9ac6a3280f",
		"name": "Sunblade Samurai",
		"layout": "normal",
		"type_line": "Enchantment Creature — Human Samurai",
		"mana_cost": "{4}{W}",
		"cmc": 5.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Vigilance",
			"Channel"
		],
		"oracle_text": "Vigilance (Attacking doesn't cause this creature to tap.)\nChannel — {2}, Discard this card: Search your library for a basic Plains card, reveal it, put it into your hand, then shuffle. You gain 2 life.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "16d147fe-1411-4c46-9afd-6e2b7612c0a5",
		"oracle_id": "508189e1-9cef-4f9c-8ff1-078c99a0f603",
		"name": "Sunken Citadel",
		"layout": "normal",
		"type_line": "Land — Cave",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "This land enters tapped. As it enters, choose a color.\n{T}: Add one mana of the chosen color.\n{T}: Add two mana of the chosen color. Spend this mana only to activate abilities of land sources."
	},
	{
		"id": "545f89c5-b41b-45de-81d7-8cde3d5f1901",
		"oracle_id": "c49db060-2d4b-4dc8-8e54-7606e079c9fe",
		"name": "Sunspear Shikari",
		"layout": "normal",
		"type_line": "Creature — Cat Soldier",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "As long as this creature is equipped, it has first strike and lifelink. (It deals combat damage before creatures without first strike. Damage dealt by it also causes you to gain that much life.)",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "1fd62e02-fb02-4ee9-b76f-5d191fd0654a",
		"oracle_id": "50d6cadc-07e4-479e-90f4-e3a20f769bab",
		"name": "Susur Secundi, Void Altar",
		"layout": "normal",
		"type_line": "Land — Planet",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Station"
		],
		"produced_mana": [
			"B"
		],
		"oracle_text": "This land enters tapped.\n{T}: Add {B}.\nStation (Tap another creature you control: Put charge counters equal to its power on this Planet. Station only as a sorcery.)\n12+ | {1}{B}, {T}, Pay 2 life, Sacrifice a creature: Draw cards equal to the sacrificed creature's power. Activate only as a sorcery."
	},
	{
		"id": "63ccad14-ec2b-4235-a917-c0355c16599a",
		"oracle_id": "f46c72b8-e2e8-42e6-a2e7-ffa5810a9bf3",
		"name": "Swarm Shambler",
		"layout": "normal",
		"type_line": "Creature — Fungus Beast",
		"mana_cost": "{G}",
		"cmc": 1.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [],
		"oracle_text": "This creature enters with a +1/+1 counter on it.\nWhenever a creature you control with a +1/+1 counter on it becomes the target of a spell an opponent controls, create a 1/1 green Insect creature token.\n{1}, {T}: Put a +1/+1 counter on this creature.",
		"power": "0",
		"toughness": "0"
	},
	{
		"id": "032abde4-a460-453b-acc1-a4a486ab00e9",
		"oracle_id": "44240b1e-c104-4eb4-8ab9-0d56607ba241",
		"name": "Swiftblade Vindicator",
		"layout": "normal",
		"type_line": "Creature — Human Soldier",
		"mana_cost": "{R}{W}",
		"cmc": 2.0,
		"colors": [
			"R",
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"keywords": [
			"Vigilance",
			"Trample",
			"Double strike"
		],
		"oracle_text": "Double strike (This creature deals both first-strike and regular combat damage.)\nVigilance (Attacking doesn't cause this creature to tap.)\nTrample (This creature can deal excess combat damage to the player or planeswalker it's attacking.)",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "1ffe5f80-a2ac-41b8-8fce-fd3485643557",
		"oracle_id": "fac42229-4f5f-4d04-85dd-5031d4e435aa",
		"name": "Sword of Body and Mind",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip",
			"Mill"
		],
		"oracle_text": "Equipped creature gets +2/+2 and has protection from green and from blue.\nWhenever equipped creature deals combat damage to a player, you create a 2/2 green Wolf creature token and that player mills ten cards.\nEquip {2}"
	},
	{
		"id": "47c187b0-f196-4180-bbe0-d7f470974880",
		"oracle_id": "d0901053-6de0-46d0-9ee3-8d40510236c1",
		"name": "Sword of Feast and Famine",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +2/+2 and has protection from black and from green.\nWhenever equipped creature deals combat damage to a player, that player discards a card and you untap all lands you control.\nEquip {2}"
	},
	{
		"id": "908770e0-5927-486a-b99b-64f165da4d90",
		"oracle_id": "2ccdc60a-49a9-44b9-a7af-0ebf18b26785",
		"name": "Sword of Fire and Ice",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +2/+2 and has protection from red and from blue.\nWhenever equipped creature deals combat damage to a player, this Equipment deals 2 damage to any target and you draw a card.\nEquip {2}"
	},
	{
		"id": "c129ca9f-f9e1-4a6f-9601-8beab332d033",
		"oracle_id": "01c8a554-45a6-46ca-b40a-af0fd4529e40",
		"name": "Sword of Light and Shadow",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +2/+2 and has protection from white and from black.\nWhenever equipped creature deals combat damage to a player, you gain 3 life and you may return up to one target creature card from your graveyard to your hand.\nEquip {2}"
	},
	{
		"id": "a9ea2959-27c3-46d4-875f-1605acefa082",
		"oracle_id": "7a8baaf9-e21f-41a0-9f15-80764f6e5e68",
		"name": "Sword of Truth and Justice",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"keywords": [
			"Proliferate",
			"Equip"
		],
		"oracle_text": "Equipped creature gets +2/+2 and has protection from white and from blue.\nWhenever equipped creature deals combat damage to a player, put a +1/+1 counter on a creature you control, then proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)\nEquip {2}"
	},
	{
		"id": "8b6378ca-089c-4c39-833d-de8eb7c598ba",
		"oracle_id": "b10ad415-0aae-4d70-82e6-a4055a40cbe4",
		"name": "Sword of War and Peace",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +2/+2 and has protection from red and from white.\nWhenever equipped creature deals combat damage to a player, this Equipment deals damage to that player equal to the number of cards in their hand and you gain 1 life for each card in your hand.\nEquip {2}"
	},
	{
		"id": "4645eebf-c9fc-4ee7-b646-61dc1205b4b0",
		"oracle_id": "b1544f21-7e98-461b-aed5-e748b0168c52",
		"name": "Swords to Plowshares",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{W}",
		"cmc": 1.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [],
		"oracle_text": "Exile target creature. Its controller gains life equal to its power."
	},
	{
		"id": "16482e12-7a8d-4999-8438-da227e6d1305",
		"oracle_id": "67a494dc-deac-43ee-9e47-20fae9788a9f",
		"name": "Sylvan Brushstrider",
		"layout": "normal",
		"type_line": "Creature — Beast",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "When this creature enters, you gain 2 life.",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "46a2108e-e45e-4b21-a03b-5f644b6043be",
		"oracle_id": "b4cf61e5-b2b7-4fb9-addf-db84dec49681",
		"name": "Take Flight",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{3}{U}",
		"cmc": 4.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nEnchanted creature gets +1/+0 and has flying and \"Whenever this creature attacks, draw a card.\""
	},
	{
		"id": "b17114ed-f98f-4b82-ba03-ef7ec5f572ba",
		"oracle_id": "81674138-08d0-4126-9e6d-27f6e7dd2403",
		"name": "Tavern Swindler",
		"layout": "normal",
		"type_line": "Creature — Human Rogue",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "{T}, Pay 3 life: Flip a coin. If you win the flip, you gain 6 life.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "c878bdc0-d697-4a2f-bba5-758b27f4247a",
		"oracle_id": "f5479d4f-bc4b-4452-a944-41be623f8367",
		"name": "Teferi's Time Twist",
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
		"keywords": [],
		"oracle_text": "Exile target permanent you control. Return that card to the battlefield under its owner's control at the beginning of the next end step. If it enters as a creature, it enters with an additional +1/+1 counter on it."
	},
	{
		"id": "d4291f04-2f94-483f-93f6-db313ecffabf",
		"oracle_id": "c786a0aa-d86f-42c3-a7ea-5cb6ab72b5ec",
		"name": "Teleportation Circle",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{3}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"oracle_text": "At the beginning of your end step, exile up to one target artifact or creature you control, then return that card to the battlefield under its owner's control."
	},
	{
		"id": "88b074f3-13fc-44df-84e1-e557b045fb4f",
		"oracle_id": "536c36d9-5ef4-441c-a6c8-5806644d805c",
		"name": "Tempered Sliver",
		"layout": "normal",
		"type_line": "Creature — Sliver",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "Sliver creatures you control have \"Whenever this creature deals combat damage to a player, put a +1/+1 counter on it.\"",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "2cfd0693-6dba-4c0d-8c42-859d7bf38c40",
		"oracle_id": "f4aedfd3-4414-493c-bbba-75db301c0737",
		"name": "Tempered in Solitude",
		"layout": "normal",
		"type_line": "Enchantment",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "Whenever a creature you control attacks alone, exile the top card of your library. You may play that card this turn."
	},
	{
		"id": "4bdd6634-6de1-4938-9038-317c15c8bfc7",
		"oracle_id": "a949c96c-362c-45a3-bd5c-ce5ce153ee9e",
		"name": "Terrain Generator",
		"layout": "normal",
		"type_line": "Land",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [],
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}.\n{2}, {T}: You may put a basic land card from your hand onto the battlefield tapped."
	},
	{
		"id": "3d8ac2b0-47ea-4aa3-bf24-c78227a0c913",
		"oracle_id": "7fe39c74-cb7c-4eee-a657-8a99a4ab383a",
		"name": "Territorial Allosaurus",
		"layout": "normal",
		"type_line": "Creature — Dinosaur",
		"mana_cost": "{2}{G}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Fight",
			"Kicker"
		],
		"oracle_text": "Kicker {2}{G} (You may pay an additional {2}{G} as you cast this spell.)\nWhen this creature enters, if it was kicked, it fights another target creature.",
		"power": "5",
		"toughness": "5"
	},
	{
		"id": "5c8e201d-b182-47fc-830e-a2d0345a5e98",
		"oracle_id": "848fc2b8-7208-4415-8be1-add84c780f6e",
		"name": "Territorial Boar",
		"layout": "normal",
		"type_line": "Creature — Boar",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "Whenever a creature you control with power 4 or greater enters, this creature gets +1/+1 and gains vigilance until end of turn.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "262ab852-b066-4e69-8d33-32755197ba96",
		"oracle_id": "75d38954-6148-4d95-bf4b-cb82efcbe8df",
		"name": "Territorial Scythecat",
		"layout": "normal",
		"type_line": "Creature — Cat",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Trample",
			"Landfall"
		],
		"oracle_text": "Trample (This creature can deal excess combat damage to the player or planeswalker it's attacking.)\nLandfall — Whenever a land you control enters, put a +1/+1 counter on this creature.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "2febfa1b-5a5e-411a-a7aa-f2ca6ee66f51",
		"oracle_id": "f8e17f4f-080d-4bba-bd05-ca27e94ccecc",
		"name": "Terror of the Peaks",
		"layout": "normal",
		"type_line": "Creature — Dragon",
		"mana_cost": "{3}{R}{R}",
		"cmc": 5.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nSpells your opponents cast that target this creature cost an additional 3 life to cast.\nWhenever another creature you control enters, this creature deals damage equal to that creature's power to any target.",
		"power": "5",
		"toughness": "4"
	},
	{
		"id": "29ad5bb3-927d-41d0-a000-3826ea117e52",
		"oracle_id": "b33d2b77-f068-4fdc-a1a8-0353a35e3973",
		"name": "Tezzeret's Gambit",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{3}{U/P}",
		"cmc": 4.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Proliferate"
		],
		"oracle_text": "({U/P} can be paid with either {U} or 2 life.)\nDraw two cards, then proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)"
	},
	{
		"id": "ffd027c5-8569-4ce5-873a-760ce66e4ed7",
		"oracle_id": "b9bb1b0e-38ce-40f1-882b-85f6c95610ff",
		"name": "Thallid Omnivore",
		"layout": "normal",
		"type_line": "Creature — Fungus",
		"mana_cost": "{3}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "{1}, Sacrifice another creature: This creature gets +2/+2 until end of turn. If a Saproling was sacrificed this way, you gain 2 life.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "ff6c08d7-9b2d-475f-9acb-f8a995e7e804",
		"oracle_id": "eee801ea-e2dc-4b03-a9f9-e87566cb2ae8",
		"name": "Thallid Soothsayer",
		"layout": "normal",
		"type_line": "Creature — Fungus",
		"mana_cost": "{3}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "{2}, Sacrifice a creature: Draw a card.",
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "29a37ed7-223e-4e19-b318-83cac54f6b16",
		"oracle_id": "fd1b4523-2399-4771-89bf-1d65f5d67056",
		"name": "The Circle of Loyalty",
		"layout": "normal",
		"type_line": "Legendary Artifact",
		"mana_cost": "{4}{W}{W}",
		"cmc": 6.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Affinity"
		],
		"oracle_text": "Affinity for Knights (This spell costs {1} less to cast for each Knight you control.)\nCreatures you control get +1/+1.\nWhenever you cast a legendary spell, create a 2/2 white Knight creature token with vigilance.\n{3}{W}, {T}: Create a 2/2 white Knight creature token with vigilance."
	},
	{
		"id": "24b23aef-6aca-4316-b904-76d4d1070e95",
		"oracle_id": "55e4d4b2-1bd8-4c29-a21a-c014a974b715",
		"name": "The First Sliver",
		"layout": "normal",
		"type_line": "Legendary Creature — Sliver",
		"mana_cost": "{W}{U}{B}{R}{G}",
		"cmc": 5.0,
		"colors": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"color_identity": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"keywords": [
			"Cascade"
		],
		"oracle_text": "Cascade (When you cast this spell, exile cards from the top of your library until you exile a nonland card that costs less. You may cast it without paying its mana cost. Put the exiled cards on the bottom in a random order.)\nSliver spells you cast have cascade.",
		"power": "7",
		"toughness": "7"
	},
	{
		"id": "331a66e3-301c-4f91-9076-46f7634419c0",
		"oracle_id": "84c0db59-255d-41af-a3d4-3f3548f1195f",
		"name": "Thieves' Guild Enforcer",
		"layout": "normal",
		"type_line": "Creature — Human Rogue",
		"mana_cost": "{B}",
		"cmc": 1.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Flash",
			"Mill"
		],
		"oracle_text": "Flash\nWhenever this creature or another Rogue you control enters, each opponent mills two cards.\nAs long as an opponent has eight or more cards in their graveyard, this creature gets +2/+1 and has deathtouch.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "91d1af95-15db-41a3-8318-999dd94b39c3",
		"oracle_id": "9ed5d67f-f976-4a67-98ed-df91c640cd74",
		"name": "Third Little Pig",
		"layout": "normal",
		"type_line": "Creature — Boar",
		"mana_cost": "{1}{B/G}",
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
			"Conjure"
		],
		"oracle_text": "Whenever you conjure one or more other cards, Third Little Pig perpetually gets +1/+1. This ability also triggers if Third Little Pig is in your graveyard.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "1bb1eb5f-acab-4c2e-ad86-43f5207e6336",
		"oracle_id": "83101ba8-a569-4827-8c53-9ca0dfcd59a7",
		"name": "Thought Scour",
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
		"keywords": [
			"Mill"
		],
		"oracle_text": "Target player mills two cards.\nDraw a card."
	},
	{
		"id": "17bfb8c5-9105-41e4-a58f-9c9eee32b18a",
		"oracle_id": "3952c288-5633-4e40-abe6-18940d079644",
		"name": "Thran Power Suit",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +1/+1 for each Aura and Equipment attached to it and has ward {2}. (Whenever equipped creature becomes the target of a spell or ability an opponent controls, counter it unless that player pays {2}.)\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "d268088d-a929-44eb-804c-02d625a7b019",
		"oracle_id": "60bc63dc-ac9f-4a2f-aef5-c90d0aa31553",
		"name": "Thrashing Brontodon",
		"layout": "normal",
		"type_line": "Creature — Dinosaur",
		"mana_cost": "{1}{G}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "{1}, Sacrifice this creature: Destroy target artifact or enchantment.",
		"power": "3",
		"toughness": "4"
	},
	{
		"id": "eef65ebc-12d6-4438-a908-2a0c28329124",
		"oracle_id": "a8052556-8962-4130-86a8-6fb7b6a324f7",
		"name": "Thriving Grove",
		"layout": "normal",
		"type_line": "Land",
		"mana_cost": "",
		"cmc": 0.0,
		"color_identity": [
			"G"
		],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "This land enters tapped. As it enters, choose a color other than green.\n{T}: Add {G} or one mana of the chosen color."
	},
	{
		"id": "37e1d56c-b702-4f15-84b0-ae9fb4c9fbe4",
		"oracle_id": "eac94269-4baa-4b8e-a0fd-d6b227d1cde3",
		"name": "Thrummingbird",
		"layout": "normal",
		"type_line": "Creature — Phyrexian Bird Horror",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Flying",
			"Proliferate"
		],
		"oracle_text": "Flying\nWhenever this creature deals combat damage to a player, proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "73dff5fc-2adf-447a-b35f-e7883e0fd821",
		"oracle_id": "d98cc18b-6ebb-4f55-9d0d-b8fbe9a92bc1",
		"name": "Thunder Lasso",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{2}{W}",
		"cmc": 3.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Equip"
		],
		"oracle_text": "When this Equipment enters, attach it to target creature you control.\nEquipped creature gets +1/+1.\nWhenever equipped creature attacks, tap target creature defending player controls.\nEquip {2}"
	},
	{
		"id": "2e650882-8ce9-4836-9b4a-f9e526cb9931",
		"oracle_id": "bb04f927-0348-4a14-9e74-381f18083f6a",
		"name": "Thunderbreak Regent",
		"layout": "normal",
		"type_line": "Creature — Dragon",
		"mana_cost": "{2}{R}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhenever a Dragon you control becomes the target of a spell or ability an opponent controls, this creature deals 3 damage to that player.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "cd2fa92d-5521-421c-b3f8-7c14bbef3080",
		"oracle_id": "589ea35b-c64e-4cf6-81c5-806e9463e992",
		"name": "Thundering Chariot",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{4}",
		"cmc": 4.0,
		"keywords": [
			"First strike",
			"Haste",
			"Crew",
			"Trample"
		],
		"oracle_text": "First strike, trample, haste\nCrew 1 (Tap any number of creatures you control with total power 1 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "63752806-2186-46c5-9faa-f0835ab3b5d1",
		"oracle_id": "a1602bd0-f346-43cf-86ec-1dd300a7f2ed",
		"name": "Thundermane Dragon",
		"layout": "normal",
		"type_line": "Creature — Dragon",
		"mana_cost": "{3}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nYou may look at the top card of your library any time.\nYou may cast creature spells with power 4 or greater from the top of your library. If you cast a creature spell this way, it gains haste until end of turn.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "2947ad7e-d365-45ff-b107-35819b308f8c",
		"oracle_id": "0d7d8f4f-abf3-408b-a289-1dd6a3ebdbf6",
		"name": "Tibalt's Rager",
		"layout": "normal",
		"type_line": "Creature — Devil",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "When this creature dies, it deals 1 damage to any target.\n{1}{R}: This creature gets +2/+0 until end of turn.",
		"power": "1",
		"toughness": "2"
	},
	{
		"id": "7c46dd99-8af8-4cf2-9f98-734f73d9c456",
		"oracle_id": "dbd6a94b-62ff-4a10-9d52-bdd90b26e425",
		"name": "Time Warp",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{3}{U}{U}",
		"cmc": 5.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Target player takes an extra turn after this one."
	},
	{
		"id": "4f1db7bc-30c5-45fd-9a45-ede37716736d",
		"oracle_id": "475aaf7c-b0f8-40f3-ad91-3e7d414de933",
		"name": "Tithebearer Giant",
		"layout": "normal",
		"type_line": "Creature — Giant Warrior",
		"mana_cost": "{5}{B}",
		"cmc": 6.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "When this creature enters, you draw a card and you lose 1 life.",
		"power": "4",
		"toughness": "5"
	},
	{
		"id": "60c3aa66-2436-40a3-a541-185f457bd55a",
		"oracle_id": "15f8049c-f21d-4cd0-aa81-1a533936cf77",
		"name": "Torch Fiend",
		"layout": "normal",
		"type_line": "Creature — Devil",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"oracle_text": "{R}, Sacrifice this creature: Destroy target artifact.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "9120abf5-9ad4-41bb-ba63-a593fcd208d0",
		"oracle_id": "4ba5bcee-fc95-4d05-965e-b1762529ec5f",
		"name": "Torment of Scarabs",
		"layout": "normal",
		"type_line": "Enchantment — Aura Curse",
		"mana_cost": "{3}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant player\nAt the beginning of enchanted player's upkeep, that player loses 3 life unless they sacrifice a nonland permanent of their choice or discard a card."
	},
	{
		"id": "2318d4f8-309e-4645-b6d1-46572edd6996",
		"oracle_id": "4f5f0988-0b1f-4f4b-bcee-cc76fa484d9e",
		"name": "Tormentor's Helm",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature gets +1/+1.\nWhenever equipped creature becomes blocked, it deals 1 damage to defending player.\nEquip {1} ({1}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "f435329e-6de7-4b05-ba70-cb63d121116e",
		"oracle_id": "6358ee1c-3577-4196-bae4-29a3c160a66a",
		"name": "Toxic Abomination",
		"layout": "normal",
		"type_line": "Creature — Phyrexian Zombie",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "When this creature enters, you lose 2 life.",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "38c3a774-986d-4702-81c3-915138d3d718",
		"oracle_id": "e87a4461-f3d1-443f-ad4c-dba91a993809",
		"name": "Tranquil Frillback",
		"layout": "normal",
		"type_line": "Creature — Dinosaur",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "When this creature enters, you may pay {G} up to three times. When you pay this cost one or more times, choose up to that many —\n• Destroy target artifact or enchantment.\n• Exile target player's graveyard.\n• You gain 4 life.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "1ad3c3e6-8def-478d-a379-eff380186540",
		"oracle_id": "3df26058-c58d-4869-ae32-922d28c3aca2",
		"name": "Treasure Chest",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Treasure"
		],
		"oracle_text": "{4}, Sacrifice this artifact: Roll a d20.\n1 | Trapped! — You lose 3 life.\n2—9 | Create five Treasure tokens.\n10—19 | You gain 3 life and draw three cards.\n20 | Search your library for a card. If it's an artifact card, you may put it onto the battlefield. Otherwise, put that card into your hand. Then shuffle."
	},
	{
		"id": "e571614b-cef1-4e44-bfe4-0029db9694eb",
		"oracle_id": "3c43efd6-b1a8-452c-ae20-9a936c3340ab",
		"name": "Treasure Vault",
		"layout": "normal",
		"type_line": "Artifact Land",
		"mana_cost": "",
		"cmc": 0.0,
		"keywords": [
			"Treasure"
		],
		"produced_mana": [
			"C"
		],
		"oracle_text": "{T}: Add {C}.\n{X}{X}, {T}, Sacrifice this land: Create X Treasure tokens."
	},
	{
		"id": "925e0135-7196-4f9c-83a5-93810dc22882",
		"oracle_id": "2769751d-ca67-4d6e-93c9-9587367ae8ab",
		"name": "Trespasser's Curse",
		"layout": "normal",
		"type_line": "Enchantment — Aura Curse",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant player\nWhenever a creature enchanted player controls enters, that player loses 1 life and you gain 1 life."
	},
	{
		"id": "3c83a6e2-2c4e-40fb-b954-f78cd1553687",
		"oracle_id": "48090c64-f41a-447b-ad7a-54e3194f759b",
		"name": "Triplicate Spirits",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{4}{W}{W}",
		"cmc": 6.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Convoke"
		],
		"oracle_text": "Convoke (Your creatures can help cast this spell. Each creature you tap while casting this spell pays for {1} or one mana of that creature's color.)\nCreate three 1/1 white Spirit creature tokens with flying."
	},
	{
		"id": "8bba47c1-a874-456e-bea3-e99e2d61cfba",
		"oracle_id": "8a15841a-dcb6-454a-b865-43a067f42b4e",
		"name": "Trufflesnout",
		"layout": "normal",
		"type_line": "Creature — Boar",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "When this creature enters, choose one —\n• Put a +1/+1 counter on this creature.\n• You gain 4 life.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "68e9ba91-9bab-4b2f-a82d-05b333b8deed",
		"oracle_id": "a2193302-402a-4cf0-8014-5facecad647b",
		"name": "Twin-Silk Spider",
		"layout": "normal",
		"type_line": "Creature — Spider",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Reach"
		],
		"oracle_text": "Reach\nWhen this creature enters, create a 1/2 green Spider creature token with reach.",
		"power": "1",
		"toughness": "2"
	},
	{
		"id": "65bc57a6-146f-4b7a-8966-1fbb991de356",
		"oracle_id": "ff812a78-3fe7-47bc-9984-1c2380cff5b1",
		"name": "Twinmaw Stormbrood // Charring Bite",
		"layout": "adventure",
		"type_line": "Creature — Dragon // Sorcery — Omen",
		"mana_cost": "{5}{W} // {1}{R}",
		"cmc": 6.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"R",
			"W"
		],
		"keywords": [
			"Flying"
		],
		"power": "5",
		"toughness": "4",
		"card_faces": [
			{
				"name": "Twinmaw Stormbrood",
				"type_line": "Creature — Dragon",
				"mana_cost": "{5}{W}",
				"oracle_text": "Flying\nWhen this creature enters, you gain 5 life.",
				"power": "5",
				"toughness": "4"
			},
			{
				"name": "Charring Bite",
				"type_line": "Sorcery — Omen",
				"mana_cost": "{1}{R}",
				"oracle_text": "Charring Bite deals 5 damage to target creature without flying. (Then shuffle this card into its owner's library.)"
			}
		]
	},
	{
		"id": "96116efa-b580-4764-aba5-09cb8ce24806",
		"oracle_id": "3b61b6da-44ed-4766-8134-fca37afd3f2a",
		"name": "Underdark Basilisk",
		"layout": "normal",
		"type_line": "Creature — Basilisk",
		"mana_cost": "{1}{G}",
		"cmc": 2.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Deathtouch"
		],
		"oracle_text": "Deathtouch",
		"power": "1",
		"toughness": "2"
	},
	{
		"id": "df45d3af-008d-450d-827c-1a859e7baba5",
		"oracle_id": "498c10c9-253d-4b15-b48c-1509381b17e8",
		"name": "Unexpected Windfall",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{2}{R}{R}",
		"cmc": 4.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Treasure"
		],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "As an additional cost to cast this spell, discard a card.\nDraw two cards and create two Treasure tokens. (They're artifacts with \"{T}, Sacrifice this token: Add one mana of any color.\")"
	},
	{
		"id": "2578f3b5-c233-4f44-8b10-5a9dc311add5",
		"oracle_id": "4eaa100c-f1ef-4a2b-9370-5dad7f3a95f2",
		"name": "Unleash Fury",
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
		"keywords": [
			"Double"
		],
		"oracle_text": "Double the power of target creature until end of turn."
	},
	{
		"id": "dba729d8-fd5e-4183-806a-0997f443a58f",
		"oracle_id": "652f049d-770e-4bd7-b65f-fe56e618366a",
		"name": "Untethered Express",
		"layout": "normal",
		"type_line": "Artifact — Vehicle",
		"mana_cost": "{4}",
		"cmc": 4.0,
		"keywords": [
			"Crew",
			"Trample"
		],
		"oracle_text": "Trample\nWhenever this Vehicle attacks, put a +1/+1 counter on it.\nCrew 1 (Tap any number of creatures you control with total power 1 or more: This Vehicle becomes an artifact creature until end of turn.)",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "30448144-639a-43c7-a408-bd6ed543c231",
		"oracle_id": "40d483fb-0dc7-413e-87f9-8d7cb7883fca",
		"name": "Unwilling Ingredient",
		"layout": "normal",
		"type_line": "Creature — Frog",
		"mana_cost": "{B}",
		"cmc": 1.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Menace"
		],
		"oracle_text": "Menace (This creature can't be blocked except by two or more creatures.)\n{2}{B}, Exile this card from your graveyard: You draw a card and you lose 1 life.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "11da39d6-cfa6-498d-91b1-11454cc7e5a3",
		"oracle_id": "df08ac72-010f-42f8-beb3-6d645c638e1e",
		"name": "Uthros, Titanic Godcore",
		"layout": "normal",
		"type_line": "Land — Planet",
		"cmc": 0.0,
		"colors": [],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Station"
		],
		"produced_mana": [
			"U"
		],
		"oracle_text": "This land enters tapped.\n{T}: Add {U}.\nStation (Tap another creature you control: Put charge counters equal to its power on this Planet. Station only as a sorcery.)\n12+ | {U}, {T}: Add {U} for each artifact you control."
	},
	{
		"id": "5a85b8d6-36f7-4bde-a5f5-12509adac68f",
		"oracle_id": "b5c03abf-4297-4402-9107-539e92d41f2f",
		"name": "Valiant Knight",
		"layout": "normal",
		"type_line": "Creature — Human Knight",
		"mana_cost": "{3}{W}",
		"cmc": 4.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [],
		"oracle_text": "Other Knights you control get +1/+1.\n{3}{W}{W}: Knights you control gain double strike until end of turn.",
		"power": "3",
		"toughness": "4"
	},
	{
		"id": "e976523b-55cf-4cc0-b537-bb7c629004b4",
		"oracle_id": "18a5e71e-eb75-4ac7-bedd-2220aaa24f78",
		"name": "Valkyrie Harbinger",
		"layout": "normal",
		"type_line": "Creature — Angel Cleric",
		"mana_cost": "{4}{W}{W}",
		"cmc": 6.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying",
			"Lifelink"
		],
		"oracle_text": "Flying\nLifelink (Damage dealt by this creature also causes you to gain that much life.)\nAt the beginning of each end step, if you gained 4 or more life this turn, create a 4/4 white Angel creature token with flying and vigilance.",
		"power": "4",
		"toughness": "5"
	},
	{
		"id": "19dbd2db-ab33-4171-ae51-aa66c79b97b2",
		"oracle_id": "64cf5d59-7bcd-4b0b-a160-c8468d4c0f60",
		"name": "Vault Skirge",
		"layout": "normal",
		"type_line": "Artifact Creature — Phyrexian Imp",
		"mana_cost": "{1}{B/P}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Flying",
			"Lifelink"
		],
		"oracle_text": "({B/P} can be paid with either {B} or 2 life.)\nFlying\nLifelink (Damage dealt by this creature also causes you to gain that much life.)",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "d05a2b18-f562-4aa5-8979-4c6942ce7edf",
		"oracle_id": "244d4807-0802-41bc-9460-55ac38a28a72",
		"name": "Vendilion Clique",
		"layout": "normal",
		"type_line": "Legendary Creature — Faerie Wizard",
		"mana_cost": "{1}{U}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Flying",
			"Flash"
		],
		"oracle_text": "Flash\nFlying\nWhen Vendilion Clique enters, look at target player's hand. You may choose a nonland card from it. If you do, that player reveals the chosen card, puts it on the bottom of their library, then draws a card.",
		"power": "3",
		"toughness": "1"
	},
	{
		"id": "e0c20579-d48d-4c9a-926c-d2ef538f9f2e",
		"oracle_id": "d157a9df-59bc-40ad-b62b-43f973f14be1",
		"name": "Venerated Loxodon",
		"layout": "normal",
		"type_line": "Creature — Elephant Cleric",
		"mana_cost": "{4}{W}",
		"cmc": 5.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Convoke"
		],
		"oracle_text": "Convoke (Your creatures can help cast this spell. Each creature you tap while casting this spell pays for {1} or one mana of that creature's color.)\nWhen this creature enters, put a +1/+1 counter on each creature that convoked it.",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "d405e1bc-bf58-4cce-8abe-57fb40ef0996",
		"oracle_id": "be3dd4f6-794d-4bce-b71e-4b3477d5d388",
		"name": "Vengeful Warchief",
		"layout": "normal",
		"type_line": "Creature — Orc Warrior",
		"mana_cost": "{4}{B}",
		"cmc": 5.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Whenever you lose life for the first time each turn, put a +1/+1 counter on this creature. (Damage causes loss of life.)",
		"power": "4",
		"toughness": "4"
	},
	{
		"id": "b36f2399-bf72-48ab-9314-834b69194d5d",
		"oracle_id": "f0bbd988-50b7-476c-9183-dfabd4a95079",
		"name": "Verdant Embrace",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{3}{G}{G}",
		"cmc": 5.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nEnchanted creature gets +3/+3 and has \"At the beginning of each upkeep, create a 1/1 green Saproling creature token.\""
	},
	{
		"id": "0a72a7ae-8c40-4c8e-8fb5-f5f2e1a71792",
		"oracle_id": "7a21ea22-3cd7-4c11-8895-5943c0d93a0d",
		"name": "Verdant Force",
		"layout": "normal",
		"type_line": "Creature — Elemental",
		"mana_cost": "{5}{G}{G}{G}",
		"cmc": 8.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [],
		"oracle_text": "At the beginning of each upkeep, create a 1/1 green Saproling creature token.",
		"power": "7",
		"toughness": "7"
	},
	{
		"id": "474aa068-bf84-46c6-a94c-9af1d69ad03a",
		"oracle_id": "6ee71432-a44d-495e-86ea-d495d891c331",
		"name": "Verdant Sun's Avatar",
		"layout": "normal",
		"type_line": "Creature — Dinosaur Avatar",
		"mana_cost": "{5}{G}{G}",
		"cmc": 7.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"oracle_text": "Whenever this creature or another creature you control enters, you gain life equal to that creature's toughness.",
		"power": "5",
		"toughness": "5"
	},
	{
		"id": "6109c345-ce73-44b6-9228-5c4882764fab",
		"oracle_id": "bd6ce147-c991-40ac-b276-65b630fad8b6",
		"name": "Volcanic Fallout",
		"layout": "normal",
		"type_line": "Instant",
		"mana_cost": "{1}{R}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "This spell can't be countered.\nVolcanic Fallout deals 2 damage to each creature and each player."
	},
	{
		"id": "bfda77d7-b984-463f-ad15-e93851a39618",
		"oracle_id": "5d96840e-f9b3-4c86-8f59-f12e5736318f",
		"name": "Voracious Greatshark",
		"layout": "normal",
		"type_line": "Creature — Shark",
		"mana_cost": "{3}{U}{U}",
		"cmc": 5.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Flash"
		],
		"oracle_text": "Flash (You may cast this spell any time you could cast an instant.)\nWhen this creature enters, counter target artifact or creature spell.",
		"power": "5",
		"toughness": "4"
	},
	{
		"id": "1a696fe5-410c-4699-b1d1-1a9c771d664a",
		"oracle_id": "25b0876e-c995-486e-8536-6e68b76b9c86",
		"name": "Voracious Tome-Skimmer",
		"layout": "normal",
		"type_line": "Creature — Faerie Rogue",
		"mana_cost": "{U/B}{U/B}{U/B}",
		"cmc": 3.0,
		"colors": [
			"B",
			"U"
		],
		"color_identity": [
			"B",
			"U"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhenever you cast a spell during an opponent's turn, you may pay 1 life. If you do, draw a card.",
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "105964a7-88b7-4340-aa66-e908189a3638",
		"oracle_id": "54702a84-3125-41a7-a875-fe2ec870836d",
		"name": "War Squeak",
		"layout": "normal",
		"type_line": "Enchantment — Aura",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Enchant"
		],
		"oracle_text": "Enchant creature\nWhen this Aura enters, target creature an opponent controls can't block this turn.\nEnchanted creature gets +1/+1 and has haste."
	},
	{
		"id": "aa5341b9-06e4-4360-a75d-f405d468276e",
		"oracle_id": "86f725f6-b48b-4dcc-9a02-e258a226e31c",
		"name": "Wardscale Crocodile",
		"layout": "normal",
		"type_line": "Creature — Crocodile",
		"mana_cost": "{4}{G}",
		"cmc": 5.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Hexproof"
		],
		"oracle_text": "Hexproof (This creature can't be the target of spells or abilities your opponents control.)",
		"power": "5",
		"toughness": "3"
	},
	{
		"id": "54f26697-0d4b-4af4-a644-3d0ae13f1d2e",
		"oracle_id": "46f01d1c-7ab6-4a58-97ce-57a4eb99843c",
		"name": "Wary Okapi",
		"layout": "normal",
		"type_line": "Creature — Antelope",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Vigilance"
		],
		"oracle_text": "Vigilance",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "5a6baaf6-832c-4352-8b7b-872ca559fe3b",
		"oracle_id": "10d366cb-b92f-401c-a88e-60b267bd8ae5",
		"name": "Weapon Rack",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{4}",
		"cmc": 4.0,
		"colors": [],
		"color_identity": [],
		"oracle_text": "This artifact enters with three +1/+1 counters on it.\n{T}: Move a +1/+1 counter from this artifact onto target creature. Activate only as a sorcery."
	},
	{
		"id": "f4acd88d-fc44-4ff8-81d7-5a8350fd6731",
		"oracle_id": "bdf28770-0962-4317-822f-c187bc6706d1",
		"name": "Whirlermaker",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{3}",
		"cmc": 3.0,
		"colors": [],
		"color_identity": [],
		"oracle_text": "{4}, {T}: Create a 1/1 colorless Thopter artifact creature token with flying."
	},
	{
		"id": "56a25eb1-bdb8-4f86-8d9a-3055ad1b2a13",
		"oracle_id": "4fbfc814-df10-4d61-ada9-c96cc8ee8d8c",
		"name": "Whirlwing Stormbrood // Dynamic Soar",
		"layout": "adventure",
		"type_line": "Creature — Dragon // Sorcery — Omen",
		"mana_cost": "{4}{U} // {2}{G}",
		"cmc": 5.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"G",
			"U"
		],
		"keywords": [
			"Flying",
			"Flash"
		],
		"power": "4",
		"toughness": "3",
		"card_faces": [
			{
				"name": "Whirlwing Stormbrood",
				"type_line": "Creature — Dragon",
				"mana_cost": "{4}{U}",
				"oracle_text": "Flash\nFlying\nYou may cast sorcery spells and Dragon spells as though they had flash.",
				"power": "4",
				"toughness": "3"
			},
			{
				"name": "Dynamic Soar",
				"type_line": "Sorcery — Omen",
				"mana_cost": "{2}{G}",
				"oracle_text": "Put three +1/+1 counters on target creature you control. (Then shuffle this card into its owner's library.)"
			}
		]
	},
	{
		"id": "a175b24c-c256-45a8-b24a-6b83e42d5efa",
		"oracle_id": "d27ffb4c-3a34-41aa-b464-6b897132c4ea",
		"name": "Wily Goblin",
		"layout": "normal",
		"type_line": "Creature — Goblin Pirate",
		"mana_cost": "{R}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [
			"Treasure"
		],
		"produced_mana": [
			"B",
			"G",
			"R",
			"U",
			"W"
		],
		"oracle_text": "When this creature enters, create a Treasure token. (It's an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "51c15046-dd24-41aa-96f3-fb008a6988dd",
		"oracle_id": "cb65ee08-bfdb-4c18-8967-8bcf31fcabfa",
		"name": "Witch's Cauldron",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{B}",
		"cmc": 1.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "{1}{B}, {T}, Sacrifice a creature: You gain 1 life and draw a card."
	},
	{
		"id": "316398d0-cf0a-43ed-a419-aaf0ea44b9c1",
		"oracle_id": "6c8f276e-4e7b-4974-ab02-9356cc0ffb2b",
		"name": "Witch's Cottage",
		"layout": "normal",
		"type_line": "Land — Swamp",
		"mana_cost": "",
		"cmc": 0.0,
		"color_identity": [
			"B"
		],
		"produced_mana": [
			"B"
		],
		"oracle_text": "({T}: Add {B}.)\nThis land enters tapped unless you control three or more other Swamps.\nWhen this land enters untapped, you may put target creature card from your graveyard on top of your library."
	},
	{
		"id": "8c9f3b3b-de16-4ae5-844e-1373e0f84469",
		"oracle_id": "abe06b4d-e7f0-4125-8cfc-e36296e8bacd",
		"name": "Witch's Familiar",
		"layout": "normal",
		"type_line": "Creature — Frog",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "1546013b-89d7-46b8-bfcb-9d150a50499f",
		"oracle_id": "8fa0fe02-2452-4386-8e0c-165757b0f0a3",
		"name": "Witch's Oven",
		"layout": "normal",
		"type_line": "Artifact",
		"mana_cost": "{1}",
		"cmc": 1.0,
		"keywords": [
			"Food"
		],
		"oracle_text": "{T}, Sacrifice a creature: Create a Food token. If the sacrificed creature's toughness was 4 or greater, create two Food tokens instead. (They're artifacts with \"{2}, {T}, Sacrifice this token: You gain 3 life.\")"
	},
	{
		"id": "3461d6e4-63ad-4354-9880-58e09bbb7d6f",
		"oracle_id": "7b0d9139-b3ad-4065-9b55-aeeda8950bee",
		"name": "Witch's Vengeance",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{1}{B}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Creatures of the creature type of your choice get -3/-3 until end of turn."
	},
	{
		"id": "2a6e2897-5f9e-4227-bf31-7903482d0467",
		"oracle_id": "3c075bb6-1831-4521-bd8d-4ed2825ae796",
		"name": "World Shaper",
		"layout": "normal",
		"type_line": "Creature — Merfolk Shaman",
		"mana_cost": "{3}{G}",
		"cmc": 4.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [
			"Mill"
		],
		"oracle_text": "Whenever this creature attacks, you may mill three cards.\nWhen this creature dies, return all land cards from your graveyard to the battlefield tapped.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "2d0fd73f-e161-4e42-b4f9-9246a9dba785",
		"oracle_id": "6eb21aca-116e-427b-9e75-8adaee0cc62a",
		"name": "Wormhole Serpent",
		"layout": "normal",
		"type_line": "Creature — Serpent",
		"mana_cost": "{4}{U}",
		"cmc": 5.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "{3}{U}: Target creature can't be blocked this turn.",
		"power": "3",
		"toughness": "5"
	},
	{
		"id": "ae7eb7e9-288e-447e-919d-a91a40717eb6",
		"oracle_id": "42a1954f-774e-4d80-98b3-a736f23e2060",
		"name": "Yavimaya Sapherd",
		"layout": "normal",
		"type_line": "Creature — Fungus",
		"mana_cost": "{2}{G}",
		"cmc": 3.0,
		"colors": [
			"G"
		],
		"color_identity": [
			"G"
		],
		"keywords": [],
		"oracle_text": "When this creature enters, create a 1/1 green Saproling creature token.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "bc846a79-9ff9-41ca-8c5b-07509e9b1047",
		"oracle_id": "5fac139a-07d3-4e6c-98e3-d98b199f7a6f",
		"name": "Young Pyromancer",
		"layout": "normal",
		"type_line": "Creature — Human Shaman",
		"mana_cost": "{1}{R}",
		"cmc": 2.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "Whenever you cast an instant or sorcery spell, create a 1/1 red Elemental creature token.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "9577d16a-e6ed-4d98-b90f-2abfc9b9586a",
		"oracle_id": "6d37ba4b-ff56-4eec-9dc2-2d7f357dc9c9",
		"name": "Youthful Valkyrie",
		"layout": "normal",
		"type_line": "Creature — Angel",
		"mana_cost": "{1}{W}",
		"cmc": 2.0,
		"colors": [
			"W"
		],
		"color_identity": [
			"W"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nWhenever another Angel you control enters, put a +1/+1 counter on this creature.",
		"power": "1",
		"toughness": "3"
	},
	{
		"id": "a7e0e09c-ed43-4a37-85f2-c60bdfdb2624",
		"oracle_id": "8ef06396-861d-4599-9976-6e5c04575456",
		"name": "Yuan-Ti Fang-Blade",
		"layout": "normal",
		"type_line": "Creature — Snake Rogue",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Venture into the dungeon",
			"Deathtouch"
		],
		"oracle_text": "Deathtouch\nWhenever this creature deals combat damage to a player, venture into the dungeon. (Enter the first room or advance to the next room.)",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "05c5a9a8-badd-43ab-8408-a13e75407681",
		"oracle_id": "23270e4a-a222-4ffb-a946-d0e20d665187",
		"name": "Zacama, Primal Calamity",
		"layout": "normal",
		"type_line": "Legendary Creature — Elder Dinosaur",
		"mana_cost": "{6}{R}{G}{W}",
		"cmc": 9.0,
		"colors": [
			"G",
			"R",
			"W"
		],
		"color_identity": [
			"G",
			"R",
			"W"
		],
		"keywords": [
			"Reach",
			"Vigilance",
			"Trample"
		],
		"oracle_text": "Reach, vigilance, trample\nWhen Zacama enters, if you cast it, untap all lands you control.\n{2}{R}: Zacama deals 3 damage to target creature.\n{2}{G}: Destroy target artifact or enchantment.\n{2}{W}: You gain 3 life.",
		"power": "9",
		"toughness": "9"
	},
	{
		"id": "1431fe83-7dc7-4c40-8d66-6525560e4323",
		"oracle_id": "9fed6494-3bdd-4bc6-901f-da5fb623b152",
		"name": "Zenith Chronicler",
		"layout": "normal",
		"type_line": "Artifact Creature — Phyrexian Construct",
		"mana_cost": "{2}",
		"cmc": 2.0,
		"oracle_text": "Whenever a player casts their first multicolored spell each turn, each other player draws a card.",
		"power": "3",
		"toughness": "1"
	},
	{
		"id": "4d0566fd-3775-48f1-ba22-6e659558c3d3",
		"oracle_id": "02f3b9c3-f611-4f05-ab3e-b296916efdad",
		"name": "Zephyr Boots",
		"layout": "normal",
		"type_line": "Artifact — Equipment",
		"mana_cost": "{1}",
		"cmc": 1.0,
		"colors": [],
		"color_identity": [],
		"keywords": [
			"Equip"
		],
		"oracle_text": "Equipped creature has flying.\nWhenever equipped creature deals combat damage to a player, draw a card, then discard a card.\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)"
	},
	{
		"id": "05b50907-41e2-4613-b030-7c6556874bd2",
		"oracle_id": "bb95db4d-5017-4121-bf79-d68476602d8c",
		"name": "Zombify",
		"layout": "normal",
		"type_line": "Sorcery",
		"mana_cost": "{3}{B}",
		"cmc": 4.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"oracle_text": "Return target creature card from your graveyard to the battlefield."
	}
]`
