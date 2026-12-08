package effects

// spellbook_cards_gap10_j001.go — the printed records of Remnants of
// Beleren's spellbook (spellbooks.go; S82 GAP10 batch j001, #6479): fifteen
// Jace cards conjurable_cards.go and the other record files do not hold.
// Same trimmed Scryfall shape; ConjurableRecords reads every list and
// TestConjurableRecordsMatchTheDump holds every field to the dump.
// Generated from the Scryfall dump.

const belerenSpellbookRecordsJSON = `[
	{
		"id": "5b870094-08bf-41fc-b9d6-e435e02dc4e0",
		"oracle_id": "4126bab7-6a2a-43b2-ba65-77299f9bb8cf",
		"name": "Jace, Arcane Strategist",
		"layout": "normal",
		"type_line": "Legendary Planeswalker — Jace",
		"mana_cost": "{4}{U}{U}",
		"cmc": 6.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "Whenever you draw your second card each turn, put a +1/+1 counter on target creature you control.\n+1: Draw a card.\n−7: Creatures you control can't be blocked this turn.",
		"loyalty": "4"
	},
	{
		"id": "7051cdfa-509e-4d84-bbae-f77556c861e4",
		"oracle_id": "2274c7ae-5a40-4fd4-a4ac-6f56b23034e4",
		"name": "Jace, Architect of Thought",
		"layout": "normal",
		"type_line": "Legendary Planeswalker — Jace",
		"mana_cost": "{2}{U}{U}",
		"cmc": 4.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "+1: Until your next turn, whenever a creature an opponent controls attacks, it gets -1/-0 until end of turn.\n−2: Reveal the top three cards of your library. An opponent separates those cards into two piles. Put one pile into your hand and the other on the bottom of your library in any order.\n−8: For each player, search that player's library for a nonland card and exile it, then that player shuffles. You may cast those cards without paying their mana costs.",
		"loyalty": "4"
	},
	{
		"id": "9204c96e-2dfc-4b9b-91fb-4a053b349a1d",
		"oracle_id": "cc2b6e58-2d6f-495e-95f3-9496105c4cba",
		"name": "Jace Beleren",
		"layout": "normal",
		"type_line": "Legendary Planeswalker — Jace",
		"mana_cost": "{1}{U}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Mill"
		],
		"oracle_text": "+2: Each player draws a card.\n−1: Target player draws a card.\n−10: Target player mills twenty cards.",
		"loyalty": "3"
	},
	{
		"id": "e3b274f6-833f-430f-ac1a-d1d1d5b03e71",
		"oracle_id": "fe0fcb4e-92fd-4e64-99d1-043092ea21e3",
		"name": "Jace, Ingenious Mind-Mage",
		"layout": "normal",
		"type_line": "Legendary Planeswalker — Jace",
		"mana_cost": "{4}{U}{U}",
		"cmc": 6.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "+1: Draw a card.\n+1: Untap all creatures you control.\n−9: Gain control of up to three target creatures.",
		"loyalty": "5"
	},
	{
		"id": "b1f3b789-4833-43f0-a5fc-f7aeed08acd4",
		"oracle_id": "4a4dc133-541f-456b-a95f-3d707e1c95e9",
		"name": "Jace, Memory Adept",
		"layout": "normal",
		"type_line": "Legendary Planeswalker — Jace",
		"mana_cost": "{3}{U}{U}",
		"cmc": 5.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Mill"
		],
		"oracle_text": "+1: Draw a card. Target player mills a card.\n0: Target player mills ten cards.\n−7: Any number of target players each draw twenty cards.",
		"loyalty": "4"
	},
	{
		"id": "86d34cbf-e424-461a-adf3-003d556a7859",
		"oracle_id": "7ca99e2f-faf2-4301-a0ae-7cb880ba965b",
		"name": "Jace, Mirror Mage",
		"layout": "normal",
		"type_line": "Legendary Planeswalker — Jace",
		"mana_cost": "{1}{U}{U}",
		"cmc": 3.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Kicker",
			"Scry"
		],
		"oracle_text": "Kicker {2}\nWhen Jace enters, if Jace was kicked, create a token that's a copy of Jace, except it's not legendary and its starting loyalty is 1.\n+1: Scry 2.\n0: Draw a card and reveal it. Remove a number of loyalty counters equal to that card's mana value from Jace.",
		"loyalty": "4"
	},
	{
		"id": "3fb1f1d8-4676-4853-b496-b88df8912780",
		"oracle_id": "bf0e9e00-fba5-448a-9052-ae730aea4bf8",
		"name": "Jace, Reality Sculptor",
		"layout": "normal",
		"type_line": "Legendary Planeswalker — Jace",
		"mana_cost": "{3}{U}{U}",
		"cmc": 5.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Empower Jace"
		],
		"oracle_text": "+1: Empower Jace X, where X is the number of Islands you control.\n−3: Until your next turn, whenever a creature attacks you or a planeswalker you control, it gets -5/-0 until end of turn.\n0: Exile all but the bottom card of each opponent's library. Activate only if there are twenty-five or more loyalty counters among Jaces you control.",
		"loyalty": "5"
	},
	{
		"id": "4d0bf49d-3730-4f03-bd94-4095068aa2fc",
		"oracle_id": "cbd483b5-5554-43ed-a729-535d01b0d5d3",
		"name": "Jace Reawakened",
		"layout": "normal",
		"type_line": "Legendary Planeswalker — Jace",
		"mana_cost": "{U}{U}",
		"cmc": 2.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Plot"
		],
		"oracle_text": "You can't cast Jace Reawakened during your first, second, or third turns of the game.\n+1: Draw a card, then discard a card.\n+1: You may exile a nonland card with mana value 3 or less from your hand. If you do, it becomes plotted.\n−6: Until end of turn, whenever you cast a spell, copy it. You may choose new targets for the copy.",
		"loyalty": "3"
	},
	{
		"id": "99713bb4-186f-42b6-aa66-e94ec8858e6a",
		"oracle_id": "55259de3-561d-4a9e-bb28-63c6a7ac5c68",
		"name": "Jace, the Living Guildpact",
		"layout": "normal",
		"type_line": "Legendary Planeswalker — Jace",
		"mana_cost": "{2}{U}{U}",
		"cmc": 4.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "+1: Look at the top two cards of your library. Put one of them into your graveyard.\n−3: Return another target nonland permanent to its owner's hand.\n−8: Each player shuffles their hand and graveyard into their library. You draw seven cards.",
		"loyalty": "5"
	},
	{
		"id": "97c67e86-5aa5-4136-a15c-c0c5704e2b94",
		"oracle_id": "7f77a84e-5a4b-4834-aefa-3cecc175ae8e",
		"name": "Jace, the Mind Sculptor",
		"layout": "normal",
		"type_line": "Legendary Planeswalker — Jace",
		"mana_cost": "{2}{U}{U}",
		"cmc": 4.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "+2: Look at the top card of target player's library. You may put that card on the bottom of that player's library.\n0: Draw three cards, then put two cards from your hand on top of your library in any order.\n−1: Return target creature to its owner's hand.\n−12: Exile all cards from target player's library, then that player shuffles their hand into their library.",
		"loyalty": "3"
	},
	{
		"id": "17d00f39-cdc0-4e26-b2c7-0aae50f76e85",
		"oracle_id": "03dafab4-841f-41cb-8f2e-8188f5177837",
		"name": "Jace, the Perfected Mind",
		"layout": "normal",
		"type_line": "Legendary Planeswalker — Jace",
		"mana_cost": "{2}{U}{U/P}",
		"cmc": 4.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Mill",
			"Compleated"
		],
		"oracle_text": "Compleated ({U/P} can be paid with {U} or 2 life. If life was paid, this planeswalker enters with two fewer loyalty counters.)\n+1: Until your next turn, up to one target creature gets -3/-0.\n−2: Target player mills three cards. Then if a graveyard has twenty or more cards in it, you draw three cards. Otherwise, you draw a card.\n−X: Target player mills three times X cards.",
		"loyalty": "5"
	},
	{
		"id": "3d9c8217-013d-4e75-bdd1-9c46c8467edb",
		"oracle_id": "ac29873e-28c3-4933-b427-61d34ff0afcd",
		"name": "Jace, Unraveler of Secrets",
		"layout": "normal",
		"type_line": "Legendary Planeswalker — Jace",
		"mana_cost": "{3}{U}{U}",
		"cmc": 5.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Scry"
		],
		"oracle_text": "+1: Scry 1, then draw a card.\n−2: Return target creature to its owner's hand.\n−8: You get an emblem with \"Whenever an opponent casts their first spell each turn, counter that spell.\"",
		"loyalty": "5"
	},
	{
		"id": "8ceb9356-b7b1-4b86-ace2-39bc726a9155",
		"oracle_id": "594f6881-c059-46f8-aa4e-7151d502de73",
		"name": "Jace, Vryn's Prodigy // Jace, Telepath Unbound",
		"layout": "transform",
		"type_line": "Legendary Creature — Human Wizard // Legendary Planeswalker — Jace",
		"cmc": 2.0,
		"color_identity": [
			"U"
		],
		"keywords": [
			"Transform",
			"Mill"
		],
		"card_faces": [
			{
				"name": "Jace, Vryn's Prodigy",
				"mana_cost": "{1}{U}",
				"type_line": "Legendary Creature — Human Wizard",
				"oracle_text": "{T}: Draw a card, then discard a card. If there are five or more cards in your graveyard, exile Jace, then return him to the battlefield transformed under his owner's control.",
				"colors": [
					"U"
				],
				"power": "0",
				"toughness": "2"
			},
			{
				"name": "Jace, Telepath Unbound",
				"type_line": "Legendary Planeswalker — Jace",
				"oracle_text": "+1: Up to one target creature gets -2/-0 until your next turn.\n−3: You may cast target instant or sorcery card from your graveyard this turn. If that spell would be put into your graveyard, exile it instead.\n−9: You get an emblem with \"Whenever you cast a spell, target opponent mills five cards.\"",
				"colors": [
					"U"
				],
				"color_indicator": [
					"U"
				],
				"loyalty": "5"
			}
		]
	},
	{
		"id": "6dece604-04f2-48ac-8e6c-ef850c0db190",
		"oracle_id": "5277a68e-1ceb-4b40-8e10-3d0564f5d7be",
		"name": "Jace, Wielder of Mysteries",
		"layout": "normal",
		"type_line": "Legendary Planeswalker — Jace",
		"mana_cost": "{1}{U}{U}{U}",
		"cmc": 4.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"keywords": [
			"Mill"
		],
		"oracle_text": "If you would draw a card while your library has no cards in it, you win the game instead.\n+1: Target player mills two cards. Draw a card.\n−8: Draw seven cards. Then if your library has no cards in it, you win the game.",
		"loyalty": "4"
	},
	{
		"id": "29a7f3e8-efcd-42bb-b315-9e9c0794dddb",
		"oracle_id": "89a6e876-0b00-4671-9652-766fd7ef9bf2",
		"name": "The Theorist, Jace Beleren",
		"layout": "normal",
		"type_line": "Legendary Planeswalker — Jace",
		"mana_cost": "{2}{U}{U}",
		"cmc": 4.0,
		"colors": [
			"U"
		],
		"color_identity": [
			"U"
		],
		"oracle_text": "At the beginning of each opponent's draw step, you draw a card.\n+1: Create a 1/1 blue Illusion creature token.\n−2: For each opponent, return up to one target artifact or creature that player controls to its owner's hand.\n−6: Draw three cards. Then put X +1/+1 counters on each creature you control, where X is the number of cards in your hand.",
		"loyalty": "3"
	}
]
`
