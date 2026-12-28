package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// attach_to_that_object_test.go — "attach this Equipment to it", "attach it to
// this creature" and "attach that Equipment" name one object (CR 400.7). Each
// case waits for the ability to be on the stack, then casts Chaos Warp with an
// empty library on the creature or the Equipment, which brings the same card
// back under the same ID as a new object. The ability attaches nothing.

type attachObjectCase struct {
	name, typeLine, oracle string
	// enters is the creature or Equipment cast to trigger the ability; empty
	// when the card's own entry does.
	enters string
	// attacks and activates start the ability another way.
	attacks, activates bool
	// warpEquipment warps the Equipment, not the creature.
	warpEquipment bool
	// retriggers: the returning card triggers the ability again, and that
	// newer one is declined first.
	retriggers bool
}

var attachObjectCases = []attachObjectCase{
	// "Attach this Equipment (or Aura) to the creature that entered."
	{name: "Hero's Blade", typeLine: effectstest.EquipTypeLine, oracle: "e6bcd25d-39b6-4619-8a27-9f3d87f4a17b", enters: "Legendary Creature — Human", retriggers: true},
	{name: "Doc Ock's Tentacles", typeLine: effectstest.EquipTypeLine, oracle: "a5a18764-eb29-4bd8-a2e9-0ce55f4f6c88", enters: "Creature — Giant", retriggers: true},
	{name: "Thornbite Staff", typeLine: "Kindred Artifact — Shaman Equipment", oracle: "dae4815e-9025-4993-ab46-52a3f1a7219e", enters: "Creature — Shaman", retriggers: true},
	{name: "Sword of the Squeak", typeLine: effectstest.EquipTypeLine, oracle: "6ede28a7-57ea-47d6-a5fb-b0f061da2689", enters: "Creature — Mouse", retriggers: true},
	{name: "Quintessential Katana", typeLine: effectstest.EquipTypeLine, oracle: "e9685c61-e33d-4ae0-9dd3-7fd0df5eb46f", enters: "Creature — Ninja", retriggers: true},
	{name: "Inventor's Goggles", typeLine: effectstest.EquipTypeLine, oracle: "ee32ab1a-1120-4c34-a538-7bde9eff5a6e", enters: "Creature — Artificer", retriggers: true},
	{name: "Cloak and Dagger", typeLine: "Kindred Artifact — Rogue Equipment", oracle: "73ca14bb-0586-4716-8d4c-738a93950ed5", enters: "Creature — Rogue", retriggers: true},
	{name: "Stormrider Rig", typeLine: effectstest.EquipTypeLine, oracle: "51c7beca-ca19-4a4d-9512-0255146a9cd0", enters: "Creature — Bear", retriggers: true},
	// The Equipment itself came back.
	{name: "Stormrider Rig", typeLine: effectstest.EquipTypeLine, oracle: "51c7beca-ca19-4a4d-9512-0255146a9cd0", enters: "Creature — Bear", warpEquipment: true},
	{name: "Hero's Blade", typeLine: effectstest.EquipTypeLine, oracle: "e6bcd25d-39b6-4619-8a27-9f3d87f4a17b", enters: "Legendary Creature — Human", warpEquipment: true},
	// "Attach target Equipment to that creature."
	{name: "Sokka and Suki", typeLine: "Legendary Creature — Human Warrior Ally", oracle: "e84becc0-6e15-4a74-aec0-9746b86ab5cc", enters: "Creature — Ally", retriggers: true},
	{name: "Kemba, Kha Enduring", typeLine: "Legendary Creature — Cat Cleric", oracle: "93c97e1a-bd7e-4307-8ada-58f53a887cf8", enters: "Creature — Cat", retriggers: true},
	// "Attach that Equipment to target creature."
	{name: "Hammer of Nazahn", typeLine: "Legendary Artifact — Equipment", oracle: "e3955573-3db5-490e-903e-65e0172a9202", enters: effectstest.EquipTypeLine, warpEquipment: true, retriggers: true},
	// "Attach the Equipment to this creature."
	{name: "Armory Automaton", typeLine: "Artifact Creature — Construct", oracle: "fa3335be-80b1-49d7-9809-5bef13be79f4", retriggers: true},
	{name: "Frodo, Determined Hero", typeLine: "Legendary Creature — Halfling Warrior", oracle: "ae50be07-c8bc-45db-b47d-701c5d9ee633", retriggers: true},
	{name: "Yuffie, Materia Hunter", typeLine: "Legendary Creature — Human Ninja", oracle: "acdcbb49-9d71-4c36-8ccb-650fb11c3a58", retriggers: true},
	{name: "Amy Rose", typeLine: "Legendary Creature — Hedgehog Warrior", oracle: "b2d597b4-f9ba-44b0-a947-0c2ecda2d308", attacks: true},
	{name: "Kazuul's Toll Collector", typeLine: "Creature — Ogre Warrior", oracle: "3b0694ff-aa92-4a2e-a366-69fdf5a57c4b", activates: true},
}

// attachObjectAnswer answers one open prompt: yes, or the Equipment, or the
// creature; no, or nothing where that is allowed, when declining.
func attachObjectAnswer(t *testing.T, g *game.Game, c *game.PendingChoice, accept bool, want ...uuid.UUID) {
	t.Helper()
	pick := func(from []uuid.UUID, least int) []uuid.UUID {
		if !accept && least == 0 {
			return nil
		}
		for _, w := range want {
			for _, id := range from {
				if id == w {
					return []uuid.UUID{id}
				}
			}
		}
		return from[:least]
	}
	var err error
	switch c.Kind {
	case game.PendingChoiceTriggerPrompt:
		err = g.ResolveTriggerPrompt(c.ID, c.Chooser, accept)
	case game.PendingChoicePickTarget:
		err = g.ResolvePickTargets(c.ID, c.Chooser, effectstest.CardTargets(pick(c.PickTargetCards, c.PickTargetMin)...))
	case game.PendingChoiceChooseCards:
		err = g.ResolveChooseCards(c.ID, c.Chooser, pick(c.ChooseCards, c.ChooseMin))
	default:
		t.Fatalf("unexpected prompt %s: %s", c.Kind, c.Reason)
	}
	if err != nil {
		t.Fatalf("answer %s: %v", c.Kind, err)
	}
}

