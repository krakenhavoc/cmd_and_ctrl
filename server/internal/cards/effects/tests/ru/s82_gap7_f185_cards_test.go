package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f185_cards_test.go — S82 GAP7 batch f185 (#6479): the cards
// built on seam S7-13, conjure a duplicate.

const (
	f185LegionOracle    = "d2e98c8e-dd2a-4358-81e4-15cb287ea143"
	f185BendOracle      = "bc16970c-610e-498f-990e-71dba8a7eb5c"
	f185PrototypeOracle = "ef04a87f-29bd-4511-948f-e30bbf0d06fe"
	f185CorridorOracle  = "cf036c4c-4694-496d-8dc1-ff40a22cc757"
	f185PoqOracle       = "cfa28073-b7c7-46b8-84c3-0a9ec961dbb2"
	f185GnomeOracle     = "a1b05d3c-db3d-426f-ac00-c614d4e27c78"
)

func TestF185EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f185LegionOracle: "Legion Reconsecrator", f185BendOracle: "Bend Mortal Limits",
		f185PrototypeOracle: "Prototype X-8", f185CorridorOracle: "Solitary Study // Endless Corridor",
		f185PoqOracle: "Mythweaver Poq", f185GnomeOracle: "Scalesoul Gnome",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// --- helpers -------------------------------------------------------------

func f185Card(g *game.Game, id uuid.UUID) (game.Card, bool) {
	var c game.Card
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok = g.LookupCardForEffect(id)
	})
	return c, ok
}

// f185Conjured lists the conjured cards named `name` in a zone.
func f185Conjured(z *game.Zone, name string) []game.Card {
	var out []game.Card
	if z == nil {
		return nil
	}
	for _, c := range z.Cards {
		if c.Conjured && c.Name == name {
			out = append(out, c)
		}
	}
	return out
}

func f185Settle(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	for i := 0; i < 8; i++ {
		effectstest.AnswerOpenOrderingIfAny(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			return
		}
	}
}

// --- Legion Reconsecrator ------------------------------------------------

// The attack exiles an opponent's creature card and conjures a duplicate
// into MY graveyard that is a black Skeleton 3/1 in addition, carrying the
// original's own perpetual change; when the Reconsecrator dies, that
// duplicate (toughness 1) is a legal target and returns, and a 2/2 is not.
func TestF185LegionReconsecratorConjuresASkeletonAndRaisesIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	legion := effectstest.PushDiesCreatureForTest(g, me.ID, "Legion Reconsecrator", f185LegionOracle, "Creature — Vampire Soldier", 3, 2)
	theirs := effectstest.PushGraveyardPermanent(opp, "Hill Giant", "Creature — Giant", "{3}{R}")
	g.WithWriteLock(func() {
		for i := range opp.Graveyard.Cards {
			if opp.Graveyard.Cards[i].InstanceID == theirs {
				opp.Graveyard.Cards[i].Power, opp.Graveyard.Cards[i].Toughness = 3, 3
				opp.Graveyard.Cards[i].Colors = []string{"R"}
			}
		}
		if err := g.PerpetuallyModifyForEffect(theirs, "test", game.AddSubtypesMod("Wizard")); err != nil {
			t.Fatalf("perpetual: %v", err)
		}
	})
	bears := effectstest.PushGraveyardPermanent(me, "Grizzly Bears", "Creature — Bear", "{1}{G}")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == bears {
				me.Graveyard.Cards[i].Power, me.Graveyard.Cards[i].Toughness = 2, 2
			}
		}
	})

	effectstest.DeclareAttack(t, g, opp.ID, legion)
	effectstest.PickCard(t, g, me.ID, theirs)
	f185Settle(t, g, me.ID)
	if !g.Exile.Contains(theirs) {
		t.Fatal("the targeted creature card was not exiled")
	}
	dups := f185Conjured(me.Graveyard, "Hill Giant")
	if len(dups) != 1 {
		t.Fatalf("%d duplicates in my graveyard, want 1", len(dups))
	}
	dup, _ := f185Card(g, dups[0].InstanceID)
	ch := dup.Effective()
	if dup.Owner != me.ID || !slices.Contains(ch.Subtypes, "Skeleton") || !slices.Contains(ch.Subtypes, "Giant") ||
		!slices.Contains(ch.Subtypes, "Wizard") || !slices.Contains(ch.Colors, "B") || !slices.Contains(ch.Colors, "R") {
		t.Errorf("duplicate: owner %v, subtypes %v, colors %v; want mine, a black and red Giant Wizard Skeleton", dup.Owner, ch.Subtypes, ch.Colors)
	}
	if dup.CurrentPower() != 3 || dup.CurrentToughness() != 1 {
		t.Errorf("duplicate is %d/%d, want base 3/1", dup.CurrentPower(), dup.CurrentToughness())
	}

	// The Reconsecrator dies: the 3/1 Skeleton is a legal target, the 2/2
	// Bears are not.
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(legion); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	g.RunStateChecksForTest()
	prompt := effectstest.LatestPickTarget(g, me.ID)
	if prompt == nil {
		t.Fatal("no target prompt for the dies trigger")
	}
	if !effectstest.HasID(prompt.PickTargetCards, dup.InstanceID) {
		t.Error("the 3/1 Skeleton duplicate is not a legal target")
	}
	if effectstest.HasID(prompt.PickTargetCards, bears) || effectstest.HasID(prompt.PickTargetCards, legion) {
		t.Error("a 2/2, or the Reconsecrator itself, is offered")
	}
	effectstest.PickCard(t, g, me.ID, dup.InstanceID)
	f185Settle(t, g, me.ID)
	if !g.Battlefield.Contains(dup.InstanceID) {
		t.Error("the Skeleton did not return to the battlefield")
	}
}

