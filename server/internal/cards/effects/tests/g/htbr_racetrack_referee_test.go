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

const htbrOracle = "f1585bd1-5871-4dea-9bdd-587dbccd5931"

func TestHtbrRacetrackRefereeIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(htbrOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered=%v completeness=%v caveats=%v", ok, spec.Completeness, spec.Caveats)
	}
}

// htbrTable puts Htbr under an OPPONENT ("players" is every player) and a
// Nulldrifter in my hand, in my main phase.
func htbrTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, opp.ID, "Htbr, Racetrack Referee", "Legendary Creature — Homunculus", htbrOracle, 2, 2)
	id := effectstest.PutInHand(me, game.Card{Name: "Nulldrifter", TypeLine: "Creature — Eldrazi Elemental",
		OracleID: effectstest.NulldrifterOracle, ManaCost: "{7}", Power: 4, Toughness: 4})
	effectstest.ToMain(t, g)
	return g, me, id
}

func htbrOffersCast(g *game.Game, seat, card uuid.UUID) bool {
	for _, m := range legal.EnumerateFor(g, seat) {
		if m.Type == legal.TypeCastSpell && strings.Contains(string(m.Params), card.String()) {
			return true
		}
	}
	return false
}

func TestHtbrRefusesAnAlternativeCost(t *testing.T) {
	g, me, id := htbrTable(t)
	err := g.CastSpell(me.ID, id, game.CastSpellParams{AlternativeCost: "evoke"})
	if !errors.Is(err, game.ErrCantCast) {
		t.Fatalf("evoke under Htbr: %v, want ErrCantCast", err)
	}
	if !me.Hand.Contains(id) {
		t.Fatal("the refused card left the hand")
	}
	// The printed cost is still fine.
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("a cast paying the mana cost: %v", err)
	}
}

// A permission that casts the card without paying its mana cost (a {0}
// price) is refused, by the engine and by the move enumerator alike; one
// that only lets the card be cast from exile, paying its cost, is not.
func TestHtbrRefusesACastWithoutPayingTheManaCost(t *testing.T) {
	g, me, _ := htbrTable(t)
	free := uuid.New()
	paid := uuid.New()
	g.WithWriteLock(func() {
		for _, id := range []uuid.UUID{free, paid} {
			g.Exile.PushTop(game.Card{InstanceID: id, Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}",
				OracleID: effectstest.SocB7GrizzlyBearsOracle, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		}
		base := game.CastPermission{Player: me.ID, Duration: g.UntilEndOfTurnDuration(), SourceName: "Test", Label: "Test — cast it"}
		withCost := base
		withCost.Cost = "{0}"
		g.GrantCastPermissionOverCardForEffect(free, withCost)
		g.GrantCastPermissionOverCardForEffect(paid, base)
	})
	if htbrOffersCast(g, me.ID, free) {
		t.Error("the enumerator offers the free cast Htbr forbids")
	}
	if err := g.CastSpell(me.ID, free, game.CastSpellParams{FromZone: "exile"}); !errors.Is(err, game.ErrCantCast) {
		t.Fatalf("a cast without paying its mana cost: %v, want ErrCantCast", err)
	}
	if err := g.CastSpell(me.ID, paid, game.CastSpellParams{FromZone: "exile"}); err != nil {
		t.Fatalf("a cast from exile paying its mana cost: %v", err)
	}
	// With Htbr gone, the free cast is a move again: the refusal was his.
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		if _, err := g.Battlefield.Remove(effectstest.FindBattlefieldByName(g, "Htbr, Racetrack Referee")); err != nil {
			t.Fatalf("remove Htbr: %v", err)
		}
	})
	if !htbrOffersCast(g, me.ID, free) {
		t.Error("without Htbr the free cast is still not offered")
	}
}
