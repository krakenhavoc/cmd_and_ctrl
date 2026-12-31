package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_cast_8833_test.go — #8838 and #8833: rows on
// "whenever a player casts a spell" (and Hakbal's and Skysovereign's
// attack rows) that were closures now declare what they do.

// board8833 is my main phase with the named permanents under me, two 2/2
// Bears, and two 3/3 Foes under the next player. Each permanent is a
// creature unless its name is in types.
func board8833(t *testing.T, types map[string]string, names ...string) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMain(t, g)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	for _, n := range []string{"One", "Two"} {
		effectstest.PushVanillaCreature(g, me.ID, "Bear "+n, 2, 2)
		effectstest.PushVanillaCreature(g, opp.ID, "Foe "+n, 3, 3)
	}
	for _, n := range names {
		typ := types[n]
		if typ == "" {
			typ = "Creature — Human Wizard"
		}
		pushUpkeepCard(t, g, me, n, typ)
	}
	if settle8833(t, g) != nil {
		t.Fatal("an order prompt before the spell")
	}
	return g, me
}

// cast8833 casts a spell of that type line, with mana value 3 if it is a
// sorcery (Divination) and 2 if it isn't, settles the stack, and returns
// the first order prompt.
func cast8833(t *testing.T, g *game.Game, me *game.Player, typeLine string) *game.PendingChoice {
	t.Helper()
	c := game.Card{InstanceID: uuid.New(), Name: "Grizzly Bears", TypeLine: typeLine, ManaCost: "{1}{G}",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID, Colors: []string{"G"}}
	if typeLine == "Sorcery" {
		c = game.Card{InstanceID: uuid.New(), Name: "Divination", TypeLine: typeLine, ManaCost: "{2}{U}",
			OracleID: effectstest.DivinationOracle, Owner: me.ID, Controller: me.ID, Colors: []string{"U"}}
	}
	me.Hand.PushTop(c)
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("casting %s: %v", c.Name, err)
	}
	return settle8833(t, g)
}

// settle8833 plays until the stack is empty, taking my own first target or
// else the first, every other prompt's first answer and every "you may",
// and returns a copy of the first order prompt it met.
func settle8833(t *testing.T, g *game.Game) (asked *game.PendingChoice) {
	t.Helper()
	for i := 0; i < 150; i++ {
		if len(g.PendingChoices) == 0 {
			if effectstest.StackFullyEmpty(g) && len(g.PendingTriggers) == 0 {
				return asked
			}
			if err := g.PassPriority(); err != nil {
				t.Fatal(err)
			}
			continue
		}
		c := g.PendingChoices[0]
		var err error
		switch c.Kind {
		case game.PendingChoicePickTarget:
			var refs []game.TargetRef
			switch {
			case len(c.PickTargetCards) > 0:
				// My own first candidate (a Bear), if I have one.
				pick := c.PickTargetCards[0]
				for _, id := range c.PickTargetCards {
					if o, ok := g.LookupCardForEffect(id); ok && o.Controller == g.Seats[0].ID {
						pick = id
						break
					}
				}
				refs = effectstest.CardRefs(pick)
			case len(c.PickTargetPlayers) > 0:
				refs = []game.TargetRef{{Kind: game.TargetPlayer, ID: c.PickTargetPlayers[0]}}
			}
			err = g.ResolvePickTargets(c.ID, c.Chooser, refs)
		case game.PendingChoiceTriggerPrompt:
			err = g.ResolveTriggerPrompt(c.ID, c.Chooser, true)
		case game.PendingChoicePayUnless:
			err = g.ResolvePayUnless(c.ID, c.Chooser, false)
		case game.PendingChoiceScry:
			err = g.ResolveScry(c.ID, c.Chooser, nil, c.ScryCards)
		case game.PendingChoiceSurveil:
			err = g.ResolveSurveil(c.ID, c.Chooser, c.ScryCards, nil)
		case game.PendingChoiceOptionPick:
			err = g.ResolveOptionPick(c.ID, c.Chooser, 0)
		case game.PendingChoiceConfirm:
			err = g.ResolveConfirm(c.ID, c.Chooser, true)
		case game.PendingChoiceChooseCards:
			n := min(max(c.ChooseMin, min(1, c.ChooseMax)), len(c.ChooseCards))
			err = g.ResolveChooseCards(c.ID, c.Chooser, c.ChooseCards[:n])
		case game.PendingChoiceTriggerOrder:
			if asked == nil {
				cp := *c
				asked = &cp
			}
			err = g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs)
		default:
			t.Fatalf("a %q prompt this test does not answer", c.Kind)
		}
		if err != nil {
			t.Fatalf("answering %q: %v", c.Kind, err)
		}
	}
	t.Fatal("the stack did not settle")
	return nil
}

// noAsk8833 checks that each named row goes on the stack with no order
// prompt beside Young Pyromancer's token (a noncreature spell) or, with
// "Creature — Bear", beside Beast Whisperer's draw.
func noAsk8833(t *testing.T, spell string, types map[string]string, names ...string) {
	t.Helper()
	beside := "Young Pyromancer"
	if spell != "Sorcery" {
		beside = "Beast Whisperer"
	}
	for _, n := range names {
		t.Run(n, func(t *testing.T) {
			g, me := board8833(t, types, n, beside)
			if asked := cast8833(t, g, me, spell); asked != nil {
				t.Errorf("asked: %q", asked.TriggerOrderWhy)
			}
		})
	}
}