// "Up to one": attacking with no creature card in any graveyard conjures
// nothing.
func TestF185LegionReconsecratorWithNothingToExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	legion := effectstest.PushDiesCreatureForTest(g, me.ID, "Legion Reconsecrator", f185LegionOracle, "Creature — Vampire Soldier", 3, 2)
	before := me.Graveyard.Size()
	effectstest.DeclareAttack(t, g, opp.ID, legion)
	f185Settle(t, g, me.ID)
	if me.Graveyard.Size() != before {
		t.Errorf("graveyard %d → %d with nothing exiled", before, me.Graveyard.Size())
	}
}

// --- Bend Mortal Limits --------------------------------------------------

// The caster learns only the creature and planeswalker cards, exiles one,
// and conjures a duplicate of it into their own graveyard.
func TestF185BendMortalLimitsLooksExilesAndDuplicates(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ids := effectstest.RevealHand(opp, effectstest.RhBolt(),
		game.Card{Name: "Big Bear", TypeLine: "Creature — Bear", ManaCost: "{3}{G}", Power: 4, Toughness: 4},
		game.Card{Name: "Chandra", TypeLine: "Legendary Planeswalker — Chandra", ManaCost: "{2}{R}{R}"})
	bolt, bear, walker := ids[0], ids[1], ids[2]
	before := me.Graveyard.Size()
	effectstest.CastCatalogSpell(t, g, "Bend Mortal Limits", "Sorcery", f185BendOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.OpenVariant(t, g)
	if !effectstest.SameIDs(pick.DiscardOptions, []uuid.UUID{bear, walker}) || pick.PickDestination != game.PickExile {
		t.Fatalf("pick options %v destination %q; want the creature and the planeswalker, exile", pick.DiscardOptions, pick.PickDestination)
	}
	for _, c := range opp.Hand.Cards {
		known := c.IsKnownTo(me.ID)
		if c.InstanceID == bolt && known {
			t.Error("the caster learned the instant in the hand")
		}
		if (c.InstanceID == bear || c.InstanceID == walker) && !known {
			t.Errorf("the caster did not learn %s", c.Name)
		}
	}
	if err := g.ResolvePendingChoice(pick.ID, me.ID, []uuid.UUID{bear}); err != nil {
		t.Fatalf("resolve the pick: %v", err)
	}
	f185Settle(t, g, me.ID)
	if !g.Exile.Contains(bear) {
		t.Fatal("the chosen card was not exiled")
	}
	dups := f185Conjured(me.Graveyard, "Big Bear")
	if len(dups) != 1 || me.Graveyard.Size() != before+2 || dups[0].Owner != me.ID {
		t.Fatalf("my graveyard: %d duplicates, size %d → %d; want one duplicate I own (and the sorcery)", len(dups), before, me.Graveyard.Size())
	}
	if p, tt := dups[0].Power, dups[0].Toughness; p != 4 || tt != 4 {
		t.Errorf("duplicate is %d/%d, want 4/4", p, tt)
	}
}

// "You may": declining exiles nothing and conjures nothing.
func TestF185BendMortalLimitsMayDecline(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ids := effectstest.RevealHand(opp, game.Card{Name: "Big Bear", TypeLine: "Creature — Bear", Power: 4, Toughness: 4})
	effectstest.CastCatalogSpell(t, g, "Bend Mortal Limits", "Sorcery", f185BendOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.OpenVariant(t, g)
	if err := g.ResolvePendingChoice(pick.ID, me.ID, nil); err != nil {
		t.Fatalf("decline: %v", err)
	}
	f185Settle(t, g, me.ID)
	if !opp.Hand.Contains(ids[0]) || len(f185Conjured(me.Graveyard, "Big Bear")) != 0 {
		t.Error("declining still exiled or conjured")
	}
}

// --- Prototype X-8 -------------------------------------------------------

// A creature spell I cast resolves, is sacrificed, and a duplicate enters
// that is a Robot artifact in addition; a creature put onto the
// battlefield without being cast does nothing.
func TestF185PrototypeX8ReplacesACastCreatureWithARobotDuplicate(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Prototype X-8", "Legendary Artifact Creature — Robot Octopus", f185PrototypeOracle, false)
	bear := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: bear, Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	f185Settle(t, g, me.ID)
	if g.Battlefield.Contains(bear) || !me.Graveyard.Contains(bear) {
		t.Fatal("the cast creature was not sacrificed")
	}
	var dup game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Conjured && c.Name == "Grizzly Bears" {
			dup = c
		}
	}
	if dup.InstanceID == uuid.Nil {
		t.Fatal("no duplicate entered")
	}
	dup, _ = f185Card(g, dup.InstanceID)
	ch := dup.Effective()
	if dup.Controller != me.ID || !slices.Contains(ch.Types, "Artifact") || !slices.Contains(ch.Types, "Creature") || !slices.Contains(ch.Subtypes, "Robot") || !slices.Contains(ch.Subtypes, "Bear") {
		t.Errorf("duplicate types %v subtypes %v, want an artifact creature Bear Robot I control", ch.Types, ch.Subtypes)
	}
	// The duplicate was not cast: no second sacrifice.
	if !g.Battlefield.Contains(dup.InstanceID) {
		t.Error("the duplicate was sacrificed too")
	}
	// Put onto the battlefield, not cast: nothing.
	other := effectstest.B12Creature(g, me.ID, "Hill Giant", "Creature — Giant", 3, 3)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventETB, CardID: other})
	})
	f185Settle(t, g, me.ID)
	if !g.Battlefield.Contains(other) || len(f185Conjured(g.Battlefield, "Hill Giant")) != 0 {
		t.Error("a creature that was not cast was sacrificed or duplicated")
	}
}

