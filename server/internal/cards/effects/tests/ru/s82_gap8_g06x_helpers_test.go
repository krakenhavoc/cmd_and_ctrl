package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g06x_helpers_test.go — helpers for the S82 GAP8 batches
// g060–g062 (#6479), the cards of seam S8-34 (prismatic and the other
// digital-only definitions of owner answer Q16).

// g06xTable is a four-seat catalog game in the first seat's main phase.
func g06xTable(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMainOf(t, g, 0)
	return g, g.Seats[0], g.Seats[1]
}

// g06xRegisteredFull fails unless every oracle ID is registered Full under
// its name with no caveats.
func g06xRegisteredFull(t *testing.T, cards map[string]string) {
	t.Helper()
	for oracle, name := range cards {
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

// g06xCreature puts a nontoken creature card with a mana cost onto the
// battlefield under `owner`.
func g06xCreature(g *game.Game, owner uuid.UUID, name, cost string, power, toughness int) uuid.UUID {
	return effectstest.ApaPush(g, owner, owner, game.Card{
		Name: name, TypeLine: "Creature — Test", ManaCost: cost, Power: power, Toughness: toughness,
	})
}

// g06xHand puts a card into p's hand and returns its ID.
func g06xHand(p *game.Player, c game.Card) uuid.UUID {
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	p.Hand.PushTop(c)
	return c.InstanceID
}

// g06xCast casts a card from `caster`'s hand with mana it is handed, then
// lets the table pass until a prompt or an empty stack.
func g06xCast(t *testing.T, g *game.Game, caster *game.Player, id uuid.UUID, mana string, params game.CastSpellParams) {
	t.Helper()
	effectstest.Acrb1AddMana(t, g, caster.ID, mana)
	if err := g.CastSpell(caster.ID, id, params); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// g06xConjured lists the conjured cards named `name` in a zone.
func g06xConjured(z *game.Zone, name string) []game.Card {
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

// g06xOnePrismatic fails unless exactly one conjured card named `name` is
// in the zone and it has prismatic; it returns that card.
func g06xOnePrismatic(t *testing.T, z *game.Zone, name string) game.Card {
	t.Helper()
	dups := g06xConjured(z, name)
	if len(dups) != 1 {
		t.Fatalf("%d conjured %q, want 1", len(dups), name)
	}
	c := dups[0]
	if !game.HasPrismatic(&c) {
		t.Errorf("the conjured %s does not have prismatic", name)
	}
	return c
}

// g06xSettle answers nothing and passes until the stack is empty or a
// prompt is open.
func g06xSettle(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 8; i++ {
		for _, s := range g.Seats {
			effectstest.AnswerOpenOrderingIfAny(t, g, s.ID)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			return
		}
	}
}

// g06xChoosePlayer answers the open "choose a player" option pick owed by
// chooser with `who`.
func g06xChoosePlayer(t *testing.T, g *game.Game, chooser, who uuid.UUID) {
	t.Helper()
	c := effectstest.LatestOptionPickFor(g, chooser)
	if c == nil {
		t.Fatalf("no option pick for %v: %+v", chooser, g.PendingChoices)
	}
	for i, o := range c.PickOptions {
		if o.Player == who {
			effectstest.AnswerOptionPick(t, g, chooser, i)
			return
		}
	}
	t.Fatalf("player %v is not offered: %+v", who, c.PickOptions)
}

// g06xLibrary replaces p's library with the given cards, top first.
func g06xLibrary(p *game.Player, cards ...game.Card) []uuid.UUID {
	p.Library.Cards = nil
	ids := make([]uuid.UUID, len(cards))
	for i := len(cards) - 1; i >= 0; i-- {
		c := cards[i]
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = p.ID, p.ID
		p.Library.PushTop(c)
		ids[i] = c.InstanceID
	}
	return ids
}
