package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_attack_targets_10216_test.go — #10216's attack rows
// (trig176 audit): Carmen, Cruel Skymarcher's "return up to one target
// permanent card with mana value less than or equal to Carmen's power"
// (176100 T6, T8) and Majestic Heliopterus' "another target Dinosaur you
// control gains flying" (176103 T11) were closures, so beside Clavileño,
// First of the Blessed making an attacking Vampire a Demon they asked "The
// game can't yet compare". Both declare footprints now: beside Clavileño
// aimed at another creature they open no prompt, and with Clavileño aimed
// at the creature they read, they still ask.

// a10216Board is one attack: my permanents (name, type line, power), the
// ones that attack, and the target each prompt takes, by name.
type a10216Board struct {
	perms  [][3]any
	attack []string
	aims   []string
	grave  bool
}

// a10216Play attacks, answers each target prompt with the first permanent
// or card named in aims it offers, orders triggers as offered (or reversed)
// when asked, and settles. It returns whether an order prompt opened, its
// reason, and the board at the end.
func a10216Play(t *testing.T, b a10216Board, mode string) (asked bool, why, final string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	if mode != "" {
		me.TriggerOrder = game.TriggerOrderAlways
	}
	effectstest.AdvanceToMain(t, g)
	ids := map[string]uuid.UUID{}
	for _, p := range b.perms {
		name, line, power := p[0].(string), p[1].(string), p[2].(int)
		var id uuid.UUID
		switch name {
		case "Carmen, Cruel Skymarcher", "Majestic Heliopterus", a10216Clavileno, "Merfolk Sovereign", "Coat of Arms":
			id = effectstest.PushCatalogPermanent(g, me.ID, name, line, effectstest.OracleByName(name), false)
			u9494Set(g, id, func(c *game.Card) { c.Power, c.Toughness = power, power })
		default:
			id = effectstest.B12Creature(g, me.ID, name, line, power, power)
		}
		ids[name] = id
	}
	if b.grave {
		ids["Grave Bear"] = effectstest.PushGraveyardPermanent(me, "Grave Bear", "Creature — Bear", "{1}{G}")
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, n := range b.attack {
		if err := g.DeclareAttacker(ids[n], opp.ID); err != nil {
			t.Fatalf("DeclareAttacker %s: %v", n, err)
		}
	}
	effectstest.LockInAttacks(t, g)
	for i := 0; i < 128; i++ {
		if c := effectstest.TriggerOrderPrompt(g); c != nil {
			if !asked {
				why = c.TriggerOrderWhy
			}
			asked = true
			order := append([]uuid.UUID(nil), c.TriggerOrderIDs...)
			if mode == "reversed" {
				for l, r := 0, len(order)-1; l < r; l, r = l+1, r-1 {
					order[l], order[r] = order[r], order[l]
				}
			}
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, order); err != nil {
				t.Fatalf("order: %v", err)
			}
			continue
		}
		answered := false
		for _, c := range g.PendingChoices {
			if c == nil || c.Kind != game.PendingChoicePickTarget {
				continue
			}
			ref := game.TargetRef{Kind: game.TargetCard}
			for _, n := range b.aims {
				for _, id := range c.PickTargetCards {
					if ref.ID == uuid.Nil && id == ids[n] {
						ref.ID = id
					}
				}
			}
			if ref.ID == uuid.Nil {
				t.Fatalf("no named target offered among %v", c.PickTargetCards)
			}
			if err := g.ResolvePickTarget(c.ID, c.Chooser, ref); err != nil {
				t.Fatalf("pick: %v", err)
			}
			answered = true
			break
		}
		if answered {
			continue
		}
		if effectstest.StackFullyEmpty(g) && len(g.PendingTriggers) == 0 && len(g.PendingChoices) == 0 {
			return asked, why, u9494Final(g)
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v (choices %+v)", i, err, g.PendingChoices)
		}
	}
	t.Fatal("the stack did not settle")
	return
}

func a10216Check(t *testing.T, quiet, asks map[string]a10216Board) {
	t.Helper()
	for name, b := range quiet {
		t.Run("quiet: "+name, func(t *testing.T) {
			asked, why, skipped := a10216Play(t, b, "")
			if asked {
				t.Errorf("a trigger-order prompt opened: %q", why)
			}
			for _, mode := range []string{"offered", "reversed"} {
				asked, _, final := a10216Play(t, b, mode)
				if !asked {
					t.Fatalf("%s: always ask did not ask, so the orders are not compared", mode)
				}
				if final != skipped {
					t.Errorf("the %s order gives another game:\n%s\n\nskipped:\n%s", mode, final, skipped)
				}
			}
		})
	}
	for name, b := range asks {
		t.Run("asks: "+name, func(t *testing.T) {
			if asked, _, _ := a10216Play(t, b, ""); !asked {
				t.Error("no trigger-order prompt opened")
			}
		})
	}
}

const a10216Clavileno = "Clavileño, First of the Blessed"

func TestCarmenBesideClavilenoAsksOnlyWhereItReadsCarmen(t *testing.T) {
	parallelUnlessRace(t)
	board := func(aims ...string) a10216Board {
		return a10216Board{
			perms: [][3]any{
				{"Carmen, Cruel Skymarcher", "Legendary Creature — Vampire Soldier", 2},
				{"Vampire Scout", "Creature — Vampire Scout", 1},
				{a10216Clavileno, "Legendary Creature — Vampire Cleric", 2},
			},
			attack: []string{"Carmen, Cruel Skymarcher", "Vampire Scout"},
			aims:   aims,
			grave:  true,
		}
	}
	a10216Check(t, map[string]a10216Board{
		"Clavileño on another Vampire": board("Vampire Scout", "Grave Bear"),
	}, map[string]a10216Board{
		// The type change is on Carmen, whose power sets what she may
		// return.
		"Clavileño on Carmen": board("Carmen, Cruel Skymarcher", "Grave Bear"),
	})
}

func TestMajesticHeliopterusBesideClavilenoAsksOnlyOnOneCreature(t *testing.T) {
	parallelUnlessRace(t)
	board := func(aims ...string) a10216Board {
		return a10216Board{
			perms: [][3]any{
				{"Majestic Heliopterus", "Creature — Dinosaur", 2},
				{"Pterodon Dinosaur", "Creature — Dinosaur", 3},
				{"Vampire Scout", "Creature — Vampire Scout", 1},
				{"Vampire Dinosaur", "Creature — Vampire Dinosaur", 1},
				{a10216Clavileno, "Legendary Creature — Vampire Cleric", 2},
			},
			attack: []string{"Majestic Heliopterus", "Vampire Scout", "Vampire Dinosaur"},
			aims:   aims,
		}
	}
	a10216Check(t, map[string]a10216Board{
		"a Dinosaur and another Vampire": board("Pterodon Dinosaur", "Vampire Scout"),
	}, map[string]a10216Board{
		// The one creature is both: it gains flying and becomes a Demon.
		"one Vampire Dinosaur": board("Vampire Dinosaur"),
	})
}
