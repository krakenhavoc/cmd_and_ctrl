package testso

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal" // registers the "if able" probe
)

const (
	omenMachineOracle = "dbf05c40-7274-4aaa-94d7-1f28cbe15e09"
	omenMurderOracle  = "938b4e2c-88d9-4637-bc00-e228920c9a78"
)

func TestOmenMachineIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(omenMachineOracle)
	if !ok {
		t.Fatal("Omen Machine is not registered")
	}
	if spec.Name != "Omen Machine" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// omenScene puts an Omen Machine under seat 0 and `top` on top of seat 1's
// library, then runs to seat 1's draw step and resolves the trigger.
func omenScene(t *testing.T, top game.Card) (*game.Game, *game.Player, int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Omen Machine", "Artifact", omenMachineOracle, 0, 0)
	top.Owner, top.Controller = opp.ID, opp.ID
	if top.InstanceID == uuid.Nil {
		top.InstanceID = uuid.New()
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	opp.Library.PushTop(top)
	hand := opp.Hand.Size()
	effectstest.AdvanceTo(t, g, game.StepDraw)
	effectstest.PassPriorityAroundTable(t, g)
	return g, opp, hand
}

// "Players can't draw cards" (CR 121.2b) and the land half: the top card is
// exiled and, a land, put onto the battlefield under that player's control.
func TestOmenMachinePutsALandOntoTheBattlefieldAndNobodyDraws(t *testing.T) {
	land := game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"}
	land.InstanceID = uuid.New()
	g, opp, hand := omenScene(t, land)
	if opp.Hand.Size() != hand {
		t.Errorf("hand went from %d to %d: the draw step drew a card", hand, opp.Hand.Size())
	}
	// Exile and the return each make a new object (CR 400.7): find it by name.
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Forest" && c.Controller == opp.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("the land is not on the battlefield under that player's control")
	}
}

// CR 608.2g: "casts it without paying its mana cost if able" is no option.
// The decline is refused while the card can be cast; the cast is free.
func TestOmenMachineMustCastTheCard(t *testing.T) {
	bear := game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", OracleID: "14c8f55d-d177-4c25-a931-ebeb9e6062a0", Power: 2, Toughness: 2}
	bear.InstanceID = uuid.New()
	g, opp, _ := omenScene(t, bear)
	c := effectstest.MustResolutionCastOffer(t, g, opp.ID, game.MayCastKeywordFreeCast, bear.InstanceID)
	if !c.MustCast {
		t.Fatal("the offer is a may, not a must")
	}
	// The enumerator offers the cast and, a cast existing, no decline (#544).
	casts, declines := 0, 0
	for _, m := range legal.EnumerateFor(g, opp.ID) {
		if m.ResolutionCast != c.ID.String() {
			continue
		}
		if m.Type == legal.TypeResolveChoice {
			declines++
		} else {
			casts++
		}
	}
	if casts == 0 || declines != 0 {
		t.Errorf("the enumerator offers %d casts and %d declines, want some and none", casts, declines)
	}
	if err := g.ResolvePendingChoice(c.ID, opp.ID, nil); !errors.Is(err, game.ErrResolutionCastRequired) {
		t.Fatalf("declining a castable card: %v, want ErrResolutionCastRequired", err)
	}
	if err := effectstest.CastThroughResolutionCast(t, g, opp.ID, bear.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("the free cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Grizzly Bears" && c.Controller == opp.ID {
			found = true
		}
	}
	if !found {
		t.Error("the cast creature is not on the battlefield under its caster")
	}
}

// "If able": Murder with no creature to target can't be cast, so the decline
// is the answer and the card stays in exile.
func TestOmenMachineLeavesAnUncastableCardInExile(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: omenMurderOracle}
	murder.InstanceID = uuid.New()
	g, opp, _ := omenScene(t, murder)
	for _, c := range g.Battlefield.Cards {
		if c.IsCreature() {
			t.Fatalf("the scene has a creature (%s); Murder would have a target", c.Name)
		}
	}
	if c := effectstest.ResolutionCastOfferFor(g, opp.ID); c != nil {
		if err := g.ResolvePendingChoice(c.ID, opp.ID, nil); err != nil {
			t.Fatalf("declining a card with no legal cast: %v", err)
		}
	}
	if !g.Exile.Contains(murder.InstanceID) {
		t.Error("the uncast card left exile")
	}
}
