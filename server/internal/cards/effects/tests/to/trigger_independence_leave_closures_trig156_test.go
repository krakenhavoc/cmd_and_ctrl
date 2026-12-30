package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_leave_closures_trig156_test.go — #10050 (trig156):
// "dies" rows written as closures declared no LeaveWatch, so a batch that
// takes only a land off the battlefield asked for an order beside them
// (trig154's audit, #10049: Blood Artist at seed 154003 T6 and Morbid
// Opportunist at 154001 T6, beside Simic Growth Chamber returning a land).

const undeclaredLeaveProbeTrig156 = "test-trig156-undeclared-leave-probe"

// tTrig156Covenant is #8617's end step (Demonic Covenant beside Athreos,
// Shroud-Veiled, two lands on top, so the Covenant sacrifices itself)
// with the named permanents on my battlefield too. Its reason is "" when
// the batch ordered itself.
func tTrig156Covenant(t *testing.T, beside ...string) (why string, g *game.Game, me *game.Player) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Demonic Covenant", "Kindred Enchantment — Demon", effectstest.OracleByName("Demonic Covenant"), false)
	a := athreos8617()
	effectstest.PushCatalogPermanent(g, me.ID, a[0], a[1], a[2], false)
	for _, name := range beside {
		oracle := effectstest.OracleByName(name)
		if name == "Undeclared Leave Probe" {
			oracle = undeclaredLeaveProbeTrig156
		}
		if oracle == "" {
			t.Fatalf("no catalog row for %s", name)
		}
		effectstest.PushCatalogPermanent(g, me.ID, name, "Creature — Vampire", oracle, false)
	}
	bear := effectstest.B12Creature(g, me.ID, "Coin Bear", "Creature — Bear", 2, 2)
	for i := 0; i < 3; i++ {
		effectstest.B17GraveyardCard(me, "Dead Bear", "Creature — Bear", "{1}{G}")
	}
	effectstest.B02TopOfLibrary(me, "Stacked", "Land")
	effectstest.B02TopOfLibrary(me, "Stacked", "Land")
	effectstest.AdvanceTo(t, g, game.StepEnd)
	for i := 0; i < 16; i++ {
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			return ch.TriggerOrderWhy, g, me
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
	return "", g, me
}

func TestCreatureDiesClosuresBesideANoncreatureLeavingDoNotAsk(t *testing.T) {
	for _, name := range []string{"Blood Artist", "Morbid Opportunist", "Pitiless Plunderer", "Midnight Reaper", "Zulaport Cutthroat", "Falkenrath Noble", "Bastion of Remembrance", "Grave Pact", "Butcher of Malakir", "Vindictive Vampire", "Lazotep Sliver", "Cemetery Puca", "Myr Retriever"} {
		t.Run(name, func(t *testing.T) {
			why, g, me := tTrig156Covenant(t, name)
			if why != "" {
				t.Fatalf("asked for an order: %q", why)
			}
			grave := me.Graveyard.Size()
			effectstest.SettleWithoutPrompts(t, g)
			// The Covenant mills two lands and goes; no creature died.
			if got := me.Graveyard.Size(); got != grave+3 {
				t.Errorf("graveyard %d → %d, want the two milled lands and the Covenant", grave, got)
			}
			if got := effectstest.CountOnBattlefield(g, "Demon", me.ID); got != 1 {
				t.Errorf("%d Demons, want 1", got)
			}
		})
	}
}

// A closure that declares nothing still asks: the check, not the probe,
// sets the declared rows aside.
func TestAnUndeclaredLeaveClosureBesideANoncreatureLeavingStillAsks(t *testing.T) {
	effectstest.RegisterForTest(t, effects.Spec{OracleID: undeclaredLeaveProbeTrig156, Name: "Undeclared Leave Probe", Triggered: []game.TriggeredAbility{
		effects.On(game.EventLTB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
			_, ok := effects.DiedCreature(ev, g)
			return ok
		}, "Undeclared Leave Probe — gain 1 life", effects.Do(effects.GainLife{Amount: 1})),
	}})
	if why, _, _ := tTrig156Covenant(t, "Undeclared Leave Probe"); why == "" {
		t.Fatal("an undeclared leave closure beside the land return did not ask")
	}
}

