package testsa

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ashiok_genderfear_test.go — S82 GAP12 (#6479): Ashiok, Genderfear's
// deceit counters and its loyalty-as-mana casts, played through the
// engine with the real catalog entry.

const ashiokGenderfearOracle = "addc7c0e-7c68-4189-9335-9f69e6ce36e5"

const ashiokGenderfearLine = "Legendary Planeswalker — Ashiok"

// ashiokDeceit is the counter the card names.
const ashiokDeceit = "deceit"

func TestAshiokGenderfearIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(ashiokGenderfearOracle)
	if !ok || spec.Name != "Ashiok, Genderfear" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// ashiokGenderfearTable is a table at the active player's main phase
// with Ashiok on their battlefield at `loyalty`.
func ashiokGenderfearTable(t *testing.T, loyalty int) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ashiok := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Ashiok, Genderfear", ashiokGenderfearLine, ashiokGenderfearOracle, loyalty)
	return g, me, opp, ashiok
}

// ashiokGenderfearExiled puts a card `owner` owns into exile, with
// `deceit` deceit counters on it, seen by every player.
func ashiokGenderfearExiled(g *game.Game, owner uuid.UUID, name, typeLine, cost string, deceit int) uuid.UUID {
	id := uuid.New()
	known := map[uuid.UUID]bool{}
	for _, p := range g.Seats {
		known[p.ID] = true
	}
	c := game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost,
		Owner: owner, Controller: owner, KnownBy: known}
	if deceit > 0 {
		c.Counters = map[string]int{ashiokDeceit: deceit}
	}
	g.WithWriteLock(func() { g.Exile.PushTop(c) })
	return id
}

func ashiokGenderfearCast(g *game.Game, who *game.Player, id uuid.UUID, pays ...game.LoyaltyPayment) error {
	return g.CastSpell(who.ID, id, game.CastSpellParams{FromZone: "exile", Strict: true, LoyaltyPayments: pays})
}

// +1: the top two cards of each opponent's library go to exile, each with
// a deceit counter; the controller's own library is untouched.
func TestAshiokGenderfearPlusOneExilesTwoFromEachOpponent(t *testing.T) {
	g, me, _, ashiok := ashiokGenderfearTable(t, 4)
	tops := map[uuid.UUID][]uuid.UUID{}
	for _, p := range g.Seats {
		second := effectstest.TopOfLibrary(p, "Second of "+p.Name, "Sorcery", "{1}")
		first := effectstest.TopOfLibrary(p, "Top of "+p.Name, "Instant", "{U}")
		tops[p.ID] = []uuid.UUID{first, second}
	}
	mine := me.Library.Size()
	if err := g.ActivateCatalogAbility(me.ID, ashiok, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("+1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		for _, id := range tops[p.ID] {
			if p.ID == me.ID {
				if effectstest.E2Zone(g, id) != game.ZoneLibrary {
					t.Errorf("my own card left my library")
				}
				continue
			}
			c := effectstest.CardInExile(t, g, id)
			if c.Counters[ashiokDeceit] != 1 {
				t.Errorf("%s: deceit counters = %v, want 1", c.Name, c.Counters)
			}
		}
	}
	if me.Library.Size() != mine {
		t.Errorf("my library has %d cards, want %d", me.Library.Size(), mine)
	}
	if got := effectstest.LoyaltyCount(g, ashiok); got != 5 {
		t.Errorf("loyalty %d, want 5", got)
	}
}

