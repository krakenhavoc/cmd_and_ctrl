package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lae'zel, Githyanki Warrior — Legendary Creature — Gith Warrior {3}{W}, 2/4
// (Alchemy Horizons: Baldur's Gate; S82 GAP8 batch g060, seam S8-34, #6479):
//
//	"Double strike
//	 Specialize {1}
//	 When you cast this spell, it gains "When this creature becomes the
//	 target of a spell or ability an opponent controls, you may exile this
//	 creature, then return it to the battlefield under its owner's
//	 control.""
//
// Specialize is S7-07 (specialize.go); the five specialized Lae'zels
// (Blessed, Illithid Thrall, Callous, Wrathful, Primal) are filed below from
// the dump's own records, per the Q16 definitions file (specialize).
//
// The cast trigger is Rivaz of the Claw's shape: as it resolves, the spell
// gains the bundle below, a layer-6 scoped effect that lasts while the
// spell is on the stack and then while the permanent it becomes is on the
// battlefield as that object (CR 400.7a; ForThePermanentThisSpellBecomes).
// Specializing changes the card, not the object, so a specialized Lae'zel
// keeps it. The granted trigger fires when an opponent's spell or ability
// targets the creature; its controller may exile it and return it under
// its owner's control (Flicker, a new object, CR 400.7). A spell countered
// before the cast trigger resolves gains nothing.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a5fd1ba0-4416-4f02-b2be-d71be39e3f9b",
		Name:            "Lae'zel, Githyanki Warrior",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"double strike"},
		Activated:       []effects.ActivatedAbility{effects.Specialize("{1}")},
		Grants: []effects.AbilityGrant{{
			Key: laezelGithyankiGrant,
			Triggered: []game.TriggeredAbility{
				effects.Optional(effects.On(game.EventBecomesTarget, laezelTargetedByAnOpponent,
					"Lae'zel — you may exile this creature, then return it to the battlefield under its owner's control",
					func(g *game.Game, item *game.StackItem) error {
						return effects.Flicker{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
					}),
					"Exile this creature, then return it to the battlefield under its owner's control?"),
			},
			Text: "When this creature becomes the target of a spell or ability an opponent controls, you may exile this creature, then return it to the battlefield under its owner's control.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouCastThisSpell("Lae'zel, Githyanki Warrior — it gains \"When this creature becomes the target of a spell or ability an opponent controls, you may exile it, then return it\"",
				func(g *game.Game, item *game.StackItem) error {
					spell := item.SourceCardID
					if g.StackItemForEffect(spell) == nil {
						return nil
					}
					g.RegisterScopedEffectForEffect(item.SourceCardID,
						[]game.AffectedObject{{ID: spell}},
						[]game.Mod{game.GrantAbilitiesMod(laezelGithyankiGrant)},
						game.ForThePermanentThisSpellBecomesDuration(spell),
						"Lae'zel, Githyanki Warrior — it gains a flicker trigger")
					return nil
				}),
		},
	})
	effects.RegisterSpecializeFamily("a5fd1ba0-4416-4f02-b2be-d71be39e3f9b", laezelGithyankiWarriorForms, map[string]string{
		"W": "Lae'zel, Blessed Warrior",
		"U": "Lae'zel, Illithid Thrall",
		"B": "Lae'zel, Callous Warrior",
		"R": "Lae'zel, Wrathful Warrior",
		"G": "Lae'zel, Primal Warrior",
	})
}

// laezelGithyankiGrant is the granted bundle's key: an on-disk identity.
const laezelGithyankiGrant = "laezel-githyanki-warrior/flicker-when-targeted"

// laezelTargetedByAnOpponent is "this creature becomes the target of a
// spell or ability an opponent controls".
func laezelTargetedByAnOpponent(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return ev.Kind == game.EventBecomesTarget && ev.CardID == source.InstanceID &&
		ev.Actor != uuid.Nil && ev.Actor != source.Controller
}

// laezelGithyankiWarriorForms are the five specialized Lae'zels as the dump prints them (TestSpecializeFamiliesMatchTheDump).
const laezelGithyankiWarriorForms = `[
		{
			"id": "fb57b2c7-d519-49e2-9604-706c0436ac3c",
			"oracle_id": "c93db66e-7096-4085-84f2-990b46b1747b",
			"name": "Lae'zel, Blessed Warrior",
			"layout": "normal",
			"type_line": "Legendary Creature — Gith Warrior",
			"mana_cost": "{3}{W}{W}",
			"cmc": 5.0,
			"colors": [
				"W"
			],
			"color_identity": [
				"W"
			],
			"keywords": [
				"Seek",
				"Double strike"
			],
			"oracle_text": "Double strike\nWhen this creature enters or specializes, seek a nonland permanent card with mana value 3 or less.",
			"power": "3",
			"toughness": "6"
		},
		{
			"id": "71d93fbd-9c6f-4abb-852c-af49f0a4abfe",
			"oracle_id": "042790ef-217e-4f61-aa3b-e5c2fd521a96",
			"name": "Lae'zel, Illithid Thrall",
			"layout": "normal",
			"type_line": "Legendary Creature — Gith Horror Warrior",
			"mana_cost": "{3}{W}{U}",
			"cmc": 5.0,
			"colors": [
				"U",
				"W"
			],
			"color_identity": [
				"U",
				"W"
			],
			"keywords": [
				"Double strike",
				"Conjure"
			],
			"oracle_text": "Double strike\nWhen this creature enters or specializes, conjure a duplicate of a random creature card from an opponent's library into your hand. It perpetually gains prismatic.",
			"power": "3",
			"toughness": "6"
		},
		{
			"id": "448d47a4-3b5c-4994-b9ea-56f5c48e8e0e",
			"oracle_id": "d722052b-c91a-4044-afdd-bf5ee1077d82",
			"name": "Lae'zel, Callous Warrior",
			"layout": "normal",
			"type_line": "Legendary Creature — Gith Warrior",
			"mana_cost": "{3}{W}{B}",
			"cmc": 5.0,
			"colors": [
				"B",
				"W"
			],
			"color_identity": [
				"B",
				"W"
			],
			"keywords": [
				"Double strike"
			],
			"oracle_text": "Double strike\nWhen this creature enters or specializes, return up to two target creature cards with total mana value 3 or less from your graveyard to the battlefield.",
			"power": "3",
			"toughness": "6"
		},
		{
			"id": "ee954e4b-0870-4978-af7c-a25667301f8c",
			"oracle_id": "3f520cbb-4c02-468d-9861-be2cc6cbf6a9",
			"name": "Lae'zel, Wrathful Warrior",
			"layout": "normal",
			"type_line": "Legendary Creature — Gith Warrior",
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
				"Double strike"
			],
			"oracle_text": "Double strike\nWhen this creature enters or specializes, create two 1/1 white Soldier creature tokens.",
			"power": "3",
			"toughness": "6"
		},
		{
			"id": "89d8db65-55fd-463a-96c6-53941bef2e0a",
			"oracle_id": "a3ad8244-c0cc-468b-aa1a-4fb87bc7a4dc",
			"name": "Lae'zel, Primal Warrior",
			"layout": "normal",
			"type_line": "Legendary Creature — Gith Warrior",
			"mana_cost": "{3}{G}{W}",
			"cmc": 5.0,
			"colors": [
				"G",
				"W"
			],
			"color_identity": [
				"G",
				"W"
			],
			"keywords": [
				"Double strike"
			],
			"oracle_text": "Double strike\nWhen this creature enters or specializes, other creatures you control and creature cards in your hand perpetually get +1/+1.",
			"power": "3",
			"toughness": "6"
		}
	]`
