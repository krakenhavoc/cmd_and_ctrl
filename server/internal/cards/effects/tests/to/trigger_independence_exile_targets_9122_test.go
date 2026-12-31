package teststo

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_exile_targets_9122_test.go — #9122: the plain exile
// step (FootprintExileTargets), which every delayed "exile it at the beginning
// of the next end step" uses, says when the exile can kill a creature by what
// it takes away, and refuses a commander. Real cards: the exile is unearth's.

// x9122Unearth unearths a creature from me's graveyard.
func x9122Unearth(t *testing.T, g *game.Game, me *game.Player, c game.Card, mana string) {
	t.Helper()
	me.Graveyard.PushTop(c)
	effectstest.FloatForTest(g, me, mana)
	if err := g.ActivateCatalogAbility(me.ID, c.InstanceID, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("unearth %s: %v", c.Name, err)
	}
	x9122Settle(t, g, "", nil)
	if !g.Battlefield.Contains(c.InstanceID) {
		t.Fatalf("%s was not unearthed", c.Name)
	}
}

func x9122Zombie(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	x9122Unearth(t, g, me, w9122Card(me, "Dregscape Zombie", "Creature — Zombie", "{1}{B}", 2, 1), "B")
}

// x9122Settle resolves everything, answering an order prompt as offered or
// reversed, and reports whether one opened. onCommander sees CR 903.9a's.
func x9122Settle(t *testing.T, g *game.Game, mode string, onCommander func()) (asked bool) {
	t.Helper()
	for i := 0; i < 128; i++ {
		if len(g.PendingChoices) > 0 {
			ch := g.PendingChoices[0]
			var err error
			switch ch.Kind {
			case game.PendingChoiceTriggerOrder:
				asked = true
				order := slices.Clone(ch.TriggerOrderIDs)
				if mode == "reversed" {
					slices.Reverse(order)
				}
				err = g.ResolveTriggerOrder(ch.ID, ch.Chooser, order)
			case game.PendingChoiceCommanderReturn:
				if onCommander != nil {
					onCommander()
				}
				err = g.ResolveCommanderReturn(ch.ID, ch.Chooser, false)
			default:
				t.Fatalf("a %q prompt opened", ch.Kind)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", ch.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return asked
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("never settled")
	return false
}

func x9122Permanent(g *game.Game, me *game.Player, name, line string) {
	effectstest.PushCatalogPermanent(g, me.ID, name, line, effectstest.OracleByName(name), false)
}

func x9122Scion(g *game.Game, me *game.Player) uuid.UUID {
	c := w9122Card(me, "Scion of the Wild", "Creature — Avatar", "{1}{G}{G}", 0, 0)
	g.Battlefield.PushTop(c)
	return c.InstanceID
}

// x9122Play plays one end step of me's on the board setup makes. It returns
// the final state, and the size of me's hand as a commander's owner was asked
// about it (-1: never).
func x9122Play(t *testing.T, mode string, setup func(t *testing.T, g *game.Game, me *game.Player)) (asked bool, final string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 2)
	setup(t, g, me)
	x9122Settle(t, g, "", nil)
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	if mode != "" {
		me.TriggerOrder = game.TriggerOrderAlways
	}
	hand := -1
	effectstest.AdvanceTo(t, g, game.StepEnd)
	asked = x9122Settle(t, g, mode, func() { hand = len(me.Hand.Cards) })
	return asked, fmt.Sprintf("%s\nhand at the commander question: %d", u9494Final(g), hand)
}

// Each board ends differently in the two orders.
func TestUnearthsExileAsksWhereTheOrderShows(t *testing.T) {
	parallelUnlessRace(t)
	for name, setup := range map[string]func(t *testing.T, g *game.Game, me *game.Player){
		// 3 creatures and 2 damage: the Scion dies if the exile comes before
		// Breeding Pit's Thrull.
		"Breeding Pit and a hurt Scion of the Wild": func(t *testing.T, g *game.Game, me *game.Player) {
			scion := x9122Scion(g, me)
			x9122Permanent(g, me, "Breeding Pit", "Enchantment")
			x9122Zombie(t, g, me)
			w9122Instant(t, g, me, "Shock", "{R}", "R", scion)
			if !g.Battlefield.Contains(scion) {
				t.Fatal("the Scion died to Shock")
			}
		},
		// CR 903.9a's question comes before or after the drawn card is seen.
		"the monarch's draw and an unearthed commander": func(t *testing.T, g *game.Game, me *game.Player) {
			c := w9122Card(me, "Tri-Sentinel, Act of Vengeance", "Legendary Artifact Creature — Robot Villain", "{7}", 7, 7)
			c.IsCommander = true
			x9122Unearth(t, g, me, c, "CCCCCCC")
			if err := g.SetMonarch(me.ID); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			if asked, _ := x9122Play(t, "", setup); !asked {
				t.Error("no trigger-order prompt opened")
			}
			_, a := x9122Play(t, "offered", setup)
			_, b := x9122Play(t, "reversed", setup)
			if a == b {
				t.Errorf("both orders give one game, so this case shows no choice:\n%s", a)
			}
		})
	}
}

func TestUnearthsExileAsksNothingWhereTheOrderCannotShow(t *testing.T) {
	parallelUnlessRace(t)
	statue := func(g *game.Game, me *game.Player) {
		x9122Permanent(g, me, "God-Pharaoh's Statue", "Legendary Artifact")
	}
	pit := func(g *game.Game, me *game.Player) { x9122Permanent(g, me, "Breeding Pit", "Enchantment") }
	for name, setup := range map[string]func(t *testing.T, g *game.Game, me *game.Player){
		"a drain": func(t *testing.T, g *game.Game, me *game.Player) {
			statue(g, me)
			x9122Zombie(t, g, me)
		},
		"a drain and a Scion of the Wild": func(t *testing.T, g *game.Game, me *game.Player) {
			statue(g, me)
			x9122Scion(g, me)
			x9122Zombie(t, g, me)
		},
		"a token": func(t *testing.T, g *game.Game, me *game.Player) {
			pit(g, me)
			x9122Zombie(t, g, me)
		},
		// The anthem counts nothing.
		"a token under Glorious Anthem": func(t *testing.T, g *game.Game, me *game.Player) {
			pit(g, me)
			x9122Permanent(g, me, "Glorious Anthem", "Enchantment")
			x9122Zombie(t, g, me)
		},
		"a second unearthed creature under Glorious Anthem": func(t *testing.T, g *game.Game, me *game.Player) {
			x9122Permanent(g, me, "Glorious Anthem", "Enchantment")
			x9122Zombie(t, g, me)
			x9122Zombie(t, g, me)
		},
		// Both exiles only take creatures from its count.
		"a second unearthed creature and a Scion of the Wild": func(t *testing.T, g *game.Game, me *game.Player) {
			x9122Scion(g, me)
			x9122Zombie(t, g, me)
			x9122Zombie(t, g, me)
		},
		// It left, so the exile does nothing and its owner isn't asked again.
		"the monarch's draw, the commander dead": func(t *testing.T, g *game.Game, me *game.Player) {
			c := w9122Card(me, "Bear", "Legendary Creature — Bear", "", 2, 2)
			c.IsCommander = true
			g.Battlefield.PushTop(c)
			scheduleAtEndStep(g, me.ID, "Unearth — exile the returned creature", effects.ExileListedCardsBody, c.InstanceID)
			w9122Dies(t, g, me, c.InstanceID)
			x9122Settle(t, g, "", nil)
			if err := g.SetMonarch(me.ID); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			k8089Same(t, func(mode string) (bool, string) { return x9122Play(t, mode, setup) })
		})
	}
}
