package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S9-23 (#6479): Giant Secrets and Tome of Gadwick, the two Alchemy:
// Eldraine spellbooks the lead transcribed from Wizards' gallery.

const (
	s923Curator = "fa642294-f654-461a-834e-1d654365cb6c"
	s923Tome    = "4ea06221-47aa-4e16-8630-7b8039608436"
)

func TestS923CardsAreRegisteredFull(t *testing.T) {
	for _, id := range []string{s923Curator, s923Curator + "#1", s923Tome} {
		s, ok := effects.Lookup(id)
		if !ok || s.Completeness != effects.CompletenessFull || len(s.Caveats) != 0 {
			t.Errorf("%s: registered %v, completeness %v, caveats %v", id, ok, s.Completeness, s.Caveats)
		}
	}
}

// The two lists are the published ones, in the published order, and each
// name has a printed record to conjure from (CheckSpellbook panics if not).
func TestS923SpellbooksAreThePublishedLists(t *testing.T) {
	want := map[string][]string{
		"Giant Secrets": {"All That Glitters", "Ethereal Armor", "Curiosity", "Staggering Insight", "On Serra's Wings", "Curator's Ward",
			"Celestial Mantle", "Metamorphic Alteration", "Aether Tunnel", "Face of Divinity", "Rousing Read", "Take Flight", "Knightly Valor"},
		"Tome of Gadwick": {"Preordain", "Ponder", "Opt", "Consider", "Serum Visions", "Brainstorm", "Thought Scour", "Sleight of Hand",
			"Peek", "Quicken", "Obsessive Search", "Piece It Together"},
	}
	for book, names := range want {
		effects.CheckSpellbook(book)
		if got := effects.Spellbook(book); !slices.Equal(got, names) {
			t.Errorf("%s: %v, want %v", book, got, names)
		}
	}
}

func s923InHand(p *game.Player, book string) []string {
	var out []string
	list := effects.Spellbook(book)
	for _, c := range p.Hand.Cards {
		if slices.Contains(list, c.Name) {
			out = append(out, c.Name)
		}
	}
	return out
}

// Giant Secrets with X = 3 conjures three different cards from its
// spellbook into the hand, and the card goes on an adventure.
func TestS923GiantSecretsConjuresXRandomCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, id := effectstest.HobA6HandAdventure(t, g, s923Curator,
		game.Face{Name: "Stormkeld Curator", ManaCost: "{4}{W}{W}", TypeLine: "Creature — Giant", Power: 6, Toughness: 6},
		game.Face{Name: "Giant Secrets", ManaCost: "{X}{U}{U}", TypeLine: "Instant — Adventure"})
	g.WithWriteLock(func() {
		me.Hand.Cards = slices.DeleteFunc(me.Hand.Cards, func(c game.Card) bool { return c.InstanceID != id })
	})
	effectstest.FillPoolColored(me, "U", 5)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Face: 1, XValue: 3}); err != nil {
		t.Fatalf("cast Giant Secrets: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	got := s923InHand(me, "Giant Secrets")
	if len(got) != 3 || len(slices.Compact(slices.Sorted(slices.Values(got)))) != 3 {
		t.Fatalf("conjured %v, want three different Giant Secrets cards", got)
	}
	effectstest.HobA6WentOnAnAdventure(t, g, id)
}

// The Curator enters and puts the chosen Aura cards from the graveyard and
// the hand onto the battlefield attached to it; an Aura left unchosen and
// a non-Aura are not offered or moved.
func TestS923StormkeldCuratorAttachesAurasFromGraveyardAndHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	aura := func(name, oracle string) game.Card {
		return game.Card{InstanceID: uuid.New(), Name: name, TypeLine: "Enchantment — Aura", ManaCost: "{U}", OracleID: oracle, Owner: me.ID, Controller: me.ID}
	}
	fromGY := aura("Ethereal Armor", "dbba75f5-2404-4bd5-982b-f6c4effa5316")
	fromHand := aura("Curiosity", "223fa044-d387-4884-bf4e-75f1b61c6a46")
	left := aura("Curiosity", "223fa044-d387-4884-bf4e-75f1b61c6a46")
	other := game.Card{InstanceID: uuid.New(), Name: "Shock", TypeLine: "Instant", Owner: me.ID, Controller: me.ID}
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(fromGY)
		me.Hand.PushTop(fromHand)
		me.Hand.PushTop(left)
		me.Hand.PushTop(other)
	})
	curator := effectstest.EnterFromHand(t, g, me.ID, "Stormkeld Curator", "Creature — Giant", s923Curator)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no Aura pick")
	}
	if slices.Contains(pick.ChooseCards, other.InstanceID) || !slices.Contains(pick.ChooseCards, left.InstanceID) {
		t.Fatalf("offered %v", pick.ChooseCards)
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{fromGY.InstanceID, fromHand.InstanceID}); err != nil {
		t.Fatalf("pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{fromGY.InstanceID, fromHand.InstanceID} {
		c := effectstest.FindBattlefieldCardByID(g, id)
		if c == nil || !c.IsAttachedTo(curator) {
			t.Fatalf("Aura %v is not on the battlefield attached to the Curator", id)
		}
	}
	if !me.Hand.Contains(left.InstanceID) || !me.Hand.Contains(other.InstanceID) {
		t.Fatal("an unchosen card moved")
	}
}

// Equipped creature gets +1/+0, and each time it attacks one card from
// Tome of Gadwick's spellbook is conjured into the controller's hand.
func TestS923TomeOfGadwickPumpsAndConjuresOnAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	tome := effectstest.PushCatalogPermanent(g, me.ID, "Tome of Gadwick", "Artifact — Book Equipment", s923Tome, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.FillPoolColored(me, "U", 1)
	effectstest.EquipTo(t, g, me.ID, tome, bear)
	if p := effectstest.EffectivePower(t, g, bear); p != 3 {
		t.Fatalf("equipped power %d, want 3", p)
	}
	before := len(s923InHand(me, "Tome of Gadwick"))
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(s923InHand(me, "Tome of Gadwick")) - before; got != 1 {
		t.Fatalf("conjured %d cards from the Tome's spellbook, want 1", got)
	}
}
