package testsex

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// firestorm_phoenix_test.go — Firestorm Phoenix (Legends, S82 #5639): the
// die-to-hand replacement and the per-card hand lock it declares
// (game/hand_card_lock.go; CR 614.1a, CR 701.20a, CR 611.2a, CR 400.7).

const firestormPhoenixOracle = "5653b40f-c566-4a14-b188-a9268ea36218"

func TestFirestormPhoenixIsRegisteredFull(t *testing.T) {
	def, ok := effects.Lookup(firestormPhoenixOracle)
	if !ok {
		t.Fatal("Firestorm Phoenix is not registered")
	}
	if def.Name != "Firestorm Phoenix" || def.Completeness != effects.CompletenessFull || len(def.Caveats) != 0 {
		t.Errorf("name %q, completeness %v, caveats %v", def.Name, def.Completeness, def.Caveats)
	}
	if !effects.KeywordSliceContains(def.PrintedKeywords, "flying") {
		t.Error("Firestorm Phoenix has no flying")
	}
}

// firestormPhoenixInHand puts the Phoenix in seat 0's hand with its
// printed cost and characteristics.
func firestormPhoenixInHand(me *game.Player) uuid.UUID {
	id := uuid.New()
	me.Hand.PushTop(game.Card{
		InstanceID: id, Name: "Firestorm Phoenix", TypeLine: "Creature — Phoenix", ManaCost: "{4}{R}{R}",
		OracleID: firestormPhoenixOracle, Colors: []string{"R"}, Power: 3, Toughness: 2,
		Owner: me.ID, Controller: me.ID,
	})
	return id
}

// castFirestormPhoenix casts the Phoenix from seat 0's hand, strictly,
// and resolves it.
func castFirestormPhoenix(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID) {
	t.Helper()
	effectstest.ApaMana(me, "R", "R", "C", "C", "C", "C")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast Firestorm Phoenix: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.AnnOnBattlefield(g, id) {
		t.Fatal("Firestorm Phoenix did not resolve onto the battlefield")
	}
}

func firestormPhoenixOnBattlefield(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	id := firestormPhoenixInHand(me)
	castFirestormPhoenix(t, g, me, id)
	return g, me, id
}

// handViewOf is `seat`'s hand as `viewer` sees it, and whether the card
// is in it.
func firestormHandCardView(g *game.Game, viewer, seat, card uuid.UUID) (protocol.CardView, bool) {
	v := protocol.ViewOfGameFor(g, viewer.String())
	for _, s := range v.Seats {
		if s.ID != seat.String() {
			continue
		}
		for _, c := range s.Hand.Cards {
			if c.InstanceID == card.String() {
				return c, true
			}
		}
	}
	return protocol.CardView{}, false
}

func TestFirestormPhoenixReturnsToHandRevealedAndUnplayableInsteadOfDying(t *testing.T) {
	g, me, id := firestormPhoenixOnBattlefield(t)
	opp := g.Seats[1]
	effectstest.Destroy(t, g, id)
	g.RunStateChecksForTest()
	if me.Graveyard.Contains(id) {
		t.Fatal("Firestorm Phoenix died")
	}
	if !me.Hand.Contains(id) {
		t.Fatal("Firestorm Phoenix is not in its owner's hand")
	}

	// CR 701.20a: shown to every player while it lasts.
	if _, ok := firestormHandCardView(g, opp.ID, me.ID, id); !ok {
		t.Error("an opponent can't see the revealed Phoenix in its owner's hand")
	}
	own, ok := firestormHandCardView(g, me.ID, me.ID, id)
	if !ok {
		t.Fatal("the owner can't see their own card")
	}
	if !strings.Contains(own.CantCast, "Firestorm Phoenix") {
		t.Errorf("cant_cast = %q, want the Phoenix's lock", own.CantCast)
	}
	if len(own.KnownBySeats) != len(g.Seats)-1 {
		t.Errorf("known_by_seats = %v, want every other seat", own.KnownBySeats)
	}

	// Its owner can't play it, with the mana to pay.
	effectstest.ApaMana(me, "R", "R", "C", "C", "C", "C")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("cast the locked Phoenix")
	}
	me.ManaPool.EmptyPool()

	// Still locked on the other players' turns; it ends as that player's
	// next turn begins (CR 611.2a).
	effectstest.AdvanceToUpkeepOfSeat(t, g, 3)
	if own, _ := firestormHandCardView(g, me.ID, me.ID, id); own.CantCast == "" {
		t.Error("the Phoenix was unlocked before its owner's next turn")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	if own, _ := firestormHandCardView(g, me.ID, me.ID, id); own.CantCast != "" {
		t.Errorf("the Phoenix is still locked on its owner's next turn: %q", own.CantCast)
	}
	if n := len(g.ScopedEffects); n != 0 {
		t.Errorf("%d scoped records on its owner's next turn, want the lock swept", n)
	}
	effectstest.AdvanceToMain(t, g)
	castFirestormPhoenix(t, g, me, id)
}

func TestFirestormPhoenixReturnsToHandFromLethalDamage(t *testing.T) {
	g, me, id := firestormPhoenixOnBattlefield(t)
	src := effectstest.PushCreatureToBattlefieldForTest(g, g.Seats[1].ID, "Shock Source")
	effectstest.Damage(t, g, src, id, 2)
	g.RunStateChecksForTest()
	if !me.Hand.Contains(id) || me.Graveyard.Contains(id) {
		t.Fatal("lethal damage did not return Firestorm Phoenix to its owner's hand")
	}
	effectstest.ApaMana(me, "R", "R", "C", "C", "C", "C")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("cast the locked Phoenix")
	}
}

// CR 400.7: once the card leaves the hand the lock names nothing; back in
// the hand it is a new object, free to be played.
func TestFirestormPhoenixLockEndsWhenTheCardLeavesTheHand(t *testing.T) {
	g, me, id := firestormPhoenixOnBattlefield(t)
	effectstest.Destroy(t, g, id)
	g.RunStateChecksForTest()
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID},
		game.ZoneRef{Kind: game.ZoneLibrary, Owner: me.ID}, id); err != nil {
		t.Fatalf("hand → library: %v", err)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneLibrary, Owner: me.ID},
		game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, id); err != nil {
		t.Fatalf("library → hand: %v", err)
	}
	if _, ok := firestormHandCardView(g, g.Seats[1].ID, me.ID, id); ok {
		t.Error("the new object is still revealed")
	}
	castFirestormPhoenix(t, g, me, id)
}

// Only a death is replaced: exiled, it stays exiled and locks nothing.
func TestFirestormPhoenixExiledIsNotReturned(t *testing.T) {
	g, me, id := firestormPhoenixOnBattlefield(t)
	effectstest.ExileCreature(t, g, id)
	if me.Hand.Contains(id) {
		t.Fatal("an exiled Phoenix went to its owner's hand")
	}
	if n := len(g.ScopedEffects); n != 0 {
		t.Errorf("%d scoped records after an exile, want 0", n)
	}
}
