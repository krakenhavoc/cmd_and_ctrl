package testss82m

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f210_test.go — S82 gap7 batch f210 (#6479) and the S7-18
// spellbook seam (spellbooks.go). Each test plays the real catalog entry.

const (
	f210WitchOracle    = "263d9b81-22ac-443a-a43a-3363652d554d"
	f210DiscipleOracle = "e5391540-78e3-4ca8-a207-37c606722065"
	f210IshkanahOracle = "c9be8101-899a-495c-8130-ccfef072455e"
	f210KeyOracle      = "16cdfb7f-43af-4561-bfff-1c8477c73990"
	f210BountyOracle   = "8936390b-fd33-4ef0-a044-fd1bbcce82c7"
	f210TibaltOracle   = "91fbc00a-0a2b-4351-8717-5228c72fd825"
	f210AnglerOracle   = "bbcd0ff4-c3bf-462c-8334-da9c1786bdf2"
)

// f210ConjuredIn lists the names of the conjured cards in z.
func f210ConjuredIn(g *game.Game, z func() *game.Zone) []string {
	var out []string
	g.ReadSnapshot(func() {
		zone := z()
		if zone == nil {
			return
		}
		for _, c := range zone.Cards {
			if c.Conjured {
				out = append(out, c.Name)
			}
		}
	})
	return out
}

// f210Draft checks the open spellbook pick for `seat`: three different
// cards, every one from `book`'s list. It answers `index` and returns the
// offered names and the one taken.
func f210Draft(t *testing.T, g *game.Game, seat uuid.UUID, book string, index int) (offered []string, took string) {
	t.Helper()
	pick := effectstest.LatestOptionPickFor(g, seat)
	if pick == nil {
		t.Fatalf("no spellbook pick is open: %+v", g.PendingChoices)
	}
	list := effects.Spellbook(book)
	for _, o := range pick.PickOptions {
		if !slices.Contains(list, o.Label) {
			t.Fatalf("offered %q, not in %s's spellbook", o.Label, book)
		}
		if slices.Contains(offered, o.Label) {
			t.Fatalf("offered %q twice: %+v", o.Label, pick.PickOptions)
		}
		offered = append(offered, o.Label)
	}
	if want := min(effects.SpellbookDraftSize, len(list)); len(offered) != want {
		t.Fatalf("offered %d cards, want %d", len(offered), want)
	}
	took = offered[index]
	effectstest.AnswerOptionPick(t, g, seat, index)
	return offered, took
}

func TestF210EverySpellbookCardIsACatalogCard(t *testing.T) {
	owners := effects.SpellbookOwners()
	if len(owners) == 0 {
		t.Fatal("no spellbooks are checked in")
	}
	for _, owner := range owners {
		effects.CheckSpellbook(owner)
		for _, name := range effects.Spellbook(owner) {
			tmpl, ok := game.ConjurableTemplate(name)
			if !ok {
				t.Errorf("%s: %q has no printed record", owner, name)
				continue
			}
			if _, ok := effects.Lookup(tmpl.OracleID); !ok {
				t.Errorf("%s: %q (%s) is not a catalog card", owner, name, tmpl.OracleID)
			}
		}
	}
}

func TestF210CurseboundWitchDraftsOneOfThreeFromItsSpellbookWhenItDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	witch := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Cursebound Witch", "Creature — Human Warlock", f210WitchOracle, false)
	effectstest.KillCreature(t, g, me.ID, witch)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Cursebound Witch", 1)
	got := f210ConjuredIn(g, func() *game.Zone { return me.Hand })
	if len(got) != 1 || got[0] != took {
		t.Fatalf("conjured into hand %v, want just %q", got, took)
	}
	c, ok := effectstest.HandCardNamed(me, took)
	if !ok || c.OracleID == "" {
		t.Fatalf("the drafted %q is not a printed card in hand: %+v", took, c)
	}
	if _, ok := effects.Lookup(c.OracleID); !ok {
		t.Fatalf("the drafted %q does not run its catalog entry", took)
	}
}

func TestF210SpellbookDraftIsARestorePointAndReplaysItsOffer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	witch := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Cursebound Witch", "Creature — Human Warlock", f210WitchOracle, false)
	effectstest.KillCreature(t, g, me.ID, witch)
	effectstest.PassPriorityAroundTable(t, g)
	before := effectstest.LatestOptionPickFor(g, me.ID)
	if before == nil {
		t.Fatal("no pick")
	}
	restored := effectstest.RestoreRoundTrip(t, g, true)
	pick := effectstest.LatestOptionPickFor(restored, me.ID)
	if pick == nil || len(pick.PickOptions) != len(before.PickOptions) {
		t.Fatalf("restored pick %+v, want the same offer as %+v", pick, before.PickOptions)
	}
	for i := range pick.PickOptions {
		if pick.PickOptions[i].Label != before.PickOptions[i].Label {
			t.Fatalf("restored offer %v differs from %v", pick.PickOptions, before.PickOptions)
		}
	}
	var rme *game.Player
	for _, p := range restored.Seats {
		if p.ID == me.ID {
			rme = p
		}
	}
	_, took := f210Draft(t, restored, me.ID, "Cursebound Witch", 2)
	if got := f210ConjuredIn(restored, func() *game.Zone { return rme.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("after a restore, conjured %v, want %q", got, took)
	}
}

