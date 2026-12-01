package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b892_test.go — Arabian Nights, batch 892 (#5641): creatures with
// keywords, other creatures, lands, life gain and loss.

const (
	oldB892Devils   = "124c8663-21f3-4cd8-a060-9d04be35c43f"
	oldB892Camel    = "d33b3591-c01f-4ac4-8626-7cbfdabaf90d"
	oldB892Nomads   = "3247fca3-7458-47ee-875b-c55f2a3e2962"
	oldB892Efreet   = "15b9b0cc-47ef-4147-aba7-a7adae41921b"
	oldB892Guardian = "34c3aebe-a224-426a-ae06-f3145193313e"
	oldB892Mijae    = "61bebdfa-5df0-4952-abf9-dc5e0e4f57ea"
	oldB892Library  = "2111588d-9af5-4a33-989e-b074d83f0463"
	oldB892Bazaar   = "54022a10-c9f0-458d-a0ed-228843cd9a40"
	oldB892Oasis    = "4533ce78-0594-4195-96fb-46cbadd0db69"
	oldB892Ali      = "6517edb3-30e2-40ba-b6e4-4554b4bbb342"
	oldB892Ogre     = "d361bdd4-afb8-493d-9091-ebe22f215834"
	oldB892Elephant = "2b7c9fe0-5a23-4172-b31f-b0d85cd465f6"
)

func TestOldB892EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB892Devils: "Stone-Throwing Devils", oldB892Elephant: "War Elephant", oldB892Nomads: "Desert Nomads",
		oldB892Camel: "Camel", oldB892Efreet: "Ydwen Efreet", oldB892Guardian: "Guardian Beast",
		oldB892Mijae: "Mijae Djinn", oldB892Library: "Library of Alexandria", oldB892Oasis: "Oasis",
		oldB892Bazaar: "Bazaar of Baghdad", oldB892Ali: "Ali from Cairo", oldB892Ogre: "Ghazbán Ogre",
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

func TestOldB892PrintedKeywordsAreLive(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	devils := effectstest.B12Push(g, me.ID, "Stone-Throwing Devils", "Creature — Devil", oldB892Devils, 1, 1)
	elephant := effectstest.B12Push(g, me.ID, "War Elephant", "Creature — Elephant", oldB892Elephant, 2, 2)
	camel := effectstest.B12Push(g, me.ID, "Camel", "Creature — Camel", oldB892Camel, 0, 1)
	nomads := effectstest.B12Push(g, me.ID, "Desert Nomads", "Creature — Human Nomad", oldB892Nomads, 2, 2)
	for id, kws := range map[uuid.UUID][]string{
		devils: {"first strike"}, elephant: {"trample", "banding"}, camel: {"banding"}, nomads: {"desertwalk"},
	} {
		for _, kw := range kws {
			if !effectstest.HasKeywordOnBattlefield(t, g, id, kw) {
				t.Errorf("%s lacks %s", effectstest.LayeredCard(t, g, id).Name, kw)
			}
		}
	}
}

func TestOldB892DesertNomadsPreventsDesertDamageOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	nomads := effectstest.B12Push(g, me.ID, "Desert Nomads", "Creature — Human Nomad", oldB892Nomads, 2, 6)
	desert := effectstest.PushCatalogPermanent(g, opp.ID, "Desert", "Land — Desert", "", false)
	forest := effectstest.PushCatalogPermanent(g, opp.ID, "Forest", "Basic Land — Forest", "", false)
	effectstest.P2Ping(t, g, desert, nomads, 2)
	if got := effectstest.DamageMarkedOn(g, nomads); got != 0 {
		t.Errorf("damage from a Desert was not prevented: %d marked", got)
	}
	effectstest.P2Ping(t, g, forest, nomads, 2)
	if got := effectstest.DamageMarkedOn(g, nomads); got != 2 {
		t.Errorf("damage from another source: %d marked, want 2", got)
	}
}

