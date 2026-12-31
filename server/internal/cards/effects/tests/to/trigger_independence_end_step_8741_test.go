package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_end_step_8741_test.go — #8741 (the trig105 audit):
// six end-step rows that were closures, or a manifest with no footprint,
// now declare what they do, so a pair of them that can't affect each
// other goes on with no prompt.

func TestThe8741RowsDeclareAFootprint(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range []struct {
		name string
		row  int
		want []game.FootprintKind
	}{
		{"Wilderness Reclamation", 0, []game.FootprintKind{game.FootprintUntapLandsYouControl}},
		{"Xolatoyac, the Smiling Flood", 1, []game.FootprintKind{game.FootprintUntapCounteredYouControl}},
		{"Gadrak, the Crown-Scourge", 0, []game.FootprintKind{game.FootprintCreateToken}},
		{"Spawnbed Protector", 0, []game.FootprintKind{game.FootprintReturnToHandTargets, game.FootprintCreateToken}},
		{"Spawnbed Protector", 1, []game.FootprintKind{game.FootprintCreateToken}},
		{"Primordial Mist", 0, []game.FootprintKind{game.FootprintManifest}},
		{"Betor, Ancestor's Voice", 0, []game.FootprintKind{game.FootprintCounterOnTargets, game.FootprintReturnFromGraveyard}},
	} {
		rows := game.CatalogTriggers(effectstest.OracleByName(c.name))
		if len(rows) <= c.row || len(rows[c.row].Footprint) != len(c.want) {
			t.Errorf("%s: %d rows, want row %d to declare %v", c.name, len(rows), c.row, c.want)
			continue
		}
		for i, k := range c.want {
			if got := rows[c.row].Footprint[i].Kind; got != k {
				t.Errorf("%s, row %d: step %d is %q, want %q", c.name, c.row, i, got, k)
			}
		}
	}
}

// end8741 is my end step with the named permanents under me, a tapped
// Forest with a flood counter, a tapped Bear, an Eldrazi and an Elf in my
// graveyard, 3 life gained and 2 lost, and two nontoken creatures dead
// this turn. It settles the stack, taking each target prompt's first
// candidate and every "you may", and returns the first order prompt.
type end8741 struct {
	g            *game.Game
	me           *game.Player
	forest, bear uuid.UUID
	asked        *game.PendingChoice
}

func newEnd8741(t *testing.T, names ...string) end8741 {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	f := end8741{g: g, me: g.Seats[0]}
	effectstest.ToMain(t, g)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	f.forest = effectstest.PushLand(g, f.me.ID, "Forest")
	f.bear = effectstest.PushVanillaCreature(g, f.me.ID, "Bear", 2, 2)
	effectstest.PushGraveyardPermanent(f.me, "Drone", "Creature — Eldrazi Drone", "{1}")
	effectstest.PushGraveyardPermanent(f.me, "Elf", "Creature — Elf", "{2}")
	for _, n := range names {
		pushUpkeepCard(t, g, f.me, n, "Enchantment")
	}
	g.WithWriteLock(func() {
		for _, err := range []error{
			g.AddCounterForEffect(f.forest, "flood", 1), g.TapTargetForEffect(f.forest), g.TapTargetForEffect(f.bear),
			g.ChangePlayerLifeForEffect(f.bear, f.me.ID, 3), g.ChangePlayerLifeForEffect(f.bear, f.me.ID, -2),
		} {
			if err != nil {
				t.Fatal(err)
			}
		}
		g.TurnTally.NontokenCreaturesDied = 2
	})
	effectstest.AdvanceToEndStep(t, g)
	for i := 0; i < 64; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoicePickTarget:
				var refs []game.TargetRef
				if len(c.PickTargetCards) > 0 {
					refs = effectstest.CardRefs(c.PickTargetCards[0])
				}
				err = g.ResolvePickTargets(c.ID, c.Chooser, refs)
			case game.PendingChoiceTriggerPrompt:
				err = g.ResolveTriggerPrompt(c.ID, c.Chooser, true)
			case game.PendingChoiceProliferate:
				err = g.ResolveProliferate(c.ID, c.Chooser, nil)
			case game.PendingChoiceTriggerOrder:
				if f.asked == nil {
					cp := *c
					f.asked = &cp
				}
				err = g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs)
			default:
				t.Fatalf("a %q prompt this test does not answer", c.Kind)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", c.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) && len(g.PendingTriggers) == 0 {
			return f
		}
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("the stack did not settle")
	return f
}

