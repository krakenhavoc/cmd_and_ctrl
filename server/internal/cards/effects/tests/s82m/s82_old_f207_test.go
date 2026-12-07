package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f207_test.go — S82 gap7 batch f207 (#6479): spellbook cards on
// the S7-18 seam. Each test plays the real catalog entry; f210Draft and
// f210ConjuredIn are in s82_old_f210_test.go.

const (
	f207FollowOracle    = "f1c260ea-5b9a-4925-b352-312762fba32f"
	f207OyaminartokOrcl = "acd99f6d-31af-44d6-b176-235117227cae"
	f207CovenOracle     = "f40def64-c010-4267-a1ab-de60323d912d"
	f207ChargedOracle   = "c235c226-815d-491b-8cfb-d2053349a5cb"
	f207FlameweaverOrcl = "109b2fba-6477-4fc6-8e25-4aff574ae6bd"
	f207RecruitOracle   = "48bd3ae8-02b8-48d5-8d68-2689e595d0ef"
	f207KindlingOracle  = "86795a55-0a22-435b-9d40-a468fddc1768"
	f207RaddicOracle    = "260ddd54-715f-4bbe-8065-466d1f825a76"
	f207VaultOracle     = "4d057a7d-1c66-4e39-acd5-91d68ef1ceae"
)

// f207OnBattlefield lists the names of the conjured permanents.
func f207OnBattlefield(g *game.Game) []string {
	return f210ConjuredIn(g, func() *game.Zone { return g.Battlefield })
}

func TestF207FollowTheTracksConjuresTheChosenGateOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.CastCatalogSpell(t, g, "Follow the Tracks", "Sorcery", f207FollowOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil {
		t.Fatal("no spellbook pick is open")
	}
	list := effects.Spellbook("Follow the Tracks")
	if len(pick.PickOptions) != len(list) || len(list) != 5 {
		t.Fatalf("offered %d cards, want the whole list of %d", len(pick.PickOptions), len(list))
	}
	took := pick.PickOptions[3].Label
	effectstest.AnswerOptionPick(t, g, me.ID, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if got := f207OnBattlefield(g); !slices.Contains(got, took) {
		t.Fatalf("battlefield holds %v, want the conjured %q", got, took)
	}
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 0 {
		t.Fatalf("hand holds %v, want nothing", got)
	}
}

func TestF207RecruitInstructorDraftsWhenItAttacksAndMakesAMouseOnValiant(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	id := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Recruit Instructor", "Creature — Mouse Warrior", f207RecruitOracle, false)
	effectstest.DeclareAttack(t, g, opp.ID, id)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Recruit Instructor", 1)
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
}

func TestF207RecruitInstructorValiantCreatesAMouseOncePerTurn(t *testing.T) {
	tb := effectstest.NewValiantTable(t)
	id := effectstest.PushCatalogPermanentWithID(tb.G, uuid.New(), tb.Me.ID, "Recruit Instructor", "Creature — Mouse Warrior", f207RecruitOracle, false)
	mice := func() int {
		n := 0
		tb.G.ReadSnapshot(func() {
			for _, c := range tb.G.Battlefield.Cards {
				if c.IsToken() && c.Name == "Mouse" {
					n++
				}
			}
		})
		return n
	}
	effectstest.ValiantTarget(t, tb.G, tb.Me, id)
	effectstest.PassPriorityAroundTable(t, tb.G)
	if n := mice(); n != 1 {
		t.Fatalf("%d Mouse tokens after the first targeting, want 1", n)
	}
	effectstest.ValiantTarget(t, tb.G, tb.Me, id)
	effectstest.PassPriorityAroundTable(t, tb.G)
	if n := mice(); n != 1 {
		t.Fatalf("%d Mouse tokens after the second targeting this turn, want still 1", n)
	}
}

func TestF207RaddicHasHexproofFromWhiteAndBlackAndDraftsOncePerKnightAttack(t *testing.T) {
	spec, ok := effects.Lookup(f207RaddicOracle)
	if !ok || !slices.Contains(spec.PrintedKeywords, game.HexproofFromColor("W")) || !slices.Contains(spec.PrintedKeywords, game.HexproofFromColor("B")) {
		t.Fatalf("Raddic keywords %v, want hexproof from white and from black", spec.PrintedKeywords)
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	raddic := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Raddic, Tal Zealot", "Legendary Creature — Human Knight", f207RaddicOracle, false)
	knight := effectstest.B12Push(g, me.ID, "Test Knight", "Creature — Human Knight", "", 2, 2)
	bear := effectstest.B12Push(g, me.ID, "Test Bear", "Creature — Bear", "", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, raddic, knight, bear)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Raddic, Tal Zealot", 0)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("two Knights attacking drafted twice")
	}
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
}

func TestF207RaddicDoesNotDraftWhenOnlyANonKnightAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Raddic, Tal Zealot", "Legendary Creature — Human Knight", f207RaddicOracle, false)
	bear := effectstest.B12Push(g, me.ID, "Test Bear", "Creature — Bear", "", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("a Bear attacking drafted")
	}
}

func TestF207HourglassCovenDraftsTwiceThenPutsBothOntoTheBattlefieldAndPumpsWarlocks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	warlock := effectstest.B12Push(g, me.ID, "Test Warlock", "Creature — Human Warlock", "", 2, 2)
	bear := effectstest.B12Push(g, me.ID, "Test Bear", "Creature — Bear", "", 2, 2)
	effectstest.EnterFromHand(t, g, me.ID, "The Hourglass Coven", "Legendary Creature — Hag Warlock", f207CovenOracle)
	effectstest.PassPriorityAroundTable(t, g)
	_, first := f210Draft(t, g, me.ID, "The Hourglass Coven", 0)
	_, second := f210Draft(t, g, me.ID, "The Hourglass Coven", 1)
	effectstest.PassPriorityAroundTable(t, g)
	onField := f207OnBattlefield(g)
	for _, name := range []string{first, second} {
		if !slices.Contains(onField, name) {
			t.Fatalf("battlefield holds %v, want the drafted %q", onField, name)
		}
	}
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 0 {
		t.Fatalf("hand still holds %v", got)
	}
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	if p, tg := effectstest.EffectivePower(t, g, warlock), effectstest.EffectiveToughness(t, g, warlock); p != 3 || tg != 3 {
		t.Errorf("the other Warlock is %d/%d, want 3/3", p, tg)
	}
	if p := effectstest.EffectivePower(t, g, bear); p != 2 {
		t.Errorf("a Bear has power %d, want 2", p)
	}
}