func TestF210FaithfulDiscipleHasVigilanceAndDraftsWhenItDies(t *testing.T) {
	spec, ok := effects.Lookup(f210DiscipleOracle)
	if !ok || !slices.Contains(spec.PrintedKeywords, "vigilance") {
		t.Fatalf("Faithful Disciple keywords %v, want vigilance", spec.PrintedKeywords)
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	d := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Faithful Disciple", "Creature — Human Cleric", f210DiscipleOracle, false)
	effectstest.KillCreature(t, g, me.ID, d)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Faithful Disciple", 0)
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
}

func TestF210IshkanahPumpsOtherSpidersAndDraftsForTwoGraveyardCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	ish := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Ishkanah, Broodmother", "Legendary Creature — Spider", f210IshkanahOracle, false)
	spider := effectstest.B12Push(g, me.ID, "Test Spider", "Creature — Spider", "", 1, 1)
	bear := effectstest.B12Push(g, me.ID, "Test Bear", "Creature — Bear", "", 2, 2)
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	var sp, bp game.Card
	g.ReadSnapshot(func() {
		sp = *effectstest.FindBattlefieldCardForTest(g, spider)
		bp = *effectstest.FindBattlefieldCardForTest(g, bear)
	})
	if sp.CurrentPower() != 2 || sp.CurrentToughness() != 3 {
		t.Errorf("other Spider is %d/%d, want 2/3", sp.CurrentPower(), sp.CurrentToughness())
	}
	if bp.CurrentPower() != 2 || bp.CurrentToughness() != 2 {
		t.Errorf("a Bear is %d/%d, want 2/2", bp.CurrentPower(), bp.CurrentToughness())
	}
	// One card in the graveyard cannot pay the cost.
	one := effectstest.GraveyardCardOf(g, me, "Old One", "Instant", "{U}", "")
	effectstest.PayMana(t, g, me, "{C}{G}")
	if err := g.ActivateCatalogAbility(me.ID, ish, 0, game.ActivateAbilityParams{Strict: true, ExileIDs: []uuid.UUID{one}}); err == nil {
		t.Fatal("activated with one card to exile")
	}
	two := effectstest.GraveyardCardOf(g, me, "Old Two", "Instant", "{U}", "")
	if err := g.ActivateCatalogAbility(me.ID, ish, 0, game.ActivateAbilityParams{Strict: true, ExileIDs: []uuid.UUID{one, two}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Ishkanah, Broodmother", 0)
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
}

func TestF210KeyToTheArchiveEntersTappedDraftsThenDiscards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	key := effectstest.EnterFromHand(t, g, me.ID, "Key to the Archive", "Artifact", f210KeyOracle)
	var tapped bool
	g.ReadSnapshot(func() { tapped = effectstest.FindBattlefieldCardForTest(g, key).Tapped })
	if !tapped {
		t.Error("Key to the Archive entered untapped")
	}
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Key to the Archive", 0)
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
	if c := effectstest.LatestChooseCardsFor(g, me.ID); c == nil || !strings.Contains(c.Reason, "discard a card") {
		t.Fatal("no discard after the draft")
	}
	spec, _ := effects.Lookup(f210KeyOracle)
	if len(spec.ManaAbilities) != 1 || !spec.ManaAbilities[0].Cost.Tap {
		t.Fatalf("mana abilities %+v, want one {T} ability", spec.ManaAbilities)
	}
}

func TestF210SlayersBountyLooksAtCreatureCardsAndDraftsWhenAClueIsSacrificed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	beast := effectstest.HandCardForTest(opp, "Hidden Beast", "Creature — Beast", "")
	bolt := effectstest.HandCardForTest(opp, "Hidden Bolt", "Instant", "")
	bounty := effectstest.EnterFromHand(t, g, me.ID, "Slayer's Bounty", "Legendary Artifact — Clue", f210BountyOracle)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	var knowsBeast, knowsBolt bool
	g.ReadSnapshot(func() {
		for _, c := range opp.Hand.Cards {
			if c.InstanceID == beast {
				knowsBeast = c.IsKnownTo(me.ID)
			}
			if c.InstanceID == bolt {
				knowsBolt = c.IsKnownTo(me.ID)
			}
		}
	})
	if !knowsBeast || knowsBolt {
		t.Fatalf("looked at the creature card: %v, the instant: %v; want true, false", knowsBeast, knowsBolt)
	}
	// Sacrificing Slayer's Bounty to its own ability drafts, and draws.
	effectstest.PayMana(t, g, me, "{C}{C}")
	hand := len(me.Hand.Cards)
	if err := g.ActivateCatalogAbility(me.ID, bounty, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Slayer's Bounty", 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
	if n := len(me.Hand.Cards); n != hand+2 {
		t.Fatalf("hand %d, want %d (a draw and a draft)", n, hand+2)
	}
}

func TestF210SlayersBountyDraftsWhenAnotherClueIsSacrificed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Slayer's Bounty", "Legendary Artifact — Clue", f210BountyOracle, false)
	clue := effectstest.B12Push(g, me.ID, "Clue", "Token Artifact — Clue", "", 0, 0)
	other := effectstest.B12Push(g, me.ID, "Treasure", "Token Artifact — Treasure", "", 0, 0)
	effectstest.SacrificeNow(t, g, me.ID, other)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("a Treasure's sacrifice drafted")
	}
	effectstest.SacrificeNow(t, g, me.ID, clue)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Slayer's Bounty", 2)
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
}

