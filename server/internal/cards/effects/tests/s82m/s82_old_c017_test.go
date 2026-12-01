package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c017_test.go — gap batch c017 (S82 OLD, #5562, #5567, #5568, #5569).
// Every card is the real catalog entry played through the engine.

const (
	c017Gustcloak = "715b4a12-a392-411b-935b-7bd64a270421"
	c017Predator  = "728464a2-9cb6-409a-a6c4-94e796a27995"
	c017Reminisce = "296c4d2b-e41c-416b-807e-5b4db638ec57"
	c017Hypnotist = "937de7f3-7f7f-4fd4-8531-0b90a11815c8"
	c017Clock     = "5d0f4665-aa10-4251-b590-129b59274fb3"
	c017Rain      = "c7d398a4-0eb3-43cc-9952-35f3b791aa7a"
	c017Specter   = "f20f0bf4-c74b-4df7-a849-270c35f5d99e"
	c017Explosion = "8e560a3a-c81b-43b3-b622-5c66ef655647"
	c017Plasma    = "540c5225-845e-4498-baae-0fbb836c1f38"
	c017Disrepair = "311666bf-705b-4f78-a0b3-0d5bf46db205"
)

func TestS82OldC017EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		c017Gustcloak: "Gustcloak Sentinel", c017Predator: "Kavu Predator", c017Reminisce: "Reminisce",
		c017Hypnotist: "Sadistic Hypnotist", c017Clock: "Clock of Omens", c017Rain: "Rain of Blades",
		c017Specter: "Shimian Specter", c017Explosion: "Erratic Explosion", c017Plasma: "Primal Plasma",
		c017Disrepair: "Quiet Disrepair",
	} {
		effectstest.CmdrB21AssertFull(t, oracle, name)
	}
}

func c017Blocked(t *testing.T) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	sentinel := effectstest.B12Push(g, me.ID, "Gustcloak Sentinel", "Creature — Human Soldier", c017Gustcloak, 3, 3)
	wall := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 4})
	effectstest.DeclareAttack(t, g, opp.ID, sentinel)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(wall, sentinel); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	return g, sentinel
}

func c017Combat(g *game.Game, id uuid.UUID) (tapped, attacking bool) {
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == id {
			return g.Battlefield.Cards[i].Tapped, g.Battlefield.Cards[i].AttackingTarget != uuid.Nil
		}
	}
	return false, false
}

