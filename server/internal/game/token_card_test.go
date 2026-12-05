package game

import (
	"testing"

	"github.com/google/uuid"
)

// token_card_test.go — S7-11 (#6479): a "token card" is a card off the
// battlefield and a token on it.

func init() {
	RegisterConjurable(Card{Name: "Test Token Card Skeleton", OracleID: "test-token-card-skeleton", TypeLine: "Creature — Skeleton Warrior", ManaCost: "{1}{B}", Power: 1, Toughness: 1})
	RegisterConjurable(Card{Name: "Test Token Card Gunk", OracleID: "test-token-card-gunk", TypeLine: "Sorcery"})
}

func makeTokenCardsForTest(t *testing.T, g *Game, spec ConjureSpec) []uuid.UUID {
	t.Helper()
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		var err error
		ids, err = g.ConjureForEffect(spec)
		if err != nil {
			t.Fatalf("token cards: %v", err)
		}
	})
	return ids
}

// Four token cards put into a graveyard are cards there: not tokens, not
// swept by CR 704.5d, announced as token cards and not as conjures.
// Returned to the battlefield, one is a token; put back into the
// graveyard, it is a card again and stays.
func TestTokenCardIsACardOffTheBattlefieldAndATokenOnIt(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	before := len(g.Events)
	ids := makeTokenCardsForTest(t, g, ConjureSpec{
		Player: me.ID, Names: []string{"Test Token Card Skeleton", "Test Token Card Skeleton", "Test Token Card Skeleton", "Test Token Card Skeleton"},
		Zone: ZoneGraveyard, TokenCard: true,
	})
	if len(ids) != 4 {
		t.Fatalf("landed %d cards, want 4", len(ids))
	}
	made, conjured := 0, 0
	for _, ev := range g.Events[before:] {
		switch ev.Kind {
		case EventTokenCardCreated:
			made++
			if ev.Label != "Test Token Card Skeleton" || ev.NewZone != ZoneGraveyard || ev.Actor != me.ID || ev.Target != me.ID {
				t.Errorf("event %+v", ev)
			}
		case EventConjured:
			conjured++
		}
	}
	if made != 4 || conjured != 0 {
		t.Errorf("events: %d token-card creations, %d conjures; want 4 and 0", made, conjured)
	}
	g.RunStateChecksForTest()
	if me.Graveyard.Size() != 4 {
		t.Fatalf("graveyard holds %d cards after the state check, want 4", me.Graveyard.Size())
	}
	sk := lookupForTest(t, g, ids[0])
	if sk.IsToken() || !sk.TokenCard || sk.Conjured || !sk.NotFromStartingDeck || sk.Owner != me.ID {
		t.Errorf("token card in a graveyard: token=%v tokenCard=%v conjured=%v notFromDeck=%v owner ok=%v",
			sk.IsToken(), sk.TokenCard, sk.Conjured, sk.NotFromStartingDeck, sk.Owner == me.ID)
	}

	if err := g.MoveCardByID(ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, ZoneRef{Kind: ZoneBattlefield}, ids[0]); err != nil {
		t.Fatalf("return to the battlefield: %v", err)
	}
	if c := lookupForTest(t, g, ids[0]); !c.IsToken() || !c.IsCreature() || c.Effective().Name != "Test Token Card Skeleton" {
		t.Errorf("on the battlefield: token=%v creature=%v name=%q; want a token creature", c.IsToken(), c.IsCreature(), c.Effective().Name)
	}
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, ids[0]); err != nil {
		t.Fatalf("back to the graveyard: %v", err)
	}
	g.RunStateChecksForTest()
	if c := lookupForTest(t, g, ids[0]); c.IsToken() || !c.TokenCard {
		t.Errorf("back in the graveyard: token=%v tokenCard=%v; want a card", c.IsToken(), c.TokenCard)
	}
	if me.Graveyard.Size() != 4 {
		t.Errorf("graveyard holds %d cards, want 4", me.Graveyard.Size())
	}
}

// Token cards shuffled into an opponent's library are that opponent's
// cards (CR 400.3), known to nobody, and the log names who made them. A
// snapshot carries the mark.
func TestTokenCardsIntoAnOpponentsLibrary(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	libBefore := opp.Library.Size()
	before := len(g.Events)
	ids := makeTokenCardsForTest(t, g, ConjureSpec{
		Player: opp.ID, By: me.ID, Names: []string{"Test Token Card Gunk", "Test Token Card Gunk"},
		Zone: ZoneLibrary, TokenCard: true,
	})
	if opp.Library.Size() != libBefore+2 {
		t.Fatalf("library holds %d, want %d", opp.Library.Size(), libBefore+2)
	}
	for _, id := range ids {
		c := lookupForTest(t, g, id)
		if c.Owner != opp.ID || c.IsKnownTo(me.ID) || c.IsKnownTo(opp.ID) || c.IsToken() {
			t.Errorf("card %+v: want owned by the opponent, unknown, not a token", c)
		}
	}
	for _, ev := range g.Events[before:] {
		if ev.Kind == EventTokenCardCreated && (ev.Actor != me.ID || ev.Target != opp.ID) {
			t.Errorf("event actor/target = %v/%v, want me/opponent", ev.Actor, ev.Target)
		}
	}
	_, restored := roundTrip(t, g)
	var c *Card
	restored.WithWriteLock(func() { c = restored.findCardByIDLocked(ids[0]) })
	if c == nil || !c.TokenCard {
		t.Fatal("the restored card is not a token card")
	}
}

// A token card made straight onto the battlefield would be a token, which
// an ordinary token creation makes: refused.
func TestTokenCardOntoTheBattlefieldIsRefused(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		if _, err := g.ConjureForEffect(ConjureSpec{Player: me.ID, Names: []string{"Test Token Card Skeleton"}, Zone: ZoneBattlefield, TokenCard: true}); err != ErrInvalidParam {
			t.Errorf("err = %v, want ErrInvalidParam", err)
		}
	})
}