// asks8833 is a pair whose order matters, which must still ask.
func asks8833(t *testing.T, spell string, types map[string]string, names ...string) {
	t.Helper()
	t.Run(names[0]+" beside "+names[1], func(t *testing.T) {
		g, me := board8833(t, types, names...)
		if cast8833(t, g, me, spell) == nil {
			t.Error("no order prompt, and the order changes the board")
		}
	})
}

// attack8838 attacks the next player with the named permanents, a Forest
// in my hand, and returns the first order prompt with the stack settled.
func attack8838(t *testing.T, names ...string) (*game.Game, *game.Player, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushVanillaCreature(g, me.ID, "Bear One", 2, 2)
	effectstest.PushVanillaCreature(g, opp.ID, "Foe One", 5, 5)
	effectstest.PushVanillaCreature(g, opp.ID, "Foe Two", 5, 5)
	effectstest.HandCardForTest(me, "Forest", "Basic Land — Forest", "")
	var attackers []uuid.UUID
	for _, n := range names {
		typ := "Legendary Creature — Human"
		if n == "Skysovereign, Consul Flagship" {
			typ = "Legendary Artifact Creature — Vehicle"
		}
		attackers = append(attackers, effectstest.B21Push(g, me.ID, n, typ, effectstest.OracleByName(n), 3, 3))
	}
	effectstest.DeclareAttack(t, g, opp.ID, attackers...)
	return g, me, settle8833(t, g)
}

// Rows on their own source: a sacrifice, a return to hand and a tap, and
// the shared Eventide helpers.
func TestThe8833OwnSourceRowsDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	noAsk8833(t, "Creature — Bear", map[string]string{"Jalira's Showroom": "Artifact"}, "Ogre Recluse")
	noAsk8833(t, "Sorcery", nil, "Illusory Demon", "Jackalope Herd", "Ogre Recluse", "Cinder Pyromancer", "Voracious Hatchling", "Crystal, Inhuman Princess")
	for _, n := range []string{"Skittering Horror", "Skittering Skirge", "Skittering Monstrosity"} {
		g, me := board8833(t, nil, n, "Beast Whisperer")
		if asked := cast8833(t, g, me, "Creature — Bear"); asked != nil {
			t.Errorf("%s asked: %q", n, asked.TriggerOrderWhy)
		}
		for _, c := range g.Battlefield.Cards {
			if c.Name == n {
				t.Errorf("%s is still on the battlefield", n)
			}
		}
	}
}

func TestThe8838PairsDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	merfolk := "Creature — Merfolk Wizard"
	t.Run("Deeproot Waters beside Merrow Reejerey", func(t *testing.T) {
		g, me := board8833(t, map[string]string{"Deeproot Waters": "Enchantment", "Merrow Reejerey": merfolk}, "Deeproot Waters", "Merrow Reejerey")
		if asked := cast8833(t, g, me, merfolk); asked != nil {
			t.Errorf("asked: %q", asked.TriggerOrderWhy)
		}
		tokens, tapped := 0, 0
		for _, c := range g.Battlefield.Cards {
			if c.IsToken() && c.HasSubtype("Merfolk") && c.Power == 1 {
				tokens++
			}
			if c.Tapped {
				tapped++
			}
		}
		if tokens != 1 || tapped != 1 {
			t.Errorf("%d Merfolk tokens and %d tapped permanents, want 1 and 1", tokens, tapped)
		}
	})
	for _, pair := range [][2]string{
		{"Hakbal of the Surging Soul", "Warkite Marauder"},
		{"Hakbal of the Surging Soul", "Xolatoyac, the Smiling Flood"},
		{"Skysovereign, Consul Flagship", "Frontier Warmonger"},
		{"Skysovereign, Consul Flagship", "Omo, Queen of Vesuva"},
	} {
		t.Run(pair[0]+" beside "+pair[1], func(t *testing.T) {
			g, me, asked := attack8838(t, pair[0], pair[1])
			if asked != nil {
				t.Errorf("asked: %q", asked.TriggerOrderWhy)
			}
			forest, damaged := false, 0
			for _, c := range g.Battlefield.Cards {
				forest = forest || c.Name == "Forest" && c.Controller == me.ID
				damaged += c.DamageMarked
			}
			if hakbal := pair[0][0] == 'H'; forest != hakbal || (damaged == 3) == hakbal {
				t.Errorf("Forest on the battlefield %v, %d damage marked", forest, damaged)
			}
		})
	}
}

// A drawn card may be the land Hakbal puts, and the Merfolk may be one of
// the creatures another trigger acts on.
func TestThe8838RowsStillAskWhereTheOrderMatters(t *testing.T) {
	if _, _, asked := attack8838(t, "Hakbal of the Surging Soul", "Svyelun of Sea and Sky"); asked == nil {
		t.Error("Hakbal beside a draw: no order prompt")
	}
	merfolk := "Creature — Merfolk Wizard"
	asks8833(t, merfolk, map[string]string{"Deeproot Waters": "Enchantment"}, "Deeproot Waters", "Defiler of Vigor")
}
