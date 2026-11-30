package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b898_cards_test.go — Limited Edition Alpha, batch 898 (S82 OLD,
// #5642): instants and sorceries. Every test plays the real catalog entry.

const (
	oldB898Chaoslace = "08842aa3-f923-46e9-a106-f542331e9cc1"
	oldB898Orders    = "38c5c952-8153-4d98-89b5-a75260383345"
	oldB898Purelace  = "3773001a-8868-49ec-a406-298cf72359c2"
	oldB898Fork      = "50c53ae0-51ba-4046-ac74-87c65e688032"
	oldB898Selection = "57f90b30-bcb0-447e-8788-5c5ded187207"
	oldB898Thought   = "6452b6a6-6235-46a3-a712-a26592450438"
	oldB898Attorney  = "65a9f643-063f-406a-8d5a-5ebbe0f04c3d"
	oldB898Camou     = "9cf44db4-627a-4197-9588-6da72e41f03d"
	oldB898Lifelace  = "eec1de80-4b3d-481d-a235-c299e0381830"
	oldB898Deathlace = "fb80aaba-352a-4b58-8db2-1e02d542819c"
	oldB898Bear      = "Creature — Bear"
)

func TestOldB898EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB898Chaoslace: "Chaoslace", oldB898Orders: "False Orders", oldB898Purelace: "Purelace",
		oldB898Fork: "Fork", oldB898Selection: "Natural Selection", oldB898Thought: "Thoughtlace",
		oldB898Attorney: "Demonic Attorney", oldB898Camou: "Camouflage", oldB898Lifelace: "Lifelace",
		oldB898Deathlace: "Deathlace",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldB898TheLacesRecolorAPermanentForGood(t *testing.T) {
	for _, tc := range []struct{ name, oracle, mana, want string }{
		{"Chaoslace", oldB898Chaoslace, "{R}", "R"}, {"Purelace", oldB898Purelace, "{W}", "W"},
		{"Thoughtlace", oldB898Thought, "{U}", "U"}, {"Lifelace", oldB898Lifelace, "{G}", "G"},
		{"Deathlace", oldB898Deathlace, "{B}", "B"},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		bear := effectstest.B27Push(g, me.ID, "Bear", oldB898Bear, "", "{1}{G}{U}", 2, 2, "G", "U")
		effectstest.CastCatalogSpell(t, g, tc.name, "Instant", tc.oracle, effectstest.CardTarget(bear))
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.EffectiveColors(t, g, bear); !slices.Equal(got, []string{tc.want}) {
			t.Errorf("%s: colors %v, want only %s", tc.name, got, tc.want)
		}
		effectstest.RunCleanup(t, g)
		if got := effectstest.EffectiveColors(t, g, bear); !slices.Equal(got, []string{tc.want}) {
			t.Errorf("%s: after the turn colors %v, want %s to last", tc.name, got, tc.want)
		}
	}
}

func TestOldB898ALaceCanTargetASpellOnTheStack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", oldB898Bear, 2, 2)
	spell := effectstest.CastCreatureSpellForCopy(t, g, "Grizzly Bears", oldB898Bear, "oracle-bears", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Chaoslace", "Instant", oldB898Chaoslace, effectstest.CardTarget(spell))
	effectstest.PassPriorityAroundTable(t, g)
	_ = bear
	if got := effectstest.EffectiveColors(t, g, spell); !slices.Equal(got, []string{"R"}) {
		t.Errorf("the recolored spell resolved as %v, want red", got)
	}
}

func TestOldB898DemonicAttorneyAntesNothingAndDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.StockLibraryFor(g, me, 3)
	effectstest.StockLibraryFor(g, opp, 3)
	mine, theirs := me.Library.Size(), opp.Library.Size()
	effectstest.CastCatalogSpell(t, g, "Demonic Attorney", "Sorcery", oldB898Attorney, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Library.Size() != mine || opp.Library.Size() != theirs {
		t.Error("a library lost a card to the ante")
	}
	if !effectstest.StackFullyEmpty(g) {
		t.Error("the spell did not resolve")
	}
}

func TestOldB898NaturalSelectionReordersTheTargetPlayersTopThreeAndMayShuffle(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	lib := effectstest.SeedLibrary(opp, "A", "B", "C", "D")
	effectstest.CastCatalogSpell(t, g, "Natural Selection", "Instant", oldB898Selection, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	ask := effectstest.PutInLibraryChoiceFor(g, me.ID)
	if ask == nil || len(ask.ScryCards) != 3 || ask.LibraryPlacement != game.LibraryPlaceTop {
		t.Fatalf("order prompt %+v, want the opponent's top three to put back on top", ask)
	}
	if err := g.ResolvePutInLibrary(ask.ID, me.ID, nil, []uuid.UUID{lib[2], lib[0], lib[1]}); err != nil {
		t.Fatal(err)
	}
	effectstest.AnswerMayChoice(t, g, me.ID, false)
	if got := effectstest.LibraryTopNames(opp, 1); len(got) != 1 || got[0] != "C" {
		t.Errorf("the opponent's top card %v, want C", got)
	}
}

func TestOldB898NaturalSelectionShuffleIsTheTargetPlayers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.StockLibraryFor(g, me, 8)
	effectstest.SeedLibrary(opp, "A", "B", "C", "D", "E", "F", "G", "H")
	mineBefore := effectstest.LibraryTopNames(me, 8)
	effectstest.CastCatalogSpell(t, g, "Natural Selection", "Instant", oldB898Selection, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	ask := effectstest.PutInLibraryChoiceFor(g, me.ID)
	if ask == nil {
		t.Fatal("no order prompt")
	}
	if err := g.ResolvePutInLibrary(ask.ID, me.ID, nil, ask.ScryCards); err != nil {
		t.Fatal(err)
	}
	var shuffles int
	g.WithWriteLock(func() {
		for _, ev := range g.EventsThisTurn() {
			if ev.Kind == game.EventLibraryShuffled && ev.Actor == opp.ID {
				shuffles++
			}
		}
	})
	before := shuffles
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	g.WithWriteLock(func() {
		shuffles = 0
		for _, ev := range g.EventsThisTurn() {
			if ev.Kind == game.EventLibraryShuffled && ev.Actor == opp.ID {
				shuffles++
			}
		}
	})
	if shuffles != before+1 {
		t.Errorf("the target player's library was shuffled %d times, want %d", shuffles, before+1)
	}
	if !slices.Equal(effectstest.LibraryTopNames(me, 8), mineBefore) {
		t.Error("the caster's own library was shuffled")
	}
}

// oldB898CastHere casts a card from the active player's hand in the step the
// table is in now (CastCatalogSpell would advance to a main phase first).
func oldB898CastHere(t *testing.T, g *game.Game, name, typeLine, oracle string, targets []game.TargetRef) uuid.UUID {
	t.Helper()
	active := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.PushCatalogHandCard(active, name, typeLine, oracle)
	if err := g.CastSpell(active.ID, id, game.CastSpellParams{Targets: targets}); err != nil {
		t.Fatalf("CastSpell %s: %v", name, err)
	}
	return id
}

func TestOldB898CamouflageIsCastOnlyInYourDeclareAttackersStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", oldB898Bear, 2, 2)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", oldB898Bear, 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Camouflage", "Instant", oldB898Camou, nil); err == nil {
		t.Fatal("Camouflage was cast in a main phase")
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatal(err)
	}
	oldB898CastHere(t, g, "Camouflage", "Instant", oldB898Camou, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(blocker, attacker); err == nil {
		t.Error("a blocker was declared by hand though piles decide the blocks this turn")
	}
	if got := g.PilesOrGuessesThisTurnForEffect(); got != 1 {
		t.Errorf("the pile tally is %d, want 1 (Camouflage's piles)", got)
	}
}

func oldB898Combat(t *testing.T) (g *game.Game, me, opp *game.Player, attackers [2]uuid.UUID, wall uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	attackers[0] = effectstest.PushVanillaCreature(g, me.ID, "First Bear", 3, 3)
	attackers[1] = effectstest.PushVanillaCreature(g, me.ID, "Second Bear", 2, 2)
	wall = effectstest.PushVanillaCreature(g, opp.ID, "Wall", 0, 5)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, a := range attackers {
		if err := g.DeclareAttacker(a, opp.ID); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(wall, attackers[0]); err != nil {
		t.Fatal(err)
	}
	effectstest.FinishBlockDeclarations(t, g)
	return g, me, opp, attackers, wall
}

func TestOldB898FalseOrdersUnblocksAndMayReblock(t *testing.T) {
	for _, reblock := range []bool{true, false} {
		g, me, _, atk, wall := oldB898Combat(t)
		oldB898CastHere(t, g, "False Orders", "Instant", oldB898Orders, effectstest.CardTarget(wall))
		effectstest.PassPriorityAroundTable(t, g)
		pick := map[uuid.UUID][]uuid.UUID{me.ID: {}}
		if reblock {
			pick[me.ID] = []uuid.UUID{atk[1]}
		}
		if got := effectstest.AnswerPermanentPicks(t, g, me.ID, pick); got == 0 {
			t.Fatal("no attacker prompt")
		}
		var blockedFirst, blockedSecond bool
		g.WithWriteLock(func() {
			blockedFirst = g.BlockedAttackerForEffect(atk[0])
			blockedSecond = g.BlockedAttackerForEffect(atk[1])
		})
		if blockedFirst {
			t.Errorf("reblock=%v: the first attacker is still blocked", reblock)
		}
		if blockedSecond != reblock {
			t.Errorf("reblock=%v: the second attacker blocked = %v", reblock, blockedSecond)
		}
	}
}

func TestOldB898FalseOrdersIsCastOnlyInTheDeclareBlockersStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	wall := effectstest.PushVanillaCreature(g, opp.ID, "Wall", 0, 5)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "False Orders", "Instant", oldB898Orders, effectstest.CardTargets(wall)); err == nil {
		t.Error("False Orders was cast in a main phase")
	}
}