// "Costs {2} less for each creature card in your graveyard": with three
// creature cards it costs {2}{U}{B}; with two it does not.
func TestF185PrototypeX8CostReduction(t *testing.T) {
	for _, tc := range []struct {
		creatures int
		ok        bool
	}{{3, true}, {2, false}} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		for i := 0; i < tc.creatures; i++ {
			effectstest.PushGraveyardTyped(me, "Dead Bear", "Creature — Bear")
		}
		effectstest.PushGraveyardTyped(me, "Old Spell", "Sorcery")
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Prototype X-8", TypeLine: "Legendary Artifact Creature — Robot Octopus",
			OracleID: f185PrototypeOracle, ManaCost: "{8}{U}{B}", Power: 8, Toughness: 8, Owner: me.ID, Controller: me.ID})
		effectstest.FloatForTest(g, me, "UUUB")
		err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true})
		if (err == nil) != tc.ok {
			t.Errorf("%d creature cards: cast err %v, want ok=%v", tc.creatures, err, tc.ok)
		}
	}
}

// --- Solitary Study // Endless Corridor ----------------------------------

// Unlocking Endless Corridor conjures a duplicate of the whole Room into
// my hand, and then my creature gains first strike; Solitary Study's
// anthem works only while its door is unlocked.
func TestF185EndlessCorridorConjuresTheRoomAndGrantsFirstStrike(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B16Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	room := effectstest.RoomCardC(me.ID, f185CorridorOracle, "Solitary Study", "{1}{W}", "Endless Corridor", "{1}{W}", "W")
	effectstest.CastRoomC(t, g, me.ID, room, 0)
	effectstest.SettleOrdering(t, g, me.ID)
	if p, _ := effectstest.SizeOfC(t, g, bear); p != 3 {
		t.Errorf("with Solitary Study unlocked the Bear has power %d, want 3", p)
	}
	effectstest.UnlockDoorC(t, g, me.ID, room.InstanceID, game.DoorRight)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickCard(t, g, me.ID, bear)
	f185Settle(t, g, me.ID)
	dups := f185Conjured(me.Hand, "Solitary Study // Endless Corridor")
	if len(dups) != 1 {
		var names []string
		for _, c := range me.Hand.Cards {
			names = append(names, c.Name)
		}
		t.Fatalf("hand %v; want one conjured duplicate of the Room", names)
	}
	if len(dups[0].Faces) != 2 || dups[0].OracleID != f185CorridorOracle {
		t.Errorf("the duplicate is not the whole Room: faces %d, oracle %q", len(dups[0].Faces), dups[0].OracleID)
	}
	if !slices.Contains(effectstest.EffectiveAbilities(t, g, bear), "first strike") {
		t.Error("the Bear did not gain first strike")
	}
}

