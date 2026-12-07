package effects

// spellbook_cards_s8_34.go — the printed records of the cards S82 GAP8
// seam S8-34 (#6479) conjures that conjurable_cards.go and
// spellbook_cards.go do not already hold: Bind to Secrecy's and Ominous
// Traveler's spellbooks (spellbooks_s8_34.go) and Davriel, Soul Broker's
// Manor Guardian. Same trimmed Scryfall shape; ConjurableRecords reads
// all three lists and TestConjurableRecordsMatchTheDump holds every field
// to the dump. Generated from the Scryfall dump.

const digitalDefinitionRecordsJSON = `[
	{
		"id": "687b8e00-80f4-474b-927f-d208a2e8c205",
		"oracle_id": "575ffeb4-6d12-4f69-bcc9-15db325daac1",
		"name": "Archghoul of Thraben",
		"layout": "normal",
		"type_line": "Creature — Zombie Cleric",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "Whenever this creature or another Zombie you control dies, look at the top card of your library. If it's a Zombie card, you may reveal it and put it into your hand. If you don't put the card into your hand, you may put it into your graveyard.",
		"power": "3",
		"toughness": "2"
	},
	{
		"id": "3bda5cf5-309c-480d-8fa3-75c66480304a",
		"oracle_id": "d72b8254-3df8-431b-955a-ec2aea493e2b",
		"name": "Bladestitched Skaab",
		"layout": "normal",
		"type_line": "Creature — Zombie Soldier",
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
		"keywords": [],
		"oracle_text": "Other Zombies you control get +1/+0.",
		"power": "2",
		"toughness": "3"
	},
	{
		"id": "d3bfa5bc-bcb9-4649-96b8-3cded84a25a2",
		"oracle_id": "f3654fbd-16a5-4953-84ac-534e8421032f",
		"name": "Champion of the Perished",
		"layout": "normal",
		"type_line": "Creature — Zombie",
		"mana_cost": "{B}",
		"cmc": 1.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "Whenever another Zombie you control enters, put a +1/+1 counter on this creature.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "c151c2e9-a7d1-42ee-a68c-885df78db53e",
		"oracle_id": "e2aeac0b-af74-4c47-9ac1-51fbf869c95f",
		"name": "Corpse Churn",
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
		"keywords": [
			"Mill"
		],
		"oracle_text": "Mill three cards, then you may return a creature card from your graveyard to your hand. (To mill three cards, put the top three cards of your library into your graveyard.)"
	},
	{
		"id": "11f7bdf8-505e-4ed2-8a3b-aba263afd196",
		"oracle_id": "c2ba1c3b-08c7-4835-81f4-2f98843fb7b8",
		"name": "Corpse Hauler",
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
		"keywords": [],
		"oracle_text": "{2}{B}, Sacrifice this creature: Return target creature card from your graveyard to your hand.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "7698e47b-ffc7-4463-9388-e18587920887",
		"oracle_id": "d8ff239c-cd71-4cd2-9e96-792a116989ca",
		"name": "Courier Bat",
		"layout": "normal",
		"type_line": "Creature — Bat",
		"mana_cost": "{2}{B}",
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
		"oracle_text": "Flying\nWhen this creature enters, if you gained life this turn, return up to one target creature card from your graveyard to your hand.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "58d2b8eb-be8e-4e6b-8207-64003a637752",
		"oracle_id": "145ef633-a2e0-4bd9-a866-5767821eb44f",
		"name": "Dominating Vampire",
		"layout": "normal",
		"type_line": "Creature — Vampire",
		"mana_cost": "{1}{R}{R}",
		"cmc": 3.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "When this creature enters, gain control of target creature with mana value less than or equal to the number of Vampires you control until end of turn. Untap that creature. It gains haste until end of turn.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "e7197657-9e30-47ae-aaef-c3813626eef8",
		"oracle_id": "a421582a-f673-4f43-beb5-28ee785da11e",
		"name": "Durable Coilbug",
		"layout": "normal",
		"type_line": "Creature — Insect",
		"mana_cost": "{1}{B}",
		"cmc": 2.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "{4}{B}: Return this card from your graveyard to your hand.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "da9d87ed-a1c2-48a7-995e-b462a87dad6a",
		"oracle_id": "46d6bc30-9a21-4476-947b-87951cd9c882",
		"name": "Falkenrath Pit Fighter",
		"layout": "normal",
		"type_line": "Creature — Vampire Warrior",
		"mana_cost": "{R}",
		"cmc": 1.0,
		"colors": [
			"R"
		],
		"color_identity": [
			"R"
		],
		"keywords": [],
		"oracle_text": "{1}{R}, Discard a card, Sacrifice a Vampire: Draw two cards. Activate only if an opponent lost life this turn.",
		"power": "2",
		"toughness": "1"
	},
	{
		"id": "02e98ae6-51f8-46be-b948-cb705a0b104b",
		"oracle_id": "5187c0b2-1996-42ea-bd77-3031b3add596",
		"name": "Fear of Death",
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
			"Enchant",
			"Mill"
		],
		"oracle_text": "Enchant creature\nWhen this Aura enters, mill two cards. (Put the top two cards of your library into your graveyard.)\nEnchanted creature gets -X/-0, where X is the number of cards in your graveyard."
	},
	{
		"id": "a993a4f2-267f-41fe-bd54-9421abbf1b66",
		"oracle_id": "67330f45-d08c-4fe2-8ae3-8d18939c512a",
		"name": "Gorging Vulture",
		"layout": "normal",
		"type_line": "Creature — Bird",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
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
		"oracle_text": "Flying\nWhen this creature enters, mill four cards. You gain 1 life for each creature card milled this way. (To mill four cards, put the top four cards of your library into your graveyard.)",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "54280b46-470f-46bd-9407-5bb5e34302b1",
		"oracle_id": "d4fdacd7-3101-44e2-a880-dde7326137a4",
		"name": "Headless Rider",
		"layout": "normal",
		"type_line": "Creature — Zombie",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "Whenever this creature or another nontoken Zombie you control dies, create a 2/2 black Zombie creature token.",
		"power": "3",
		"toughness": "1"
	},
	{
		"id": "3a79a435-9b58-4bcd-8544-79d9a71d85a2",
		"oracle_id": "9c5897cd-f209-4e51-adc2-d791e5671029",
		"name": "Heron-Blessed Geist",
		"layout": "normal",
		"type_line": "Creature — Spirit",
		"mana_cost": "{4}{W}",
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
		"oracle_text": "Flying\n{3}{W}, Exile this card from your graveyard: Create two 1/1 white Spirit creature tokens with flying. Activate only if you control an enchantment and only as a sorcery.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "de7b7d93-fe69-4b18-b398-cf1a61eed175",
		"oracle_id": "cede233b-4e27-4738-8099-c8e46862ba96",
		"name": "Howlpack Piper // Wildsong Howler",
		"layout": "transform",
		"type_line": "Creature — Human Werewolf // Creature — Werewolf",
		"cmc": 4.0,
		"color_identity": [
			"G"
		],
		"keywords": [
			"Transform",
			"Daybound",
			"Nightbound"
		],
		"card_faces": [
			{
				"name": "Howlpack Piper",
				"mana_cost": "{3}{G}",
				"type_line": "Creature — Human Werewolf",
				"oracle_text": "This spell can't be countered.\n{1}{G}, {T}: You may put a creature card from your hand onto the battlefield. If it's a Wolf or Werewolf, untap this creature. Activate only as a sorcery.\nDaybound (If a player casts no spells during their own turn, it becomes night next turn.)",
				"colors": [
					"G"
				],
				"power": "2",
				"toughness": "2"
			},
			{
				"name": "Wildsong Howler",
				"type_line": "Creature — Werewolf",
				"oracle_text": "Whenever this creature enters or transforms into Wildsong Howler, look at the top six cards of your library. You may reveal a creature card from among them and put it into your hand. Put the rest on the bottom of your library in a random order.\nNightbound (If a player casts at least two spells during their own turn, it becomes day next turn.)",
				"colors": [
					"G"
				],
				"color_indicator": [
					"G"
				],
				"power": "4",
				"toughness": "4"
			}
		]
	},
	{
		"id": "5f826404-3df5-4b0c-9739-837938ac8401",
		"oracle_id": "b6492082-d0ef-4f7c-a4b1-f8ecf6eb0890",
		"name": "Liliana's Elite",
		"layout": "normal",
		"type_line": "Creature — Zombie",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "This creature gets +1/+1 for each creature card in your graveyard.",
		"power": "1",
		"toughness": "1"
	},
	{
		"id": "c02063ff-5b25-47de-9359-de44dddfac89",
		"oracle_id": "035f0aae-9c23-4b22-8c87-0d66b84b7962",
		"name": "Locked in the Cemetery",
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
		"oracle_text": "Enchant creature\nWhen this Aura enters, if there are five or more cards in your graveyard, tap enchanted creature.\nEnchanted creature doesn't untap during its controller's untap step."
	},
	{
		"id": "2940839a-9aa3-4e0e-801e-ef927d40dd77",
		"oracle_id": "05b4e715-49d6-4cc0-9ae5-70c41b7ab58c",
		"name": "Manor Guardian",
		"layout": "normal",
		"type_line": "Creature — Demon",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [
			"Seek"
		],
		"oracle_text": "When Manor Guardian dies, each player seeks a nonland card with mana value 2 or less. (To seek a card, put one at random from your library into your hand.)",
		"power": "4",
		"toughness": "3"
	},
	{
		"id": "9060b7b5-3ef1-443e-8f8a-450cc42c43a6",
		"oracle_id": "249e18a4-12c5-4836-a172-cb4e9b9cb7d7",
		"name": "Naga Oracle",
		"layout": "normal",
		"type_line": "Creature — Snake Cleric",
		"mana_cost": "{3}{U}",
		"cmc": 4.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Surveil"
		],
		"oracle_text": "When this creature enters, surveil 3. (Look at the top three cards of your library, then put any number of them into your graveyard and the rest on top of your library in any order.)",
		"power": "2",
		"toughness": "4"
	},
	{
		"id": "0c0a75e1-234e-4798-9fdc-d5679c6f4277",
		"oracle_id": "a30159ae-f6a6-4e29-bca2-769d3657d310",
		"name": "Necrotic Wound",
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
		"keywords": [
			"Undergrowth"
		],
		"oracle_text": "Undergrowth — Target creature gets -X/-X until end of turn, where X is the number of creature cards in your graveyard. If that creature would die this turn, exile it instead."
	},
	{
		"id": "d319c8a2-ae7b-4077-8b11-97937979fed2",
		"oracle_id": "e8210145-a6ac-4f84-a74c-a5799c5e9434",
		"name": "Obsessive Stitcher",
		"layout": "normal",
		"type_line": "Creature — Human Wizard",
		"mana_cost": "{1}{U}{B}",
		"cmc": 3.0,
		"colors": [
			"B",
			"U"
		],
		"color_identity": [
			"B",
			"U"
		],
		"keywords": [],
		"oracle_text": "{T}: Draw a card, then discard a card.\n{2}{U}{B}, {T}, Sacrifice this creature: Return target creature card from your graveyard to the battlefield.",
		"power": "0",
		"toughness": "3"
	},
	{
		"id": "3b34b726-b614-47c9-a36c-f04e47e24bf8",
		"oracle_id": "1f65c853-5262-4b75-b324-1fe0c165170d",
		"name": "Patrician Geist",
		"layout": "normal",
		"type_line": "Creature — Spirit Knight",
		"mana_cost": "{2}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Flying"
		],
		"oracle_text": "Flying\nOther Spirits you control get +1/+1.\nSpells you cast from your graveyard cost {1} less to cast.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "2d08f061-5ef8-46fa-a547-4389cd6ffe10",
		"oracle_id": "d70ee6f1-541b-43b4-897c-68a231beb894",
		"name": "Shipwreck Sifters",
		"layout": "normal",
		"type_line": "Creature — Spirit",
		"mana_cost": "{1}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [],
		"oracle_text": "When this creature enters, draw a card, then discard a card.\nWhenever you discard a Spirit card or a card with disturb, put a +1/+1 counter on this creature.",
		"power": "1",
		"toughness": "2"
	},
	{
		"id": "795e42fd-78d8-4c82-b512-b0255f697b5d",
		"oracle_id": "3dc225a2-61b6-4ac9-a86b-df0c2b0b3898",
		"name": "Steelclad Spirit",
		"layout": "normal",
		"type_line": "Creature — Spirit",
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
		"oracle_text": "Defender\nWhenever an enchantment you control enters, this creature can attack this turn as though it didn't have defender.",
		"power": "3",
		"toughness": "3"
	},
	{
		"id": "fd7b2ee8-9f2f-4624-a788-15b88e6a2d50",
		"oracle_id": "02b5acf3-47cb-4d39-9307-e02656f1879b",
		"name": "Strategic Planning",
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
		"oracle_text": "Look at the top three cards of your library. Put one of them into your hand and the rest into your graveyard."
	},
	{
		"id": "485d6a5a-2054-47d5-91b8-71ce308ed4dc",
		"oracle_id": "c85987b4-090e-472e-b9af-1114cce56ffb",
		"name": "Stromkirk Bloodthief",
		"layout": "normal",
		"type_line": "Creature — Vampire Rogue",
		"mana_cost": "{2}{B}",
		"cmc": 3.0,
		"colors": [
			"B"
		],
		"color_identity": [
			"B"
		],
		"keywords": [],
		"oracle_text": "At the beginning of your end step, if an opponent lost life this turn, put a +1/+1 counter on target Vampire you control.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "54c92a0d-ab6e-45b2-b7a8-e13a5dd4e74e",
		"oracle_id": "45d49831-548a-4a0e-9a18-9f7397913895",
		"name": "Tovolar, Dire Overlord // Tovolar, the Midnight Scourge",
		"layout": "transform",
		"type_line": "Legendary Creature — Human Werewolf // Legendary Creature — Werewolf",
		"cmc": 3.0,
		"color_identity": [
			"G",
			"R"
		],
		"keywords": [
			"Daybound",
			"Transform",
			"Nightbound"
		],
		"card_faces": [
			{
				"name": "Tovolar, Dire Overlord",
				"mana_cost": "{1}{R}{G}",
				"type_line": "Legendary Creature — Human Werewolf",
				"oracle_text": "Whenever a Wolf or Werewolf you control deals combat damage to a player, draw a card.\nAt the beginning of your upkeep, if you control three or more Wolves and/or Werewolves, it becomes night. Then transform any number of Human Werewolves you control.\nDaybound",
				"colors": [
					"G",
					"R"
				],
				"power": "3",
				"toughness": "3"
			},
			{
				"name": "Tovolar, the Midnight Scourge",
				"type_line": "Legendary Creature — Werewolf",
				"oracle_text": "Whenever a Wolf or Werewolf you control deals combat damage to a player, draw a card.\n{X}{R}{G}: Target Wolf or Werewolf you control gets +X/+0 and gains trample until end of turn.\nNightbound",
				"colors": [
					"G",
					"R"
				],
				"color_indicator": [
					"G",
					"R"
				],
				"power": "4",
				"toughness": "4"
			}
		]
	},
	{
		"id": "dc7f0181-0c0c-4084-9277-add0a2fe842c",
		"oracle_id": "134dfb35-0c32-4143-aa63-7701f406b59e",
		"name": "Unmarked Grave",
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
		"keywords": [],
		"oracle_text": "Search your library for a nonlegendary card, put that card into your graveyard, then shuffle."
	},
	{
		"id": "b6d7adfe-0356-4d5a-b13b-5dce5f163b9e",
		"oracle_id": "91a45e96-2a93-4c48-b472-11904d2b856d",
		"name": "Vampire Socialite",
		"layout": "normal",
		"type_line": "Creature — Vampire Noble",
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
			"Menace"
		],
		"oracle_text": "Menace (This creature can't be blocked except by two or more creatures.)\nWhen this creature enters, if an opponent lost life this turn, put a +1/+1 counter on each other Vampire you control.\nAs long as an opponent lost life this turn, each other Vampire you control enters with an additional +1/+1 counter on it.",
		"power": "2",
		"toughness": "2"
	},
	{
		"id": "ad198283-db1a-4312-a95c-f2f889072e32",
		"oracle_id": "ac3d07cd-88c4-4e22-9d86-f92d34f406d4",
		"name": "Wolfkin Outcast // Wedding Crasher",
		"layout": "transform",
		"type_line": "Creature — Human Werewolf // Creature — Werewolf",
		"cmc": 6.0,
		"color_identity": [
			"G"
		],
		"keywords": [
			"Transform",
			"Daybound",
			"Nightbound"
		],
		"card_faces": [
			{
				"name": "Wolfkin Outcast",
				"mana_cost": "{5}{G}",
				"type_line": "Creature — Human Werewolf",
				"oracle_text": "This spell costs {2} less to cast if you control a Wolf or Werewolf.\nDaybound (If a player casts no spells during their own turn, it becomes night next turn.)",
				"colors": [
					"G"
				],
				"power": "5",
				"toughness": "4"
			},
			{
				"name": "Wedding Crasher",
				"type_line": "Creature — Werewolf",
				"oracle_text": "Whenever this creature or another Wolf or Werewolf you control dies, draw a card.\nNightbound (If a player casts at least two spells during their own turn, it becomes day next turn.)",
				"colors": [
					"G"
				],
				"color_indicator": [
					"G"
				],
				"power": "6",
				"toughness": "5"
			}
		]
	},
	{
		"id": "e7da6c4c-bc16-4478-bed7-8e6835c8c596",
		"oracle_id": "232284f7-c623-4895-9ab9-8b1a39926830",
		"name": "Wonder",
		"layout": "normal",
		"type_line": "Creature — Incarnation",
		"mana_cost": "{3}{U}",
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
		"oracle_text": "Flying\nAs long as this card is in your graveyard and you control an Island, creatures you control have flying.",
		"power": "2",
		"toughness": "2"
	}
]`
