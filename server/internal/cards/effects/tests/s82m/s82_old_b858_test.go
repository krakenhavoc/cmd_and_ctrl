package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b858_test.go — The Dark, batch 858 (activated abilities, #5638): each test plays the
// real catalog entry through the real engine paths.

const (
	b858Hag      = "2b483041-4dea-468a-9857-50dae2e8a57d"
	b858Bandits  = "7fcc8aab-6f7b-4474-b4e4-58cf4a119b22"
	b858RagMan   = "8132c521-44e2-4fc0-b3de-e5b92d04463a"
	b858Wizard   = "912c99a0-ee97-4bb9-8ab7-2e469d74fa03"
	b858Niall    = "9d2dd032-bcef-4d04-8836-1eaff1c56b98"
	b858Flood    = "e8eb2abb-daf9-43e0-b909-d96b679f71c2"
	b858Cage     = "eb260cd3-9060-4a5e-bc60-a8ca13d542cc"
	b858Tower    = "f9afad36-933f-4d18-acb7-32e5cb5c8161"
	b858WarBarge = "fd57331f-1cfa-4f88-a925-fc171738c3c0"
)

func TestS82OldB858CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		b858Hag: "Scarwood Hag", b858Bandits: "Scarwood Bandits", b858RagMan: "Rag Man",
		b858Wizard: "Goblin Wizard", b858Niall: "Niall Silvain", b858Flood: "Flood",
		b858Cage: "Barl's Cage", b858Tower: "Tower of Coireall", b858WarBarge: "War Barge",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

func b858Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, effectstest.Top100ActiveSeat(g), effectstest.Top100Opponent(g)
}

func TestS82OldB858ScarwoodHagGrantsAndRemovesForestwalk(t *testing.T) {
	g, me, opp := b858Table(t)
	hag := effectstest.B12Push(g, me.ID, "Scarwood Hag", "Creature — Hag", b858Hag, 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.ApaMana(me, "G", "G", "G")
	if err := g.ActivateCatalogAbility(me.ID, hag, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)}); err == nil {
		t.Fatal("the forestwalk row was paid with three of its four {G}")
	}
	me.ManaPool = game.ManaPool{}
	effectstest.ApaMana(me, "G", "G", "G", "G")
	effectstest.ApaActivate(t, g, me, hag, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear)})
	if !effectstest.EffectiveAbilitiesContain(t, g, bear, "forestwalk") {
		t.Fatal("the target did not gain forestwalk")
	}
	effectstest.Untap(g, hag)
	effectstest.ApaActivate(t, g, me, hag, 1, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear)})
	if effectstest.EffectiveAbilitiesContain(t, g, bear, "forestwalk") {
		t.Error("the target kept forestwalk after the second row")
	}
}

func TestS82OldB858ScarwoodBanditsStealAnArtifactUnlessAnOpponentPays(t *testing.T) {
	for _, paid := range []bool{false, true} {
		g, me, opp := b858Table(t)
		bandits := effectstest.B12Push(g, me.ID, "Scarwood Bandits", "Creature — Human Rogue", b858Bandits, 2, 2)
		if !effectstest.EffectiveAbilitiesContain(t, g, bandits, "forestwalk") {
			t.Fatal("the Bandits lack forestwalk")
		}
		rock := effectstest.BlbB1Push(g, opp.ID, "Rock", "Artifact", "", 0, 0)
		effectstest.ApaMana(me, "G", "C", "C")
		if err := g.ActivateCatalogAbility(me.ID, bandits, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bandits)}); err == nil {
			t.Fatal("targeted a creature that is not an artifact")
		}
		if err := g.ActivateCatalogAbility(me.ID, bandits, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(rock)}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		who := uuid.Nil
		if paid {
			who = opp.ID
			effectstest.B06AddMana(opp, "C", "C")
		}
		asked := effectstest.AppAnswerWith(t, g, effectstest.AppOnly(who))
		for _, id := range asked {
			if id == me.ID {
				t.Error("the Bandits' controller was asked to pay")
			}
		}
		stolen := effectstest.ControllerOf(t, g, rock) == me.ID
		if stolen == paid {
			t.Errorf("paid=%v: the artifact is controlled by its owner? %v", paid, !stolen)
		}
		if !paid {
			// For as long as the Bandits remain: when they leave, it goes back.
			effectstest.LeaveBattlefield(t, g, me.ID, bandits)
			if effectstest.ControllerOf(t, g, rock) != opp.ID {
				t.Error("the artifact stayed stolen after the Bandits left")
			}
		}
	}
}

