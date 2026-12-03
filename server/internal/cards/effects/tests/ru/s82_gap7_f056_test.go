package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f056_test.go — Unknown Event, S82 gap7 batch f056 (#6479).

const (
	f056Dockbreacher = "7e950254-6269-4a02-b416-3a8c144852ce"
	f056Drake        = "1f471a5a-85c7-4542-b6df-c5c3c0bf4dc8"
	f056DropBear     = "a5edc165-09ec-4136-9da3-8c97ff7d07e3"
	f056EchoingEcho  = "57c80a60-2a01-4dec-a5cc-6d63c491d793"
	f056Efteekay     = "04e26fd7-e236-40c3-af05-7749c664ab56"
	f056Highlander   = "1c2e5bbf-9b09-46c6-b654-fb7c887f3f8b"
	f056Elemental    = "0be72320-f870-486b-a3fb-128024a958ec"
	f056Emerin       = "626b0f06-60bb-4683-97c2-4732cf5d9c28"
	f056EmrakulChat  = "3c51bc3d-9f98-4d91-bb7b-a44d48ea06f9"
	f056Establishing = "cc5acc2c-e2be-4cd0-bd75-02ba4a702c79"
)

func TestF056EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f056Dockbreacher: "Dockbreacher", f056Drake: "Drake with Set's Mechanic", f056DropBear: "Drop Bear",
		f056EchoingEcho: "Echoing Echo", f056Efteekay: "Efteekay, Flame of the Kav", f056Highlander: "Eldest Dragon Highlander",
		f056Elemental: "Elemental, My Dear", f056Emerin: "Emerin, Shivan Angel", f056EmrakulChat: "Emrakul and Chatterfang",
		f056Establishing: "Establishing Shot",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v name=%q completeness=%s caveats=%v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f056Cast(t *testing.T, g *game.Game, p *game.Player, c game.Card, params game.CastSpellParams) uuid.UUID {
	t.Helper()
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	if err := g.CastSpell(p.ID, c.InstanceID, params); err != nil {
		t.Fatalf("cast %s: %v", c.Name, err)
	}
	return c.InstanceID
}

func TestF056DockbreacherReplacesTreasuresBeyondTheFirst(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Dockbreacher", "Creature — Merfolk Pirate", f056Dockbreacher, 2, 3)
	hand := me.Hand.Size()
	count := func() int {
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == opp.ID && c.HasSubtype("Treasure") {
				n++
			}
		}
		return n
	}
	g.WithWriteLock(func() { _ = g.CreateTokenForEffect(opp.ID, effects.TreasureToken(), 3) })
	if got := count(); got != 1 {
		t.Errorf("Treasures after creating three = %d, want 1", got)
	}
	if got := me.Hand.Size(); got != hand+2 {
		t.Errorf("Dockbreacher's controller drew %d, want 2", got-hand)
	}
	g.WithWriteLock(func() { _ = g.CreateTokenForEffect(opp.ID, effects.TreasureToken(), 1) })
	if got := count(); got != 1 {
		t.Errorf("a second creation made a Treasure: %d", got)
	}
	if got := me.Hand.Size(); got != hand+3 {
		t.Errorf("hand = %d, want %d", got, hand+3)
	}
	// Its controller's own Treasures are untouched.
	g.WithWriteLock(func() { _ = g.CreateTokenForEffect(me.ID, effects.TreasureToken(), 2) })
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.HasSubtype("Treasure") {
			n++
		}
	}
	if n != 2 {
		t.Errorf("own Treasures = %d, want 2", n)
	}
}

func TestF056DrakeRaisesThePoisonLimitByTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Drake with Set's Mechanic", "Creature — Drake", f056Drake, 2, 2)
	_ = g.AddPlayerCounter(me.ID, game.CounterPoison, 11)
	g.RunStateChecksForTest()
	if me.Eliminated {
		t.Fatal("lost at 11 poison with Poison Tolerance +2")
	}
	_ = g.AddPlayerCounter(me.ID, game.CounterPoison, 1)
	g.RunStateChecksForTest()
	if !me.Eliminated {
		t.Error("alive at 12 poison")
	}
}

