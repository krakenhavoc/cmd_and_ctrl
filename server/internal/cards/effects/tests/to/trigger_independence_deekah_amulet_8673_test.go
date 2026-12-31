package teststo

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_deekah_amulet_8673_test.go — #8673 (trig96, seeds
// 9600001, 9600103 and 9600005): Deekah, Fractal Theorist's magecraft
// ("create a 0/0 Fractal. Put X +1/+1 counters on it, where X is that
// spell's mana value") and Primal Amulet's charge counter ("Then if there
// are four or more, you may remove those counters and transform it") were
// closures, so every cast batch with one of them asked "The game can't yet
// compare X's trigger with the others". Both now declare a footprint.

// t8673Table puts the named catalog permanents under the active seat, every
// seat on "when it matters", in its main phase.
func t8673Table(t *testing.T, cards ...[2]string) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.ToMain(t, g)
	for _, c := range cards {
		pushUpkeepCard(t, g, me, c[0], c[1])
	}
	return g, me
}

// t8673Cast casts a sorcery of the given cost from a pool of that many blue.
func t8673Cast(t *testing.T, g *game.Game, me *game.Player, cost string, n int) {
	t.Helper()
	if err := effectstest.SocB19CastWithPool(g, me, game.Card{Name: "Spell", TypeLine: "Sorcery", ManaCost: cost}, "U", n, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", cost, err)
	}
}

// t8673FirstPrompt passes priority until the cast's batch is on the stack
// and returns its order prompt, or nil when it went on with none.
func t8673FirstPrompt(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	for i := 0; i < 16; i++ {
		if c := effectstest.TriggerOrderPrompt(g); c != nil {
			return c
		}
		if len(g.PendingChoices) > 0 || len(g.PendingTriggers) == 0 && len(g.StackMeta) > 1 {
			return nil
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatalf("pass: %v", err)
		}
	}
	return nil
}

// t8673NotUndescribed fails a prompt that asks because a row is still
// undescribed rather than for the reason the test sets up.
func t8673NotUndescribed(t *testing.T, c *game.PendingChoice) {
	t.Helper()
	t.Logf("asked: %q", c.TriggerOrderWhy)
	if strings.Contains(c.TriggerOrderWhy, "Deekah") && strings.Contains(c.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked because Deekah is undescribed: %q", c.TriggerOrderWhy)
	}
}

var (
	t8673Deekah     = [2]string{"Deekah, Fractal Theorist", "Legendary Creature — Human Wizard"}
	t8673Archmage   = [2]string{"Archmage of Runes", "Creature — Giant Wizard"}
	t8673Guttersnip = [2]string{"Guttersnipe", "Creature — Goblin Shaman"}
	t8673Swiftspear = [2]string{"Monastery Swiftspear", "Creature — Human Monk"}
	// Soul's Attendant: Soul Warden's "you may" twin. Soul Warden's fixed
	// gain for the Fractal is read as an item of the batch and commutes
	// with the rest (#9791), so it no longer keeps a prompt.
	t8673SoulWarden = [2]string{"Soul's Attendant", "Creature — Human Cleric"}
	t8673Amulet     = [2]string{"Primal Amulet", "Artifact"}
	t8673Veyran     = [2]string{"Veyran, Voice of Duality", "Legendary Creature — Efreet Wizard"}
)

// fractals lists my Fractal tokens' +1/+1 counters.
func t8673Fractals(g *game.Game, me uuid.UUID) []int {
	var out []int
	for _, c := range effectstest.SocB19Named(g, me, "Fractal") {
		out = append(out, c.Counters[game.CounterPlusOne])
	}
	return out
}

// Deekah beside Archmage of Runes' draw, Guttersnipe's ping and prowess: the
// Fractal joins the board and its counters go only on it, which none of the
// others reads. With Veyran (the audit's seed 9600103 batch) each magecraft
// triggers twice, and Veyran's own pump reads only Veyran.
func TestDeekahBesideADrawAPingAndProwessDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	g, me := t8673Table(t, t8673Deekah, t8673Archmage, t8673Guttersnip, t8673Swiftspear)
	t8673Cast(t, g, me, "{2}{U}", 3)
	if c := t8673FirstPrompt(t, g); c != nil {
		t.Fatalf("the batch asked: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := t8673Fractals(g, me.ID); len(got) != 1 || got[0] != 3 {
		t.Errorf("Fractals with counters %v, want one with 3", got)
	}
}

