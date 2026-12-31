package teststo

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_necromancy_10216_test.go — #10216's Necromancy row
// (trig176 audit, 176406 T9): "when this enchantment leaves the
// battlefield, that creature's controller sacrifices it" was a delayed
// body with no footprint, so beside Pitiless Plunderer's Treasure it asked
// "The game can't yet compare". It now declares the sacrifice of the one
// creature it returned, read while that creature is still its
// controller's. Beside Overseer of the Damned's Zombie for an opponent's
// creature (176206 T12), which can't see my own creature die
// (LeaveWatch.OpponentsOnly), the batch opens no prompt. With the creature
// under another player it still asks, and beside Pitiless Plunderer, which
// does see it die, it asks for that.

// t10216Necromancy reanimates the opponent's Gravecrawler with Necromancy
// under me, puts the watcher on my side and a Bear on the dying side
// (mine, or with opponentsBear the opponent's), and destroys Necromancy and
// the Bear at once. stolen gives the Gravecrawler to the opponent first. It
// returns the game, the Gravecrawler and the first order prompt.
func t10216Necromancy(t *testing.T, watcher [2]string, opponentsBear, stolen bool, more ...[2]string) (*game.Game, uuid.UUID, *game.PendingChoice) {
	return t10216NecromancyMode(t, game.TriggerOrderWhenItMatters, watcher, opponentsBear, stolen, more...)
}

func t10216NecromancyMode(t *testing.T, mode game.TriggerOrderMode, watcher [2]string, opponentsBear, stolen bool, more ...[2]string) (*game.Game, uuid.UUID, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = mode
	}
	zombie := effectstest.AdGraveyardCreature(opp, "Gravecrawler")
	effectstest.NmAdvanceTo(t, g, game.StepPrecombatMain)
	n := t10216CastNecromancy(t, g, zombie)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.AdZone(g, zombie) != game.ZoneBattlefield {
		t.Fatalf("Necromancy didn't return the Gravecrawler: it is in %v", effectstest.AdZone(g, zombie))
	}
	for _, w := range append([][2]string{watcher}, more...) {
		effectstest.PushCatalogPermanent(g, me.ID, w[0], w[1], effectstest.OracleByName(w[0]), false)
	}
	side := me.ID
	if opponentsBear {
		side = opp.ID
	}
	bear := effectstest.B12Creature(g, side, "Bear", "Creature — Bear", 2, 2)
	if stolen {
		effectstest.StealForTest(t, g, zombie, opp.ID)
	}
	g.WithWriteLock(func() {
		if got := g.DestroyPermanentsForEffect([]uuid.UUID{n, bear}); got != 2 {
			t.Fatalf("destroyed %d, want Necromancy and the Bear", got)
		}
	})
	return g, zombie, effectstest.SettleUntilOrderPrompt(t, g)
}

var (
	t10216Overseer  = [2]string{"Overseer of the Damned", "Creature — Demon"}
	t10216Plunderer = [2]string{"Pitiless Plunderer", "Creature — Human Pirate"}
)

func t10216Count(g *game.Game, controller uuid.UUID, name string) (n int) {
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == controller && c.Name == name {
				n++
			}
		}
	})
	return n
}

func TestNecromancysSacrificeBesideOverseerOfTheDamnedDoesNotAsk(t *testing.T) {
	g, zombie, ch := t10216Necromancy(t, t10216Overseer, true, false)
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	if who, ok := effectstest.AdSacrificedBy(g, zombie); !ok || who != me.ID {
		t.Errorf("the Gravecrawler was sacrificed by %v (ok=%v), want me", who, ok)
	}
	if !opp.Graveyard.Contains(zombie) {
		t.Errorf("the Gravecrawler is in %v, want its owner's graveyard", effectstest.AdZone(g, zombie))
	}
	// One for the opponent's Bear; my own Gravecrawler makes none.
	if n := t10216Count(g, me.ID, "Zombie"); n != 1 {
		t.Errorf("%d Zombies, want 1", n)
	}
}

