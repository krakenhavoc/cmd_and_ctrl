package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// dungeon_master_test.go — S82 seam S9-01 (#6479): Dungeon Master enters
// with 1d4+1 loyalty, its +1 gives the target opponent a self-defined
// Skeleton whose death gains that player's opponents 2 life, its d20 skips
// a turn on a 1 and draws on 12 or more, and its −6 makes the four party
// tokens its reminder text describes.

const dungeonMasterOracle = "6bbd0bf6-cb22-431f-be1b-e76febf68cfc"

func dungeonMasterOnBattlefield(t *testing.T, g *game.Game, owner uuid.UUID, loyalty int) uuid.UUID {
	t.Helper()
	id := effectstest.PushCatalogPermanent(g, owner, "Dungeon Master", "Legendary Planeswalker — Dungeon Master", dungeonMasterOracle, false)
	effectstest.PutCounters(t, g, id, game.CounterLoyalty, loyalty)
	return id
}

func TestDungeonMasterEntersWithOneD4PlusOneLoyalty(t *testing.T) {
	spec, ok := effects.Lookup(dungeonMasterOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec: %+v", spec)
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	before := len(effectstest.RollEventsOf(g))
	dm := effectstest.CastCatalogSpell(t, g, "Dungeon Master", "Legendary Planeswalker — Dungeon Master", dungeonMasterOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	rolls := effectstest.RollEventsOf(g)[before:]
	if len(rolls) != 1 || rolls[0].Sides != 4 {
		t.Fatalf("rolls as it entered: %+v, want one d4", rolls)
	}
	if got, want := effectstest.LoyaltyOf(g, dm), rolls[0].Amount+1; got != want {
		t.Errorf("loyalty %d, want %d (rolled %d, plus 1)", got, want, rolls[0].Amount)
	}
}

func TestDungeonMasterSkeletonGoesToTheTargetOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	other := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	dm := dungeonMasterOnBattlefield(t, g, me.ID, 3)
	if err := g.ActivateCatalogAbility(me.ID, dm, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err == nil {
		t.Fatal("the +1 targeted its own controller")
	}
	if err := g.ActivateCatalogAbility(me.ID, dm, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("+1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LoyaltyOf(g, dm); got != 4 {
		t.Errorf("loyalty %d, want 4", got)
	}
	var skel game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Skeleton" && c.IsToken() {
			skel = c
		}
	}
	if skel.Controller != opp.ID || skel.Power != 1 || skel.Toughness != 1 || !skel.HasColor("B") || len(skel.Colors) != 1 || !skel.HasSubtype("Skeleton") {
		t.Fatalf("the Skeleton is %+v, want a 1/1 black Skeleton the opponent controls", skel)
	}
	life := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		life[p.ID] = p.Life
	}
	effectstest.KillCreature(t, g, opp.ID, skel.InstanceID)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		want := life[p.ID] + 2
		if p.ID == opp.ID {
			want = life[p.ID]
		}
		if p.Life != want {
			t.Errorf("%s life %d, want %d", p.Name, p.Life, want)
		}
	}
	_ = other
}

func TestDungeonMasterD20SkipsOnAOneAndDrawsOnTwelveOrMore(t *testing.T) {
	seen := map[string]bool{}
	for k := 0; k < effectstest.D5681Keys && len(seen) < 3; k++ {
		g := effectstest.NewCatalogGame(t)
		g.SetRNGKeyForTest(effectstest.D5681SearchKey(k))
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		dm := dungeonMasterOnBattlefield(t, g, me.ID, 3)
		hand := effectstest.HandSize(me)
		before := len(effectstest.RollEventsOf(g))
		if err := g.ActivateCatalogAbility(me.ID, dm, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("+1 d20: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		rolls := effectstest.RollEventsOf(g)[before:]
		if len(rolls) != 1 || rolls[0].Sides != 20 {
			t.Fatalf("rolls: %+v, want one d20", rolls)
		}
		r := rolls[0].Amount
		drew := effectstest.HandSize(me) - hand
		skips := g.TurnSkipsFor(me.ID)
		switch {
		case r == 1:
			seen["one"] = true
			if skips != 1 || drew != 0 {
				t.Errorf("rolled 1: skips %d, drew %d; want 1, 0", skips, drew)
			}
		case r >= 12:
			seen["high"] = true
			if skips != 0 || drew != 1 {
				t.Errorf("rolled %d: skips %d, drew %d; want 0, 1", r, skips, drew)
			}
		default:
			seen["mid"] = true
			if skips != 0 || drew != 0 {
				t.Errorf("rolled %d: skips %d, drew %d; want 0, 0", r, skips, drew)
			}
		}
	}
	if len(seen) < 3 {
		t.Fatalf("only saw %v across %d keys", seen, effectstest.D5681Keys)
	}
}

func TestDungeonMasterMinusSixGivesYouAnAdventuringParty(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	dm := dungeonMasterOnBattlefield(t, g, me.ID, 5)
	if err := g.ActivateCatalogAbility(me.ID, dm, 2, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("−6 was activated with five loyalty")
	}
	effectstest.PutCounters(t, g, dm, game.CounterLoyalty, 1)
	if err := g.ActivateCatalogAbility(me.ID, dm, 2, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("−6: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	type want struct {
		p, t  int
		color string
		kw    string
	}
	wants := map[string]want{
		"Fighter": {3, 3, "R", "first strike"},
		"Cleric":  {1, 1, "W", "lifelink"},
		"Rogue":   {2, 2, "B", "hexproof"},
		"Wizard":  {1, 1, "U", "flying"},
	}
	got := 0
	for _, c := range g.Battlefield.Cards {
		w, ok := wants[c.Name]
		if !ok || !c.IsToken() {
			continue
		}
		got++
		if c.Controller != me.ID || c.Power != w.p || c.Toughness != w.t || !c.HasColor(w.color) || len(c.Colors) != 1 ||
			!c.HasSubtype(c.Name) || !effectstest.HasEffectiveKeyword(t, g, c.InstanceID, w.kw) {
			t.Errorf("%s is %+v", c.Name, c)
		}
	}
	if got != 4 {
		t.Errorf("%d party tokens, want 4", got)
	}
}
