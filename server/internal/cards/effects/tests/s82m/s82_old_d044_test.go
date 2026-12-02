package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d044_test.go — Onslaught gap batch d044 (#5610, S82): ten G
// cards. Each test plays the real catalog entry.

const (
	d044GoblinBurrows    = "ad65bb8e-57de-49f3-ba7c-be62cf3fe3df"
	d044GoblinMachinist  = "c6c4cc65-6ccb-437b-ae97-3201be95b6df"
	d044GoblinPyromancer = "696ee797-0c32-4bff-8c3d-02d05835b138"
	d044GoblinSkyRaider  = "9e0ebf3b-9295-43a9-9b5c-4ffac6a6b630"
	d044GoblinSledder    = "ae93292a-458a-441b-a7de-4b10f0d20cc0"
	d044GoblinTaskmaster = "64fddd5e-06e4-4d54-9ea6-0c9b82f3b153"
	d044GrasslandCrus    = "b4cff81a-0c60-417d-acf9-2170ebdbea14"
	d044GravelSlinger    = "0aab31b7-7196-4843-b4f1-c15e9e05dd86"
	d044Graxiplon        = "b81ed78a-1bcc-4a98-8d06-6c9fdff0a8d3"
	d044GrinningDemon    = "3db0207d-d80b-4915-b157-6a3e5b3a154e"
)

func TestD044CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d044GoblinBurrows:    "Goblin Burrows",
		d044GoblinMachinist:  "Goblin Machinist",
		d044GoblinPyromancer: "Goblin Pyromancer",
		d044GoblinSkyRaider:  "Goblin Sky Raider",
		d044GoblinSledder:    "Goblin Sledder",
		d044GoblinTaskmaster: "Goblin Taskmaster",
		d044GrasslandCrus:    "Grassland Crusader",
		d044GravelSlinger:    "Gravel Slinger",
		d044Graxiplon:        "Graxiplon",
		d044GrinningDemon:    "Grinning Demon",
	} {
		def, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if def.Name != name || def.Completeness != effects.CompletenessFull {
			t.Errorf("%s: name %q, completeness %v", name, def.Name, def.Completeness)
		}
	}
}

func TestD044MorphCostsAreThePrintedOnes(t *testing.T) {
	for _, tc := range []struct{ name, oracle, faceUp string }{
		{"Goblin Taskmaster", d044GoblinTaskmaster, "{R}"},
		{"Gravel Slinger", d044GravelSlinger, "{1}{W}"},
		{"Grinning Demon", d044GrinningDemon, "{2}{B}{B}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.ManaCost != effects.MorphCastCost || ac.FaceDown.FaceUpCost != tc.faceUp {
			t.Errorf("%s: morph = %+v, want a {3} face-down cast turning up for %s", tc.name, ac, tc.faceUp)
		}
	}
}

func d044Unsick(g *game.Game, ids ...uuid.UUID) {
	g.WithWriteLock(func() {
		for _, id := range ids {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == id {
					g.Battlefield.Cards[i].SummonedThisTurn = false
				}
			}
		}
	})
}

func TestD044GoblinBurrowsTapsForColorlessAndPumpsAGoblin(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	burrows := effectstest.B12Push(g, me.ID, "Goblin Burrows", "Land", d044GoblinBurrows, 0, 0)
	other := effectstest.B12Push(g, me.ID, "Goblin Burrows", "Land", d044GoblinBurrows, 0, 0)
	goblin := effectstest.B12Creature(g, me.ID, "My Goblin", "Creature — Goblin", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "My Bears", "Creature — Bear", 2, 2)
	effectstest.TapForMana(t, g, me.ID, other)
	if got := effectstest.SortedPool(me); len(got) != 1 || got[0] != "C" {
		t.Errorf("pool = %v, want {C}", got)
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{R}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, burrows, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear), Strict: true}); err == nil {
		t.Fatal("the Burrows pumped a Bear")
	}
	if err := g.ActivateCatalogAbility(me.ID, burrows, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(goblin), Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.MkmMPPT(t, g, goblin); p != 3 || th != 1 {
		t.Errorf("the Goblin is %d/%d, want 3/1", p, th)
	}
}

