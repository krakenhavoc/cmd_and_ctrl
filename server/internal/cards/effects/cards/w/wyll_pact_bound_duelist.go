package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wyll, Pact-Bound Duelist — Legendary Creature — Human Warlock {3}{R}{R}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f143, #6479):
//
//	"Specialize {2}
//	 When Wyll, Pact-Bound Duelist enters, gain control of target artifact or
//	 creature an opponent controls with mana value 4 or less until the end of
//	 your next turn."
//
// Specialize is S7-07 (specialize.go); the five specialized Wylls are filed below
// from the dump's own records. The control change is a layer-2 effect pinned to
// the target and lasting through the end of your next turn (CR 611.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b2d74afb-90bf-49fd-8280-7fddf8700174",
		Name:         "Wyll, Pact-Bound Duelist",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Specialize("{2}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Wyll, Pact-Bound Duelist — gain control of target artifact or creature an opponent controls with mana value 4 or less until the end of your next turn", effects.WyllEnterControlStealer),
				effects.TargetPermanent("target artifact or creature an opponent controls with mana value 4 or less",
					effects.And(effects.Or(effects.Artifact(), effects.Creature()), effects.OpponentControls(), effects.ManaValueLE(4)))),
		},
	})
	effects.RegisterSpecializeFamily("b2d74afb-90bf-49fd-8280-7fddf8700174", wyllPactBoundDuelistForms, map[string]string{
		"R": "Wyll of the Blade Pact",
		"W": "Wyll of the Celestial Pact",
		"U": "Wyll of the Elder Pact",
		"G": "Wyll of the Fey Pact",
		"B": "Wyll of the Fiend Pact",
	})
}

// wyllPactBoundDuelistForms are the five specialized Wylls as the dump prints them (TestSpecializeFamiliesMatchTheDump).
const wyllPactBoundDuelistForms = `[
		{
			"id": "a152383d-f98d-496f-8221-d9cbf161e431",
			"oracle_id": "c1cdb8fa-adae-47c1-a81d-d296590d8280",
			"name": "Wyll of the Blade Pact",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Warlock",
			"mana_cost": "{3}{R}{R}{R}",
			"cmc": 6.0,
			"colors": [
				"R"
			],
			"color_identity": [
				"R"
			],
			"oracle_text": "When this creature specializes, you may sacrifice another creature or an artifact. If you do, untap Wyll of the Blade Pact. After this main phase, there is an additional combat phase followed by an additional main phase.",
			"power": "5",
			"toughness": "5"
		},
		{
			"id": "b499fb56-f014-4480-ad1d-09d7a8790c4a",
			"oracle_id": "a74d6cb3-e2e0-4deb-8fce-971a341c1999",
			"name": "Wyll of the Celestial Pact",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Warlock",
			"mana_cost": "{3}{R}{R}{W}",
			"cmc": 6.0,
			"colors": [
				"R",
				"W"
			],
			"color_identity": [
				"R",
				"W"
			],
			"oracle_text": "When this creature specializes, you may sacrifice another creature or an artifact. When you do, return target creature card from your graveyard to the battlefield. It gains haste. If its mana value is 4 or greater, sacrifice it at the beginning of your next end step.",
			"power": "5",
			"toughness": "5"
		},
		{
			"id": "b0d69e24-5406-4914-86e7-ddad528b9f18",
			"oracle_id": "bf15a083-99ba-40e7-8cab-722ef1e39fb6",
			"name": "Wyll of the Elder Pact",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Warlock",
			"mana_cost": "{3}{U}{R}{R}",
			"cmc": 6.0,
			"colors": [
				"R",
				"U"
			],
			"color_identity": [
				"R",
				"U"
			],
			"oracle_text": "When this creature specializes, you may sacrifice another creature or an artifact. When you do, return target instant or sorcery card from your graveyard to your hand.",
			"power": "5",
			"toughness": "5"
		},
		{
			"id": "90356fd8-c16b-432a-a215-5051b40d4850",
			"oracle_id": "bd276f47-63a1-49e8-9f6e-ed88ef3b9c45",
			"name": "Wyll of the Fey Pact",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Warlock",
			"mana_cost": "{3}{R}{R}{G}",
			"cmc": 6.0,
			"colors": [
				"G",
				"R"
			],
			"color_identity": [
				"G",
				"R"
			],
			"oracle_text": "When this creature specializes, you may sacrifice another creature or an artifact. If you do, Wyll of the Fey Pact perpetually gets +3/+3 and gains trample.",
			"power": "5",
			"toughness": "5"
		},
		{
			"id": "de0ebe17-2d7a-4764-9862-689ac2815321",
			"oracle_id": "a65cb73e-d654-4975-8e6d-2842a0bae38d",
			"name": "Wyll of the Fiend Pact",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Warlock",
			"mana_cost": "{3}{B}{R}{R}",
			"cmc": 6.0,
			"colors": [
				"B",
				"R"
			],
			"color_identity": [
				"B",
				"R"
			],
			"oracle_text": "When this creature specializes, you may sacrifice another creature or an artifact. When you do, draw three cards unless target opponent pays 5 life.",
			"power": "5",
			"toughness": "5"
		}
	]`
