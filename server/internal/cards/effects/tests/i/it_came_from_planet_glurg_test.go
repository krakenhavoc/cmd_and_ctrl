package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	s818Glurg  = "d9aecc0c-1383-431e-b235-67039ac2d5b3"
	glurgAngel = "4b7ac066-e5c7-43e6-9e7e-2739b24a905d" // Serra Angel
	glurgElf   = "c6a3a882-a127-4590-93d7-679ef4313efe" // Elvish Visionary
)

func glurgHasKeyword(c game.Card, kw string) bool { return game.HasKeyword(&c, kw) }

func TestS818GlurgIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(s818Glurg)
	if !ok || spec.Name != "It Came from Planet Glurg" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered %v: %+v", ok, spec)
	}
}

// s818GlurgBoard seeds a Serra Angel (4/4 flying, vigilance) for the
// opponent and an Elvish Visionary (1/1, draws on entering) for me, and
// gives me a library to draw from.
func s818GlurgBoard(t *testing.T) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	angel := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), OracleID: glurgAngel, Name: "Serra Angel", TypeLine: "Creature — Angel", ManaCost: "{3}{W}{W}",
		Colors: []string{"W"}, Power: 4, Toughness: 4, PrintedPTKnown: true, Keywords: []string{"Flying", "Vigilance"},
		Owner: opp.ID, Controller: opp.ID,
	})
	elf := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), OracleID: glurgElf, Name: "Elvish Visionary", TypeLine: "Creature — Elf Shaman", ManaCost: "{1}{G}",
		Colors: []string{"G"}, Power: 1, Toughness: 1, PrintedPTKnown: true, Owner: me.ID, Controller: me.ID,
	})
	for i := 0; i < 3; i++ {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Island", TypeLine: "Basic Land — Island", Owner: me.ID, Controller: me.ID})
	}
	return g, me, angel, elf
}

func s818CastGlurg(t *testing.T, g *game.Game, me *game.Player, x int) uuid.UUID {
	t.Helper()
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, OracleID: s818Glurg, Name: "It Came from Planet Glurg",
		TypeLine: "Legendary Creature — Alien Ooze", ManaCost: "{X}{X}{G}{U}", Power: 0, Toughness: 0, PrintedPTKnown: true,
		Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{XValue: x}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	return id
}

// s818PassUntilCopyPrompt passes priority until the copy prompt is open.
func s818PassUntilCopyPrompt(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	for i := 0; i < 16; i++ {
		if c := effectstest.CopyPrompt(g); c != nil {
			return c
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	return nil
}

func TestS818GlurgEntersAsACopyOfXDifferentCreaturesCombined(t *testing.T) {
	g, me, angel, elf := s818GlurgBoard(t)
	id := s818CastGlurg(t, g, me, 2)
	c := s818PassUntilCopyPrompt(t, g)
	if c == nil {
		t.Fatal("no copy prompt")
	}
	if err := g.ResolveCopyTarget(c.ID, c.Chooser, angel); err != nil {
		t.Fatalf("first pick: %v", err)
	}
	// The second question is open over the same entry; a restore point
	// keeps the first pick.
	g = effectstest.RestoreRoundTrip(t, g, true)
	c = effectstest.CopyPrompt(g)
	if c == nil {
		t.Fatal("no second copy prompt")
	}
	for _, opt := range c.CopyOptions {
		if opt == angel {
			t.Error("the second question offers the creature already chosen")
		}
	}
	hand := len(g.Seats[g.Turn.ActiveSeat].Hand.Cards)
	if err := g.ResolveCopyTarget(c.ID, c.Chooser, elf); err != nil {
		t.Fatalf("second pick: %v", err)
	}
	if !g.Battlefield.Contains(id) {
		t.Fatal("Glurg did not enter")
	}
	lc := effectstest.LayeredCard(t, g, id)
	if lc.Power != 5 || lc.Toughness != 5 {
		t.Errorf("P/T %d/%d, want the total 5/5", lc.Power, lc.Toughness)
	}
	if !game.HasName(lc, "Serra Angel") || !game.HasName(lc, "Elvish Visionary") || game.HasName(lc, "It Came from Planet Glurg") {
		t.Errorf("names %q, want both copied names and not its own", lc.Name)
	}
	if lc.ManaValue() != 7 || !lc.HasSubtype("Angel") || !lc.HasSubtype("Elf") || lc.IsLegendary() {
		t.Errorf("copy %q %q MV %d, want the two creatures combined", lc.Name, lc.TypeLine, lc.ManaValue())
	}
	if !glurgHasKeyword(lc, "flying") {
		t.Error("it lacks the Angel's flying")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(g.Seats[g.Turn.ActiveSeat].Hand.Cards); got != hand+1 {
		t.Errorf("hand %d, want %d: the Visionary's text box did not draw on entering", got, hand+1)
	}
}

func TestS818GlurgWithXOneCopiesOneCreature(t *testing.T) {
	g, me, angel, _ := s818GlurgBoard(t)
	id := s818CastGlurg(t, g, me, 1)
	c := s818PassUntilCopyPrompt(t, g)
	if c == nil {
		t.Fatal("no copy prompt")
	}
	if err := g.ResolveCopyTarget(c.ID, c.Chooser, angel); err != nil {
		t.Fatalf("pick: %v", err)
	}
	lc := effectstest.LayeredCard(t, g, id)
	if lc.Name != "Serra Angel" || lc.Power != 4 || lc.Combined {
		t.Errorf("X=1 copy is %q %d/%d combined=%v, want a plain Serra Angel", lc.Name, lc.Power, lc.Toughness, lc.Combined)
	}
}

func TestS818GlurgWithTooFewCreaturesOrADeclineEntersAsItself(t *testing.T) {
	g, me, angel, _ := s818GlurgBoard(t)
	id := s818CastGlurg(t, g, me, 3)
	if c := s818PassUntilCopyPrompt(t, g); c != nil {
		t.Fatal("asked to copy three different creatures with two on the battlefield")
	}
	if g.Battlefield.Contains(id) {
		t.Error("the 0/0 Glurg survived (CR 704.5f)")
	}

	g, me, angel, _ = s818GlurgBoard(t)
	id = s818CastGlurg(t, g, me, 2)
	c := s818PassUntilCopyPrompt(t, g)
	if err := g.ResolveCopyTarget(c.ID, c.Chooser, angel); err != nil {
		t.Fatalf("first pick: %v", err)
	}
	c = effectstest.CopyPrompt(g)
	if err := g.ResolveCopyTarget(c.ID, c.Chooser, uuid.Nil); err != nil {
		t.Fatalf("decline: %v", err)
	}
	if g.Battlefield.Contains(id) {
		t.Error("declining the second pick still copied something")
	}
}