// --- Mythweaver Poq ------------------------------------------------------

// A land I play is duplicated onto the battlefield, once each turn; Poq's
// P/T counts my lands; a token land is not duplicated.
func TestF185MythweaverPoqDuplicatesLandsOnceEachTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	poq := effectstest.PushCatalogPermanent(g, me.ID, "Mythweaver Poq", "Legendary Creature — Cat Shaman", f185PoqOracle, false)
	lands := func() int {
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.IsLand() {
				n++
			}
		}
		return n
	}
	base := lands()
	forest := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: forest, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, forest, game.CastSpellParams{}); err != nil {
		t.Fatalf("play the Forest: %v", err)
	}
	f185Settle(t, g, me.ID)
	if n := len(f185Conjured(g.Battlefield, "Forest")); n != 1 || lands() != base+2 {
		t.Fatalf("%d conjured Forests, lands %d → %d; want one duplicate", n, base, lands())
	}
	if c, _ := f185Card(g, poq); c.CurrentPower() != base+2 || c.CurrentToughness() != base+2 {
		t.Errorf("Poq is %d/%d, want %d/%d", c.CurrentPower(), c.CurrentToughness(), base+2, base+2)
	}
	// A second land this turn: the ability has triggered already.
	plains := effectstest.B12Permanent(g, me.ID, "Plains", "Basic Land — Plains")
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventETB, CardID: plains})
	})
	f185Settle(t, g, me.ID)
	if n := len(f185Conjured(g.Battlefield, "Plains")); n != 0 {
		t.Errorf("a second land this turn was duplicated (%d)", n)
	}
}

func TestF185MythweaverPoqIgnoresTokenLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Mythweaver Poq", "Legendary Creature — Cat Shaman", f185PoqOracle, false)
	tok := effectstest.B12Permanent(g, me.ID, "Forest", "Token Land — Forest")
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventETB, CardID: tok})
	})
	f185Settle(t, g, me.ID)
	if n := len(f185Conjured(g.Battlefield, "Forest")); n != 0 {
		t.Errorf("a token land was duplicated (%d)", n)
	}
}

// --- Scalesoul Gnome -----------------------------------------------------

