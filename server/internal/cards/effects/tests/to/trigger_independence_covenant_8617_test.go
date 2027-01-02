package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_covenant_8617_test.go — #8617, part 2 (the trig90
// audit): Demonic Covenant's end step was a chain of keyed tails with no
// footprint, and Athreos, Shroud-Veiled's coin counter a closure, so the
// two together always asked for an order.

const (
	endStepDraw8617      = "test-8617-end-step-draw"
	leaveProbe8617       = "test-8617-leave-probe"
	endStepGraveyard8617 = "test-8617-end-step-graveyard"
)

func TestDemonicCovenantDeclaresAFootprint(t *testing.T) {
	want := []game.FootprintKind{game.FootprintCreateToken, game.FootprintMill, game.FootprintSacrificeSource}
	for _, r := range game.CatalogTriggers(effectstest.OracleByName("Demonic Covenant")) {
		if len(r.Footprint) != len(want) {
			continue
		}
		for i, k := range want {
			if r.Footprint[i].Kind != k {
				t.Fatalf("footprint %+v, want %v", r.Footprint, want)
			}
		}
		if r.Footprint[1].N != 2 {
			t.Fatalf("mills %d, want 2", r.Footprint[1].N)
		}
		return
	}
	t.Fatal("no Demonic Covenant row declares a token, a mill and a sacrifice")
}

// Every catalog row that declares LeaveWatch.Creature matches no
// noncreature leaving the battlefield, with a coin counter or without.
func TestLeaveWatchRowsMatchOnlyTheirFilter(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	seen, matched := 0, 0
	// The row is asked from inside a real exit, while the engine still
	// knows the permanent as it last existed. One probe reads whichever
	// row is under test.
	var probe func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game)
	effectstest.RegisterForTest(t, effects.Spec{OracleID: leaveProbe8617, Name: "Leave Probe", Triggered: []game.TriggeredAbility{
		effects.On(game.EventLTB, func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
			if probe != nil {
				probe(ev, source, ch, g)
			}
			return false
		}, "Leave Probe", effects.Do(effects.GainLife{Amount: 1})),
	}})
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if !r.LeaveWatch.Creature {
				continue
			}
			seen++
			if r.AppliesTo == nil {
				t.Errorf("%s row %d: a leave watch with no AppliesTo matches everything", key, i)
				continue
			}
			saw, got := false, false
			probe = func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) {
				saw, got = true, r.AppliesTo(ev, source, ch, g)
			}
			for _, exile := range []bool{false, true} {
				for _, typeLine := range []string{"Enchantment", "Artifact", "Creature — Bear", "Creature — Zombie"} {
					g := effectstest.NewCatalogGame(t)
					me := g.Seats[0]
					effectstest.PushCatalogPermanent(g, me.ID, "Leave Probe", "Enchantment", leaveProbe8617, false)
					id := effectstest.B12Creature(g, me.ID, "Probe", typeLine, 2, 2)
					saw, got = false, false
					g.WithWriteLock(func() {
						if err := g.AddCounterForEffect(id, effects.StdB31CoinCounter, 1); err != nil {
							t.Fatal(err)
						}
						var err error
						if exile {
							err = g.ExileCardForEffect(id)
						} else {
							err = g.DestroyPermanentForEffect(id)
						}
						if err != nil {
							t.Fatal(err)
						}
					})
					effectstest.PassPriorityAroundTable(t, g)
					creature := strings.HasPrefix(typeLine, "Creature")
					switch {
					case !saw:
						t.Errorf("%s row %d: the probe never saw the %s leave", key, i, typeLine)
					case got && !creature:
						t.Errorf("%s row %d declares a creature-only leave watch but matches a %s (exiled %v)", key, i, typeLine, exile)
					case got && r.LeaveWatch.Subtype != "" && !strings.Contains(typeLine, r.LeaveWatch.Subtype):
						t.Errorf("%s row %d declares a %s-only leave watch but matches a %s (exiled %v)", key, i, r.LeaveWatch.Subtype, typeLine, exile)
					case got && exile && r.LeaveWatch.DiesOnly:
						// #10346: an exile is no death.
						t.Errorf("%s row %d declares a dies-only leave watch but matches an exiled %s", key, i, typeLine)
					case got && r.LeaveWatch.OpponentsOnly:
						// #10216: the probe and the creature are both mine.
						t.Errorf("%s row %d declares an opponents-only leave watch but matches its own controller's %s (exiled %v)", key, i, typeLine, exile)
					case got && creature:
						matched++
					}
				}
			}
			if r.LeaveWatch.YourControlOnly {
				// #10346: an opponent's creature dying, with the probe
				// and the row's permanent both mine.
				g := effectstest.NewCatalogGame(t)
				me, opp := g.Seats[0], g.Seats[1]
				effectstest.PushCatalogPermanent(g, me.ID, "Leave Probe", "Enchantment", leaveProbe8617, false)
				id := effectstest.B12Creature(g, opp.ID, "Probe", "Creature — Bear", 2, 2)
				saw, got = false, false
				g.WithWriteLock(func() {
					if err := g.DestroyPermanentForEffect(id); err != nil {
						t.Fatal(err)
					}
				})
				effectstest.PassPriorityAroundTable(t, g)
				switch {
				case !saw:
					t.Errorf("%s row %d: the probe never saw the opponent's creature die", key, i)
				case got:
					t.Errorf("%s row %d declares a your-creatures-only leave watch but matches an opponent's creature", key, i)
				}
			}
		}
	}
	t.Logf("%d rows declare a creature leave watch, %d matched a creature leaving", seen, matched)
	// #10017: the registry's "a creature dies" rows and the card files'.
	if seen < 70 {
		t.Fatalf("%d creature leave watches in the catalog, want the registry's and the card files'", seen)
	}
	if matched == 0 {
		t.Fatal("no leave-watch row matched a creature with a coin counter dying: the probe's events are wrong")
	}
}