func TestS82OldB858RagManDiscardsOneRevealedCreatureAtRandomOnYourTurn(t *testing.T) {
	g, me, opp := b858Table(t)
	rag := effectstest.B12Push(g, me.ID, "Rag Man", "Creature — Human Minion", b858RagMan, 2, 1)
	opp.Hand.Cards = nil
	var c1, c2, land uuid.UUID
	c1 = effectstest.PutInHand(opp, game.Card{Name: "Bear A", TypeLine: "Creature — Bear"})
	c2 = effectstest.PutInHand(opp, game.Card{Name: "Bear B", TypeLine: "Creature — Bear"})
	land = effectstest.PutInHand(opp, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
	effectstest.ApaMana(me, "B", "B", "B")
	effectstest.ApaActivate(t, g, me, rag, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}})
	gone := 0
	for _, id := range []uuid.UUID{c1, c2} {
		if !opp.Hand.Contains(id) {
			gone++
			if !effectstest.InGraveyard(opp, id) {
				t.Error("the discarded card is not in the graveyard")
			}
		}
	}
	if gone != 1 {
		t.Errorf("%d creature cards were discarded, want exactly 1", gone)
	}
	if !opp.Hand.Contains(land) {
		t.Error("the land card was discarded")
	}
	// Only during your turn.
	effectstest.AdvanceToMainOf(t, g, 1)
	effectstest.Untap(g, rag)
	effectstest.ApaMana(me, "B", "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, rag, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(g.Seats[1].ID)}}); err == nil {
		t.Error("Rag Man activated on an opponent's turn")
	}
}

func TestS82OldB858GoblinWizardPutsAGoblinFromHandAndShieldsGoblins(t *testing.T) {
	g, me, _ := b858Table(t)
	wiz := effectstest.B12Push(g, me.ID, "Goblin Wizard", "Creature — Goblin Wizard", b858Wizard, 1, 1)
	gob := effectstest.PutInHand(me, game.Card{Name: "Goblin Token Maker", TypeLine: "Creature — Goblin", Power: 1, Toughness: 1})
	bear := effectstest.PutInHand(me, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	effectstest.B16Activate(t, g, me.ID, wiz, 0, game.ActivateAbilityParams{})
	c := effectstest.LatestChooseCardsFor(g, me.ID)
	if c == nil {
		t.Fatal("no put-from-hand prompt")
	}
	if !effectstest.HasID(c.ChooseCards, gob) || effectstest.HasID(c.ChooseCards, bear) {
		t.Errorf("offered %v: want the Goblin and not the Bear", c.ChooseCards)
	}
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{gob}); err != nil {
		t.Fatal(err)
	}
	if !g.Battlefield.Contains(gob) || !me.Hand.Contains(bear) {
		t.Error("the Goblin should be on the battlefield and the Bear still in hand")
	}
	// {R}: Target Goblin gains protection from white; a Bear is not a legal target.
	effectstest.ApaMana(me, "R")
	if err := g.ActivateCatalogAbility(me.ID, wiz, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2))}); err == nil {
		t.Error("the protection row targeted a Bear")
	}
	effectstest.ApaActivate(t, g, me, wiz, 1, game.ActivateAbilityParams{Targets: effectstest.CardTarget(gob)})
	if !effectstest.EffectiveAbilitiesContain(t, g, gob, "protection from white") {
		t.Error("the Goblin did not gain protection from white")
	}
}

