package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f140_cards_test.go — S82 GAP7 batch f140 (#6479): the
// specialized Karlach, Klement and Lae'zel cards (S7-07). Their specialize
// cards are built in other batches, so the specialization is the engine's own
// event, emitted for the card (EventSpecialize), which is what
// effects.WhenThisSpecializes watches.

const (
	f140KarlachSpellrager = "7a24b1ed-962b-42a6-b4dd-2979523050ff"
	f140KarlachZealot     = "bffd6043-6bc6-4125-8df0-1c49e1a189cd"
	f140KlementDeath      = "efee1083-77c9-4c55-9676-b2f2a6507c1f"
	f140KlementKnowledge  = "3aa9bae0-7cc6-4002-beef-184772f99fb4"
	f140KlementLife       = "2d22d905-2f30-426c-b610-e5579141da10"
	f140LaezelBlessed     = "c93db66e-7096-4085-84f2-990b46b1747b"
	f140LaezelCallous     = "d722052b-c91a-4044-afdd-bf5ee1077d82"
	f140LaezelPrimal      = "a3ad8244-c0cc-468b-aa1a-4fb87bc7a4dc"
)

func TestF140EveryBuiltCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f140KarlachSpellrager: "Karlach, Tiefling Spellrager", f140KarlachZealot: "Karlach, Tiefling Zealot",
		f140KlementDeath: "Klement, Death Acolyte", f140KlementKnowledge: "Klement, Knowledge Acolyte",
		f140KlementLife: "Klement, Life Acolyte", f140LaezelBlessed: "Lae'zel, Blessed Warrior",
		f140LaezelCallous: "Lae'zel, Callous Warrior", f140LaezelPrimal: "Lae'zel, Primal Warrior",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func f140Card(g *game.Game, id uuid.UUID) (game.Card, bool) {
	var c game.Card
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok = g.LookupCardForEffect(id)
	})
	return c, ok
}

func f140Mana(p *game.Player, colors ...string) {
	for _, c := range colors {
		p.ManaPool.AddMana(game.ManaToken{Color: c})
	}
}

// f140Specializes is the card specializing from `from`: the event the card
// watches, emitted as SpecializeForEffect emits it.
func f140Specializes(t *testing.T, g *game.Game, id uuid.UUID, from game.ZoneKind) {
	t.Helper()
	g.WithWriteLock(func() {
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			t.Fatal("no such card")
		}
		g.EmitEvent(game.Event{
			Kind: game.EventSpecialize, Actor: c.Controller, CardID: id, Label: "Specialize card",
			Colors: []string{"W"}, OldZone: from,
			PublicNames: map[uuid.UUID]string{id: c.Name},
		})
	})
	g.RunStateChecksForTest()
	// Two triggers of one source are put on the stack in the order its
	// controller picks.
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceTriggerOrder {
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, append([]uuid.UUID(nil), c.TriggerOrderIDs...)); err != nil {
				t.Fatalf("ResolveTriggerOrder: %v", err)
			}
			break
		}
	}
}

func f140Tokens(g *game.Game, controller uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Controller == controller {
			out = append(out, c)
		}
	}
	return out
}

func f140CastCreature(t *testing.T, g *game.Game, me *game.Player, name string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Test", ManaCost: "{G}",
			Colors: []string{"G"}, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return id
}

func f140OnBattlefield(g *game.Game, id uuid.UUID) bool {
	z := g.FindCardZoneForEffect(id)
	return z != nil && z.Kind == game.ZoneBattlefield
}

func f140Table(t *testing.T) (*game.Game, *game.Player) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat]
}

func f140Push(g *game.Game, me *game.Player, name, oracle, cost string, p, tgh int) uuid.UUID {
	return effectstest.ApcB1Push(g, me.ID, name, "Legendary Creature — Test", oracle, cost, p, tgh)
}