func TestOldB898ForkCopiesAnInstantRedAndMayChooseNewTargets(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B27Push(g, me.ID, "Bear", oldB898Bear, "", "{1}{G}", 2, 2, "G")
	other := effectstest.B27Push(g, me.ID, "Other", oldB898Bear, "", "{1}{G}", 2, 2, "G")
	lace := effectstest.CastCatalogSpell(t, g, "Purelace", "Instant", oldB898Purelace, effectstest.CardTarget(bear))
	effectstest.CastCatalogSpell(t, g, "Fork", "Instant", oldB898Fork, effectstest.CardTarget(lace))
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.LatestPickTarget(g, me.ID)
	if prompt == nil {
		t.Fatal("the copy was offered no new targets")
	}
	if err := g.ResolvePickTarget(prompt.ID, me.ID, effectstest.Pr7aCard(other)); err != nil {
		t.Fatalf("ResolvePickTarget: %v", err)
	}
	var copyColors []string
	g.ReadSnapshot(func() {
		for _, c := range g.Stack.Cards {
			if c.Name == "Purelace" && c.InstanceID != lace {
				copyColors = c.Colors
			}
		}
	})
	if !slices.Equal(copyColors, []string{"R"}) {
		t.Errorf("the copy's colors %v, want red", copyColors)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{bear, other} {
		if got := effectstest.EffectiveColors(t, g, id); !slices.Equal(got, []string{"W"}) {
			t.Errorf("a target is %v, want white (the spell and its retargeted copy)", got)
		}
	}
}