// Pitiless Plunderer sees my Gravecrawler die, so the sacrifice makes it
// trigger again partway through the batch: that is the reason it asks.
func TestNecromancysSacrificeBesidePitilessPlundererAsksForThePlunderer(t *testing.T) {
	_, _, ch := t10216Necromancy(t, t10216Plunderer, false, false)
	if ch == nil {
		t.Fatal("no prompt, but Pitiless Plunderer sees the Gravecrawler die")
	}
	if !strings.Contains(ch.TriggerOrderWhy, "Pitiless Plunderer") || strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked %q, want Pitiless Plunderer's reason", ch.TriggerOrderWhy)
	}
}

// Overseer of the Damned does see a creature an opponent controls die.
func TestNecromancysSacrificeOfAnOpponentsCreatureBesideOverseerStillAsks(t *testing.T) {
	_, _, ch := t10216Necromancy(t, t10216Overseer, true, true)
	if ch == nil {
		t.Fatal("no prompt, but the creature is another player's, whose sacrifice the footprint doesn't describe")
	}
}

// t10216End answers an order prompt as offered or reversed until the stack
// is empty, and returns how many it answered and the end as a string.
func t10216End(t *testing.T, g *game.Game, reversed bool) (int, string) {
	t.Helper()
	asked := 0
	for i := 0; ; i++ {
		if i > 200 {
			t.Fatal("the stack never settled")
		}
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			if c.Kind != game.PendingChoiceTriggerOrder {
				t.Fatalf("an unexpected %s prompt", c.Kind)
			}
			asked++
			order := slices.Clone(c.TriggerOrderIDs)
			if reversed {
				slices.Reverse(order)
			}
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, order); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			break
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	var out []string
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			out = append(out, fmt.Sprintf("%s under %v tapped=%v", c.Name, c.Controller == g.Seats[0].ID, c.Tapped))
		}
		for _, p := range g.Seats {
			out = append(out, fmt.Sprintf("graveyard %d life %d", len(p.Graveyard.Cards), p.Life))
		}
	})
	sort.Strings(out)
	return asked, strings.Join(out, "\n")
}

// Asked every time, both orders of the Overseer batch end the same game.
func TestNecromancysSacrificeBesideOverseerEndsTheSameEitherWay(t *testing.T) {
	parallelUnlessRace(t)
	var ends []string
	for _, reversed := range []bool{false, true} {
		g, _, _ := t10216NecromancyMode(t, game.TriggerOrderAlways, t10216Overseer, true, false)
		asked, end := t10216End(t, g, reversed)
		if asked == 0 {
			t.Fatal("asked every time, and still no order prompt: the batch is not what this test means")
		}
		ends = append(ends, end)
	}
	if ends[0] != ends[1] {
		t.Errorf("the orders differ:\n%s\n--- reversed\n%s", ends[0], ends[1])
	}
}

// Plague Belcher sees the Gravecrawler, a Zombie of mine, die: beside the
// Overseer batch it asks for that (#10049's subtype filter reads the
// leaver's types, and this one has the type).
func TestNecromancysZombieBesidePlagueBelcherStillAsks(t *testing.T) {
	_, _, ch := t10216Necromancy(t, t10216Overseer, true, false, [2]string{"Plague Belcher", "Creature — Zombie Beast"})
	if ch == nil {
		t.Fatal("no prompt, but Plague Belcher sees the Gravecrawler, a Zombie, die")
	}
	if !strings.Contains(ch.TriggerOrderWhy, "Plague Belcher") {
		t.Errorf("asked %q, want Plague Belcher's reason", ch.TriggerOrderWhy)
	}
}

// t10216CastNecromancy casts Necromancy from the active seat's hand at
// sorcery speed, resolves it, and aims its enters trigger at target,
// leaving the trigger on the stack.
func t10216CastNecromancy(t *testing.T, g *game.Game, target uuid.UUID) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{
		InstanceID: id, Name: "Necromancy", TypeLine: "Enchantment", OracleID: effectstest.OracleByName("Necromancy"),
		ManaCost: "{2}{B}", Colors: []string{"B"}, Owner: me.ID, Controller: me.ID,
	})
	effectstest.FillPoolColored(me, "B", 3)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell Necromancy: %v", err)
	}
	effectstest.AdResolveSpell(t, g, id)
	effectstest.PickTriggerTarget(t, g, me.ID, target)
	return id
}
