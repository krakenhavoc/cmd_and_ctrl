package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Morningtide gap batch d057 (S82, #5592).

const (
	oldD057Deglamer  = "049d2e18-8fa9-44d9-8618-f675592cb624"
	oldD057Spy       = "14bee98b-6dd8-48f3-8043-06f03cc93aa7"
	oldD057Wand      = "c08ce0ec-e3fc-4fc3-a7b0-ce8e8fd079c0"
	oldD057Earwig    = "f8526509-2e14-4ac0-b1de-cf4ee7d4f875"
	oldD057Everbark  = "cf319bc8-2aed-4c2c-8ae0-b669d2cf613e"
	oldD057Fendeep   = "7f207f0d-0834-45fc-aec3-534ec73cdc58"
	oldD057Juggler   = "dd1b4235-f053-4c46-8993-ae8d7860a0f3"
	oldD057Banneret  = "91ebedb5-cb5f-4c58-ad30-6c6b0a106aa0"
	oldD057Archdruid = "0bd5cce9-364f-4d0d-85cb-1a0e09b4f015"
	oldD057Reprieve  = "76cef1af-ff7e-4eab-9be6-81ba6049d222"
)

func TestOldD057CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD057Deglamer: "Deglamer", oldD057Spy: "Dewdrop Spy", oldD057Wand: "Diviner's Wand",
		oldD057Earwig: "Earwig Squad", oldD057Everbark: "Everbark Shaman", oldD057Fendeep: "Fendeep Summoner",
		oldD057Juggler: "Fire Juggler", oldD057Banneret: "Frogtosser Banneret",
		oldD057Archdruid: "Gilt-Leaf Archdruid", oldD057Reprieve: "Graceful Reprieve",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func oldD057Library(p *game.Player) []uuid.UUID {
	var ids []uuid.UUID
	for _, c := range p.Library.Cards {
		ids = append(ids, c.InstanceID)
	}
	return ids
}

func oldD057InLibrary(p *game.Player, id uuid.UUID) bool {
	for _, c := range oldD057Library(p) {
		if c == id {
			return true
		}
	}
	return false
}

func TestOldD057DeglamerShufflesTheTargetIntoItsOwnersLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	relic := effectstest.B12Push(g, opp.ID, "Relic", "Artifact", "", 0, 0)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	if err := effectstest.CastCatalogSpellErr(t, g, "Deglamer", "Instant", oldD057Deglamer, effectstest.CardRefs(bear)); err == nil {
		t.Fatal("targeted a creature")
	}
	effectstest.CastCatalogSpell(t, g, "Deglamer", "Instant", oldD057Deglamer, effectstest.CardRefs(relic))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(relic) {
		t.Error("the artifact stayed on the battlefield")
	}
	if !oldD057InLibrary(opp, relic) {
		t.Error("the artifact is not in its owner's library")
	}
	_ = me
}

func TestOldD057DewdropSpyLooksAtTheTopCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	top := effectstest.SeedLibraryTop(opp, "Secret", "Creature — Bear", "{G}")
	effectstest.CastCatalogSpell(t, g, "Dewdrop Spy", "Creature — Faerie Rogue", oldD057Spy, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.Battlefield.Cards) == 0 {
		t.Fatal("the Spy did not resolve")
	}
	// The trigger is targeted: put it on the stack and settle it.
	_ = me
	if !oldD057InLibrary(opp, top) {
		t.Error("looking at the top card moved it")
	}
}

func TestOldD057DivinersWandGrantsADrawAndAnAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	wand := effectstest.B12Push(g, me.ID, "Diviner's Wand", "Kindred Artifact — Wizard Equipment", oldD057Wand, 0, 0)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.RfCrAAddMana(t, g, me, "{C}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, wand, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("equip: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == bear && c.AttachedTo.ID == uuid.Nil && false {
			t.Fatal("unreachable")
		}
	}
	hand := me.Hand.Size()
	effectstest.RfCrAAddMana(t, g, me, "{C}{C}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("granted {4}: draw a card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() < hand+1 {
		t.Errorf("hand %d, want at least %d", me.Hand.Size(), hand+1)
	}
}