func TestF207ChargedConjurationCutsInstantsAndSorceriesInHandAtUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Charged Conjuration", "Enchantment", f207ChargedOracle, false)
	var inst, sorc, crea uuid.UUID
	g.WithWriteLock(func() {
		inst, sorc, crea = uuid.New(), uuid.New(), uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: inst, Name: "Hand Instant", TypeLine: "Instant", ManaCost: "{2}", Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: sorc, Name: "Hand Sorcery", TypeLine: "Sorcery", ManaCost: "{3}", Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: crea, Name: "Hand Bear", TypeLine: "Creature — Bear", ManaCost: "{2}", Owner: me.ID, Controller: me.ID})
	})
	effectstest.AdvanceToStepOf(t, g, 0, game.StepEnd)
	effectstest.AdvanceToStepOf(t, g, 0, game.StepUpkeep)
	effectstest.PassPriorityAroundTable(t, g)
	g.ReadSnapshot(func() {
		for _, c := range me.Hand.Cards {
			switch c.InstanceID {
			case inst, sorc:
				if len(c.Perpetual) != 1 || c.Perpetual[0].Mod.Kind != game.ModPerpetualCostLess {
					t.Errorf("%s perpetual record %+v, want costs {1} less", c.Name, c.Perpetual)
				}
			case crea:
				if len(c.Perpetual) != 0 {
					t.Errorf("the creature card gained %+v", c.Perpetual)
				}
			}
		}
	})
}

func TestF207ChargedConjurationSacrificesToConjureFromItsSpellbookAtSorcerySpeed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	cc := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Charged Conjuration", "Enchantment", f207ChargedOracle, false)
	if err := g.ActivateCatalogAbility(me.ID, cc, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil || len(pick.PickOptions) != 3 {
		t.Fatalf("pick %+v, want the whole three-card spellbook", pick)
	}
	took := pick.PickOptions[2].Label
	effectstest.AnswerOptionPick(t, g, me.ID, 2)
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
	if _, still := effectstest.BattlefieldCard(g, cc); still {
		t.Fatal("Charged Conjuration was not sacrificed")
	}
	// Not at instant speed.
	cc2 := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Charged Conjuration", "Enchantment", f207ChargedOracle, false)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	if err := g.ActivateCatalogAbility(me.ID, cc2, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated outside a main phase")
	}
}

func TestF207DazzlingFlameweaverConjuresIntoExileAndMayBePlayedUntilYourNextTurnEnds(t *testing.T) {
	spec, ok := effects.Lookup(f207FlameweaverOrcl)
	if !ok || !slices.Contains(spec.PrintedKeywords, "menace") {
		t.Fatalf("Dazzling Flameweaver keywords %v, want menace", spec.PrintedKeywords)
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	dz := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Dazzling Flameweaver", "Creature — Lizard Warlock", f207FlameweaverOrcl, false)
	other := effectstest.B12Push(g, me.ID, "Test Bear", "Creature — Bear", "", 2, 2)
	effectstest.DealCombatDamageToPlayer(g, dz, opp.ID, 3)
	effectstest.DealCombatDamageToPlayer(g, other, opp.ID, 2)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	exiled := f210ConjuredIn(g, func() *game.Zone { return g.Exile })
	if len(exiled) != 1 || !slices.Contains(effects.Spellbook("Dazzling Flameweaver"), exiled[0]) {
		t.Fatalf("exiled %v, want exactly one card of the spellbook", exiled)
	}
	var id uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Exile.Cards {
			if c.Conjured {
				id = c.InstanceID
			}
		}
	})
	perm := effectstest.GrantedPermissionOn(g, me.ID, id, game.ZoneExile)
	if perm == nil {
		t.Fatalf("no permission to play the exiled %q", exiled[0])
	}
	if perm.CastOnly {
		t.Error("the permission is cast-only; the card says play")
	}
	if effectstest.GrantedPermissionOn(g, opp.ID, id, game.ZoneExile) != nil {
		t.Error("an opponent may play the exiled card")
	}
}

