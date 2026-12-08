package testst

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_kami_knight_test.go — The Kami Knight (S82 seam S10-14, #6479), on
// the owner's Q27 reading: other creatures you control gain the power and
// toughness raises and the abilities of Equipment attached to the Knight,
// not its penalties; and goad does nothing to creatures you control.

const (
	kamiKnightOracle   = "192882de-ff15-4a01-abfd-fdbf01defe5b"
	kamiBattlegear     = "b81fed36-07c4-4903-b5b4-24e62d2ce239" // +4/-1
	kamiLoxodonHammer  = "dba35ac5-7ad3-488a-a006-6b9a1d54eea5" // +3/+0, trample, lifelink
	kamiKnightTypeLine = "Legendary Creature — Spirit Warrior"
)

func kamiSetup(t *testing.T) (g *game.Game, me, opp *game.Player, knight, bear uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	knight = effectstest.PushCatalogPermanent(g, me.ID, "The Kami Knight", kamiKnightTypeLine, kamiKnightOracle, false)
	bear = effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	return g, me, opp, knight, bear
}

func kamiPT(t *testing.T, g *game.Game, id uuid.UUID) (int, int) {
	t.Helper()
	return effectstest.EffectivePower(t, g, id), effectstest.EffectiveToughness(t, g, id)
}

func TestKamiKnightIsFullWithItsQ27Reading(t *testing.T) {
	spec, ok := effects.Lookup(kamiKnightOracle)
	if !ok {
		t.Fatal("The Kami Knight is not registered")
	}
	if spec.Completeness != effects.CompletenessFull || !spec.CaveatIsReading || len(spec.Caveats) != 1 {
		t.Errorf("completeness %v, reading %v, caveats %v; want Full with one reading caveat", spec.Completeness, spec.CaveatIsReading, spec.Caveats)
	}
}

// Loxodon Warhammer on the Knight: the Bear gets +3/+0, trample and
// lifelink; an opponent's creature gets nothing; the Knight gets it once.
func TestKamiKnightSharesEquipmentBonuses(t *testing.T) {
	g, me, opp, knight, bear := kamiSetup(t)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	hammer := effectstest.PushCatalogPermanent(g, me.ID, "Loxodon Warhammer", "Artifact — Equipment", kamiLoxodonHammer, false)
	kp, kt := kamiPT(t, g, knight)
	if p, tough := kamiPT(t, g, bear); p != 2 || tough != 2 {
		t.Fatalf("the Bear is %d/%d before any Equipment is attached", p, tough)
	}
	effectstest.AttachForTest(t, g, hammer, knight)

	if p, tough := kamiPT(t, g, knight); p != kp+3 || tough != kt {
		t.Errorf("the Knight is %d/%d, want %d/%d", p, tough, kp+3, kt)
	}
	if p, tough := kamiPT(t, g, bear); p != 5 || tough != 2 {
		t.Errorf("the Bear is %d/%d, want 5/2", p, tough)
	}
	for _, kw := range []string{"trample", "lifelink"} {
		if !effectstest.EffectiveAbilitiesContain(t, g, bear, kw) {
			t.Errorf("the Bear lacks %s", kw)
		}
		if effectstest.EffectiveAbilitiesContain(t, g, theirs, kw) {
			t.Errorf("an opponent's creature gained %s", kw)
		}
	}
	if p, tough := kamiPT(t, g, theirs); p != 2 || tough != 2 {
		t.Errorf("their Bear is %d/%d, want 2/2", p, tough)
	}

	// Moved to the Bear: the Knight is not equipped, so nothing is shared,
	// and the Bear has the Warhammer's effect once.
	effectstest.AttachForTest(t, g, hammer, bear)
	if p, tough := kamiPT(t, g, bear); p != 5 || tough != 2 {
		t.Errorf("the Bear wearing the Warhammer is %d/%d, want 5/2 (once)", p, tough)
	}
	if p, tough := kamiPT(t, g, knight); p != kp || tough != kt {
		t.Errorf("the unequipped Knight is %d/%d, want %d/%d", p, tough, kp, kt)
	}
}

// Barbed Battlegear's +4/-1: the -1 is a penalty, so the Bear gets +4/+0.
func TestKamiKnightSharesOnlyTheBonusHalf(t *testing.T) {
	g, me, _, knight, bear := kamiSetup(t)
	gear := effectstest.PushCatalogPermanent(g, me.ID, "Barbed Battlegear", "Artifact — Equipment", kamiBattlegear, false)
	kp, kt := kamiPT(t, g, knight)
	effectstest.AttachForTest(t, g, gear, knight)
	if p, tough := kamiPT(t, g, knight); p != kp+4 || tough != kt-1 {
		t.Errorf("the Knight is %d/%d, want %d/%d", p, tough, kp+4, kt-1)
	}
	if p, tough := kamiPT(t, g, bear); p != 6 || tough != 2 {
		t.Errorf("the Bear is %d/%d, want 6/2 (+4/+0, no -1)", p, tough)
	}
}

// A Knight that loses all its abilities shares nothing and protects no one.
func TestKamiKnightSilencedSharesNothing(t *testing.T) {
	g, me, _, knight, bear := kamiSetup(t)
	gear := effectstest.PushCatalogPermanent(g, me.ID, "Bonesplitter", "Artifact — Equipment", "452e3f5f-ce17-4682-966b-5cc100210aee", false)
	kp, _ := kamiPT(t, g, knight)
	effectstest.AttachForTest(t, g, gear, knight)
	if p, _ := kamiPT(t, g, bear); p != 4 {
		t.Fatalf("the Bear has power %d, want 4", p)
	}
	g.WithWriteLock(func() {
		c := g.Battlefield.Cards[slices.IndexFunc(g.Battlefield.Cards, func(c game.Card) bool { return c.InstanceID == knight })]
		g.RegisterScopedEffectForEffect(uuid.Nil, []game.AffectedObject{game.PinObject(c.InstanceID, c.EnteredBattlefieldAt)},
			[]game.Mod{game.LoseAllAbilitiesMod()}, g.UntilEndOfTurnDuration(), "loses all abilities")
		g.RecomputeLayersIfStaleLocked()
	})
	if p, _ := kamiPT(t, g, bear); p != 2 {
		t.Errorf("the Bear has power %d under a silenced Knight, want 2", p)
	}
	if p, _ := kamiPT(t, g, knight); p != kp+2 {
		t.Errorf("the silenced Knight has power %d, want %d (its own Bonesplitter)", p, kp+2)
	}
}

// "Creatures you control can't be goaded": a goad on your creature does
// nothing while the Knight is here, and an opponent's creature is goaded
// as usual.
func TestKamiKnightYourCreaturesCantBeGoaded(t *testing.T) {
	g, me, opp, knight, bear := kamiSetup(t)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		g.GoadForEffect(bear, opp.ID)
		g.GoadForEffect(theirs, me.ID)
		g.RecomputeLayersIfStaleLocked()
	})
	c := effectstest.LayeredCard(t, g, bear)
	if c.Goaded() || c.IsGoadedBy(opp.ID) || len(c.AllGoaders()) != 0 {
		t.Errorf("your Bear is goaded under the Knight: goaders %v", c.AllGoaders())
	}
	o := effectstest.LayeredCard(t, g, theirs)
	if !o.Goaded() {
		t.Error("an opponent's creature was not goaded")
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	refusal := func() *game.AttackRequirementError {
		var r *game.AttackRequirementError
		g.WithWriteLock(func() {
			g.RecomputeLayersIfStaleLocked()
			r = g.AttackRequirementsUnmetForEffect()
		})
		return r
	}
	if r := refusal(); r != nil {
		t.Errorf("declaring no attackers is refused under the Knight: %v", r)
	}

	// The goad has not ended; with the Knight gone it applies again.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, knight); err != nil {
		t.Fatalf("move the Knight: %v", err)
	}
	if c := effectstest.LayeredCard(t, g, bear); !c.IsGoadedBy(opp.ID) {
		t.Error("the Bear is not goaded once the Knight is gone")
	}
	if r := refusal(); r == nil {
		t.Error("the goaded Bear may stay home once the Knight is gone")
	}
}