func TestOldB892CamelPreventsDesertDamageToItAndItsBandOnlyWhileAttacking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	camel := effectstest.B12Push(g, me.ID, "Camel", "Creature — Camel", oldB892Camel, 0, 6)
	mate := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 6)
	outsider := effectstest.B12Creature(g, me.ID, "Other Bear", "Creature — Bear", 2, 6)
	desert := effectstest.PushCatalogPermanent(g, opp.ID, "Desert", "Land — Desert", "", false)
	// Not attacking: no prevention.
	effectstest.P2Ping(t, g, desert, camel, 1)
	if got := effectstest.DamageMarkedOn(g, camel); got != 1 {
		t.Fatalf("a home Camel had %d damage prevented (marked %d, want 1)", 1-got, got)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	decls := []game.AttackDeclaration{
		{Attacker: camel, Target: opp.ID, Band: 1},
		{Attacker: mate, Target: opp.ID, Band: 1},
		{Attacker: outsider, Target: opp.ID},
	}
	if _, err := g.DeclareAttackersWith(decls, game.DeclareAttackersParams{}); err != nil {
		t.Fatalf("declare the band: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.P2Ping(t, g, desert, camel, 1)
	effectstest.P2Ping(t, g, desert, mate, 1)
	effectstest.P2Ping(t, g, desert, outsider, 1)
	if got := effectstest.DamageMarkedOn(g, camel); got != 1 {
		t.Errorf("an attacking Camel took Desert damage: marked %d, want the earlier 1", got)
	}
	if got := effectstest.DamageMarkedOn(g, mate); got != 0 {
		t.Errorf("a creature banded with the Camel took Desert damage: %d", got)
	}
	if got := effectstest.DamageMarkedOn(g, outsider); got != 1 {
		t.Errorf("an attacker outside the band had its damage prevented: marked %d, want 1", got)
	}
}

func TestOldB892AliFromCairoFloorsDamageAtOneLifeButNotLifeLoss(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Ali from Cairo", "Creature — Human", oldB892Ali, 0, 1)
	src := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	g.WithWriteLock(func() { me.Life = 3 })
	effectstest.P2Ping(t, g, src, me.ID, 10)
	if got := effectstest.LifeOf(g, me.ID); got != 1 {
		t.Errorf("life %d after lethal damage, want 1", got)
	}
	// Opponents are not protected.
	g.WithWriteLock(func() { opp.Life = 3 })
	effectstest.P2Ping(t, g, src, opp.ID, 10)
	if got := effectstest.LifeOf(g, opp.ID); got > 0 {
		t.Errorf("an opponent's life %d after lethal damage, want at most 0", got)
	}
}

func TestOldB892GuardianBeastProtectsNoncreatureArtifactsWhileUntapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	beast := effectstest.B12Push(g, me.ID, "Guardian Beast", "Creature — Beast", oldB892Guardian, 2, 4)
	rock := effectstest.PushCatalogPermanent(g, me.ID, "Rock", "Artifact", "", false)
	golem := effectstest.PushCatalogPermanent(g, me.ID, "Golem", "Artifact Creature — Golem", "", false)
	theirs := effectstest.PushCatalogPermanent(g, opp.ID, "Their Rock", "Artifact", "", false)
	check := func(label string, want bool) {
		t.Helper()
		if got := effectstest.HasKeywordOnBattlefield(t, g, rock, "indestructible"); got != want {
			t.Errorf("%s: my artifact indestructible = %v, want %v", label, got, want)
		}
		if effectstest.HasKeywordOnBattlefield(t, g, golem, "indestructible") {
			t.Errorf("%s: an artifact creature is covered", label)
		}
		if effectstest.HasKeywordOnBattlefield(t, g, theirs, "indestructible") {
			t.Errorf("%s: an opponent's artifact is covered", label)
		}
		rc := effectstest.LayeredCard(t, g, rock)
		x := rc.Effective().ExtraRestrictions
		if got := x.Has(game.CantBecomeEnchanted) && x.Has(game.OthersCantGainControl); got != want {
			t.Errorf("%s: can't-be-enchanted and no-control-change = %v, want %v", label, got, want)
		}
	}
	check("untapped", true)
	effectstest.TapForTest(t, g, beast)
	check("tapped", false)
}

func TestOldB892GuardianBeastKeepsOtherPlayersFromTakingAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Guardian Beast", "Creature — Beast", oldB892Guardian, 2, 4)
	rock := effectstest.PushCatalogPermanent(g, me.ID, "Rock", "Artifact", "", false)
	// The static is read with fresh layers, as it is whenever the table acts.
	if !effectstest.HasKeywordOnBattlefield(t, g, rock, "indestructible") {
		t.Fatal("the Beast's grant is not live")
	}
	g.WithWriteLock(func() {
		ctx := effects.NewContext(g, &game.StackItem{ID: uuid.New(), SourceCardID: rock, Controller: opp.ID})
		if err := (effects.GainControl{Target: rock, Controller: opp.ID, Duration: game.IndefiniteDuration()}).Apply(ctx); err != nil {
			t.Fatalf("gain control: %v", err)
		}
	})
	if got := effectstest.LayeredCard(t, g, rock).Controller; got != me.ID {
		t.Errorf("the artifact is controlled by %v, want its owner", got)
	}
}