func TestF056DropBearCountsForestsAndBearsAndFights(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	victim := effectstest.B12Creature(g, opp.ID, "Rat", "Creature — Rat", 1, 2)
	effectstest.B10AddMana(me, "R", "R", "R", "G", "G")
	bear := f056Cast(t, g, me, game.Card{Name: "Drop Bear", TypeLine: "Creature — Koala Bear Horror", ManaCost: "{3}{R}{G}", OracleID: f056DropBear}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTarget(t, g, me.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	// Two Forests + the Bear + itself.
	if p, tough := effectstest.PtOf(t, g, bear); p != 4 || tough != 4 {
		t.Errorf("Drop Bear is %d/%d, want 4/4", p, tough)
	}
	if g.Battlefield.Contains(victim) {
		t.Error("the fought creature survived")
	}
}

func TestF056EchoingEchoGivesEchoToEverySameNamedCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.B12Creature(g, me.ID, "Goblin", "Creature — Goblin", 1, 1)
	b := effectstest.B12Creature(g, opp.ID, "Goblin", "Creature — Goblin", 1, 1)
	c := effectstest.B12Creature(g, me.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.B10AddMana(me, "W")
	f056Cast(t, g, me, game.Card{Name: "Echoing Echo", TypeLine: "Sorcery", ManaCost: "{W}", OracleID: f056EchoingEcho}, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(a)})
	effectstest.PassPriorityAroundTable(t, g)
	for i := 0; i < 400; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			break
		}
		if g.Turn.Step == game.StepUpkeep && g.Turn.ActiveSeat == 0 {
			effectstest.PassPriorityAroundTable(t, g)
			break
		}
	}
	// Echo asks the controller of each Goblin; mine is asked, the Ogre has none.
	asked := 0
	for _, pc := range g.PendingChoices {
		if pc != nil && pc.Chooser == opp.ID {
			asked++
		}
	}
	if asked == 0 {
		t.Error("the opponent's same-named Goblin was not asked for echo at their upkeep")
	}
	_, _, _ = a, b, c
}

