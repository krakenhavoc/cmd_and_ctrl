package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f068_test.go — Unknown Event, S82 gap7 batch f068 (#6479).

const (
	f068Gate     = "dc9192c2-cc45-42ae-a340-68a9e088f459"
	f068Mantis   = "92bd07be-3ed2-41de-a08c-95ba66b044d7"
	f068Riku     = "d5f626b2-162f-4388-8f0c-93aa33ce390c"
	f068Riven    = "c7bcf425-1922-4270-b87e-adaf7c2023d7"
	f068Nemesis  = "c21658ae-f570-43e5-82f4-d7f862251553"
	f068Familiar = "ba621907-7aaa-448a-8acc-5d28521eb581"
	f068Save     = "9b27b13a-2f02-4a18-a7f3-2253bf5b6c25"
)

func TestF068EveryBuiltCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f068Gate: "Reflective Gate", f068Mantis: "Rideable Mantis", f068Riku: "Riku and Riku",
		f068Riven: "Riven Turnbull and Princess Lucrezia", f068Nemesis: "Rosewater's Nemesis",
		f068Familiar: "Sagrada Familiar", f068Save: "Save Point",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v name=%q completeness=%s caveats=%v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f068Cast(t *testing.T, g *game.Game, p *game.Player, c game.Card, params game.CastSpellParams) uuid.UUID {
	t.Helper()
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	if err := g.CastSpell(p.ID, c.InstanceID, params); err != nil {
		t.Fatalf("cast %s: %v", c.Name, err)
	}
	return c.InstanceID
}

func TestF068RivenTapsForBlueAndBlack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	riven := effectstest.B12Push(g, me.ID, "Riven Turnbull and Princess Lucrezia", "Legendary Creature — Human Advisor Wizard", f068Riven, 10, 11)
	effectstest.ActivateManaFor(t, g, me.ID, riven, 0, game.ManaAbilityParams{})
	if me.ManaPool.CountColor("U") != 1 || me.ManaPool.CountColor("B") != 1 || me.ManaPool.Total() != 2 {
		t.Errorf("pool after tapping = %d mana (U %d, B %d), want one blue and one black",
			me.ManaPool.Total(), me.ManaPool.CountColor("U"), me.ManaPool.CountColor("B"))
	}
}

func TestF068NemesisHasProtectionFromPhyrexiansAndPoisonTolerance(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.B12Push(g, me.ID, "Rosewater's Nemesis", "Creature — Monkey Cleric", f068Nemesis, 4, 6)
	abs := effectstest.EffectiveAbilities(t, g, id)
	if !effectstest.HasKeyword(abs, "vigilance") || !effectstest.HasKeyword(abs, "protection from Phyrexians") {
		t.Errorf("abilities = %v", abs)
	}
	_ = g.AddPlayerCounter(me.ID, game.CounterPoison, 12)
	g.RunStateChecksForTest()
	if me.Eliminated {
		t.Fatal("lost at 12 poison with Poison Tolerance +3")
	}
	_ = g.AddPlayerCounter(me.ID, game.CounterPoison, 1)
	g.RunStateChecksForTest()
	if !me.Eliminated {
		t.Error("alive at 13 poison")
	}
}

func TestF068RikuCopiesOnceEach(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	riku := effectstest.B12Push(g, me.ID, "Riku and Riku", "Legendary Creature — Human Wizard", f068Riku, 2, 2)
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.PlayerRefs(opp.ID))
	effectstest.B10AddMana(me, "U", "R", "U", "R")
	if err := effectstest.ActivateOn(t, g, me.ID, riku, 1, bolt); err == nil {
		t.Fatal("the creature-spell ability accepted an instant")
	}
	if err := effectstest.ActivateOn(t, g, me.ID, riku, 0, bolt); err != nil {
		t.Fatalf("copy the instant: %v", err)
	}
	if err := effectstest.ActivateOn(t, g, me.ID, riku, 0, bolt); err == nil {
		t.Error("the copy ability was activated twice")
	}
	effectstest.PassPriorityAroundTable(t, g)
	// The card offers no new targets for the copy (CR 707.10c).
	if effectstest.CopyPromptFor(g, me.ID) != nil {
		t.Fatal("new targets were offered for Riku's copy")
	}
	if opp.Life != 40-6 {
		t.Errorf("the opponent is at %d, want 34 (the Bolt and its copy)", opp.Life)
	}
}

func TestF068RikuCopiesACreatureSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	riku := effectstest.B12Push(g, me.ID, "Riku and Riku", "Legendary Creature — Human Wizard", f068Riku, 2, 2)
	spell := effectstest.CastCreatureSpellForCopy(t, g, "Grizzly Bears", "Creature — Bear", "oracle-bears", 2, 2)
	effectstest.B10AddMana(me, "G", "U")
	if err := effectstest.ActivateOn(t, g, me.ID, riku, 1, spell); err != nil {
		t.Fatalf("copy the creature spell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Grizzly Bears" && c.Controller == me.ID {
			n++
		}
	}
	if n != 2 {
		t.Errorf("Grizzly Bears on the battlefield = %d, want 2 (the spell and its token copy)", n)
	}
}

