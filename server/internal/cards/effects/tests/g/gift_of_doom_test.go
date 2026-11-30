package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const giftOfDoomOracle = "2dd1450e-902e-480a-9c42-1c47549d2eeb"

func TestGiftOfDoomIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(giftOfDoomOracle)
	if !ok || spec.Name != "Gift of Doom" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// doomTable casts Gift of Doom face down for {3} and resolves it, beside a
// fodder creature and a host creature of the active player's.
func doomTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	var fodder, host uuid.UUID
	g.WithWriteLock(func() {
		for _, name := range []string{"Fodder", "Host"} {
			c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
			g.Battlefield.PushTop(c)
			if name == "Fodder" {
				fodder = c.InstanceID
			} else {
				host = c.InstanceID
			}
		}
	})
	gift := effectstest.RfdHandCard(me, "Gift of Doom", "Enchantment — Aura", "{4}{B}", giftOfDoomOracle, 0, 0)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.CastSpell(me.ID, gift, game.CastSpellParams{AlternativeCost: "morph", Strict: true}); err != nil {
		t.Fatalf("cast face down: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, gift)
	if !ok || !c.FaceDown {
		t.Fatalf("the face-down Gift is not on the battlefield: %v %+v", ok, c.FaceDownKind)
	}
	return g, me, gift, fodder, host
}

func turnDoomUp(g *game.Game, me *game.Player, gift uuid.UUID, params game.SpecialActionParams) error {
	params.Strict = true
	return g.PerformSpecialAction(me.ID, gift, game.SpecialActionTurnFaceUp, params)
}

// Morph—Sacrifice another creature: the named creature is sacrificed, the
// Gift turns face up, and as it does it is attached to the creature
// chosen, which gains deathtouch and indestructible.
func TestGiftOfDoomTurnsUpBySacrificeAndAttaches(t *testing.T) {
	g, me, gift, fodder, host := doomTable(t)
	if err := turnDoomUp(g, me, gift, game.SpecialActionParams{SacrificeID: fodder, AttachID: host}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	if !me.Graveyard.Contains(fodder) {
		t.Fatal("the creature was not sacrificed")
	}
	a, ok := effectstest.BattlefieldCard(g, gift)
	if !ok || a.FaceDown || !a.IsAttachedTo(host) {
		t.Fatalf("Gift on battlefield %v, face down %v, attached to host %v", ok, a.FaceDown, a.IsAttachedTo(host))
	}
	h, _ := effectstest.BattlefieldCard(g, host)
	if !game.HasKeyword(&h, "deathtouch") || !game.HasKeyword(&h, "indestructible") {
		t.Fatal("the enchanted creature lacks deathtouch or indestructible")
	}
}

// "You may": declined, the Aura turns up unattached and the state-based
// actions put it into its owner's graveyard (CR 704.5m).
func TestGiftOfDoomUnattachedGoesToTheGraveyard(t *testing.T) {
	g, me, gift, fodder, _ := doomTable(t)
	if err := turnDoomUp(g, me, gift, game.SpecialActionParams{SacrificeID: fodder}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	if !me.Graveyard.Contains(gift) {
		t.Fatal("an unattached Aura stayed on the battlefield")
	}
}

// The refusals: no sacrifice named, the Gift itself as the sacrifice, the
// sacrificed creature as the host, an opponent's creature to sacrifice.
// Nothing is paid by a refused action.
func TestGiftOfDoomRefusesWhatCannotPay(t *testing.T) {
	g, me, gift, fodder, host := doomTable(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := uuid.New()
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(game.Card{InstanceID: theirs, Name: "Theirs", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	})
	for name, params := range map[string]game.SpecialActionParams{
		"no sacrifice":             {},
		"itself":                   {SacrificeID: gift},
		"the sacrificed as host":   {SacrificeID: fodder, AttachID: fodder},
		"an opponent's creature":   {SacrificeID: theirs},
		"the Gift as its own host": {SacrificeID: fodder, AttachID: gift},
	} {
		if err := turnDoomUp(g, me, gift, params); err == nil {
			t.Fatalf("%s: turned face up", name)
		}
	}
	for _, id := range []uuid.UUID{fodder, host, theirs} {
		if !g.Battlefield.Contains(id) {
			t.Fatal("a refused action sacrificed something")
		}
	}
	if c, _ := effectstest.BattlefieldCard(g, gift); !c.FaceDown {
		t.Fatal("a refused action turned the Gift up")
	}
}

// With no other creature to sacrifice the action is not offered at all.
func TestGiftOfDoomIsNotOfferedWithNothingToSacrifice(t *testing.T) {
	g, me, gift, fodder, host := doomTable(t)
	for _, id := range []uuid.UUID{fodder, host} {
		if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, id); err != nil {
			t.Fatalf("clear the board: %v", err)
		}
	}
	if err := turnDoomUp(g, me, gift, game.SpecialActionParams{}); err == nil {
		t.Fatal("turned face up with nothing to sacrifice")
	}
}