// leaveWatchFloorTrig156 is how many catalog rows declared
// LeaveWatch.Creature after #10050 (414 with trig179's Timothar and
// Lifeline). It may only rise.
const leaveWatchFloorTrig156 = 414

const tribalTrig156 = "Zombie Mutant Elf Goblin Human Vampire Rat Soldier Berserker God Angel Spirit Orc Army Dwarf Merfolk Wizard Knight Dragon Demon Saproling Sliver Horror Ninja Villain Hero Cleric Warrior Rogue Phyrexian"

// Every row that declares LeaveWatch.Creature matches none of the
// noncreature permanents TestLeaveWatchRowsMatchOnlyTheirFilter doesn't
// try: a land, a planeswalker, a battle, a Vehicle, an Equipment, a
// Treasure token, and a Kindred or Legendary noncreature with every
// creature type a "dies" row names (a Kindred Elf is an Elf, CR 308.3,
// but it doesn't die, CR 700.4). Mine and an opponent's, destroyed and
// exiled.
func TestLeaveWatchRowsMatchNoOtherNoncreature(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	others := []string{"Land", "Land — Forest", "Legendary Planeswalker — Jace", "Battle — Siege", "Artifact — Vehicle", "Artifact — Equipment",
		"Token Artifact — Treasure", "Kindred Enchantment — " + tribalTrig156, "Kindred Artifact — " + tribalTrig156, "Legendary Enchantment — " + tribalTrig156}
	var cur game.TriggeredAbility
	got := false
	effectstest.RegisterForTest(t, effects.Spec{OracleID: leaveProbe8617, Name: "Leave Probe", Triggered: []game.TriggeredAbility{
		effects.On(game.EventLTB, func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
			got = got || cur.AppliesTo(ev, source, ch, g)
			return false
		}, "Leave Probe", effects.Do(effects.GainLife{Amount: 1})),
	}})
	seen := 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if !r.LeaveWatch.Creature || r.AppliesTo == nil {
				continue
			}
			seen++
			cur = r
			for j, typeLine := range others {
				for _, opp := range []bool{false, true} {
					exile := (j+seen)%2 == 0
					g := effectstest.NewCatalogGame(t)
					me := g.Seats[0]
					owner := me.ID
					if opp {
						owner = g.Seats[1].ID
					}
					effectstest.PushCatalogPermanent(g, me.ID, "Leave Probe", "Enchantment", leaveProbe8617, false)
					id := effectstest.B12Creature(g, owner, "Probe", typeLine, 0, 0)
					got = false
					g.WithWriteLock(func() {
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
					if got {
						t.Errorf("%s row %d declares a creature-only leave watch but matches a %s (an opponent's %v, exiled %v)", key, i, typeLine, opp, exile)
					}
				}
			}
		}
	}
	if seen < leaveWatchFloorTrig156 {
		t.Errorf("%d rows declare LeaveWatch.Creature, want at least %d: a row lost its declaration", seen, leaveWatchFloorTrig156)
	}
	t.Logf("%d rows declare LeaveWatch.Creature", seen)
}

// "Whenever this creature or another creature dies": the source's own
// half is a death too, so it fires only if the source left the battlefield
// as a creature (CR 700.4). Cordial Vampire made a noncreature (an
// Enchantment) and destroyed doesn't trigger; as a creature it does. The
// shared helpers read it that way since #10050, so those rows can declare
// LeaveWatch.Creature.
func TestSelfOrAnotherCreatureDiesSeesOnlyTheSourceDyingAsACreature(t *testing.T) {
	for _, c := range []struct {
		typeLine string
		want     bool
	}{
		{"Creature — Vampire", true},
		{"Enchantment", false},
	} {
		t.Run(c.typeLine, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			id := effectstest.PushCatalogPermanent(g, me.ID, "Cordial Vampire", c.typeLine, effectstest.OracleByName("Cordial Vampire"), false)
			g.WithWriteLock(func() {
				if err := g.DestroyPermanentForEffect(id); err != nil {
					t.Fatal(err)
				}
			})
			fired := len(g.PendingTriggers) > 0 || len(g.StackMeta) > 0
			if fired != c.want {
				t.Errorf("as %q: triggered %v, want %v", c.typeLine, fired, c.want)
			}
		})
	}
}
