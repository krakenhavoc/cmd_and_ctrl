package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_closures_8487_test.go — #8487 (the trig74 audit):
// Marauding Raptor's damage to the creature that entered and Bladegriff
// Prototype's destroy were closures with no footprint, so each batch
// beside one asked "The game can't yet compare X's trigger" (7474000 t5,
// 7474006 t5–t7; 7474003 t13–t14, 7474007 t13). Each is now a Do step
// that declares its footprint (ADR 0018's sixty-ninth amendment).

const (
	t8487RaptorOracle     = "b3fe2f61-c58e-4ebc-a5e3-99d6b6f62caf"
	t8487BladegriffOracle = "9fff90b6-98ef-4f78-b08d-7e46dfc03403"
	t8487OliviaOracle     = "4e5e0b22-ee5a-4c19-be95-2f9bd50641bc"
)

func TestTheTwo8487RowsDeclareAFootprint(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		want         []game.FootprintKind
	}{
		{"Marauding Raptor", t8487RaptorOracle, []game.FootprintKind{game.FootprintDamageSubject, game.FootprintPumpSource}},
		{"Bladegriff Prototype", t8487BladegriffOracle, []game.FootprintKind{game.FootprintDestroyTargets}},
	} {
		rows := game.CatalogTriggers(c.oracle)
		if len(rows) != 1 || len(rows[0].Footprint) != len(c.want) {
			t.Errorf("%s: %d rows (first footprint %v), want one row with %v", c.name, len(rows), firstFootprint(rows), c.want)
			continue
		}
		for i, k := range c.want {
			if rows[0].Footprint[i].Kind != k {
				t.Errorf("%s: step %d is %q, want %q", c.name, i, rows[0].Footprint[i].Kind, k)
			}
		}
	}
	// The Raptor's condition declares its entry filter, so a Treasure
	// entering is no reactor (seed 7474006 t7, beside Gemcutter
	// Buccaneer's Treasure).
	if w := game.CatalogTriggers(t8487RaptorOracle)[0].EntryWatch; !w.Creature || !w.YourControl || w.Land || len(w.Subtypes) > 0 {
		t.Errorf("Marauding Raptor's entry filter %+v, want another creature you control", w)
	}
}

func t8487Damage(g *game.Game, name string) int {
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			return c.DamageMarked
		}
	}
	return -1
}

func t8487Power(t *testing.T, g *game.Game, id uuid.UUID) int {
	t.Helper()
	var p int
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			t.Fatal("the Raptor is gone")
		}
		p = c.Effective().Power
	})
	return p
}

// The Raptor's 2 damage goes to the creature that entered, and Soul
// Warden's life to me: the same in either order.
func TestMaraudingRaptorBesideSoulWardenDoesNotAsk(t *testing.T) {
	for _, c := range []struct {
		name, typeLine string
		pump           int
	}{
		{"Grizzly Bears", "Creature — Bear", 0},
		// A Dinosaur dealt damage this way pumps the Raptor.
		{"Grizzly Bears", "Creature — Dinosaur", 2},
	} {
		t.Run(c.typeLine, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			raptor := effectstest.PushCatalogPermanent(g, me.ID, "Marauding Raptor", "Creature — Dinosaur", t8487RaptorOracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
			effectstest.ToMain(t, g)
			t8341Settle(t, g)
			life, power := me.Life, t8487Power(t, g, raptor)
			effectstest.CastCatalogSpell(t, g, c.name, c.typeLine, effectstest.SocB7GrizzlyBearsOracle, nil)
			if ch := t8341Settle(t, g); ch != nil {
				t.Fatalf("a creature entering under Marauding Raptor and Soul Warden asked: %q", ch.TriggerOrderWhy)
			}
			if me.Life != life+1 {
				t.Errorf("life %d → %d, want Soul Warden's 1", life, me.Life)
			}
			if got := t8487Damage(g, c.name); got != 2 {
				t.Errorf("the creature that entered has %d damage marked, want the Raptor's 2", got)
			}
			if got := t8487Power(t, g, raptor); got != power+c.pump {
				t.Errorf("the Raptor's power %d → %d, want +%d", power, got, c.pump)
			}
		})
	}
}

// The order shows when another item touches the creature the Raptor
// damages: Good-Fortune Unicorn's counter first lets a 2/2 survive.
func TestMaraudingRaptorBesideGoodFortuneUnicornStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Marauding Raptor", "Creature — Dinosaur", t8487RaptorOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Good-Fortune Unicorn", "Creature — Unicorn", goodFortuneUnicornOracle, false)
	effectstest.ToMain(t, g)
	t8341Settle(t, g)
	effectstest.CastCatalogSpell(t, g, "Grizzly Bears", "Creature — Bear", effectstest.SocB7GrizzlyBearsOracle, nil)
	if ch := t8341Settle(t, g); ch == nil {
		t.Fatal("Marauding Raptor beside Good-Fortune Unicorn did not ask")
	}
}

