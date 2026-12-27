package testsr

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Copies of a Room (CR 709.5): the copy has both halves and none of the
// original's unlocked designations, so it starts with no name, mana cost or
// rules text and its controller unlocks its doors as any Room's.

const (
	roomCopyAnnexOracle     = "bd388ad9-a47b-4b0b-b94a-8e4343cd3de5"
	roomCopyAniktheaOracle  = "991fd651-0cba-41ee-855a-d01a1a7c8f60"
	roomCopyMetamorphOracle = "340bbe8b-e987-4c3e-ab4e-9dee63e57d4f"
)

// roomCopyAnnex is Unholy Annex // Ritual Chamber: the right door's "When
// you unlock this door, create a 6/6 black Demon" shows which door works.
func roomCopyAnnex(owner uuid.UUID) game.Card {
	return effectstest.RoomsDCard(owner, roomCopyAnnexOracle, "Unholy Annex", "{2}{B}", "Ritual Chamber", "{3}{B}{B}", "B")
}

// roomCopyWantDoors asserts what the permanent shows for its open doors.
func roomCopyWantDoors(t *testing.T, g *game.Game, id uuid.UUID, name string, manaValue, offers int) game.Card {
	t.Helper()
	c := effectstest.LayeredCard(t, g, id)
	if c.Name != name || c.ManaValue() != manaValue {
		t.Errorf("the copy is %q with mana value %d, want %q and %d", c.Name, c.ManaValue(), name, manaValue)
	}
	if got := len(game.UnlockOffers(c)); got != offers {
		t.Errorf("the copy offers %d unlocks, want %d", got, offers)
	}
	return c
}

// roomCopyNewToken makes `make` create one token and returns its ID.
func roomCopyNewToken(t *testing.T, g *game.Game, make func()) uuid.UUID {
	t.Helper()
	before := map[uuid.UUID]bool{}
	for _, c := range g.Battlefield.Cards {
		before[c.InstanceID] = true
	}
	make()
	for _, c := range g.Battlefield.Cards {
		if !before[c.InstanceID] && c.IsToken() {
			return c.InstanceID
		}
	}
	t.Fatal("no token was created")
	return uuid.Nil
}

func roomCopyTokenOf(t *testing.T, g *game.Game, controller, of uuid.UUID) uuid.UUID {
	t.Helper()
	return roomCopyNewToken(t, g, func() {
		g.WithWriteLock(func() {
			ctx := effects.NewContext(g, &game.StackItem{ID: uuid.New(), Controller: controller, SourceCardID: of})
			if err := (effects.CreateTokenCopy{Controller: controller, Copy: of, N: 1}).Apply(ctx); err != nil {
				t.Fatal(err)
			}
		})
	})
}

func TestTokenCopyOfARoomIsALockedRoomItsControllerCanUnlock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	room := roomCopyAnnex(me.ID)
	effectstest.RoomsDCast(t, g, me, room, 0)

	tok := roomCopyTokenOf(t, g, me.ID, room.InstanceID)
	c := roomCopyWantDoors(t, g, tok, "", 0, 2)
	if len(c.Effective().Colors) != 0 || !c.IsToken() || !c.HasSubtype("Room") {
		t.Errorf("the token is %q with colours %v, want a colourless token Room", c.TypeLine, c.Effective().Colors)
	}
	effectstest.RoomsDUnlock(t, g, me, tok, game.DoorRight)
	roomCopyWantDoors(t, g, tok, "Ritual Chamber", 5, 1)
	if n := effectstest.RoomsDCountNamed(g, "Demon"); n != 1 {
		t.Errorf("unlocking the token's right door made %d Demons, want 1", n)
	}
	// The original kept its own door, and only that one.
	roomCopyWantDoors(t, g, room.InstanceID, "Unholy Annex", 3, 1)
}

// Anikthea's "except it's a 3/3 black Zombie creature in addition to its
// other types" is on neither half, so it holds with every door locked, and
// a copy of that token has it too (CR 707.9b).
func TestAniktheaCopiesARoomAsALockedZombieRoom(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	room := roomCopyAnnex(me.ID)
	me.Graveyard.PushTop(room)
	tok := roomCopyNewToken(t, g, func() {
		effectstest.CastCatalogSpell(t, g, "Anikthea, Hand of Erebos", "Legendary Enchantment Creature — Demigod", roomCopyAniktheaOracle, nil)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PickTriggerTarget(t, g, me.ID, room.InstanceID)
		effectstest.PassPriorityAroundTable(t, g)
	})
	zombie := func(id uuid.UUID, name string, mv, offers int) {
		t.Helper()
		c := roomCopyWantDoors(t, g, id, name, mv, offers)
		if !c.IsCreature() || !c.IsEnchantment() || !c.HasSubtype("Zombie") || !c.HasSubtype("Room") ||
			c.CurrentPower() != 3 || c.CurrentToughness() != 3 || !slices.Equal(c.Effective().Colors, []string{"B"}) {
			t.Errorf("the token is a %d/%d %v %q, want a 3/3 black Zombie Room enchantment creature",
				c.CurrentPower(), c.CurrentToughness(), c.Effective().Colors, c.TypeLine)
		}
	}
	zombie(tok, "", 0, 2)
	effectstest.RoomsDUnlock(t, g, me, tok, game.DoorRight)
	zombie(tok, "Ritual Chamber", 5, 1)
	zombie(roomCopyTokenOf(t, g, me.ID, tok), "", 0, 2)

	// Phyrexian Metamorph adds a type as it copies: one shared type line
	// still (CR 709.5a), so its doors work.
	id := effectstest.CastCatalogSpell(t, g, "Phyrexian Metamorph", "Artifact Creature — Phyrexian Shapeshifter", roomCopyMetamorphOracle, nil)
	effectstest.ResolveWithCopyChoice(t, g, tok)
	zombie(id, "", 0, 2)
	if c := effectstest.LayeredCard(t, g, id); !c.IsArtifact() {
		t.Errorf("Phyrexian Metamorph is %q, want an artifact too", c.TypeLine)
	}
	effectstest.RoomsDUnlock(t, g, me, id, game.DoorLeft)
	zombie(id, "Unholy Annex", 3, 1)
}