// Combat damage to a player discovers that much; a spell cast from exile
// is duplicated into my hand.
func TestF185ScalesoulGnomeDiscoversAndDuplicatesPlaysFromExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	gnome := effectstest.PushDiesCreatureForTest(g, me.ID, "Scalesoul Gnome", f185GnomeOracle, "Artifact Creature — Gnome", 3, 5)
	// A library of lands: the discover finds nothing and is complete at
	// once (CR 701.57b), so its event names the N.
	g.WithWriteLock(func() {
		me.Library.Cards = nil
		for i := 0; i < 3; i++ {
			me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
		}
	})
	effectstest.AttackWith(t, g, opp.ID, gnome)
	f185Settle(t, g, me.ID)
	found := false
	for _, ev := range g.Events {
		if ev.Kind == game.EventDiscover && ev.Actor == me.ID && ev.Amount == 3 {
			found = true
		}
	}
	if !found {
		t.Error("no discover 3 after 3 combat damage")
	}

	g2 := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g2)
	me2 := g2.Seats[g2.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g2, me2.ID, "Scalesoul Gnome", "Artifact Creature — Gnome", f185GnomeOracle, false)
	ox := uuid.New()
	me2.Hand.PushTop(game.Card{InstanceID: ox, Name: "Ox", TypeLine: "Creature — Ox", Power: 2, Toughness: 4, Owner: me2.ID, Controller: me2.ID})
	g2.WithWriteLock(func() {
		if err := g2.ExileCardWithPermissionForEffect(ox, game.CastPermission{Player: me2.ID, Duration: g2.UntilEndOfTurnDuration()}); err != nil {
			t.Fatalf("exile with permission: %v", err)
		}
	})
	if err := g2.CastSpell(me2.ID, ox, game.CastSpellParams{FromZone: "exile"}); err != nil {
		t.Fatalf("cast from exile: %v", err)
	}
	f185Settle(t, g2, me2.ID)
	if n := len(f185Conjured(me2.Hand, "Ox")); n != 1 {
		t.Errorf("%d conjured Oxen in hand, want 1", n)
	}
	// A spell cast from hand is not played from exile.
	ox2 := uuid.New()
	me2.Hand.PushTop(game.Card{InstanceID: ox2, Name: "Yak", TypeLine: "Creature — Ox", Power: 2, Toughness: 2, Owner: me2.ID, Controller: me2.ID})
	if err := g2.CastSpell(me2.ID, ox2, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast from hand: %v", err)
	}
	f185Settle(t, g2, me2.ID)
	if n := len(f185Conjured(me2.Hand, "Yak")); n != 0 {
		t.Errorf("a spell cast from hand was duplicated")
	}
}

const (
	f185KithkinOracle    = "17cec832-4c13-49e3-bf50-b2f83b93dcd5"
	f185CrawlerOracle    = "aa1d3608-675b-459b-a21b-7dd66ca13beb"
	f185HuntmasterOracle = "d50cf74b-d72a-4b15-b759-a5b375c04860"
)

func TestF185SecondThreeAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f185KithkinOracle: "Kithkin Brinefarer", f185CrawlerOracle: "Chitinous Crawler", f185HuntmasterOracle: "Grizzled Huntmaster",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// --- Kithkin Brinefarer --------------------------------------------------

// Drawing a Kithkin card, or moving one from the library to the hand any
// other way, conjures a duplicate of it into my hand; a non-Kithkin draw
// does not.
func TestF185KithkinBrinefarerDuplicatesKithkinFromTheLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Kithkin Brinefarer", "Creature — Kithkin Warrior Bard", f185KithkinOracle, false)
	push := func(name, typeLine string) uuid.UUID {
		id := uuid.New()
		g.WithWriteLock(func() {
			me.Library.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
		})
		return id
	}
	push("Kinsbaile Skirmisher", "Creature — Kithkin Soldier")
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	f185Settle(t, g, me.ID)
	if n := len(f185Conjured(me.Hand, "Kinsbaile Skirmisher")); n != 1 {
		t.Fatalf("%d duplicates after drawing a Kithkin, want 1", n)
	}
	push("Grizzly Bears", "Creature — Bear")
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	f185Settle(t, g, me.ID)
	if n := len(f185Conjured(me.Hand, "Grizzly Bears")); n != 0 {
		t.Errorf("a non-Kithkin draw was duplicated")
	}
	tutored := push("Cenn's Tactician", "Creature — Kithkin Soldier")
	g.RunStateChecksForTest()
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneLibrary, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, tutored); err != nil {
		t.Fatalf("move: %v", err)
	}
	f185Settle(t, g, me.ID)
	if n := len(f185Conjured(me.Hand, "Cenn's Tactician")); n != 1 {
		t.Errorf("%d duplicates after a Kithkin was put into the hand from the library, want 1", n)
	}
}