func TestD044GoblinMachinistPumpsByTheRevealedCardAndBottomsTheRun(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	machinist := effectstest.B12Push(g, me.ID, "Goblin Machinist", "Creature — Goblin", d044GoblinMachinist, 0, 5)
	deep := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: deep, Name: "Deep Card", TypeLine: "Sorcery", ManaCost: "{R}", Owner: me.ID, Controller: me.ID})
	spell := uuid.New()
	land := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: spell, Name: "Big Spell", TypeLine: "Sorcery", ManaCost: "{3}{R}", Owner: me.ID, Controller: me.ID})
	me.Library.PushTop(game.Card{InstanceID: land, Name: "Mountain", TypeLine: "Basic Land — Mountain", Owner: me.ID, Controller: me.ID})
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{R}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, machinist, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.MkmMPPT(t, g, machinist); p != 4 || th != 5 {
		t.Errorf("the Machinist is %d/%d, want 4/5 (the revealed spell has mana value 4)", p, th)
	}
	ord := effectstest.PutInLibraryChoiceFor(g, me.ID)
	if ord == nil || len(ord.ScryCards) != 2 {
		t.Fatalf("the two revealed cards are ordered onto the bottom: %+v", ord)
	}
	if err := g.ResolvePutInLibrary(ord.ID, me.ID, ord.ScryCards, nil); err != nil {
		t.Fatalf("ResolvePutInLibrary: %v", err)
	}
	if top, _ := me.Library.Top(); top.InstanceID != deep {
		t.Error("the unrevealed card is no longer on top of the library")
	}
	bottom := map[uuid.UUID]bool{}
	for _, c := range me.Library.Cards[:2] {
		bottom[c.InstanceID] = true
	}
	if !bottom[spell] || !bottom[land] {
		t.Errorf("the revealed cards are not on the bottom: %v", bottom)
	}
}

func TestD044GoblinPyromancerBoostsGoblinsThenDestroysThemAtTheEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.B12Creature(g, me.ID, "My Goblin", "Creature — Goblin", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Goblin", "Creature — Goblin Warrior", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "My Bears", "Creature — Bear", 2, 2)
	pyro := effectstest.CastCatalogSpell(t, g, "Goblin Pyromancer", "Creature — Goblin Wizard", d044GoblinPyromancer, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for name, tc := range map[string]struct {
		id     uuid.UUID
		pw, th int
	}{"my Goblin": {mine, 4, 1}, "their Goblin": {theirs, 4, 1}, "the Bear": {bear, 2, 2}} {
		if p, th := effectstest.MkmMPPT(t, g, tc.id); p != tc.pw || th != tc.th {
			t.Errorf("%s is %d/%d, want %d/%d", name, p, th, tc.pw, tc.th)
		}
	}
	effectstest.AdvanceToStepInTurn(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"my Goblin": mine, "their Goblin": theirs, "the Pyromancer": pyro} {
		if g.Battlefield.Contains(id) {
			t.Errorf("%s survived the end step", name)
		}
	}
	if !g.Battlefield.Contains(bear) {
		t.Error("a non-Goblin was destroyed")
	}
}

func TestD044GoblinSkyRaiderFlies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.B12Push(g, g.Seats[0].ID, "Goblin Sky Raider", "Creature — Goblin Warrior", d044GoblinSkyRaider, 1, 2)
	if !effectstest.EffectiveAbilitiesContain(t, g, id, "flying") {
		t.Error("no flying")
	}
}

func TestD044GoblinSledderSacrificesAGoblinForAPump(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	sledder := effectstest.B12Push(g, me.ID, "Goblin Sledder", "Creature — Goblin", d044GoblinSledder, 1, 1)
	goblin := effectstest.B12Creature(g, me.ID, "My Goblin", "Creature — Goblin", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "My Bears", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, sledder, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{bear}, Targets: effectstest.CardTarget(sledder), Strict: true}); err == nil {
		t.Fatal("a Bear paid the Goblin sacrifice")
	}
	if err := g.ActivateCatalogAbility(me.ID, sledder, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{goblin}, Targets: effectstest.CardTarget(bear), Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(goblin) {
		t.Error("the Goblin was not sacrificed")
	}
	if p, th := effectstest.MkmMPPT(t, g, bear); p != 3 || th != 3 {
		t.Errorf("the Bear is %d/%d, want 3/3", p, th)
	}
}

func TestD044GoblinTaskmasterPumpsOnlyGoblins(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	master := effectstest.B12Push(g, me.ID, "Goblin Taskmaster", "Creature — Goblin", d044GoblinTaskmaster, 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "My Bears", "Creature — Bear", 2, 2)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{R}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, master, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear), Strict: true}); err == nil {
		t.Fatal("the Taskmaster pumped a Bear")
	}
	if err := g.ActivateCatalogAbility(me.ID, master, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(master), Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.MkmMPPT(t, g, master); p != 2 || th != 1 {
		t.Errorf("the Taskmaster is %d/%d, want 2/1", p, th)
	}
}