// t8487Connect attacks the next seat with Bladegriff Prototype and a 2/2
// Rogue, Olivia at home, and an opponent's 2/2 Bear for the destroy. It
// settles combat, answering the damaged player's pick with the Bear, and
// returns the first order prompt.
func t8487Connect(t *testing.T, extra func(g *game.Game, me, opp *game.Player)) (*game.Game, *game.Player, *game.PendingChoice, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	blade := effectstest.PushCatalogPermanent(g, me.ID, "Bladegriff Prototype", "Artifact Creature — Construct", t8487BladegriffOracle, false)
	rogue := effectstest.B21Push(g, me.ID, "Footpad", "Creature — Human Rogue", "", 2, 2)
	effectstest.PushCatalogPermanent(g, me.ID, "Olivia, Opulent Outlaw", "Legendary Creature — Vampire Assassin", t8487OliviaOracle, false)
	bear := effectstest.B21Push(g, opp.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	if extra != nil {
		extra(g, me, opp)
	}
	effectstest.DeclareAttack(t, g, opp.ID, blade, rogue)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	var first *game.PendingChoice
	for i := 0; i < 96; i++ {
		if p := effectstest.LatestPickTarget(g, opp.ID); p != nil {
			if err := g.ResolvePickTarget(p.ID, opp.ID, game.TargetRef{Kind: game.TargetCard, ID: bear}); err != nil {
				t.Fatalf("pick: %v", err)
			}
			continue
		}
		if c := effectstest.TriggerOrderPrompt(g); c != nil {
			if first == nil {
				cp := *c
				first = &cp
			}
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
				t.Fatalf("order: %v", err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) && g.Turn.Step == game.StepEndCombat {
			return g, me, first, bear
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d at %s: %v", i, g.Turn.Step, err)
		}
	}
	t.Fatal("combat did not settle")
	return nil, nil, nil, uuid.Nil
}

// The issue's board (7474003 t13): Bladegriff's destroy of an opponent's
// Bear and Olivia's Treasure touch different things.
func TestBladegriffPrototypeBesideOliviaDoesNotAsk(t *testing.T) {
	g, me, first, bear := t8487Connect(t, nil)
	if first != nil {
		t.Fatalf("Bladegriff Prototype beside Olivia asked: %q", first.TriggerOrderWhy)
	}
	if z := effectstest.ZoneOf(g, bear); z != game.ZoneGraveyard {
		t.Errorf("the Bear is in %q, want the graveyard", z)
	}
	if got := effectstest.CountOnBattlefield(g, "Treasure", me.ID); got != 1 {
		t.Errorf("%d Treasures, want Olivia's one", got)
	}
}

// A Bear with a regeneration shield is refused: the shield taps it
// instead of the move the step declares.
func TestBladegriffPrototypeAtARegeneratingTargetStillAsks(t *testing.T) {
	_, _, first, _ := t8487Connect(t, func(g *game.Game, _, opp *game.Player) {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.Controller == opp.ID && c.Name == "Grizzly Bears" {
				c.RegenerationShields = 1
			}
		}
	})
	if first == nil {
		t.Fatal("Bladegriff Prototype at a regenerating Bear did not ask")
	}
}

// t8487CastBody casts a vanilla creature of the given size from my hand.
func t8487CastBody(t *testing.T, g *game.Game, name string, power, toughness int) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{
		InstanceID: id, Name: name, TypeLine: "Creature — Bear", OracleID: effectstest.SocB7GrizzlyBearsOracle,
		Power: power, Toughness: toughness, Owner: me.ID, Controller: me.ID,
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell %s: %v", name, err)
	}
}

// The seed 7474006 shape: an unattached Skullclamp watches creatures
// leaving the battlefield. The Raptor's 2 damage can't kill a 3/3, so no
// departure is declared and Soul Warden's life beside it doesn't ask. A
// 2/2 does die, and Skullclamp's watch keeps the batch asking.
func TestMaraudingRaptorDeclaresADeathOnlyWhereTheDamageIsLethal(t *testing.T) {
	for _, c := range []struct {
		toughness int
		asks      bool
	}{{3, false}, {2, true}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, me.ID, "Marauding Raptor", "Creature — Dinosaur", t8487RaptorOracle, false)
		effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
		effectstest.PushCatalogPermanent(g, me.ID, "Skullclamp", "Artifact — Equipment", effectstest.SkullclampOracle, false)
		effectstest.ToMain(t, g)
		t8341Settle(t, g)
		t8487CastBody(t, g, "Test Body", 3, c.toughness)
		ch := t8341Settle(t, g)
		if asked := ch != nil; asked != c.asks {
			why := ""
			if ch != nil {
				why = ch.TriggerOrderWhy
			}
			t.Errorf("a 3/%d entering under Marauding Raptor, Soul Warden and Skullclamp: asked %v (%q), want %v", c.toughness, asked, why, c.asks)
		} else if ch != nil && !strings.Contains(ch.TriggerOrderWhy, "Skullclamp") {
			t.Errorf("a 3/%d asked %q, want it to name Skullclamp", c.toughness, ch.TriggerOrderWhy)
		}
	}
}