func attachObjectAbilities(g *game.Game) int {
	n := 0
	for _, it := range g.StackMeta {
		if it != nil && it.Kind != game.StackItemSpell {
			n++
		}
	}
	return n
}

func runAttachObjectCase(t *testing.T, c attachObjectCase, warp bool) (g *game.Game, equipment, host uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	me.Library.Cards = nil
	put := func(name, typeLine, oracle, cost string) uuid.UUID {
		return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine,
			OracleID: oracle, ManaCost: cost, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	}
	cast := func(name, typeLine, oracle string) uuid.UUID {
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, ManaCost: "{5}",
			Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast %s: %v", name, err)
		}
		return id
	}
	isEquipment := game.Card{TypeLine: c.typeLine}.HasSubtype("Equipment")
	switch {
	case isEquipment && c.enters == effectstest.EquipTypeLine:
		host = put("Bear", "Creature — Bear", "", "")
		put(c.name, c.typeLine, c.oracle, "")
		equipment = cast("Plain Blade", c.enters, "")
	case isEquipment:
		equipment = put(c.name, c.typeLine, c.oracle, "")
		host = cast("Entrant", c.enters, "")
	default:
		equipment = put("Plain Blade", effectstest.EquipTypeLine, "", "{2}")
		if c.enters != "" {
			put(c.name, c.typeLine, c.oracle, "")
			host = cast("Entrant", c.enters, "")
		} else if c.attacks || c.activates {
			host = put(c.name, c.typeLine, c.oracle, "")
		} else {
			host = cast(c.name, c.typeLine, c.oracle)
		}
	}
	if c.attacks {
		effectstest.DeclareAttack(t, g, g.Seats[1].ID, host)
	}
	if c.activates {
		if err := g.ActivateCatalogAbility(me.ID, host, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(equipment)}); err != nil {
			t.Fatalf("activate: %v", err)
		}
	}
	step := func(accept bool) {
		t.Helper()
		if n := len(g.PendingChoices); n > 0 {
			attachObjectAnswer(t, g, g.PendingChoices[0], accept, equipment, host)
			return
		}
		if len(g.PendingTriggers) > 0 {
			g.RunStateChecksForTest()
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	for i := 0; attachObjectAbilities(g) == 0 || len(g.PendingChoices) > 0; i++ {
		if i > 40 {
			t.Fatal("setup: the ability never reached the stack")
		}
		step(true)
	}
	if warp {
		subject := host
		if c.warpEquipment {
			subject = equipment
		}
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Chaos Warp", TypeLine: "Instant", OracleID: effectstest.PlChaosWarpOracle,
			ManaCost: "{2}{R}", Colors: []string{"R"}, Owner: me.ID, Controller: me.ID})
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Targets: effectstest.CardTarget(subject)}); err != nil {
			t.Fatalf("cast Chaos Warp: %v", err)
		}
		before, _ := effectstest.BattlefieldCard(g, subject)
		for i := 0; g.Stack.Size() > 0; i++ {
			if i > 20 {
				t.Fatal("Chaos Warp never resolved")
			}
			step(false)
		}
		after, ok := effectstest.BattlefieldCard(g, subject)
		if !ok || after.ObjectEpoch == before.ObjectEpoch {
			t.Fatal("setup: Chaos Warp did not bring the same card back as a new object")
		}
		if c.retriggers {
			// The newer ability is on top: decline it.
			for i := 0; attachObjectAbilities(g) != 1 || len(g.PendingTriggers) > 0 || len(g.PendingChoices) > 0; i++ {
				if i > 40 {
					t.Fatal("the newer ability never left the stack")
				}
				step(false)
			}
		}
		if attachObjectAbilities(g) != 1 {
			t.Fatalf("setup: %d abilities on the stack, want the first one", attachObjectAbilities(g))
		}
		if effectstest.AttachmentHostOf(t, g, equipment).ID != uuid.Nil {
			t.Fatal("setup: the Equipment is attached before the first ability resolves")
		}
	}
	for i := 0; !effectstest.StackFullyEmpty(g) || len(g.PendingChoices) > 0; i++ {
		if i > 40 {
			t.Fatal("the ability never resolved")
		}
		step(true)
	}
	return g, equipment, host
}

func TestAnAttachAbilityFindsOnlyTheObjectItNames(t *testing.T) {
	for _, c := range attachObjectCases {
		label := c.name
		if c.warpEquipment {
			label += " (the Equipment came back)"
		}
		t.Run(label, func(t *testing.T) {
			g, equipment, host := runAttachObjectCase(t, c, false)
			if got := effectstest.AttachmentHostOf(t, g, equipment); got.ID != host {
				t.Fatalf("control: undisturbed, the Equipment is on %+v, want the creature", got)
			}
			g, equipment, _ = runAttachObjectCase(t, c, true)
			if got := effectstest.AttachmentHostOf(t, g, equipment); got.ID != uuid.Nil {
				t.Error("the ability attached an Equipment to a new object it doesn't name")
			}
		})
	}
}