// t8617EndStep is Demonic Covenant beside one more permanent of mine, two
// library cards on top, at my end step with its triggers' targets chosen.
func t8617EndStep(t *testing.T, beside [3]string, top ...string) (g *game.Game, me *game.Player, covenant, bear uuid.UUID, ch *game.PendingChoice) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	covenant = effectstest.PushCatalogPermanent(g, me.ID, "Demonic Covenant", "Kindred Enchantment — Demon", effectstest.OracleByName("Demonic Covenant"), false)
	effectstest.PushCatalogPermanent(g, me.ID, beside[0], beside[1], beside[2], false)
	bear = effectstest.B12Creature(g, me.ID, "Coin Bear", "Creature — Bear", 2, 2)
	// Three creature cards in my graveyard, for a condition that counts them.
	for i := 0; i < 3; i++ {
		effectstest.B17GraveyardCard(me, "Dead Bear", "Creature — Bear", "{1}{G}")
	}
	for i := len(top) - 1; i >= 0; i-- {
		effectstest.B02TopOfLibrary(me, "Stacked", top[i])
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	for i := 0; i < 16; i++ {
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			return g, me, covenant, bear, ch
		}
		if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
			if err := g.ResolvePickTarget(p.ID, p.Chooser, game.TargetRef{Kind: game.TargetCard, ID: bear}); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if len(g.PendingTriggers) == 0 && len(g.StackMeta) > 0 {
			break
		}
		_ = g.PassPriority()
	}
	return g, me, covenant, bear, effectstest.TriggerOrderPrompt(g)
}

func athreos8617() [3]string {
	return [3]string{"Athreos, Shroud-Veiled", "Legendary Enchantment Creature — God", effectstest.OracleByName("Athreos, Shroud-Veiled")}
}

// The 9090301 shape: no prompt, whether or not the Covenant goes. Failed
// on develop.
func TestDemonicCovenantBesideAthreosDoesNotAsk(t *testing.T) {
	for _, c := range []struct {
		name  string
		top   []string
		stays bool
	}{
		{"mixed types", []string{"Creature — Bear", "Land"}, true},
		{"two lands", []string{"Land", "Land"}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, me, covenant, bear, ch := t8617EndStep(t, athreos8617(), c.top...)
			if ch != nil {
				t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
			}
			grave := me.Graveyard.Size()
			effectstest.SettleWithoutPrompts(t, g)
			if got := effects.OnBattlefield(g, covenant); got != c.stays {
				t.Errorf("the Covenant on the battlefield = %v, want %v", got, c.stays)
			}
			want := grave + 2
			if !c.stays {
				want++
			}
			if got := me.Graveyard.Size(); got != want {
				t.Errorf("graveyard %d → %d, want %d", grave, got, want)
			}
			b, ok := effectstest.BattlefieldCard(g, bear)
			if !ok || b.Counters[effects.StdB31CoinCounter] != 1 {
				t.Errorf("the target has counters %v, want one coin", b.Counters)
			}
			if got := effectstest.CountOnBattlefield(g, "Demon", me.ID); got != 1 {
				t.Errorf("%d Demons, want 1", got)
			}
		})
	}
}

