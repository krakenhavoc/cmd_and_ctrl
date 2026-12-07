package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// prismatic_test.go — S8-34 (#6479): a card that perpetually gained
// prismatic may be cast with mana of any type (prismatic.go).

func prismaticHandCard(t *testing.T, g *Game, p *Player, cost string, prismatic bool) uuid.UUID {
	t.Helper()
	c := NewCard("Prismatic Test Seer", p.ID)
	c.TypeLine = "Creature — Human Wizard"
	c.ManaCost = cost
	c.Power, c.Toughness = 2, 2
	p.Hand.PushTop(c)
	if prismatic {
		g.WithWriteLock(func() {
			if err := g.GainKeywordPerpetuallyForEffect(c.InstanceID, KeywordPrismatic); err != nil {
				t.Fatalf("gain prismatic: %v", err)
			}
		})
	}
	return c.InstanceID
}

// Three black mana pays {1}{W}{C} for a prismatic spell, colourless
// included, and not for the same card without it.
func TestPrismaticSpellIsCastWithManaOfAnyType(t *testing.T) {
	for _, tc := range []struct {
		name      string
		prismatic bool
	}{{"prismatic", true}, {"plain", false}} {
		t.Run(tc.name, func(t *testing.T) {
			g := newActiveGame(t)
			me := g.Seats[0]
			toMainPhase(t, g)
			id := prismaticHandCard(t, g, me, "{1}{W}{C}", tc.prismatic)
			me.ManaPool.AddMana(ManaToken{Color: "B"}, ManaToken{Color: "B"}, ManaToken{Color: "B"})
			err := g.CastSpell(me.ID, id, CastSpellParams{Strict: true})
			if !tc.prismatic {
				var short *InsufficientManaError
				if !errors.As(err, &short) {
					t.Fatalf("cast: %v, want insufficient mana without prismatic", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("cast: %v", err)
			}
			if !g.Stack.Contains(id) {
				t.Error("the prismatic spell is not on the stack")
			}
			if len(me.ManaPool) != 0 {
				t.Errorf("pool after the cast: %v, want empty", me.ManaPool)
			}
		})
	}
}

// Prismatic is a perpetual keyword: it follows the card out of a hand and
// back, and the auto-tapper pays a prismatic spell with Swamps.
func TestPrismaticFollowsTheCardAndTheAutoTapperPaysIt(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	toMainPhase(t, g)
	id := prismaticHandCard(t, g, me, "{G}{U}", true)
	g.WithWriteLock(func() {
		if _, err := MoveCard(me.Hand, me.Graveyard, id); err != nil {
			t.Fatalf("move: %v", err)
		}
		if _, err := MoveCard(me.Graveyard, me.Hand, id); err != nil {
			t.Fatalf("move back: %v", err)
		}
	})
	var c *Card
	for i := range me.Hand.Cards {
		if me.Hand.Cards[i].InstanceID == id {
			c = &me.Hand.Cards[i]
		}
	}
	if c == nil || !HasPrismatic(c) {
		t.Fatal("the card lost prismatic between zones")
	}
	pushUntappedLands(t, g, me, 2, "Basic Land — Swamp")
	if err := g.CastSpell(me.ID, id, CastSpellParams{AutoTap: true}); err != nil {
		t.Fatalf("cast with two Swamps: %v", err)
	}
	if !g.Stack.Contains(id) {
		t.Error("the prismatic spell is not on the stack")
	}
}

// Prismatic widens only the spell's cast: a snow {S} still needs a snow
// source (CR 107.4h), and the price shown is the printed one.
func TestPrismaticKeepsSnowAndThePrintedCost(t *testing.T) {
	cost, err := ParseCost("{S}{U}")
	if err != nil {
		t.Fatal(err)
	}
	c := NewCard("Prismatic Snow Test", uuid.New())
	c.PerpetualKeywords = []string{KeywordPrismatic}
	c.stampPrinted()
	got := prismaticCost(c, cost)
	for _, r := range got.Required {
		if r.SourceOnly() && r.AnyMana {
			t.Errorf("a snow {S} was widened: %+v", r)
		}
	}
	if got.String() != cost.String() {
		t.Errorf("price %q, want the printed %q", got.String(), cost.String())
	}
	if kw, ok := CanonicalKeyword("Prismatic"); !ok || kw != KeywordPrismatic {
		t.Error("prismatic is not a canonical keyword")
	}
}