func TestF068SavePointDrawsAndEndsCombatWithAnExtraOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	hand := me.Hand.Size()
	effectstest.B10AddMana(me, "W", "W")
	save := f068Cast(t, g, me, game.Card{Name: "Save Point", TypeLine: "Enchantment", ManaCost: "{1}{W}", OracleID: f068Save}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand after Save Point = %d, want %d", got, hand+1)
	}
	if err := effectstest.ActivateOn(t, g, me.ID, save, 0, uuid.Nil); err == nil {
		t.Fatal("Save Point was activated outside combat")
	}
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	if err := effectstest.ActivateOn(t, g, me.ID, save, 0, uuid.Nil); err != nil {
		t.Fatalf("activate in combat: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(save) {
		t.Error("Save Point was not sacrificed")
	}
	c := effectstest.B12Card(t, g, bear)
	if c.AttackingTarget != uuid.Nil {
		t.Error("the attacker is still attacking")
	}
	if c.Tapped {
		t.Error("the creature that attacked was not untapped")
	}
	var upcoming []game.PlannedStep
	g.ReadSnapshot(func() { upcoming = g.UpcomingStepsForEffect() })
	added := false
	for _, st := range upcoming {
		if st.Step == game.StepBeginCombat {
			added = true
		}
	}
	if !added {
		t.Errorf("no additional combat phase follows: %+v", upcoming)
	}
}

func TestF068ReflectiveGateColoursFollowThePermanents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	gate := effectstest.B12Push(g, me.ID, "Reflective Gate", "Artifact Land — Gate Food", f068Gate, 0, 0)
	effectstest.ActivateManaFor(t, g, me.ID, gate, 0, game.ManaAbilityParams{})
	if me.ManaPool.CountColor("C") != 1 {
		t.Fatalf("the colourless ability did not add {C}: pool %d", me.ManaPool.Total())
	}
	// With only colourless permanents the coloured ability adds nothing.
	gate2 := effectstest.B12Push(g, me.ID, "Reflective Gate", "Artifact Land — Gate Food", f068Gate, 0, 0)
	before := me.ManaPool.Total()
	effectstest.ActivateManaFor(t, g, me.ID, gate2, 1, game.ManaAbilityParams{})
	if me.ManaPool.Total() != before {
		t.Errorf("a coloured mana appeared with no coloured permanent: %d -> %d", before, me.ManaPool.Total())
	}
	// A green permanent allows {G}, and only {G}.
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", Colors: []string{"G"},
		Power: 2, Toughness: 2, Owner: g.Seats[1].ID, Controller: g.Seats[1].ID})
	gate3 := effectstest.B12Push(g, me.ID, "Reflective Gate", "Artifact Land — Gate Food", f068Gate, 0, 0)
	effectstest.ActivateManaFor(t, g, me.ID, gate3, 1, game.ManaAbilityParams{})
	if me.ManaPool.CountColor("G") != 1 {
		t.Errorf("green mana = %d, want 1 (an opponent's green creature)", me.ManaPool.CountColor("G"))
	}
}

func TestF068ReflectiveGateSacrificesForThreeLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	gate := effectstest.B12Push(g, me.ID, "Reflective Gate", "Artifact Land — Gate Food", f068Gate, 0, 0)
	effectstest.B10AddMana(me, "C", "C")
	life := me.Life
	if err := effectstest.ActivateOn(t, g, me.ID, gate, 0, uuid.Nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 || g.Battlefield.Contains(gate) {
		t.Errorf("life %d (was %d), gate on battlefield %v", me.Life, life, g.Battlefield.Contains(gate))
	}
}

func TestF068MantisReadsTheSaddlersColours(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mantis := effectstest.B12Push(g, me.ID, "Rideable Mantis", "Creature — Insect Mount", f068Mantis, 3, 3)
	blue := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Blue Rider", TypeLine: "Creature — Merfolk", Colors: []string{"U"},
		Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	if err := effectstest.SaddleAbility(t, g, me.ID, mantis, blue); err != nil {
		t.Fatalf("saddle: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, mantis)
	effectstest.PassPriorityAroundTable(t, g)
	abs := effectstest.EffectiveAbilities(t, g, mantis)
	if !effectstest.HasKeyword(abs, "flying") {
		t.Errorf("abilities = %v, want flying (saddled by a blue creature)", abs)
	}
	if effectstest.HasKeyword(abs, "trample") {
		t.Error("gained trample although no red creature saddled it")
	}
}

func TestF068SagradaFamiliarMakesTokensForACommandersColours(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Sagrada Familiar", "Artifact Creature — Wall", f068Familiar, 0, 5)
	effectstest.B10AddMana(me, "U", "R", "C")
	f068Cast(t, g, me, game.Card{Name: "Two-Colour Commander", TypeLine: "Legendary Creature — Wizard", ManaCost: "{2}{U}{R}", Colors: []string{"U", "R"},
		Power: 3, Toughness: 3, IsCommander: true}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountOnBattlefield(g, "Stained Glass", me.ID); n != 2 {
		t.Errorf("Stained Glass tokens = %d, want 2 (a blue and red commander)", n)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Stained Glass" {
			if e := c.Effective(); len(e.Colors) != 5 || e.Power != 1 || e.Toughness != 1 {
				t.Errorf("a token is %d/%d with colours %v, want 1/1 in all five", e.Power, e.Toughness, e.Colors)
			}
		}
	}
	// A commander spell costs {1} less: {2}{U}{R} takes three mana.
	effectstest.B10AddMana(me, "U", "R", "C")
	f068Cast(t, g, me, game.Card{Name: "Another Commander", TypeLine: "Legendary Creature — Wizard", ManaCost: "{2}{U}{R}", Colors: []string{"U", "R"},
		Power: 3, Toughness: 3, IsCommander: true}, game.CastSpellParams{Strict: true})
	// A spell that is not a commander makes no tokens.
	effectstest.PassPriorityAroundTable(t, g)
	before := effectstest.CountOnBattlefield(g, "Stained Glass", me.ID)
	effectstest.B10AddMana(me, "G", "G")
	f068Cast(t, g, me, game.Card{Name: "Plain Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountOnBattlefield(g, "Stained Glass", me.ID); got != before {
		t.Errorf("a non-commander spell made %d tokens", got-before)
	}
}