func TestD044GrasslandCrusaderPumpsAnElfOrSoldier(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	crusader := effectstest.B12Push(g, me.ID, "Grassland Crusader", "Creature — Human Cleric Soldier", d044GrasslandCrus, 2, 4)
	elf := effectstest.B12Creature(g, me.ID, "My Elf", "Creature — Elf Warrior", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "My Bears", "Creature — Bear", 2, 2)
	d044Unsick(g, crusader)
	if err := g.ActivateCatalogAbility(me.ID, crusader, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear), Strict: true}); err == nil {
		t.Fatal("the Crusader pumped a Bear")
	}
	if err := g.ActivateCatalogAbility(me.ID, crusader, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(elf), Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.MkmMPPT(t, g, elf); p != 3 || th != 3 {
		t.Errorf("the Elf is %d/%d, want 3/3", p, th)
	}
}

func TestD044GravelSlingerPingsAnAttackerAndStays(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := effectstest.SeatsForCombat(g)
	slinger := effectstest.B12Push(g, me.ID, "Gravel Slinger", "Creature — Human Soldier", d044GravelSlinger, 1, 3)
	idle := effectstest.B12Creature(g, them.ID, "Idle Bear", "Creature — Bear", 2, 5)
	attacker := effectstest.B12Creature(g, them.ID, "Attacking Bear", "Creature — Bear", 2, 5)
	d044Unsick(g, slinger)
	effectstest.AttackIntoBlocks(t, g, me.ID, attacker)
	if err := g.ActivateCatalogAbility(me.ID, slinger, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(idle), Strict: true}); err == nil {
		t.Fatal("the Slinger hit a creature that is neither attacking nor blocking")
	}
	if err := g.ActivateCatalogAbility(me.ID, slinger, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(attacker), Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.P1g2WantDamage(t, g, attacker, 1, "the attacker")
	if !g.Battlefield.Contains(slinger) {
		t.Error("the Slinger left the battlefield")
	}
}

func TestD044GraxiplonIsBlockableOnlyAgainstThreeCreaturesSharingAType(t *testing.T) {
	for _, tc := range []struct {
		name  string
		types []string
		want  game.BlockReason
	}{
		{"three creatures of three types", []string{"Bear", "Ogre", "Elf"}, game.BlockReasonCantBeBlocked},
		{"two Bears and an Ogre", []string{"Bear", "Bear", "Ogre"}, game.BlockReasonCantBeBlocked},
		{"two Bears", []string{"Bear", "Bear"}, game.BlockReasonCantBeBlocked},
		{"three Bears", []string{"Bear", "Bear", "Bear"}, ""},
		{"three Humans among others", []string{"Human Soldier", "Human Wizard", "Human Cleric", "Ogre"}, ""},
	} {
		g := effectstest.NewCatalogGame(t)
		me, them := effectstest.SeatsForCombat(g)
		grax := effectstest.B12Push(g, me.ID, "Graxiplon", "Creature — Beast", d044Graxiplon, 3, 4)
		var first uuid.UUID
		for i, ty := range tc.types {
			id := effectstest.B12Creature(g, them.ID, "Defender", "Creature — "+ty, 2, 2)
			if i == 0 {
				first = id
			}
		}
		effectstest.AttackIntoBlocks(t, g, them.ID, grax)
		if tc.want == "" {
			if r := effectstest.BlockRefusal(t, g, first, grax); r != "" {
				t.Errorf("%s: refusal %q, want the block allowed", tc.name, r)
			}
			continue
		}
		// With no legal blocker the engine skips the declaration, so the
		// refusal reads off the rule when it still asks.
		if r := effectstest.BlockRefusal(t, g, first, grax); r != tc.want && r != "blocks_declared" {
			t.Errorf("%s: refusal %q, want %q", tc.name, r, tc.want)
		}
	}
}

func TestD044GrinningDemonCostsTwoLifeAtUpkeepFaceUpOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Grinning Demon", "Creature — Demon", d044GrinningDemon, 6, 6)
	life := me.Life
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-2 {
		t.Errorf("life %d -> %d, want -2", life, me.Life)
	}
}

func TestD044GrinningDemonFaceDownCostsNoLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.S36CastFaceDown(t, g, "Grinning Demon", "Creature — Demon", d044GrinningDemon, "morph", 6, 6)
	if p, th := effectstest.MkmMPPT(t, g, id); p != 2 || th != 2 {
		t.Fatalf("face down it is %d/%d, want 2/2", p, th)
	}
	life := me.Life
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Errorf("a face-down Demon cost life: %d -> %d", life, me.Life)
	}
}
