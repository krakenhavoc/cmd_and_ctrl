package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f171_test.go — gap7 batches f171 and f172 (#6479): S7-11,
// non-token card creation ("token cards" put into a zone, tokens named
// after cards).

const (
	f171BoneRattler = "52014814-4086-465c-9a2e-a63aebc53d66"
	f171LeechMedic  = "1f33dbe2-e1e7-4312-bce3-7863391a3e17"
	f171Dreadmaws   = "82f1e02b-7a1a-4771-b435-e00214a73e07"
)

func f171Registered(t *testing.T, oracle, name string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: registered %v, %+v", name, ok, spec)
	}
}

func f171Named(zone []game.Card, name string) []game.Card {
	var out []game.Card
	for _, c := range zone {
		if c.Name == name {
			out = append(out, c)
		}
	}
	return out
}

func TestF171DreadmawsMakesXNamedDinosaurTokens(t *testing.T) {
	f171Registered(t, f171Dreadmaws, "Then, Dreadmaws Ate Everyone")
	g, me, _ := effectstest.EoTable(t)
	effectstest.Pr8CastX(t, g, "Then, Dreadmaws Ate Everyone", "Sorcery", f171Dreadmaws, 3, nil)
	maws := f171Named(g.BattlefieldCardsForEffect(), "Colossal Dreadmaw")
	if len(maws) != 3 {
		t.Fatalf("%d Colossal Dreadmaws, want 3", len(maws))
	}
	for _, m := range maws {
		eff := m.Effective()
		if !m.IsToken() || m.Controller != me.ID || eff.Power != 6 || eff.Toughness != 6 || !game.HasKeyword(&m, "trample") ||
			!m.HasSubtype("Dinosaur") || len(eff.Colors) != 1 || eff.Colors[0] != "G" || m.ManaCost != "" {
			t.Errorf("token %+v: want a 6/6 green Dinosaur token with trample and no mana cost", m)
		}
	}
}

func TestF171DreadmawsWithXZeroMakesNothing(t *testing.T) {
	g, _, _ := effectstest.EoTable(t)
	effectstest.Pr8CastX(t, g, "Then, Dreadmaws Ate Everyone", "Sorcery", f171Dreadmaws, 0, nil)
	if n := len(f171Named(g.BattlefieldCardsForEffect(), "Colossal Dreadmaw")); n != 0 {
		t.Errorf("%d Dreadmaws for X = 0", n)
	}
}

func TestF171LeechMedicPutsALeechesTokenCardIntoTheHand(t *testing.T) {
	f171Registered(t, f171LeechMedic, "Leech Medic")
	g, me, opp := effectstest.EoTable(t)
	effectstest.EnterFromHand(t, g, me.ID, "Leech Medic", "Creature — Leech Cleric", f171LeechMedic)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	leeches := f171Named(me.Hand.Cards, "Leeches")
	if len(leeches) != 1 {
		t.Fatalf("%d Leeches in hand, want 1", len(leeches))
	}
	l := leeches[0]
	if !l.TokenCard || l.IsToken() || l.Conjured || l.Owner != me.ID || l.ManaCost != "{1}{W}{W}" || !l.IsKnownTo(me.ID) || l.IsKnownTo(opp.ID) {
		t.Errorf("Leeches %+v: want a token card in my hand, known to me only", l)
	}
	if _, ok := effects.Lookup(l.OracleID); !ok {
		t.Error("the Leeches token card has no catalog entry")
	}
}

func TestF171BoneRattlerFillsTheGraveyardWithSkeletonTokenCards(t *testing.T) {
	f171Registered(t, f171BoneRattler, "Bone Rattler")
	g, me, _ := effectstest.EoTable(t)
	rattler := effectstest.PushCatalogPermanent(g, me.ID, "Bone Rattler", "Creature — Skeleton", f171BoneRattler, false)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, rattler); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g) // the trigger: exile it
	effectstest.PassPriorityAroundTable(t, g) // when you do: the Skeletons
	g.RunStateChecksForTest()
	if !g.Exile.Contains(rattler) {
		t.Fatal("Bone Rattler was not exiled")
	}
	skels := f171Named(me.Graveyard.Cards, "Reassembling Skeleton")
	if len(skels) != 4 {
		t.Fatalf("%d Reassembling Skeletons in the graveyard, want 4", len(skels))
	}
	for _, s := range skels {
		if !s.TokenCard || s.IsToken() {
			t.Errorf("skeleton token=%v tokenCard=%v, want a token card", s.IsToken(), s.TokenCard)
		}
	}
	// A Skeleton returns itself, as a token, and is a card again when it
	// dies.
	skel := skels[0].InstanceID
	if err := g.ActivateCatalogAbility(me.ID, skel, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate the Skeleton from the graveyard: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := g.LookupCardForEffect(skel)
	if !ok || !g.Battlefield.Contains(skel) || !c.IsToken() || !c.Tapped {
		t.Fatalf("returned Skeleton: on battlefield %v, token %v, tapped %v", g.Battlefield.Contains(skel), c.IsToken(), c.Tapped)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, skel); err != nil {
		t.Fatal(err)
	}
	g.RunStateChecksForTest()
	if c, ok := g.LookupCardForEffect(skel); !ok || !me.Graveyard.Contains(skel) || c.IsToken() {
		t.Error("the Skeleton did not stay in the graveyard as a card")
	}
}

// A Bone Rattler that left the graveyard before its trigger resolved is
// not exiled, so the reflexive trigger never exists.
func TestF171BoneRattlerGoneFromTheGraveyardMakesNothing(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	rattler := effectstest.PushCatalogPermanent(g, me.ID, "Bone Rattler", "Creature — Skeleton", f171BoneRattler, false)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, rattler); err != nil {
		t.Fatal(err)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, rattler); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f171Named(me.Graveyard.Cards, "Reassembling Skeleton")); n != 0 || g.Exile.Contains(rattler) {
		t.Errorf("%d Skeletons, rattler exiled %v; want none and not exiled", n, g.Exile.Contains(rattler))
	}
}

var _ = uuid.Nil