func TestF140KlementDeathMakesTwoZombies(t *testing.T) {
	g, me := f140Table(t)
	id := f140Push(g, me, "Klement, Death Acolyte", f140KlementDeath, "{1}{W}{B}", 3, 3)
	f140Specializes(t, g, id, game.ZoneBattlefield)
	effectstest.PassPriorityAroundTable(t, g)
	toks := f140Tokens(g, me.ID)
	if len(toks) != 2 {
		t.Fatalf("%d tokens, want two", len(toks))
	}
	for _, tok := range toks {
		if tok.CurrentPower() != 2 || tok.CurrentToughness() != 2 || !tok.HasSubtype("Zombie") || !slices.Contains(tok.Colors, "B") {
			t.Errorf("token %q %d/%d %v, want a 2/2 black Zombie", tok.Name, tok.CurrentPower(), tok.CurrentToughness(), tok.Colors)
		}
	}
}

func TestF140KlementLifeBoonGivesTheNextCreatureALifelinkCounterOnce(t *testing.T) {
	g, me := f140Table(t)
	id := f140Push(g, me, "Klement, Life Acolyte", f140KlementLife, "{1}{W}{W}", 3, 3)
	f140Specializes(t, g, id, game.ZoneBattlefield)
	effectstest.PassPriorityAroundTable(t, g)
	f140Mana(me, "G", "G")
	first := f140CastCreature(t, g, me, "Bear")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	second := f140CastCreature(t, g, me, "Wolf")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	a, ok1 := f140Card(g, first)
	b, ok2 := f140Card(g, second)
	if !ok1 || !ok2 || !f140OnBattlefield(g, first) || !f140OnBattlefield(g, second) {
		t.Fatalf("the creatures did not resolve: %v %v stack %d", f140OnBattlefield(g, first), f140OnBattlefield(g, second), g.Stack.Size())
	}
	if a.Counters[game.CounterLifelink] != 1 {
		t.Errorf("first creature has %d lifelink counters, want 1", a.Counters[game.CounterLifelink])
	}
	if b.Counters[game.CounterLifelink] != 0 {
		t.Errorf("second creature has %d lifelink counters, want 0 (the boon is one-time)", b.Counters[game.CounterLifelink])
	}
}