func TestS82OldB858NiallSilvainRegeneratesTheTarget(t *testing.T) {
	g, me, _ := b858Table(t)
	niall := effectstest.B12Push(g, me.ID, "Niall Silvain", "Creature — Ouphe", b858Niall, 2, 2)
	ally := effectstest.B12Creature(g, me.ID, "Ally", "Creature — Bear", 2, 2)
	effectstest.ApaMana(me, "G", "G", "G", "G")
	effectstest.ApaActivate(t, g, me, niall, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(ally)})
	effectstest.DestroyIt(t, g, ally)
	if !g.Battlefield.Contains(ally) {
		t.Error("the shielded creature was destroyed")
	}
}

func TestS82OldB858FloodTapsOnlyCreaturesWithoutFlying(t *testing.T) {
	g, me, opp := b858Table(t)
	flood := effectstest.BlbB1Push(g, me.ID, "Flood", "Enchantment", b858Flood, 0, 0)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	bird := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bird", TypeLine: "Creature — Bird",
		Keywords: []string{"flying"}, Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	effectstest.ApaMana(me, "U", "U")
	if err := g.ActivateCatalogAbility(me.ID, flood, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bird)}); err == nil {
		t.Fatal("Flood targeted a flier")
	}
	effectstest.ApaActivate(t, g, me, flood, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear)})
	if !effectstest.HmlTapped(t, g, bear) {
		t.Error("the Bear is untapped")
	}
}

func TestS82OldB858BarlsCageHoldsATappedCreatureThroughItsNextUntap(t *testing.T) {
	g, me, opp := b858Table(t)
	cage := effectstest.BlbB1Push(g, me.ID, "Barl's Cage", "Artifact", b858Cage, 0, 0)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.ApaMana(me, "C", "C", "C")
	effectstest.ApaActivate(t, g, me, cage, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear)})
	effectstest.AdvanceToMainOf(t, g, 1)
	if !effectstest.HmlTapped(t, g, bear) {
		t.Error("the Bear untapped during its controller's next untap step")
	}
}

func TestS82OldB858TowerOfCoireallStopsWallsBlocking(t *testing.T) {
	g, me, opp := b858Table(t)
	tower := effectstest.BlbB1Push(g, me.ID, "Tower of Coireall", "Artifact", b858Tower, 0, 0)
	runner := effectstest.B12Creature(g, me.ID, "Runner", "Creature — Human", 2, 2)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 4)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.ApaActivate(t, g, me, tower, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(runner)})
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(runner, opp.ID); err != nil {
		t.Fatal(err)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlockers([]game.BlockDeclaration{{Blocker: wall, Attacker: runner}}); err == nil {
		t.Error("a Wall blocked a creature that can't be blocked by Walls")
	}
	if err := g.DeclareBlockers([]game.BlockDeclaration{{Blocker: bear, Attacker: runner}}); err != nil {
		t.Errorf("a non-Wall could not block: %v", err)
	}
}

func TestS82OldB858WarBargeGrantsIslandwalkAndDestroysWhenItLeaves(t *testing.T) {
	for _, leaves := range []bool{true, false} {
		g, me, opp := b858Table(t)
		barge := effectstest.BlbB1Push(g, me.ID, "War Barge", "Artifact", b858WarBarge, 0, 0)
		bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
		effectstest.ApaMana(me, "C", "C", "C")
		effectstest.ApaActivate(t, g, me, barge, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear)})
		if !effectstest.EffectiveAbilitiesContain(t, g, bear, "islandwalk") {
			t.Fatal("the target did not gain islandwalk")
		}
		if leaves {
			effectstest.LeaveBattlefield(t, g, me.ID, barge)
			effectstest.PassPriorityAroundTable(t, g)
		}
		if g.Battlefield.Contains(bear) == leaves {
			t.Errorf("barge leaves=%v: the creature is on the battlefield? %v", leaves, g.Battlefield.Contains(bear))
		}
	}
}