// count is how many permanents of mine have the name, or are face down
// for "face down".
func (f end8741) count(name string) int {
	n := 0
	for _, c := range f.g.Battlefield.Cards {
		if c.Controller == f.me.ID && (c.Name == name && !c.FaceDown || name == "face down" && c.FaceDown) {
			n++
		}
	}
	return n
}

func TestThe8741RowsDoNotAskBesideEachOther(t *testing.T) {
	parallelUnlessRace(t)
	// What each card has done once the end step has settled.
	did := map[string]func(t *testing.T, f end8741){
		"Wilderness Reclamation": func(t *testing.T, f end8741) {
			if t8578Tapped(f.g, f.forest) {
				t.Error("the Forest is still tapped")
			}
		},
		"Xolatoyac, the Smiling Flood": func(t *testing.T, f end8741) {
			if t8578Tapped(f.g, f.forest) {
				t.Error("the Forest with a counter is still tapped")
			}
		},
		"Gadrak, the Crown-Scourge": func(t *testing.T, f end8741) {
			if n := f.count("Treasure"); n != 2 {
				t.Errorf("%d Treasures, want 2", n)
			}
		},
		"Spawnbed Protector": func(t *testing.T, f end8741) {
			if n := f.count("Eldrazi Scion"); n != 2 {
				t.Errorf("%d Scions, want 2", n)
			}
			for _, c := range f.me.Graveyard.Cards {
				if c.Name == "Drone" {
					t.Error("the Drone is still in the graveyard")
				}
			}
		},
		"Primordial Mist": func(t *testing.T, f end8741) {
			if n := f.count("face down"); n != 1 {
				t.Errorf("%d face-down permanents, want 1", n)
			}
		},
		"Betor, Ancestor's Voice": func(t *testing.T, f end8741) {
			total := 0
			for _, c := range f.g.Battlefield.Cards {
				total += c.Counters[game.CounterPlusOne]
			}
			if total != 3 {
				t.Errorf("%d +1/+1 counters, want 3 for the life gained", total)
			}
			if f.count("Drone")+f.count("Elf") != 1 {
				t.Error("no creature card came back")
			}
		},
	}
	for _, pair := range [][2]string{
		{"Wilderness Reclamation", "Gadrak, the Crown-Scourge"},
		{"Wilderness Reclamation", "Xolatoyac, the Smiling Flood"},
		{"Wilderness Reclamation", "Primordial Mist"},
		{"Xolatoyac, the Smiling Flood", "Gadrak, the Crown-Scourge"},
		{"Xolatoyac, the Smiling Flood", "Spawnbed Protector"},
		{"Gadrak, the Crown-Scourge", "Spawnbed Protector"},
		{"Gadrak, the Crown-Scourge", "Primordial Mist"},
		{"Wilderness Reclamation", "Betor, Ancestor's Voice"},
	} {
		t.Run(pair[0]+" and "+pair[1], func(t *testing.T) {
			f := newEnd8741(t, pair[0], pair[1])
			if f.asked != nil {
				t.Fatalf("asked: %q", f.asked.TriggerOrderWhy)
			}
			did[pair[0]](t, f)
			did[pair[1]](t, f)
		})
	}
}

// What still asks: the two that want the one graveyard card, and a
// proliferate beside the untap of whatever has a counter.
func TestThe8741RowsStillAskWhenTheOrderCanMatter(t *testing.T) {
	for _, pair := range [][2]string{
		{"Betor, Ancestor's Voice", "Spawnbed Protector"},
		{"Xolatoyac, the Smiling Flood", "Atraxa, Praetors' Voice"},
	} {
		t.Run(pair[0]+" and "+pair[1], func(t *testing.T) {
			if f := newEnd8741(t, pair[0], pair[1]); f.asked == nil {
				t.Error("the batch did not ask")
			}
		})
	}
}