// If the Covenant is a creature Athreos sees it go, so the prompt stays.
func TestAnAnimatedDemonicCovenantBesideAthreosStillAsks(t *testing.T) {
	const animate = "test-8617-animate-enchantments"
	effectstest.RegisterForTest(t, effects.Spec{OracleID: animate, Name: "Animate Probe", Static: []game.StaticAbility{{
		Layer:     game.Layer4Type,
		AppliesTo: func(c *game.Card, _ *game.Game, _ *game.Card) bool { return c.Name == "Demonic Covenant" },
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Types = append(c.Types, "Creature")
		},
	}, {
		Layer: game.Layer7PT, SubLayer: game.SubLayer7B_Set,
		AppliesTo: func(c *game.Card, _ *game.Game, _ *game.Card) bool { return c.Name == "Demonic Covenant" },
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Power, c.Toughness = 5, 5
		},
	}}, Triggered: []game.TriggeredAbility{
		effects.AtYourEndStep("Animate Probe — gain 1 life", effects.Do(effects.GainLife{Amount: 1})),
	}})
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	// Athreos under an opponent, so only the Covenant and the probe trigger.
	a := athreos8617()
	effectstest.PushCatalogPermanent(g, g.Seats[1].ID, a[0], a[1], a[2], false)
	effectstest.PushCatalogPermanent(g, me.ID, "Demonic Covenant", "Kindred Enchantment — Demon", effectstest.OracleByName("Demonic Covenant"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Animate Probe", "Enchantment", animate, false)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("an animated Demonic Covenant did not ask")
	}
	if want := "Athreos watches permanents leaving the battlefield."; ch.TriggerOrderWhy != want {
		t.Errorf("why %q, want %q", ch.TriggerOrderWhy, want)
	}
}

// An item that reads the library or the graveyard the mill touches still
// asks.
func TestDemonicCovenantBesideALibraryOrGraveyardReaderStillAsks(t *testing.T) {
	effectstest.RegisterForTest(t, effects.Spec{OracleID: endStepDraw8617, Name: "End Step Draw Probe", Triggered: []game.TriggeredAbility{
		effects.AtYourEndStep("End Step Draw Probe — draw a card", effects.Do(effects.DrawCards{N: 1})),
	}})
	effectstest.RegisterForTest(t, effects.Spec{OracleID: endStepGraveyard8617, Name: "End Step Graveyard Probe", Triggered: []game.TriggeredAbility{
		effects.AtYourEndStep("End Step Graveyard Probe — gain 1 life", effects.Do(
			effects.If{Cond: effects.CondThreeCreatureCardsInYourGraveyard{}, Then: []effects.Applier{effects.GainLife{Amount: 1}}})),
	}})
	for _, c := range []struct {
		card [3]string
		why  string
	}{
		{[3]string{"End Step Draw Probe", "Enchantment", endStepDraw8617}, "These triggers both work on the same library or graveyard."},
		{[3]string{"End Step Graveyard Probe", "Enchantment", endStepGraveyard8617},
			"End Step Graveyard Probe's trigger checks its \"if\" again as it resolves, and another of these triggers can change the answer."},
	} {
		_, _, _, _, ch := t8617EndStep(t, c.card, "Creature — Bear", "Land")
		if ch == nil {
			t.Errorf("Demonic Covenant beside %s did not ask", c.card[0])
		} else if ch.TriggerOrderWhy != c.why {
			t.Errorf("beside %s: why %q, want %q", c.card[0], ch.TriggerOrderWhy, c.why)
		}
	}
}

// Spirit-Sister's Call returns a card from the graveyard the mill fills:
// a real choice, so the prompt stays.
func TestDemonicCovenantBesideSpiritSistersCallStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	for _, c := range [][2]string{{"Demonic Covenant", "Kindred Enchantment — Demon"}, {"Spirit-Sister's Call", "Enchantment"}} {
		effectstest.PushCatalogPermanent(g, me.ID, c[0], c[1], effectstest.OracleByName(c[0]), false)
	}
	dead := effectstest.B17GraveyardCard(me, "Dead Bear", "Creature — Bear", "{1}{G}")
	effectstest.AdvanceTo(t, g, game.StepEnd)
	for i := 0; i < 8 && effectstest.TriggerOrderPrompt(g) == nil; i++ {
		if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
			if err := g.ResolvePickTarget(p.ID, p.Chooser, game.TargetRef{Kind: game.TargetCard, ID: dead}); err != nil {
				t.Fatal(err)
			}
			continue
		}
		_ = g.PassPriority()
	}
	if effectstest.TriggerOrderPrompt(g) == nil {
		t.Fatal("Demonic Covenant beside Spirit-Sister's Call did not ask")
	}
}