func TestF056EfteekayDiscountsKavuAndShootsOnEntry(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Efteekay, Flame of the Kav", "Legendary Creature — Kavu Soldier", f056Efteekay, 4, 2)
	victim := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	// A {1}{R} Kavu costs {R}.
	effectstest.B10AddMana(me, "R")
	f056Cast(t, g, me, game.Card{Name: "Kavu Test", TypeLine: "Creature — Kavu", ManaCost: "{1}{R}", Power: 3, Toughness: 3}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTarget(t, g, me.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(victim) {
		t.Error("3 damage did not kill the 3/3")
	}
}

func TestF056HighlanderPumpsElderDragons(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	d := effectstest.B12Push(g, me.ID, "Eldest Dragon Highlander", "Legendary Creature — Elder Dragon", f056Highlander, 7, 7)
	other := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B10AddMana(me, "W", "U", "B", "R", "G")
	if err := g.ActivateCatalogAbility(me.ID, d, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.PtOf(t, g, d); p != 14 {
		t.Errorf("power = %d, want 14", p)
	}
	if p, _ := effectstest.PtOf(t, g, other); p != 2 {
		t.Errorf("a non-Elder Dragon got pumped: %d", p)
	}
}

func TestF056ElementalMyDearInvestigatesThenCountsClues(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B10AddMana(me, "U", "U", "U", "U", "U")
	f056Cast(t, g, me, game.Card{Name: "Elemental, My Dear", TypeLine: "Sorcery", ManaCost: "{X}{U}{U}", OracleID: f056Elemental}, game.CastSpellParams{Strict: true, XValue: 3})
	effectstest.PassPriorityAroundTable(t, g)
	clues, el := 0, uuid.Nil
	for _, c := range g.Battlefield.Cards {
		if c.Controller != me.ID {
			continue
		}
		if c.HasSubtype("Clue") {
			clues++
		}
		if c.HasSubtype("Elemental") && c.IsToken() {
			el = c.InstanceID
		}
	}
	if clues != 3 || el == uuid.Nil {
		t.Fatalf("clues=%d elemental=%v", clues, el)
	}
	if p, tough := effectstest.PtOf(t, g, el); p != 3 || tough != 3 {
		t.Errorf("Elemental is %d/%d, want 3/3", p, tough)
	}
}

func TestF056EmerinGrantsAngelsAndDragonsAndPaysTreasures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	e := effectstest.B12Push(g, me.ID, "Emerin, Shivan Angel", "Legendary Creature — Angel Dragon", f056Emerin, 4, 5)
	angel := effectstest.B12Creature(g, me.ID, "Angel", "Creature — Angel", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	for _, id := range []uuid.UUID{e, angel} {
		if !effectstest.HasKeywordOnBattlefield(t, g, id, "flying") || !effectstest.HasKeywordOnBattlefield(t, g, id, "lifelink") {
			t.Errorf("%v lacks flying/lifelink", id)
		}
	}
	if effectstest.HasKeywordOnBattlefield(t, g, bear, "flying") {
		t.Error("a Bear gained flying")
	}
	// Sacrificing a Treasure gains 2.
	g.WithWriteLock(func() { _ = g.CreateTokenForEffect(me.ID, effects.TreasureToken(), 1) })
	var tr uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.HasSubtype("Treasure") {
			tr = c.InstanceID
		}
	}
	life := effectstest.LifeOf(g, me.ID)
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(tr) })
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID); got != life+2 {
		t.Errorf("life = %d, want %d", got, life+2)
	}
	_ = opp
}

func TestF056EmrakulAndChatterfangMakesFifteenScionsAndHasNonSquirrelProtection(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mana := make([]string, 11)
	for i := range mana {
		mana[i] = "G"
	}
	effectstest.B10AddMana(me, mana...)
	id := f056Cast(t, g, me, game.Card{Name: "Emrakul and Chatterfang", TypeLine: "Legendary Creature — Eldrazi Squirrel", ManaCost: "{8}{G}{G}{G}", OracleID: f056EmrakulChat, Power: 15, Toughness: 15}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() && c.HasSubtype("Squirrel") && c.HasSubtype("Scion") {
			n++
		}
	}
	if n != 15 {
		t.Errorf("Scion tokens = %d, want 15", n)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, id, "protection from non-squirrels") {
		t.Error("no protection from non-Squirrels")
	}
	q, ok := game.ParseProtectionQuality("protection from non-Squirrels")
	if !ok || q.Kind != game.ProtectionQualityNonSubtype || q.Value != "Squirrel" {
		t.Errorf("parsed %+v ok=%v", q, ok)
	}
}

func TestF056EstablishingShotDealsThreeOnlyAsTheFirstSpell(t *testing.T) {
	for _, first := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		effectstest.B10AddMana(me, "R", "R")
		if !first {
			f056Cast(t, g, me, game.Card{Name: "Spacer", TypeLine: "Artifact", ManaCost: "{0}"}, game.CastSpellParams{Strict: true})
			effectstest.PassPriorityAroundTable(t, g)
		}
		before := effectstest.LifeOf(g, opp.ID)
		f056Cast(t, g, me, game.Card{Name: "Establishing Shot", TypeLine: "Instant", ManaCost: "{R}", OracleID: f056Establishing},
			game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
		effectstest.PassPriorityAroundTable(t, g)
		want := 2
		if first {
			want = 3
		}
		if got := before - effectstest.LifeOf(g, opp.ID); got != want {
			t.Errorf("first=%v: damage = %d, want %d", first, got, want)
		}
	}
}