func TestF210TibaltAddsRedDraftsIntoExileAndMayCastItThisTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	tib := effectstest.PushWalkerForTest(g, me.ID, "Tibalt, Wicked Tormentor", f210TibaltOracle, 3)
	if err := g.ActivateCatalogAbility(me.ID, tib, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate +1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Tibalt, Wicked Tormentor", 0)
	if n := me.ManaPool.Total(); n != 2 {
		t.Errorf("mana pool %d, want {R}{R}", n)
	}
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
	if effectstest.GrantedPermissionOn(g, me.ID, id, game.ZoneExile) == nil {
		t.Fatalf("no permission to cast the exiled %q", took)
	}
}

func TestF210TibaltPunisherDamagesTheTargetOrItsControllerAndRummages(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	tib := effectstest.PushWalkerForTest(g, me.ID, "Tibalt, Wicked Tormentor", f210TibaltOracle, 3)
	ogre := effectstest.B12Push(g, opp.ID, "Ogre", "Creature — Ogre", "", 3, 5)
	if err := g.ActivateCatalogAbility(me.ID, tib, 1, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: ogre}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, opp.ID, false)
	var dmg int
	g.ReadSnapshot(func() { dmg = effectstest.FindBattlefieldCardForTest(g, ogre).DamageMarked })
	if dmg != 4 {
		t.Fatalf("declining left %d damage on the target, want 4", dmg)
	}
	// Next turn, the other branch: the controller takes 4 and Tibalt's
	// controller may rummage.
	g2 := effectstest.NewCatalogGame(t)
	me2, opp2 := g2.Seats[0], g2.Seats[1]
	effectstest.AdvanceTo(t, g2, game.StepPrecombatMain)
	tib2 := effectstest.PushWalkerForTest(g2, me2.ID, "Tibalt, Wicked Tormentor", f210TibaltOracle, 3)
	ogre2 := effectstest.B12Push(g2, opp2.ID, "Ogre", "Creature — Ogre", "", 3, 5)
	effectstest.HandCardForTest(me2, "Spare", "Instant", "")
	life := opp2.Life
	if err := g2.ActivateCatalogAbility(me2.ID, tib2, 1, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: ogre2}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g2)
	effectstest.AnswerPayUnless(t, g2, opp2.ID, true)
	if opp2.Life != life-4 {
		t.Fatalf("paying cost the controller %d life, want 4", life-opp2.Life)
	}
	g2.ReadSnapshot(func() { dmg = effectstest.FindBattlefieldCardForTest(g2, ogre2).DamageMarked })
	if dmg != 0 {
		t.Fatalf("the target took %d after its controller paid", dmg)
	}
	if effectstest.LatestChooseCardsFor(g2, me2.ID) == nil {
		t.Fatalf("Tibalt's controller is not offered the discard: %+v", g2.PendingChoices)
	}
}

func TestF210TibaltMinusXCreatesXDevils(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	tib := effectstest.PushWalkerForTest(g, me.ID, "Tibalt, Wicked Tormentor", f210TibaltOracle, 3)
	if err := g.ActivateCatalogAbility(me.ID, tib, 2, game.ActivateAbilityParams{Strict: true, XValue: 2}); err != nil {
		t.Fatalf("activate −X: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.IsToken() && c.Name == "Devil" && c.Controller == me.ID {
				n++
			}
		}
	})
	if n != 2 {
		t.Fatalf("%d Devils, want 2", n)
	}
}

func TestF210TirelessAnglerDraftsForAnIslandOrSwampOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Tireless Angler", "Creature — Human Rogue", f210AnglerOracle, false)
	effectstest.EnterFromHand(t, g, me.ID, "Forest", "Basic Land — Forest", "")
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("a Forest drafted")
	}
	effectstest.EnterFromHand(t, g, me.ID, "Swamp", "Basic Land — Swamp", "")
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Tireless Angler", 0)
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
}