// Whenever I attack, the Kithkin creature cards in my hand perpetually get
// +1/+1, and they keep it in another zone; other cards do not.
func TestF185KithkinBrinefarerPumpsKithkinInHandOnAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushDiesCreatureForTest(g, me.ID, "Kithkin Brinefarer", f185KithkinOracle, "Creature — Kithkin Warrior Bard", 3, 3)
	attacker := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	kith, bear, spell := uuid.New(), uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: kith, Name: "Kinsbaile Skirmisher", TypeLine: "Creature — Kithkin Soldier", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: bear, Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: spell, Name: "Kithkin Rally", TypeLine: "Tribal Instant — Kithkin", Owner: me.ID, Controller: me.ID})
	})
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	f185Settle(t, g, me.ID)
	if c, _ := f185Card(g, kith); c.CurrentPower() != 3 || c.CurrentToughness() != 3 {
		t.Errorf("the Kithkin creature card is %d/%d in hand, want 3/3", c.CurrentPower(), c.CurrentToughness())
	}
	if c, _ := f185Card(g, bear); c.CurrentPower() != 2 {
		t.Errorf("the non-Kithkin creature card changed: power %d", c.CurrentPower())
	}
	if c, _ := f185Card(g, spell); len(c.Perpetual) != 0 {
		t.Error("a Kithkin noncreature card got a perpetual change")
	}
}

// --- Chitinous Crawler ---------------------------------------------------

// At the beginning of combat on my turn, the targeted creature card in my
// graveyard gets a duplicate there.
func TestF185ChitinousCrawlerDuplicatesIntoTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Chitinous Crawler", "Creature — Insect Horror", f185CrawlerOracle, false)
	dead := effectstest.PushGraveyardPermanent(me, "Hill Giant", "Creature — Giant", "{3}{R}")
	effectstest.PushGraveyardTyped(me, "Old Spell", "Sorcery")
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	prompt := effectstest.LatestPickTarget(g, me.ID)
	if prompt == nil {
		t.Fatal("no target prompt for the combat trigger")
	}
	effectstest.PickCard(t, g, me.ID, dead)
	f185Settle(t, g, me.ID)
	if n := len(f185Conjured(me.Graveyard, "Hill Giant")); n != 1 {
		t.Fatalf("%d duplicates in my graveyard, want 1", n)
	}
	if !me.Graveyard.Contains(dead) {
		t.Error("the original left the graveyard")
	}
}

func f185CrawlerTable(t *testing.T, permanents int) (*game.Game, *game.Player, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	crawler := effectstest.PushCatalogPermanent(g, me.ID, "Chitinous Crawler", "Creature — Insect Horror", f185CrawlerOracle, false)
	ox := effectstest.PushGraveyardPermanent(me, "Ox", "Creature — Ox", "{1}{G}")
	forest := effectstest.PushGraveyardPermanent(me, "Forest", "Basic Land — Forest", "")
	for i := 2; i < permanents; i++ {
		effectstest.PushGraveyardPermanent(me, "Rock", "Artifact", "{1}")
	}
	effectstest.PushGraveyardTyped(me, "Old Spell", "Sorcery")
	return g, me, crawler, ox, forest
}