func TestOldB892LibraryOfAlexandriaDrawsOnlyWithExactlySevenCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	lib := effectstest.PushCatalogPermanent(g, me.ID, "Library of Alexandria", "Land", oldB892Library, false)
	setHand := func(n int) {
		g.WithWriteLock(func() {
			for me.Hand.Size() > n {
				_, _ = me.Hand.Remove(me.Hand.Cards[0].InstanceID)
			}
			for me.Hand.Size() < n {
				me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Card", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
			}
		})
	}
	for _, n := range []int{6, 8} {
		setHand(n)
		if err := g.ActivateCatalogAbility(me.ID, lib, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
			t.Fatalf("drew with %d cards in hand", n)
		}
	}
	setHand(7)
	lib0 := me.Library.Size()
	if err := g.ActivateCatalogAbility(me.ID, lib, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate with seven cards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 8 || me.Library.Size() != lib0-1 {
		t.Errorf("hand %d, library %d -> %d: one card should have been drawn", me.Hand.Size(), lib0, me.Library.Size())
	}
}

func TestOldB892LibraryOfAlexandriaAddsColorlessMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	lib := effectstest.PushCatalogPermanent(g, me.ID, "Library of Alexandria", "Land", oldB892Library, false)
	if err := g.ActivateManaAbility(me.ID, lib, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap for mana: %v", err)
	}
	if got := me.ManaPool.Total(); got != 1 {
		t.Errorf("pool %d, want 1", got)
	}
}

func TestOldB892BazaarDrawsTwoThenDiscardsThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bazaar := effectstest.PushCatalogPermanent(g, me.ID, "Bazaar of Baghdad", "Land", oldB892Bazaar, false)
	hand := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, bazaar, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand+2 {
		t.Fatalf("hand %d, want %d after drawing two", got, hand+2)
	}
	var picks []uuid.UUID
	for _, c := range me.Hand.Cards[:3] {
		picks = append(picks, c.InstanceID)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, picks...)
	if got := me.Hand.Size(); got != hand-1 {
		t.Errorf("hand %d, want %d after discarding three", got, hand-1)
	}
}

func TestOldB892OasisShieldsOneDamageToTheTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	oasis := effectstest.PushCatalogPermanent(g, me.ID, "Oasis", "Land", oldB892Oasis, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 6)
	src := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	if err := g.ActivateCatalogAbility(me.ID, oasis, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.P2Ping(t, g, src, bear, 3)
	if got := effectstest.DamageMarkedOn(g, bear); got != 2 {
		t.Errorf("damage marked %d, want 2 (one prevented)", got)
	}
	effectstest.P2Ping(t, g, src, bear, 1)
	if got := effectstest.DamageMarkedOn(g, bear); got != 3 {
		t.Errorf("damage marked %d, want 3: the shield is spent", got)
	}
}

// oldB892Flip answers the open coin call for `flipper` and reports whether the flip was won.
func oldB892Flip(t *testing.T, g *game.Game, flipper uuid.UUID) bool {
	t.Helper()
	flip := effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall)
	if flip == nil {
		t.Fatal("no coin call is open")
	}
	if err := g.ResolveCoinCall(flip.ID, flipper, "heads"); err != nil {
		t.Fatalf("coin: %v", err)
	}
	flips := effectstest.RandomEvents(g, game.EventFlipCoin)
	return len(flips) > 0 && flips[len(flips)-1].Won
}

