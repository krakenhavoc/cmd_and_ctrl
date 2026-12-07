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
		"oracle_text": "When this creature dies, draw a card.",
		"power": "3",
		"toughness": "2"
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
		"oracle_text": "Choose one —\n• Abrade deals 3 damage to target creature.\n• Destroy target artifact."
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
		"oracle_text": "Crackle with Power deals five times X damage to each of up to X targets."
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
		"oracle_text": "Target creature gets +3/+3 until end of turn."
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
	}
]`