// −3: the target creature is exiled with a deceit counter, and Ashiok's
// controller may then cast it during their turn, paying with loyalty.
func TestAshiokGenderfearMinusThreeThenCastWithLoyalty(t *testing.T) {
	g, me, opp, ashiok := ashiokGenderfearTable(t, 5)
	bear := effectstest.PushCatalogPermanent(g, opp.ID, "Their Bear", "Creature — Bear", "", false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].ManaCost = "{1}{G}"
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = 2, 2
			}
		}
	})
	if err := g.ActivateCatalogAbility(me.ID, ashiok, 1, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatalf("−3: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.CardInExile(t, g, bear)
	if c.Counters[ashiokDeceit] != 1 {
		t.Fatalf("deceit counters = %v, want 1", c.Counters)
	}
	if got := effectstest.LoyaltyCount(g, ashiok); got != 2 {
		t.Fatalf("loyalty %d, want 2", got)
	}

	// {1}{G} with two loyalty and no mana: Ashiok goes to 0 and leaves.
	g.Turn.Step = game.StepPrecombatMain
	if err := ashiokGenderfearCast(g, me, bear, game.LoyaltyPayment{PermanentID: ashiok, Amount: 2}); err != nil {
		t.Fatalf("cast the stolen creature with loyalty: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	got, ok := effectstest.BattlefieldCard(g, bear)
	if !ok || got.Controller != me.ID || got.Owner != opp.ID {
		t.Fatalf("the creature did not resolve under Ashiok's controller: %+v %v", got, ok)
	}
	if got.Counters[ashiokDeceit] != 0 {
		t.Errorf("the deceit counter followed the card out of exile: %v", got.Counters)
	}
	if _, still := effectstest.BattlefieldCard(g, ashiok); still {
		t.Error("Ashiok stayed on the battlefield with no loyalty")
	}
}

// Loyalty from another planeswalker, with mana for the rest; the view
// offers both walkers.
func TestAshiokGenderfearSpendsAnyWalkersLoyaltyWithMana(t *testing.T) {
	g, me, opp, ashiok := ashiokGenderfearTable(t, 4)
	other := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Ashiok, Nightmare Muse", "Legendary Planeswalker — Ashiok", "ebc9ff52-c914-4c48-9d35-0e4cd07741cb", 3)
	spell := ashiokGenderfearExiled(g, opp.ID, "Their Insight", "Sorcery", "{2}{W}{R}", 1)

	v := protocol.ViewOfGameFor(g, me.ID.String())
	var pay *protocol.LoyaltyPayView
	for _, c := range v.Exile.Cards {
		if c.InstanceID == spell.String() {
			if !c.CastableHere {
				t.Error("the view does not offer the deceit card")
			}
			pay = c.LoyaltyPay
		}
	}
	if pay == nil || len(pay.Walkers) != 2 || pay.Max != 4 {
		t.Fatalf("loyalty_pay = %+v, want both walkers and a budget of 4", pay)
	}

	effectstest.FloatForTest(g, me, "W")
	if err := ashiokGenderfearCast(g, me, spell,
		game.LoyaltyPayment{PermanentID: ashiok, Amount: 1},
		game.LoyaltyPayment{PermanentID: other, Amount: 2}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if effectstest.LoyaltyCount(g, ashiok) != 3 || effectstest.LoyaltyCount(g, other) != 1 {
		t.Errorf("loyalty = %d and %d, want 3 and 1", effectstest.LoyaltyCount(g, ashiok), effectstest.LoyaltyCount(g, other))
	}
	if effectstest.E2Zone(g, spell) != game.ZoneStack {
		t.Error("the spell is not on the stack")
	}
}

// What Ashiok does not open: a card its controller owns, a card with no
// deceit counter, a land card (cast, not play), a cast on an opponent's
// turn; and loyalty is not spendable on any other cast.
func TestAshiokGenderfearRefusals(t *testing.T) {
	t.Run("my own card", func(t *testing.T) {
		g, me, _, ashiok := ashiokGenderfearTable(t, 4)
		id := ashiokGenderfearExiled(g, me.ID, "My Spell", "Sorcery", "{U}", 1)
		if err := ashiokGenderfearCast(g, me, id, game.LoyaltyPayment{PermanentID: ashiok, Amount: 1}); err == nil {
			t.Fatal("cast a card I own")
		}
		if effectstest.LoyaltyCount(g, ashiok) != 4 || effectstest.E2Zone(g, id) != game.ZoneExile {
			t.Error("a refused cast paid something")
		}
	})
	t.Run("no deceit counter", func(t *testing.T) {
		g, me, opp, ashiok := ashiokGenderfearTable(t, 4)
		id := ashiokGenderfearExiled(g, opp.ID, "Their Spell", "Sorcery", "{U}", 0)
		if err := ashiokGenderfearCast(g, me, id, game.LoyaltyPayment{PermanentID: ashiok, Amount: 1}); err == nil {
			t.Fatal("cast a card with no deceit counter")
		}
	})
	t.Run("a land card", func(t *testing.T) {
		g, me, opp, _ := ashiokGenderfearTable(t, 4)
		id := ashiokGenderfearExiled(g, opp.ID, "Their Land", "Land", "", 1)
		if err := g.PlayCard(me.ID, id); err == nil {
			t.Fatal("played a land through a cast permission")
		}
		if effectstest.E2Zone(g, id) != game.ZoneExile {
			t.Error("the land left exile")
		}
	})
	t.Run("an opponent's turn", func(t *testing.T) {
		g, me, opp, ashiok := ashiokGenderfearTable(t, 4)
		id := ashiokGenderfearExiled(g, opp.ID, "Their Instant", "Instant", "{U}", 1)
		g.WithWriteLock(func() {
			for i, p := range g.Seats {
				if p.ID == opp.ID {
					g.Turn.ActiveSeat = i
				}
			}
		})
		err := ashiokGenderfearCast(g, me, id, game.LoyaltyPayment{PermanentID: ashiok, Amount: 1})
		if !errors.Is(err, game.ErrSorcerySpeedRequired) {
			t.Fatalf("cast during an opponent's turn: err = %v, want the timing refusal", err)
		}
		if effectstest.LoyaltyCount(g, ashiok) != 4 {
			t.Error("a refused cast spent loyalty")
		}
	})
	t.Run("a hand cast", func(t *testing.T) {
		g, me, _, ashiok := ashiokGenderfearTable(t, 4)
		id := uuid.New()
		g.WithWriteLock(func() {
			me.Hand.PushTop(game.Card{InstanceID: id, Name: "My Instant", TypeLine: "Instant", ManaCost: "{U}", Owner: me.ID, Controller: me.ID})
		})
		err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true,
			LoyaltyPayments: []game.LoyaltyPayment{{PermanentID: ashiok, Amount: 1}}})
		if !errors.Is(err, game.ErrInvalidParam) {
			t.Fatalf("err = %v, want ErrInvalidParam", err)
		}
		if effectstest.LoyaltyCount(g, ashiok) != 4 {
			t.Error("a refused cast spent loyalty")
		}
	})
	t.Run("loyalty never pays {C}", func(t *testing.T) {
		g, me, opp, ashiok := ashiokGenderfearTable(t, 4)
		id := ashiokGenderfearExiled(g, opp.ID, "Their Eldrazi Spell", "Sorcery", "{C}{U}", 1)
		err := ashiokGenderfearCast(g, me, id, game.LoyaltyPayment{PermanentID: ashiok, Amount: 2})
		if !errors.Is(err, game.ErrInvalidParam) {
			t.Fatalf("err = %v, want ErrInvalidParam", err)
		}
		if err := ashiokGenderfearCast(g, me, id, game.LoyaltyPayment{PermanentID: ashiok, Amount: 1}); !errors.Is(err, game.ErrInsufficientMana) {
			t.Fatalf("with no {C} floating: err = %v, want ErrInsufficientMana", err)
		}
		effectstest.FloatForTest(g, me, "C")
		if err := ashiokGenderfearCast(g, me, id, game.LoyaltyPayment{PermanentID: ashiok, Amount: 1}); err != nil {
			t.Fatalf("{C} from the pool, {U} from loyalty: %v", err)
		}
	})
}
