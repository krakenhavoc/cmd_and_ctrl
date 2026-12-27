package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// siege_waits_for_its_trigger_test.go — CR 704.5v and 310.12b: a Siege at
// zero defense stays on the battlefield while its defeated trigger waits,
// so it is exiled from the battlefield and never touches the graveyard.

const (
	vampireHexmageOracle = "fcb2a95b-cef0-4b29-8b2b-538f380aff2b"
	mythosOfIllunaOracle = "42b10f0f-19cd-45d2-a2db-d5463ddc5e5b"
	stifleOracle         = "b3b00911-ece7-4484-bc36-f211ce72b6cc"
)

func offeredTransformedCast(g *game.Game, who uuid.UUID) bool {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceResolutionCast && c.Chooser == who {
			return true
		}
	}
	return false
}

// karsusDefeated is a Siege whose last defense counter four damage has just
// taken off, with its defeated trigger on the stack.
func karsusDefeated(t *testing.T, g *game.Game) (uuid.UUID, [4]*game.Player) {
	t.Helper()
	s := effectstest.PlayersFromActive(g)
	id := effectstest.KarsusProtectedBy(t, g, s[0], s[1])
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(uuid.Nil, id, 4); err != nil {
			t.Fatalf("damage the Siege: %v", err)
		}
	})
	effectstest.Settle(t, g)
	if effectstest.TriggerOnStack(g, id) == nil {
		t.Fatal("the defeated trigger is not on the stack")
	}
	return id, s
}

func wentToTheGraveyard(g *game.Game, id uuid.UUID) bool {
	for _, ev := range g.Events {
		if ev.Kind == game.EventZoneMove && ev.CardID == id && ev.NewZone == game.ZoneGraveyard {
			return true
		}
	}
	return false
}

func defeatsOf(g *game.Game, id uuid.UUID) int {
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventBattleDefeated && ev.CardID == id {
			n++
		}
	}
	return n
}

func TestDefeatedSiegeIsExiledFromTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id, s := karsusDefeated(t, g)
	if effectstest.BattlefieldCardFor(g, id) == nil {
		t.Fatal("the Siege left the battlefield before its defeated trigger resolved")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, id) || !offeredTransformedCast(g, s[0].ID) {
		t.Error("the defeated Siege should be exiled and its back face offered to its controller")
	}
	if wentToTheGraveyard(g, id) {
		t.Error("the Siege went through the graveyard")
	}
	if n := defeatsOf(g, id); n != 1 {
		t.Errorf("defeated %d times, want once", n)
	}
}

// A Siege destroyed in response is a new object in the graveyard (CR 400.7):
// the trigger exiles nothing and nothing is cast.
func TestSiegeDestroyedInResponseIsNotCastTransformed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id, s := karsusDefeated(t, g)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(id); err != nil {
			t.Fatalf("destroy the Siege: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.InExile(g, id) || offeredTransformedCast(g, s[0].ID) {
		t.Error("a Siege destroyed in response was exiled and offered")
	}
	if !s[0].Graveyard.Contains(id) {
		t.Error("the destroyed Siege should be in its owner's graveyard")
	}
}

// With its trigger countered, the Siege goes to the graveyard at the next
// check and is not defeated again.
func TestSiegeWithItsTriggerCounteredGoesToTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id, s := karsusDefeated(t, g)
	trig := effectstest.TriggerOnStack(g, id)
	stifle := uuid.New()
	s[0].Hand.PushTop(game.Card{InstanceID: stifle, Name: "Stifle", TypeLine: "Instant", OracleID: stifleOracle, Owner: s[0].ID, Controller: s[0].ID})
	if err := g.CastSpell(s[0].ID, stifle, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: trig.ID}}}); err != nil {
		t.Fatalf("cast Stifle: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !s[0].Graveyard.Contains(id) {
		t.Error("the Siege should be in its owner's graveyard")
	}
	if n := defeatsOf(g, id); n != 1 {
		t.Errorf("defeated %d times, want once", n)
	}
}

// Vampire Hexmage's "remove all counters from target permanent" defeats a
// Siege as damage does.
func TestVampireHexmageDefeatsASiege(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	s := effectstest.PlayersFromActive(g)
	id := effectstest.KarsusProtectedBy(t, g, s[0], s[1])
	effectstest.AdvanceToMain(t, g)
	hex := effectstest.PushCatalogPermanent(g, s[0].ID, "Vampire Hexmage", "Creature — Vampire Shaman", vampireHexmageOracle, false)
	if err := g.ActivateCatalogAbility(s[0].ID, hex, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: id}}}); err != nil {
		t.Fatalf("activate Vampire Hexmage: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, id) || !offeredTransformedCast(g, s[0].ID) {
		t.Error("the defeated Siege should be exiled and its back face offered to its controller")
	}
}

// Mythos of Illuna's token copy of a Siege is exiled when it is defeated, and
// a token can't be cast.
func TestDefeatedTokenCopyOfASiegeIsNotCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	s := effectstest.PlayersFromActive(g)
	id := effectstest.KarsusProtectedBy(t, g, s[0], s[1])
	effectstest.CastCatalogSpell(t, g, "Mythos of Illuna", "Sorcery", mythosOfIllunaOracle, []game.TargetRef{{Kind: game.TargetCard, ID: id}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerProtectorPrompt(t, g, s[0].ID, s[1].ID)
	effectstest.PassPriorityAroundTable(t, g)
	token := uuid.Nil
	for _, c := range g.Battlefield.Cards {
		if c.IsBattle() && c.IsToken() {
			token = c.InstanceID
		}
	}
	if token == uuid.Nil {
		t.Fatal("no token copy of the Siege")
	}
	effectstest.DefeatBattle(t, g, token, 4)
	if offeredTransformedCast(g, s[0].ID) {
		t.Error("a token was offered as a cast")
	}
	if effectstest.BattlefieldCardFor(g, token) != nil {
		t.Error("the defeated token is still on the battlefield")
	}
}