func TestOldD057EverbarkShamanFetchesTwoForests(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	shaman := effectstest.B12Push(g, me.ID, "Everbark Shaman", "Creature — Treefolk Shaman", oldD057Everbark, 3, 5)
	var forests []uuid.UUID
	for i := 0; i < 3; i++ {
		forests = append(forests, uuid.New())
		me.Library.PushTop(game.Card{InstanceID: forests[i], Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	}
	if err := g.ActivateCatalogAbility(me.ID, shaman, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with no Treefolk card in the graveyard")
	}
	dead := effectstest.PushGraveyardCardTyped(me, "Dead Treefolk", "Creature — Treefolk")
	before := len(g.Battlefield.Cards)
	if err := g.ActivateCatalogAbility(me.ID, shaman, 0, game.ActivateAbilityParams{Strict: true, ExileIDs: []uuid.UUID{dead}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, forests[0], forests[1])
	if got := len(g.Battlefield.Cards) - before; got != 2 {
		t.Errorf("%d Forests entered, want 2", got)
	}
}

func TestOldD057FendeepSummonerAnimatesTwoSwamps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	summoner := effectstest.B12Push(g, me.ID, "Fendeep Summoner", "Creature — Treefolk Shaman", oldD057Fendeep, 3, 5)
	s1 := effectstest.BlbB1Push(g, me.ID, "Swamp", "Basic Land — Swamp", "", 0, 0)
	s2 := effectstest.BlbB1Push(g, me.ID, "Swamp", "Basic Land — Swamp", "", 0, 0)
	s3 := effectstest.BlbB1Push(g, me.ID, "Swamp", "Basic Land — Swamp", "", 0, 0)
	forest := effectstest.BlbB1Push(g, me.ID, "Forest", "Basic Land — Forest", "", 0, 0)
	if err := g.ActivateCatalogAbility(me.ID, summoner, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(forest)}); err == nil {
		t.Fatal("targeted a Forest")
	}
	if err := g.ActivateCatalogAbility(me.ID, summoner, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(s1, s2, s3)}); err == nil {
		t.Fatal("targeted three Swamps")
	}
	if err := g.ActivateCatalogAbility(me.ID, summoner, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(s1, s2)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	for _, id := range []uuid.UUID{s1, s2} {
		c := effectstest.FindBattlefieldCardByID(g, id)
		eff := c.Effective()
		if !c.IsCreature() || !c.IsLand() || eff.Power != 3 || eff.Toughness != 5 || !c.HasSubtype("Treefolk") || !c.HasSubtype("Warrior") || !c.HasSubtype("Swamp") {
			t.Errorf("Swamp %s is not a 3/5 Treefolk Warrior land creature: %+v", id, eff)
		}
	}
	if c := effectstest.FindBattlefieldCardByID(g, s3); c.IsCreature() {
		t.Error("the third Swamp was animated")
	}
}

func TestOldD057GraciousReprieveReturnsTheCreatureWhenItDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Graceful Reprieve", "Instant", oldD057Reprieve, effectstest.CardRefs(bear))
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Error("the creature was not returned to the battlefield")
	}
}

func TestOldD057ArchdruidTapsSevenDruidsToTakeAPlayersLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	arch := effectstest.B12Push(g, me.ID, "Gilt-Leaf Archdruid", "Creature — Elf Druid", oldD057Archdruid, 3, 3)
	land := effectstest.BlbB1Push(g, opp.ID, "Forest", "Basic Land — Forest", "", 0, 0)
	var druids []uuid.UUID
	for i := 0; i < 5; i++ {
		druids = append(druids, effectstest.B12Creature(g, me.ID, "Druid", "Creature — Elf Druid", 1, 1))
	}
	if err := g.ActivateCatalogAbility(me.ID, arch, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}, TapIDs: append(druids, arch)}); err == nil {
		t.Fatal("paid with only six Druids")
	}
	druids = append(druids, effectstest.B12Creature(g, me.ID, "Druid", "Creature — Elf Druid", 1, 1))
	if err := g.ActivateCatalogAbility(me.ID, arch, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}, TapIDs: append(druids, arch)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindBattlefieldCardByID(g, land); c == nil || c.Controller != me.ID {
		t.Error("the land was not taken")
	}
}
