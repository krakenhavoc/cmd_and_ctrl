package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_offspring_8488_test.go — #8488: the offspring
// Zinnia, Valley's Voice gives a creature spell ("create a token that's a
// copy of it, except it's 1/1", CR 702.175a) declares a footprint
// (game.FootprintCreateTokenCopyOfSource). A Hanged Executioner cast with
// it makes two triggers, its own Spirit and the copy, the same in either
// order, and the copy's own "When this enters" Spirit resolves right
// after the copy is made. Before, the batch asked "The game can't yet
// compare Hanged Executioner's trigger with the others".

const (
	o8488Zinnia            = "d8c16a3a-dd9d-410c-a5d5-06339a89970f"
	o8488HangedExecutioner = "6ff4ff67-ad08-447f-a112-1a071c1474a4"
	o8488BladeSplicer      = "194166ad-0179-42a3-86b9-ba7f322ec576"
	o8488JackedRabbit      = "5a343a5f-3f9b-43c3-8532-8391de7a5443"
)

// The keyed footprint names the body effects registers, by its on-disk
// name.
func TestGrantedOffspringFootprintKeyNamesItsBody(t *testing.T) {
	fp := game.KeyedBodyFootprint(effects.GrantedOffspringTokenBodyKey)
	if len(fp) != 1 || fp[0].Kind != game.FootprintCreateTokenCopyOfSource {
		t.Fatalf("granted offspring's body declares %+v, want one token copy of its source", fp)
	}
	if effects.GrantedOffspringTokenBodyKey != "offspring/granted-token" {
		t.Fatalf("granted offspring's body is %q, which keyedBodyFootprints does not name", effects.GrantedOffspringTokenBodyKey)
	}
}

// o8488Cast puts a catalog creature card in me's hand, floats its cost
// and offspring's {2}, and casts it with offspring paid, x its X. It
// passes priority until the spell has resolved and its enters triggers
// wait to be put on the stack or ordered.
func o8488Cast(t *testing.T, g *game.Game, me *game.Player, name, typeLine, cost, oracle string, p, tough, x int) uuid.UUID {
	t.Helper()
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle,
			Power: p, Toughness: tough, Colors: []string{"W"}, Owner: me.ID, Controller: me.ID})
	})
	mana := "{W}{W}{W}{W}{W}"
	for i := 0; i < x; i++ {
		mana += "{W}"
	}
	effectstest.FloatMana(t, g, me, mana)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{OptionalCosts: []int{0}, XValue: x, Strict: true}); err != nil {
		t.Fatalf("cast %s with offspring: %v", name, err)
	}
	for i := 0; i < 8 && !g.Battlefield.Contains(id); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !g.Battlefield.Contains(id) {
		t.Fatalf("%s did not resolve", name)
	}
	return id
}

func TestGrantedOffspringBesideItsCreaturesOwnTokenDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Zinnia, Valley's Voice", "Legendary Creature — Bird Bard", o8488Zinnia, false)
	o8488Cast(t, g, me, "Hanged Executioner", "Creature — Spirit", "{2}{W}", o8488HangedExecutioner, 1, 1, 0)
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("a trigger-order prompt opened: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	tokens, cards := effectstest.CopiesOnBattlefield(g, "Hanged Executioner")
	if len(tokens) != 1 || len(cards) != 1 {
		t.Fatalf("%d token and %d card Executioners, want 1 and 1", len(tokens), len(cards))
	}
	spirits := 0
	g.ReadSnapshot(func() {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.IsToken() && c.HasSubtype("Spirit") && c.Name != "Hanged Executioner" {
				spirits++
			}
		}
	})
	if spirits != 2 {
		t.Errorf("%d Spirit tokens, want 2: one from the card and one from its copy", spirits)
	}
}

// Jacked Rabbit cast for X = 5 with offspring: ravenous's draw beside the
// copy, which enters with no counters and draws nothing (it was not cast).
func TestGrantedOffspringBesideRavenousDrawDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Zinnia, Valley's Voice", "Legendary Creature — Bird Bard", o8488Zinnia, false)
	hand := len(me.Hand.Cards)
	o8488Cast(t, g, me, "Jacked Rabbit", "Creature — Rabbit Warrior", "{X}{1}{W}", o8488JackedRabbit, 1, 2, 5)
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("a trigger-order prompt opened: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := len(me.Hand.Cards); got != hand+1 {
		t.Errorf("hand went %d → %d, want one ravenous draw (the copy draws none)", hand, got)
	}
	tokens, _ := effectstest.CopiesOnBattlefield(g, "Jacked Rabbit")
	if len(tokens) != 1 {
		t.Fatalf("%d token Rabbits, want 1", len(tokens))
	}
}

// Where the copy carries a static, it still asks: Blade Splicer's copy
// gives Golems first strike as it enters, which the check can't yet
// compare with what the rest of the batch reads.
func TestGrantedOffspringOfACreatureWithAStaticStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Zinnia, Valley's Voice", "Legendary Creature — Bird Bard", o8488Zinnia, false)
	o8488Cast(t, g, me, "Blade Splicer", "Creature — Phyrexian Human Artificer", "{2}{W}", o8488BladeSplicer, 1, 1, 0)
	if c := effectstest.TriggerOrderPrompt(g); c == nil {
		t.Fatal("offspring of Blade Splicer, whose copy brings a static, must still ask")
	}
}

// The step's own reading: it reads its source and enters one nonland
// token under its controller.
func TestTokenCopyOfSourceDeclaresItsEntry(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	src := effectstest.PushBattlefieldCreature(g, me.ID)
	var source game.Card
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == src {
			source = c
		}
	}
	item := game.NewTriggeredItem(&source, "probe")
	item.ID = uuid.New()
	var d game.FootprintDeclaration
	var ok bool
	g.WithWriteLock(func() {
		d, ok = g.FootprintDeclarationForTest(item, game.FootprintStep{Kind: game.FootprintCreateTokenCopyOfSource, N: 1})
	})
	if !ok {
		t.Fatal("the check refuses a copy of a vanilla creature")
	}
	if !d.Reads[src] || !d.Emits[game.EventETB] || !d.Emits[game.EventTokenCreated] || len(d.Entries) != 1 || d.Entries[0].Controller != me.ID {
		t.Errorf("declaration %+v: want the source read and one token entering under %s", d, me.ID)
	}
}
