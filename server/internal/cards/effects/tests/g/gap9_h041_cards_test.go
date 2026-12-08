package testsg

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// gap9_h041_cards_test.go — S82 GAP9 batch h041 (owner answer Q24 (a)): The
// Magical City, New, a land commander played from the command zone.

const h041City = "72516e21-c236-40dc-a2b0-0161ce0d0255"

func TestH041MagicalCityIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(h041City)
	if !ok {
		t.Fatal("The Magical City, New is not in the catalog")
	}
	if spec.Name != "The Magical City, New" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 || !spec.LandCommander {
		t.Errorf("name %q, completeness %v, caveats %v, land commander %v", spec.Name, spec.Completeness, spec.Caveats, spec.LandCommander)
	}
}

// Q24 (a) is about every land whose text lets it be your commander: The
// Goblin Sparring Grounds, built before the answer, declares it too.
func TestH041EveryLandCommanderInTheCatalogDeclaresIt(t *testing.T) {
	spec, ok := effects.Lookup("20f917f4-4430-4d91-8b31-8473a8f0baea")
	if !ok || !spec.LandCommander {
		t.Errorf("The Goblin Sparring Grounds: registered %v, land commander %v", ok, spec.LandCommander)
	}
}

func h041Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

// h041CommandCity puts The Magical City, New in `p`'s command zone as their
// commander.
func h041CommandCity(g *game.Game, p *game.Player) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Command.PushTop(game.Card{InstanceID: id, Name: "The Magical City, New", TypeLine: "Legendary Land",
			OracleID: h041City, IsCommander: true, Owner: p.ID, Controller: p.ID})
	})
	return id
}

// h041PlayFromCommand is the bot's own move for the play, if it offers one.
func h041PlayFromCommand(g *game.Game, seat, id uuid.UUID) (legal.Move, bool) {
	for _, m := range legal.EnumerateFor(g, seat) {
		if m.Type == legal.TypeCastSpell && m.Kind == legal.KindLand && m.Source == id {
			return m, true
		}
	}
	return legal.Move{}, false
}

func TestH041MagicalCityIsPlayedFromTheCommandZoneEntersTappedAndComesBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	city := h041CommandCity(g, me)
	m, ok := h041PlayFromCommand(g, me.ID, city)
	if !ok {
		t.Fatal("no move plays The Magical City, New from the command zone")
	}
	if !strings.Contains(m.Label, "from the command zone") || strings.Contains(m.Label, "for {") {
		t.Errorf("the first play's label %q, want a command zone play with no tax", m.Label)
	}
	if err := g.CastSpell(me.ID, city, game.CastSpellParams{FromZone: "command", Strict: true}); err != nil {
		t.Fatalf("play from the command zone: %v", err)
	}
	c := h041Card(g, city)
	if c.InstanceID != city || !effectstest.RvBattlefieldCard(g, city).Tapped {
		t.Fatal("the city did not enter the battlefield tapped")
	}
	if got := g.LandsPlayedThisTurnFor(me.ID); got != 1 {
		t.Errorf("lands played %d, want 1", got)
	}
	// Destroyed, it goes back to the command zone as a commander does
	// (CR 903.9a), and the next play owes {2}.
	if err := g.DestroyPermanentForEffect(city); err != nil {
		t.Fatalf("destroy: %v", err)
	}
	effectstest.AnswerCommanderReturn(t, g, me.ID, true)
	if !me.Command.Contains(city) {
		t.Fatal("the city did not return to the command zone")
	}
	g.GrantAdditionalLandPlayForEffect(me.ID, 1)
	if _, ok := h041PlayFromCommand(g, me.ID, city); ok {
		t.Error("the bot is offered the {2} play with no mana")
	}
	if err := g.CastSpell(me.ID, city, game.CastSpellParams{FromZone: "command", Strict: true}); err == nil {
		t.Fatal("the second play was made without paying {2}")
	}
	effectstest.FloatMana(t, g, me, "{C}{C}")
	m, ok = h041PlayFromCommand(g, me.ID, city)
	if !ok || !strings.Contains(m.Label, "for {2}") {
		t.Fatalf("the bot's second play: offered %v, label %q, want the {2} tax named", ok, m.Label)
	}
	if err := g.CastSpell(me.ID, city, game.CastSpellParams{FromZone: "command", Strict: true}); err != nil {
		t.Fatalf("second play with {2} floating: %v", err)
	}
	if !effectstest.RvBattlefieldCard(g, city).Tapped || me.CommanderCasts[city] != 2 {
		t.Errorf("after the second play: count %d, want 2", me.CommanderCasts[city])
	}
	if got := effectstest.PoolSize(g, me.ID); got != 0 {
		t.Errorf("%d mana left in the pool, want the {2} spent", got)
	}
}

func TestH041MagicalCityManaPutsACounterOnItForALegendarySpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	city := effectstest.PushCatalogPermanent(g, me.ID, "The Magical City, New", "Legendary Land", h041City, false)
	effectstest.AdvanceToMain(t, g)
	for _, tc := range []struct {
		name, typeLine string
		want           int
	}{{"Plain Bear", "Creature — Bear", 0}, {"Famous Hero", "Legendary Creature — Human", 1}} {
		g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, city).Tapped = false })
		before := effectstest.CountersOf(t, g, city)
		if err := g.ActivateManaAbility(me.ID, city, 0, game.ManaAbilityParams{}); err != nil {
			t.Fatalf("tap for mana: %v", err)
		}
		effectstest.B10ResolveAllManaPicks(t, g, me.ID, "U")
		effectstest.CastFromHandForTest(t, g, me, tc.name, tc.typeLine, "{U}", "", game.CastSpellParams{})
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.CountersOf(t, g, city) - before; got != tc.want {
			t.Errorf("%s: %d +1/+1 counters put on the city, want %d", tc.name, got, tc.want)
		}
	}
}

func TestH041MagicalCityBecomesA11HumanArtistUntilEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	city := effectstest.PushCatalogPermanent(g, me.ID, "The Magical City, New", "Legendary Land", h041City, false)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, city).Counters = map[string]int{game.CounterPlusOne: 2}
	})
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, city, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("{4} was activated with three mana")
	}
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, city, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("{4}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := h041Card(g, city)
	if !c.IsCreature() || !c.IsLand() || !c.HasSubtype("Human") || !c.HasSubtype("Artist") {
		t.Fatalf("the city is %v — %v, want a Human Artist creature land", c.Effective().Types, c.Effective().Subtypes)
	}
	if cols := c.Effective().Colors; len(cols) != 3 {
		t.Errorf("the city's colours %v, want white, blue and red", cols)
	}
	if p, tt := effectstest.PtOf(t, g, city); p != 3 || tt != 3 {
		t.Errorf("the city is %d/%d with two +1/+1 counters, want 3/3", p, tt)
	}
	effectstest.EndTurn(t, g)
	if c := h041Card(g, city); c.IsCreature() {
		t.Error("the city is still a creature next turn")
	}
}

// The deck checker's half is the card's text; the game's is the flag. A
// land in the command zone without it stays there.
func TestH041OnlyTheFlagOpensTheCommandZone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Command.PushTop(game.Card{InstanceID: id, Name: "Gaea's Cradle", TypeLine: "Legendary Land",
			IsCommander: true, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{FromZone: "command", Strict: true}); !errors.Is(err, game.ErrCantPlayLand) {
		t.Errorf("a legendary land commander with no such text: %v, want ErrCantPlayLand", err)
	}
	if _, ok := h041PlayFromCommand(g, me.ID, id); ok {
		t.Error("the bot is offered a land play no land commander text opens")
	}
}