func TestS82OldC017GustcloakSentinelMayUntapAndLeaveCombatWhenBlocked(t *testing.T) {
	g, sentinel := c017Blocked(t)
	if tapped, attacking := c017Combat(g, sentinel); !tapped || !attacking {
		t.Fatalf("before the trigger: tapped=%v attacking=%v, want both", tapped, attacking)
	}
	effectstest.AnswerLatestTriggerPrompt(t, g, g.Seats[0].ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if tapped, attacking := c017Combat(g, sentinel); tapped || attacking {
		t.Errorf("accepted: tapped=%v attacking=%v, want untapped and out of combat", tapped, attacking)
	}
}

func TestS82OldC017GustcloakSentinelDeclinedStaysInCombat(t *testing.T) {
	g, sentinel := c017Blocked(t)
	effectstest.AnswerLatestTriggerPrompt(t, g, g.Seats[0].ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if tapped, attacking := c017Combat(g, sentinel); !tapped || !attacking {
		t.Errorf("declined: tapped=%v attacking=%v, want it still tapped and attacking", tapped, attacking)
	}
}

func TestS82OldC017KavuPredatorGrowsByTheLifeAnOpponentGains(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	kavu := effectstest.B12Push(g, me.ID, "Kavu Predator", "Creature — Kavu", c017Predator, 2, 2)
	effectstest.GainLifeNow(t, g, kavu, me, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PlusOnes(g, kavu); got != 0 {
		t.Fatalf("its controller gained life: %d counters, want 0", got)
	}
	effectstest.GainLifeNow(t, g, kavu, opp, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PlusOnes(g, kavu); got != 3 {
		t.Fatalf("an opponent gained 3: %d counters, want 3", got)
	}
	if !effectstest.HasEffectiveKeyword(t, g, kavu, "trample") {
		t.Error("Kavu Predator lost trample")
	}
}

func TestS82OldC017ReminisceShufflesTheTargetsGraveyardIntoTheirLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for i := 0; i < 3; i++ {
		opp.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Old", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	}
	mine := me.Graveyard.Size()
	lib := opp.Library.Size()
	effectstest.CastAt(t, g, "Reminisce", "Sorcery", c017Reminisce, effectstest.PbPlayer(opp.ID))
	if opp.Graveyard.Size() != 0 || opp.Library.Size() != lib+3 {
		t.Errorf("graveyard %d library %d, want 0 and %d", opp.Graveyard.Size(), opp.Library.Size(), lib+3)
	}
	if me.Graveyard.Size() != mine+1 {
		t.Errorf("caster's graveyard %d, want %d (only Reminisce itself)", me.Graveyard.Size(), mine+1)
	}
}

func TestS82OldC017SadisticHypnotistSacrificesACreatureAndTheTargetDiscardsTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for opp.Hand.Size() > 0 {
		_, _ = opp.Hand.PopTop()
	}
	keep := effectstest.EoHand(opp, "Keep", "Instant")
	pitchA := effectstest.EoHand(opp, "PitchA", "Instant")
	pitchB := effectstest.EoHand(opp, "PitchB", "Instant")
	hyp := effectstest.B12Push(g, me.ID, "Sadistic Hypnotist", "Creature — Human Minion", c017Hypnotist, 2, 2)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 1)
	effectstest.AdvanceToMain(t, g)
	// Sorcery speed only: refused outside a main phase, with a sacrifice, then allowed.
	if err := g.ActivateCatalogAbility(me.ID, hyp, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{fodder}}); err == nil {
		t.Fatal("activated with no target")
	}
	effectstest.B16Activate(t, g, me.ID, hyp, 0, game.ActivateAbilityParams{
		SacrificeIDs: []uuid.UUID{fodder},
		Targets:      []game.TargetRef{effectstest.PbPlayer(opp.ID)},
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, opp.ID, pitchA, pitchB)
	if g.Battlefield.Contains(fodder) {
		t.Error("the sacrificed creature is still on the battlefield")
	}
	if opp.Hand.Size() != 1 || !opp.Hand.Contains(keep) {
		t.Errorf("hand %d, want only the card they kept", opp.Hand.Size())
	}
}

func TestS82OldC017SadisticHypnotistIsRefusedAtInstantSpeed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	hyp := effectstest.B12Push(g, me.ID, "Sadistic Hypnotist", "Creature — Human Minion", c017Hypnotist, 2, 2)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 1)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	err := g.ActivateCatalogAbility(me.ID, hyp, 0, game.ActivateAbilityParams{
		Strict:       true,
		SacrificeIDs: []uuid.UUID{fodder},
		Targets:      []game.TargetRef{effectstest.PbPlayer(opp.ID)},
	})
	if err == nil {
		t.Fatal("activated during combat")
	}
	if !g.Battlefield.Contains(fodder) {
		t.Error("the creature was sacrificed by a refused activation")
	}
}

func TestS82OldC017ClockOfOmensTapsTwoArtifactsToUntapAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	clock := effectstest.B12Push(g, me.ID, "Clock of Omens", "Artifact", c017Clock, 0, 0)
	a := effectstest.B12Permanent(g, me.ID, "Rock A", "Artifact")
	b := effectstest.B12Permanent(g, me.ID, "Rock B", "Artifact")
	spent := effectstest.B12Permanent(g, me.ID, "Spent", "Artifact")
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B16Tap(g, spent)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, clock, 0, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{a}, Targets: effectstest.B16TargetCard(spent)}); err == nil {
		t.Fatal("paid with one artifact")
	}
	if err := g.ActivateCatalogAbility(me.ID, clock, 0, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{a, bear}, Targets: effectstest.B16TargetCard(spent)}); err == nil {
		t.Fatal("paid with a creature that is not an artifact")
	}
	effectstest.B16Activate(t, g, me.ID, clock, 0, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{a, b}, Targets: effectstest.B16TargetCard(spent)})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.B16Tapped(t, g, spent) {
		t.Error("the target artifact stayed tapped")
	}
	if !effectstest.B16Tapped(t, g, a) || !effectstest.B16Tapped(t, g, b) {
		t.Error("the two artifacts paid as the cost were not tapped")
	}
	if effectstest.B16Tapped(t, g, clock) {
		t.Error("the Clock itself tapped though it was not named in the cost")
	}
}