// Descend 8: with eight permanent cards the exiled creature card may be
// cast as the ability resolves, paying its cost; with seven the ability
// can't be activated.
func TestF185ChitinousCrawlerDescendCastsTheExiledCard(t *testing.T) {
	g, me, crawler, ox, _ := f185CrawlerTable(t, 7)
	if err := g.ActivateCatalogAbility(me.ID, crawler, 0, game.ActivateAbilityParams{ExileIDs: []uuid.UUID{ox}}); err == nil {
		t.Fatal("activated with seven permanent cards in the graveyard")
	}

	g, me, crawler, ox, _ = f185CrawlerTable(t, 8)
	if err := g.ActivateCatalogAbility(me.ID, crawler, 0, game.ActivateAbilityParams{ExileIDs: []uuid.UUID{ox}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if !g.Exile.Contains(ox) {
		t.Fatal("the cost did not exile the card")
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordPaidOrElse, ox)
	effectstest.FloatForTest(g, me, "GG")
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, ox, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the exiled card: %v", err)
	}
	f185Settle(t, g, me.ID)
	if !g.Battlefield.Contains(ox) {
		t.Error("the exiled creature card was not cast")
	}
}

// Declining leaves the card in exile; an exiled land is played as the
// ability resolves when the player accepts.
func TestF185ChitinousCrawlerDeclineAndPlayALand(t *testing.T) {
	g, me, crawler, ox, _ := f185CrawlerTable(t, 8)
	if err := g.ActivateCatalogAbility(me.ID, crawler, 0, game.ActivateAbilityParams{ExileIDs: []uuid.UUID{ox}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DeclineResolutionCast(t, g, me.ID)
	f185Settle(t, g, me.ID)
	if !g.Exile.Contains(ox) {
		t.Error("a declined card left exile")
	}

	g, me, crawler, _, forest := f185CrawlerTable(t, 8)
	if err := g.ActivateCatalogAbility(me.ID, crawler, 0, game.ActivateAbilityParams{ExileIDs: []uuid.UUID{forest}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayCastPrompt(t, g, me.ID, true)
	f185Settle(t, g, me.ID)
	if !g.Battlefield.Contains(forest) {
		t.Error("the exiled land was not played")
	}
}

// --- Grizzled Huntmaster -------------------------------------------------

// Exile an Elf from the hand, find the second Elf in the hand and the third
// in the library: two cards left the hand, so two duplicates of the chosen
// outside card are conjured, and the outside card stays outside.
func TestF185GrizzledHuntmasterConjuresOnePerCardFromHand(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 2, effectstest.OutsideCard("Colossal Dreadmaw", "Creature — Dinosaur"), effectstest.OutsideCard("Lotus", "Artifact"))
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	elf1, elf2, elf3, other := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: elf1, Name: "Elvish Mystic", TypeLine: "Creature — Elf Druid", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: elf2, Name: "Elvish Mystic", TypeLine: "Creature — Elf Druid", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: other, Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		me.Library.PushTop(game.Card{InstanceID: elf3, Name: "Elvish Mystic", TypeLine: "Creature — Elf Druid", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	})
	effectstest.EnterFromHand(t, g, me.ID, "Grizzled Huntmaster", "Creature — Human Warrior", f185HuntmasterOracle)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.OpenVariant(t, g)
	if err := g.ResolvePendingChoice(pick.ID, me.ID, []uuid.UUID{elf1}); err != nil {
		t.Fatalf("exile from hand: %v", err)
	}
	search := effectstest.SearchChoiceFor(g, me.ID)
	if search == nil {
		t.Fatal("no search of the hand and library")
	}
	if search.SearchZonesPending() {
		t.Fatal("the hand-and-library search asked which zones to search")
	}
	effectstest.AnswerSearchByID(t, g, me.ID, elf2, elf3)
	if !g.Exile.Contains(elf1) || !g.Exile.Contains(elf2) || !g.Exile.Contains(elf3) || !me.Hand.Contains(other) {
		t.Fatal("the named cards were not all exiled, or another card was")
	}
	choose := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if choose == nil {
		t.Fatal("no pick from outside the game")
	}
	var dreadmaw uuid.UUID
	for _, id := range choose.ChooseCards {
		c, ok := g.LookupOutsideCardForEffect(id)
		if ok && c.Name == "Colossal Dreadmaw" {
			dreadmaw = id
		}
		if ok && c.Name == "Lotus" {
			t.Error("a noncreature card is offered from outside the game")
		}
	}
	if dreadmaw == uuid.Nil {
		t.Fatal("the creature card outside the game is not offered")
	}
	effectstest.AnswerChooseCards(t, g, me.ID, dreadmaw)
	f185Settle(t, g, me.ID)
	if n := len(f185Conjured(me.Hand, "Colossal Dreadmaw")); n != 2 {
		t.Errorf("%d Dreadmaws conjured, want 2 (two cards left the hand)", n)
	}
	if _, ok := g.LookupOutsideCardForEffect(dreadmaw); !ok {
		t.Error("the chosen card left the outside-the-game pool")
	}
}

// Declining the first exile asks nothing more and conjures nothing.
func TestF185GrizzledHuntmasterMayDecline(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 2, effectstest.OutsideCard("Colossal Dreadmaw", "Creature — Dinosaur"))
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Elvish Mystic", TypeLine: "Creature — Elf Druid", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	})
	effectstest.EnterFromHand(t, g, me.ID, "Grizzled Huntmaster", "Creature — Human Warrior", f185HuntmasterOracle)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.OpenVariant(t, g)
	if err := g.ResolvePendingChoice(pick.ID, me.ID, nil); err != nil {
		t.Fatalf("decline: %v", err)
	}
	f185Settle(t, g, me.ID)
	if effectstest.SearchChoiceFor(g, me.ID) != nil || effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
		t.Error("declining still searched or asked for an outside card")
	}
	if n := len(f185Conjured(me.Hand, "Colossal Dreadmaw")); n != 0 {
		t.Errorf("%d Dreadmaws conjured after declining", n)
	}
}