func TestDeekahBesideVeyranDoesNotAsk(t *testing.T) {
	g, me := t8673Table(t, t8673Deekah, t8673Veyran, t8673Swiftspear)
	t8673Cast(t, g, me, "{1}{U}", 2)
	if c := t8673FirstPrompt(t, g); c != nil {
		t.Fatalf("the batch asked: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := t8673Fractals(g, me.ID); len(got) != 2 || got[0] != 2 || got[1] != 2 {
		t.Errorf("Fractals with counters %v, want two with 2", got)
	}
}

// Soul Warden watches creatures entering: the Fractal's entry triggers it
// between the items, so the order shows.
func TestDeekahStillAsksBesideAnEntryWatcher(t *testing.T) {
	g, me := t8673Table(t, t8673Deekah, t8673Guttersnip, t8673SoulWarden)
	t8673Cast(t, g, me, "{2}{U}", 3)
	c := t8673FirstPrompt(t, g)
	if c == nil {
		t.Fatal("no prompt beside Soul's Attendant, want one")
	}
	t8673NotUndescribed(t, c)
}

// A spell of mana value 0 makes a 0/0 Fractal that dies after the item
// resolves (CR 704.5f): a death no step declares, so the batch asks.
func TestDeekahStillAsksWhenTheFractalWouldDie(t *testing.T) {
	g, me := t8673Table(t, t8673Deekah, t8673Guttersnip)
	t8673Cast(t, g, me, "{0}", 0)
	if c := t8673FirstPrompt(t, g); c == nil {
		t.Fatal("no prompt for a 0/0 Fractal, want one")
	}
}

// t8673SetCounters puts n charge counters on every Primal Amulet.
func t8673SetCounters(g *game.Game, n int) {
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].Name == "Primal Amulet" {
			g.Battlefield.Cards[i].Counters = map[string]int{game.CounterCharge: n}
		}
	}
}

// Two Amulets with no counters beside prowess: neither can reach four this
// batch, so each only puts a charge counter on itself.
func TestTwoPrimalAmuletsBesideProwessDoNotAsk(t *testing.T) {
	g, me := t8673Table(t, t8673Amulet, t8673Amulet, t8673Swiftspear)
	t8673Cast(t, g, me, "{1}{U}", 3)
	if c := t8673FirstPrompt(t, g); c != nil {
		t.Fatalf("the batch asked: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Primal Amulet" && c.Counters[game.CounterCharge] != 1 {
			t.Errorf("an Amulet has %d charge counters, want 1", c.Counters[game.CounterCharge])
		}
	}
}

// An Amulet with three counters reaches four as its trigger resolves, and
// may transform into a land: that item still asks.
func TestPrimalAmuletStillAsksWhenItCanTransform(t *testing.T) {
	g, me := t8673Table(t, t8673Amulet, t8673Amulet, t8673Swiftspear)
	t8673SetCounters(g, 3)
	t8673Cast(t, g, me, "{1}{U}", 3)
	c := t8673FirstPrompt(t, g)
	if c == nil {
		t.Fatal("no prompt with an Amulet at three counters, want one")
	}
	t8673NotUndescribed(t, c)
}

// One Amulet at two counters beside prowess: its trigger brings it to
// three, below four, so it still doesn't ask.
func TestPrimalAmuletAtTwoCountersBesideProwessDoesNotAsk(t *testing.T) {
	g, me := t8673Table(t, t8673Amulet, t8673Swiftspear)
	t8673SetCounters(g, 2)
	t8673Cast(t, g, me, "{1}{U}", 3)
	if c := t8673FirstPrompt(t, g); c != nil {
		t.Fatalf("the batch asked at two counters: %q", c.TriggerOrderWhy)
	}
}