func TestF140KlementKnowledgeSeeksThreeKeepsOneAndShufflesTheRest(t *testing.T) {
	g, me := f140Table(t)
	me.Hand.Cards = nil
	ids := effectstest.GsSetLibrary(me,
		game.Card{Name: "Land", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Bolt", TypeLine: "Instant", ManaCost: "{R}"},
		game.Card{Name: "A", TypeLine: "Creature — Bear", ManaCost: "{1}{G}"},
		game.Card{Name: "B", TypeLine: "Artifact", ManaCost: "{2}"},
		game.Card{Name: "C", TypeLine: "Enchantment", ManaCost: "{3}"},
		game.Card{Name: "D", TypeLine: "Creature — Bear", ManaCost: "{4}"})
	before := me.Library.Size()
	id := f140Push(g, me, "Klement, Knowledge Acolyte", f140KlementKnowledge, "{1}{W}{U}", 3, 4)
	f140Specializes(t, g, id, game.ZoneBattlefield)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 3 {
		t.Fatalf("hand %d, want the three sought cards", me.Hand.Size())
	}
	for _, h := range me.Hand.Cards {
		if h.Name == "Land" || h.Name == "Bolt" {
			t.Fatalf("sought %q, which is not a nonland permanent card", h.Name)
		}
	}
	keep := me.Hand.Cards[0].InstanceID
	effectstest.AnswerChooseCardsOrPick(t, g, me.ID, keep)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 1 || !me.Hand.Contains(keep) {
		t.Fatalf("hand %d, want only the chosen card", me.Hand.Size())
	}
	if me.Library.Size() != before-1 {
		t.Errorf("library %d, want %d (the other two went back)", me.Library.Size(), before-1)
	}
	if len(ids) != 6 {
		t.Fatal("library setup")
	}
}

func TestF140LaezelBlessedSeeksOnEnteringAndOnSpecializing(t *testing.T) {
	g, me := f140Table(t)
	me.Hand.Cards = nil
	ids := effectstest.GsSetLibrary(me,
		game.Card{Name: "Land", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Bolt", TypeLine: "Instant", ManaCost: "{R}"},
		game.Card{Name: "Big", TypeLine: "Creature — Giant", ManaCost: "{4}{G}"},
		game.Card{Name: "Small", TypeLine: "Creature — Bear", ManaCost: "{1}{G}"},
		game.Card{Name: "Cog", TypeLine: "Artifact", ManaCost: "{3}"})
	f140Mana(me, "W", "W", "W", "W", "W")
	cast := effectstest.CastFromHandForTest(t, g, me, "Lae'zel, Blessed Warrior", "Legendary Creature — Gith Warrior", "{3}{W}{W}", f140LaezelBlessed, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != 1 {
		t.Fatalf("hand %d after entering, want one sought card", got)
	}
	first := me.Hand.Cards[0]
	if first.Name != "Small" && first.Name != "Cog" {
		t.Fatalf("sought %q, want a nonland permanent card with mana value 3 or less", first.Name)
	}
	f140Specializes(t, g, cast, game.ZoneBattlefield)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 2 {
		t.Fatalf("hand %d after specializing, want a second sought card", me.Hand.Size())
	}
	for _, h := range me.Hand.Cards {
		if h.Name != "Small" && h.Name != "Cog" {
			t.Errorf("sought %q", h.Name)
		}
	}
	if len(ids) != 5 {
		t.Fatal("library setup")
	}
}

func TestF140LaezelCallousReturnsTwoCreaturesWithTotalManaValueThree(t *testing.T) {
	g, me := f140Table(t)
	one := effectstest.GraveyardCardOf(g, me, "One", "Creature — Bear", "{1}", "")
	two := effectstest.GraveyardCardOf(g, me, "Two", "Creature — Bear", "{1}{G}", "")
	three := effectstest.GraveyardCardOf(g, me, "Three", "Creature — Bear", "{2}{G}", "")
	id := f140Push(g, me, "Lae'zel, Callous Warrior", f140LaezelCallous, "{3}{W}{B}", 3, 6)
	f140Specializes(t, g, id, game.ZoneBattlefield)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt")
	}
	if err := g.ResolvePickTargets(p.ID, me.ID, []game.TargetRef{
		{Kind: game.TargetCard, ID: one}, {Kind: game.TargetCard, ID: three},
	}); err == nil {
		t.Fatal("two cards with total mana value 4 were accepted")
	}
	if err := g.ResolvePickTargets(p.ID, me.ID, []game.TargetRef{
		{Kind: game.TargetCard, ID: one}, {Kind: game.TargetCard, ID: two},
	}); err != nil {
		t.Fatalf("two cards with total mana value 3: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !f140OnBattlefield(g, one) || !f140OnBattlefield(g, two) || f140OnBattlefield(g, three) {
		t.Errorf("battlefield: One %v, Two %v, Three %v; want the first two only",
			f140OnBattlefield(g, one), f140OnBattlefield(g, two), f140OnBattlefield(g, three))
	}
}

func TestF140LaezelPrimalPumpsOtherCreaturesAndHandCreaturesPerpetually(t *testing.T) {
	g, me := f140Table(t)
	other := effectstest.B12Creature(g, me.ID, "Ogre", "Creature — Ogre", 3, 3)
	theirs := effectstest.B12Creature(g, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, "Troll", "Creature — Troll", 4, 4)
	inHand := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: inHand, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	spell := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: spell, Name: "Bolt", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	id := f140Push(g, me, "Lae'zel, Primal Warrior", f140LaezelPrimal, "{3}{G}{W}", 3, 6)
	f140Specializes(t, g, id, game.ZoneBattlefield)
	effectstest.PassPriorityAroundTable(t, g)
	for name, want := range map[string]struct {
		id   uuid.UUID
		p, t int
	}{"Ogre": {other, 4, 4}, "Primal": {id, 3, 6}, "Troll": {theirs, 4, 4}, "hand Bear": {inHand, 3, 3}} {
		c, ok := f140Card(g, want.id)
		if !ok || c.CurrentPower() != want.p || c.CurrentToughness() != want.t {
			t.Errorf("%s is %d/%d, want %d/%d", name, c.CurrentPower(), c.CurrentToughness(), want.p, want.t)
		}
	}
	// The change is on the card: it follows it to the battlefield.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, inHand); err != nil {
		t.Fatalf("move: %v", err)
	}
	if c, _ := f140Card(g, inHand); c.CurrentPower() != 3 {
		t.Errorf("the hand creature is %d power on the battlefield, want 3", c.CurrentPower())
	}
}

func TestF140KarlachSpellragerReturnsFromTheGraveyardAndSeeksASpell(t *testing.T) {
	g, me := f140Table(t)
	me.Hand.Cards = nil
	effectstest.GsSetLibrary(me,
		game.Card{Name: "Big Sorcery", TypeLine: "Sorcery", ManaCost: "{3}{R}"},
		game.Card{Name: "Creature", TypeLine: "Creature — Bear", ManaCost: "{1}"},
		game.Card{Name: "Bolt", TypeLine: "Instant", ManaCost: "{R}"})
	id := effectstest.PushGraveyardPermanent(me, "Karlach, Tiefling Spellrager", "Legendary Creature — Tiefling Barbarian", "{1}{U}{R}")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == id {
				me.Graveyard.Cards[i].OracleID = f140KarlachSpellrager
				me.Graveyard.Cards[i].Owner, me.Graveyard.Cards[i].Controller = me.ID, me.ID
				me.Graveyard.Cards[i].Power, me.Graveyard.Cards[i].Toughness = 4, 4
			}
		}
	})
	f140Specializes(t, g, id, game.ZoneGraveyard)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !f140OnBattlefield(g, id) {
		t.Fatal("Karlach did not return to the battlefield")
	}
	var bolt uuid.UUID
	for _, c := range me.Hand.Cards {
		bolt = c.InstanceID
		if c.Name != "Bolt" {
			t.Fatalf("sought %q, want the instant with mana value 3 or less", c.Name)
		}
	}
	if bolt == uuid.Nil {
		t.Fatal("no spell was sought")
	}
	// The card can be cast without paying its mana cost, with an empty pool.
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{Strict: true, AlternativeCost: game.AltCostKeyGrantedCost, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID}}}); err != nil {
		t.Fatalf("free cast of the sought card: %v", err)
	}
	if c, _ := f140Card(g, id); !slices.ContainsFunc(c.Perpetual, func(p game.PerpetualMod) bool { return len(p.Mod.Grants) > 0 }) {
		t.Error("Karlach did not perpetually gain the can't-block ability")
	}
}

func TestF140KarlachZealotMakesAKnightAndPumpsTheTeam(t *testing.T) {
	g, me := f140Table(t)
	other := effectstest.B12Creature(g, me.ID, "Ogre", "Creature — Ogre", 3, 3)
	id := f140Push(g, me, "Karlach, Tiefling Zealot", f140KarlachZealot, "{1}{R}{W}", 4, 4)
	f140Specializes(t, g, id, game.ZoneBattlefield)
	effectstest.PassPriorityAroundTable(t, g)
	toks := f140Tokens(g, me.ID)
	if len(toks) != 1 || !toks[0].HasSubtype("Knight") {
		t.Fatalf("tokens %v, want one Knight", toks)
	}
	if c, _ := f140Card(g, toks[0].InstanceID); c.CurrentPower() != 3 || c.CurrentToughness() != 3 || !game.HasKeyword(&c, "haste") {
		t.Errorf("the Knight is %d/%d, want 3/3 with haste", c.CurrentPower(), c.CurrentToughness())
	}
	if c, _ := f140Card(g, other); c.CurrentPower() != 4 || !game.HasKeyword(&c, "haste") {
		t.Errorf("the Ogre is %d power, want 4 with haste", c.CurrentPower())
	}
}
