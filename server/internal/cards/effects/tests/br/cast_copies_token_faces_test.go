package testsbr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cast_copies_token_faces_test.go: the token a copy of a permanent spell
// becomes (CR 608.3f) is a token on both of its faces, and a Room on both of
// its halves (CR 707.10g, CR 709.5b).

func spellCopyTokenOf(t *testing.T, g *game.Game, me *game.Player, card game.Card) uuid.UUID {
	t.Helper()
	me.Hand.PushTop(card)
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	castCopiesStackCopy(t, g, me, card.InstanceID)
	for i := 0; i < 4 && !effectstest.StackFullyEmpty(g); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.OracleID == card.OracleID && c.InstanceID != card.InstanceID {
			return c.InstanceID
		}
	}
	t.Fatal("the copy made no token")
	return uuid.Nil
}

func TestACopiedRoomSpellsTokenHasDoorsToUnlock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	room := spellCopyTokenOf(t, g, me, effectstest.RoomsDCard(me.ID, "4f70b0ee-c24c-45fa-b878-9ba69266344f", "Smoky Lounge", "{2}{R}", "Misty Salon", "{3}{U}", "R"))
	g.WithWriteLock(func() {
		if doors := g.UnlockedDoorsForEffect(room); doors != 0 {
			t.Errorf("the token entered with doors %b unlocked, want none: a stack copy wasn't cast", doors)
		}
		if err := g.UnlockDoorForEffect(room, game.DoorRight, me.ID); err != nil {
			t.Fatalf("unlock the token's door: %v", err)
		}
	})
	c, _ := effectstest.BattlefieldCard(g, room)
	if c.Unlocked != game.DoorRightUnlocked || c.Name != "Misty Salon" || !c.IsToken() {
		t.Errorf("the token is %q (%s), doors %b, want the token Misty Salon", c.Name, c.TypeLine, c.Unlocked)
	}
}

func TestACopiedDoubleFacedSpellsTokenIsATokenOnBothFaces(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	card := game.Card{InstanceID: uuid.New(), OracleID: uuid.NewString(), Owner: me.ID, Controller: me.ID, Layout: game.LayoutTransform, Faces: []game.Face{
		{Name: "Day Bear", TypeLine: "Creature — Bear", ManaCost: "{G}", Power: 2, Toughness: 2},
		{Name: "Night Bear", TypeLine: "Creature — Werewolf", Power: 3, Toughness: 3},
	}}
	card.SettleImported()
	bear := spellCopyTokenOf(t, g, me, card)
	c, _ := effectstest.BattlefieldCard(g, bear)
	if !c.IsToken() || len(c.Faces) != 2 {
		t.Fatalf("the token is %q with %d faces", c.TypeLine, len(c.Faces))
	}
	c.SetFace(1)
	if c.Name != "Night Bear" || !c.IsToken() {
		t.Errorf("turned over it is %q (%s), want a token still", c.Name, c.TypeLine)
	}
}