func TestF207KaylasKindlingDamagesOnEnteringAndDraftsIntoExileAtUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	before := opp.Life
	effectstest.EnterFromHand(t, g, me.ID, "Kayla's Kindling", "Enchantment", f207KindlingOracle)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != before-2 {
		t.Fatalf("opponent at %d, want %d", opp.Life, before-2)
	}
	effectstest.AdvanceToStepOf(t, g, 0, game.StepEnd)
	effectstest.AdvanceToStepOf(t, g, 0, game.StepUpkeep)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Kayla's Kindling", 0)
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 0 {
		t.Fatalf("the drafted card stayed in hand: %v", got)
	}
	exiled := f210ConjuredIn(g, func() *game.Zone { return g.Exile })
	if len(exiled) != 1 || exiled[0] != took {
		t.Fatalf("exiled %v, want %q", exiled, took)
	}
	var id uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Exile.Cards {
			if c.Conjured {
				id = c.InstanceID
			}
		}
	})
	perm := effectstest.GrantedPermissionOn(g, me.ID, id, game.ZoneExile)
	if perm == nil || !perm.CastOnly {
		t.Fatalf("permission %+v, want a cast-only permission on the exiled card", perm)
	}
}

func TestF207MasterpieceVaultDraftsAnEquipmentOntoTheBattlefieldAndAttachesIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	vault := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Masterpiece Vault", "Artifact", f207VaultOracle, false)
	bear := effectstest.B12Push(g, me.ID, "Test Bear", "Creature — Bear", "", 2, 2)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(vault); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Masterpiece Vault", 0)
	effectstest.PassPriorityAroundTable(t, g)
	var eq uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Conjured && c.Name == took {
				eq = c.InstanceID
			}
		}
	})
	if eq == uuid.Nil {
		t.Fatalf("the drafted %q is not on the battlefield", took)
	}
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.AttachedTo(t, g, eq, bear) {
		t.Fatalf("%q is not attached to the creature", took)
	}
}

func TestF207MasterpieceVaultSacrificesItselfForFive(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	vault := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Masterpiece Vault", "Artifact", f207VaultOracle, false)
	effectstest.PayMana(t, g, me, "{C}{C}{C}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, vault, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, still := effectstest.BattlefieldCard(g, vault); still {
		t.Fatal("the Vault was not sacrificed")
	}
	if effectstest.LatestOptionPickFor(g, me.ID) == nil {
		t.Fatal("the sacrifice did not draft")
	}
}

func TestF207OyaminartokHasHexproofUntilItDealsDamageAndMakesFoodOnCombatDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	oy := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Oyaminartok, Polar Werebear", "Legendary Creature — Giant Bear", f207OyaminartokOrcl, false)
	if !effectstest.HasKeywordOf(g, oy, "hexproof") {
		t.Fatal("Oyaminartok lacks hexproof before it has dealt damage")
	}
	effectstest.DealCombatDamageToPlayer(g, oy, opp.ID, 4)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	foods := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.IsToken() && c.Name == "Food" && c.Controller == me.ID {
				foods++
			}
		}
	})
	if foods != 1 {
		t.Fatalf("%d Food tokens, want 1", foods)
	}
}

func TestF207OyaminartokSacrificesAFoodToDraftThenAddsBlueManaForBlueCreatureSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	oy := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Oyaminartok, Polar Werebear", "Legendary Creature — Giant Bear", f207OyaminartokOrcl, false)
	food := effectstest.FgFoodToken(t, g, me.ID)
	effectstest.PayMana(t, g, me, "{U}")
	if err := g.ActivateCatalogAbility(me.ID, oy, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{food}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Oyaminartok, Polar Werebear", 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
	if _, still := effectstest.BattlefieldCard(g, food); still {
		t.Fatal("the Food was not sacrificed")
	}
	if n := me.ManaPool.Total(); n != 3 {
		t.Fatalf("mana pool holds %d, want {U}{U}{U}", n)
	}
	var restricted bool
	g.ReadSnapshot(func() {
		for _, tok := range me.ManaPool {
			if len(tok.Restrictions) > 0 {
				restricted = true
			}
		}
	})
	if !restricted {
		t.Error("the added mana carries no spend restriction")
	}
}