func TestS82OldC017ClockOfOmensMayTapItselfAsOneOfTheTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	clock := effectstest.B12Push(g, me.ID, "Clock of Omens", "Artifact", c017Clock, 0, 0)
	a := effectstest.B12Permanent(g, me.ID, "Rock A", "Artifact")
	spent := effectstest.B12Permanent(g, me.ID, "Spent", "Artifact")
	effectstest.B16Tap(g, spent)
	effectstest.AdvanceToMain(t, g)
	effectstest.B16Activate(t, g, me.ID, clock, 0, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{clock, a}, Targets: effectstest.B16TargetCard(spent)})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.B16Tapped(t, g, spent) {
		t.Error("the target artifact stayed tapped")
	}
}

func TestS82OldC017RainOfBladesHurtsOnlyAttackingCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	small := effectstest.B12Creature(g, me.ID, "Small", "Creature — Bear", 1, 1)
	big := effectstest.B12Creature(g, me.ID, "Big", "Creature — Bear", 3, 3)
	idle := effectstest.B12Creature(g, me.ID, "Idle", "Creature — Bear", 1, 1)
	effectstest.DeclareAttack(t, g, opp.ID, small, big)
	id := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: id, Name: "Rain of Blades", TypeLine: "Instant", OracleID: c017Rain, ManaCost: "{W}", Owner: opp.ID, Controller: opp.ID})
	effectstest.B06AddMana(opp, "W")
	if err := g.CastSpell(opp.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(small) {
		t.Error("the attacking 1/1 survived")
	}
	if !g.Battlefield.Contains(big) || !g.Battlefield.Contains(idle) {
		t.Error("the 3/3 attacker or the creature that was not attacking died")
	}
}