func TestOldB892MijaeDjinnIsRemovedFromCombatAndTappedOnALostFlip(t *testing.T) {
	sawWin, sawLoss := false, false
	for i := 0; i < 80 && !(sawWin && sawLoss); i++ {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		djinn := effectstest.B12Push(g, me.ID, "Mijae Djinn", "Creature — Djinn", oldB892Mijae, 6, 3)
		effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
		if err := g.DeclareAttacker(djinn, opp.ID); err != nil {
			t.Fatalf("attack: %v", err)
		}
		effectstest.LockInAttacks(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		won := oldB892Flip(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.LayeredCard(t, g, djinn)
		if won {
			sawWin = true
			if c.AttackingTarget == uuid.Nil {
				t.Error("won the flip but the Djinn left combat")
			}
		} else {
			sawLoss = true
			if c.AttackingTarget != uuid.Nil {
				t.Error("lost the flip but the Djinn is still attacking")
			}
			if !effectstest.TappedOnBattlefield(t, g, djinn) {
				t.Error("lost the flip but the Djinn is untapped")
			}
		}
	}
	if !sawWin || !sawLoss {
		t.Errorf("never saw both outcomes (won %v, lost %v)", sawWin, sawLoss)
	}
}

func TestOldB892YdwenEfreetLeavesCombatUnblockingItsAttackerOnALostFlip(t *testing.T) {
	sawWin, sawLoss := false, false
	for i := 0; i < 80 && !(sawWin && sawLoss); i++ {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		attacker := effectstest.B12Creature(g, me.ID, "Ogre", "Creature — Ogre", 3, 3)
		efreet := effectstest.B12Push(g, opp.ID, "Ydwen Efreet", "Creature — Efreet", oldB892Efreet, 3, 6)
		effectstest.Pr7bAttack(t, g, opp.ID, attacker)
		effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
		if err := g.DeclareBlocker(efreet, attacker); err != nil {
			t.Fatalf("block: %v", err)
		}
		effectstest.FinishBlockDeclarations(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		won := oldB892Flip(t, g, opp.ID)
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.LayeredCard(t, g, efreet)
		blocking := c.BlockingTarget != uuid.Nil || len(c.BlockedAttackers()) > 0
		unblocked := false
		g.ReadSnapshot(func() { unblocked = g.UnblockedAttackerForEffect(attacker) })
		if won {
			sawWin = true
			if !blocking || unblocked {
				t.Errorf("won the flip: blocking %v, attacker unblocked %v", blocking, unblocked)
			}
		} else {
			sawLoss = true
			if blocking {
				t.Error("lost the flip but the Efreet is still blocking")
			}
			if !unblocked {
				t.Error("lost the flip but the attacker it blocked alone did not become unblocked")
			}
		}
	}
	if !sawWin || !sawLoss {
		t.Errorf("never saw both outcomes (won %v, lost %v)", sawWin, sawLoss)
	}
}

func TestOldB892GhazbanOgreGoesToTheOnePlayerWithMostLife(t *testing.T) {
	cases := []struct {
		name  string
		lives [4]int
		want  int // seat index that controls the Ogre after upkeep
	}{
		{"an opponent leads", [4]int{20, 25, 20, 20}, 1},
		{"its controller leads", [4]int{25, 20, 20, 20}, 0},
		{"a tie for the most", [4]int{25, 25, 20, 20}, 0},
		{"all level", [4]int{20, 20, 20, 20}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			ogre := effectstest.B12Push(g, me.ID, "Ghazbán Ogre", "Creature — Ogre", oldB892Ogre, 2, 2)
			g.WithWriteLock(func() {
				for i, l := range tc.lives {
					g.Seats[i].Life = l
				}
			})
			effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
			effectstest.PassPriorityAroundTable(t, g)
			if got := effectstest.LayeredCard(t, g, ogre).Controller; got != g.Seats[tc.want].ID {
				t.Errorf("the Ogre is controlled by seat %d's player, want seat %d's", seatOf(g, got), tc.want)
			}
		})
	}
}

func seatOf(g *game.Game, id uuid.UUID) int {
	for i, p := range g.Seats {
		if p.ID == id {
			return i
		}
	}
	return -1
}