func TestS82OldC017ShimianSpecterExilesEveryCopyOfAChosenNonlandCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	specter := effectstest.B12Push(g, me.ID, "Shimian Specter", "Creature — Specter", c017Specter, 2, 2)
	ids := effectstest.RevealHand(opp,
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}"},
		game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}"})
	gy := uuid.New()
	opp.Graveyard.PushTop(game.Card{InstanceID: gy, Name: "Divination", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	lib := uuid.New()
	opp.Library.PushTop(game.Card{InstanceID: lib, Name: "Divination", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	other := uuid.New()
	opp.Library.PushTop(game.Card{InstanceID: other, Name: "Opt", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID})
	effectstest.DealCombatDamageToPlayer(g, specter, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.OpenVariant(t, g)
	if slices.Contains(p.PickTargetCards, ids[0]) {
		t.Fatal("a land was offered")
	}
	if err := g.ResolvePendingChoice(p.ID, me.ID, []uuid.UUID{ids[1]}); err != nil {
		t.Fatalf("resolve the pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// "All cards": the graveyard copy is public and taken with no choice; the
	// hand and the library are searched, so the chooser names what they find.
	if effectstest.SearchChoiceFor(g, me.ID) == nil {
		t.Fatal("no search prompt for the hand and the library")
	}
	effectstest.AnswerSearchByID(t, g, me.ID, ids[1], ids[2], lib)
	for name, id := range map[string]uuid.UUID{"chosen card": ids[1], "hand copy": ids[2], "graveyard copy": gy, "library copy": lib} {
		if !g.Exile.Contains(id) {
			t.Errorf("the %s was not exiled", name)
		}
	}
	if g.Exile.Contains(other) || g.Exile.Contains(ids[0]) {
		t.Error("a card with another name was exiled")
	}
}

func TestS82OldC017ErraticExplosionDealsTheManaValueAndBottomsEveryRevealedCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	me.Library.Cards = nil
	bottom := effectstest.SeedLibraryTop(me, "Bottom", "Creature — Bear", "{1}")
	hit := effectstest.SeedLibraryTop(me, "Hit", "Creature — Bear", "{2}{R}")
	land := effectstest.SeedLibraryTop(me, "Mountain", "Basic Land — Mountain", "")
	life := effectstest.LifeOf(g, opp.ID)
	effectstest.CastAt(t, g, "Erratic Explosion", "Sorcery", c017Explosion, effectstest.PbPlayer(opp.ID))
	if order := effectstest.PutInLibraryChoiceFor(g, me.ID); order != nil {
		if err := g.ResolvePutInLibrary(order.ID, me.ID, order.ScryCards, nil); err != nil {
			t.Fatalf("ResolvePutInLibrary: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != life-3 {
		t.Errorf("life %d, want %d", got, life-3)
	}
	if me.Hand.Contains(hit) {
		t.Error("the nonland card went to hand")
	}
	if me.Library.Size() != 3 {
		t.Fatalf("library has %d cards, want 3", me.Library.Size())
	}
	// The unrevealed card stays on top (last, the library being stored
	// bottom-first) with both revealed cards under it.
	if me.Library.Cards[len(me.Library.Cards)-1].InstanceID != bottom {
		t.Error("the unrevealed card should still be the top card, with both revealed cards under it")
	}
	for _, id := range []uuid.UUID{hit, land} {
		if !me.Library.Contains(id) {
			t.Error("a revealed card is not in the library")
		}
	}
}

func TestS82OldC017PrimalPlasmaBecomesTheChosenForm(t *testing.T) {
	for _, tc := range []struct {
		pick       int
		power, tgh int
		flying     bool
		defender   bool
	}{
		{0, 3, 3, false, false},
		{1, 2, 2, true, false},
		{2, 1, 6, false, true},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.ToMainForCost(t, g)
		id := effectstest.PushHandCardWithManaCost(me, "Primal Plasma", "Creature — Elemental Shapeshifter", "")
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == id {
				me.Hand.Cards[i].OracleID = c017Plasma
				me.Hand.Cards[i].Power, me.Hand.Cards[i].Toughness = 0, 0
			}
		}
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerOptionPick(t, g, me.ID, tc.pick)
		effectstest.PassPriorityAroundTable(t, g)
		if p, th := effectstest.EffectivePower(t, g, id), effectstest.EffectiveToughness(t, g, id); p != tc.power || th != tc.tgh {
			t.Errorf("form %d: %d/%d, want %d/%d", tc.pick, p, th, tc.power, tc.tgh)
		}
		if got := effectstest.HasEffectiveKeyword(t, g, id, "flying"); got != tc.flying {
			t.Errorf("form %d: flying = %v", tc.pick, got)
		}
		if got := effectstest.HasEffectiveKeyword(t, g, id, "defender"); got != tc.defender {
			t.Errorf("form %d: defender = %v", tc.pick, got)
		}
		if subs := effectstest.EffectiveSubtypes(t, g, id); slices.Contains(subs, "Wall") || !slices.Contains(subs, "Shapeshifter") {
			t.Errorf("form %d subtypes %v, want Shapeshifter and no Wall", tc.pick, subs)
		}
	}
}

func c017Upkeep(t *testing.T, g *game.Game, me *game.Player, mode int) {
	t.Helper()
	effectstest.B12ToMyNextUpkeep(t, g)
	c := effectstest.ModePickChoiceFor(g, me.ID)
	if c == nil {
		effectstest.PassPriorityAroundTable(t, g)
		c = effectstest.ModePickChoiceFor(g, me.ID)
	}
	if c == nil {
		t.Fatal("the upkeep trigger asked for no mode")
	}
	if err := g.ResolveModePick(c.ID, me.ID, []int{mode}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestS82OldC017QuietDisrepairDestroysTheEnchantedPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	rock := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	aura := effectstest.AuraCast(t, g, "Quiet Disrepair", c017Disrepair, rock)
	if !g.Battlefield.Contains(aura) {
		t.Fatal("the Aura did not enter on the artifact")
	}
	life := me.Life
	c017Upkeep(t, g, me, 0)
	if g.Battlefield.Contains(rock) {
		t.Error("the enchanted artifact survived")
	}
	if g.Battlefield.Contains(aura) {
		t.Error("the Aura stayed with nothing to enchant")
	}
	if me.Life != life {
		t.Errorf("life %d, want %d", me.Life, life)
	}
}

func TestS82OldC017QuietDisrepairSecondModeGainsTwoLifeAndKeepsThePermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	rock := effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")
	aura := effectstest.AuraCast(t, g, "Quiet Disrepair", c017Disrepair, rock)
	life := me.Life
	c017Upkeep(t, g, me, 1)
	if me.Life != life+2 {
		t.Errorf("life %d, want %d", me.Life, life+2)
	}
	if !g.Battlefield.Contains(rock) || !g.Battlefield.Contains(aura) {
		t.Error("the gain-life mode destroyed something")
	}
}

func TestS82OldC017QuietDisrepairOnlyEnchantsArtifactsAndEnchantments(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	bear := effectstest.B12Creature(g, g.Seats[1].ID, "Bear", "Creature — Bear", 2, 2)
	if err := effectstest.CastCatalogSpellErr(t, g, "Quiet Disrepair", "Enchantment — Aura", c017Disrepair, []game.TargetRef{{Kind: game.TargetCard, ID: bear}}); err == nil {
		t.Error("enchanted a plain creature")
	}
}

var _ = effects.Lookup
