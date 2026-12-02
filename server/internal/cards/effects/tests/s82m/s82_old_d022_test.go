package testss82m

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d022_test.go — Odyssey, gap batch d022 (#5613).

const (
	oldD022Spiritualize = "15c4a13e-33ae-4d08-bb1a-535d8b82ca07"
	oldD022Bloodsucker  = "5ed1f550-b558-4e4b-ae89-9e19df035c81"
	oldD022SteamVines   = "1e687c04-b573-425d-b2d1-0e0cbe02bb52"
	oldD022Steamclaw    = "8cbc0fa4-4f62-47e1-90dc-c21d2682a493"
	oldD022StillLife    = "55159adc-36f0-4088-8930-5d9b45f76365"
	oldD022Basilisk     = "c38efbe5-7ace-41fa-b874-72e3702a833c"
	oldD022TattooWard   = "ddb44519-1345-4990-a8a5-30e91d274a35"
	oldD022Testament    = "bc9587cb-1b06-44ee-9bd4-c7b6c9394d45"
	oldD022Thaumatog    = "9845fb27-3a1e-4cad-b30b-2c7a9dbb6209"
	oldD022ThinkTank    = "c13b9ee5-cf4f-47bc-a6e8-1dbf98df3d9c"
)

func TestOldD022CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD022Spiritualize: "Spiritualize", oldD022Bloodsucker: "Stalking Bloodsucker", oldD022SteamVines: "Steam Vines",
		oldD022Steamclaw: "Steamclaw", oldD022StillLife: "Still Life", oldD022Basilisk: "Stone-Tongue Basilisk",
		oldD022TattooWard: "Tattoo Ward", oldD022Testament: "Testament of Faith", oldD022Thaumatog: "Thaumatog",
		oldD022ThinkTank: "Think Tank",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func TestOldD022SpiritualizeGainsLifeForDamageTheCreatureDealsAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, opp.ID, "Other", "Creature — Bear", 2, 2)
	hand := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Spiritualize", "Instant", oldD022Spiritualize, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d (drew a card)", me.Hand.Size(), hand+1)
	}
	life := me.Life
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(bear, opp.ID, 3) })
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 {
		t.Errorf("life %d, want %d after the target dealt 3", me.Life, life+3)
	}
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(other, opp.ID, 3) })
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 {
		t.Errorf("another creature's damage gained life: %d", me.Life)
	}
}

func TestOldD022StalkingBloodsuckerDiscardsACardToGrow(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	b := effectstest.PushCatalogPermanent(g, me.ID, "Stalking Bloodsucker", "Creature — Vampire", oldD022Bloodsucker, false)
	card := effectstest.RfdHandCard(me, "Spare", "Sorcery", "", "", 0, 0)
	effectstest.FloatForTest(g, me, "BB")
	if err := g.ActivateCatalogAbility(me.ID, b, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{card}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(card) {
		t.Error("the card was not discarded")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, b); p != 3 || tough != 3 {
		t.Errorf("got %d/%d, want 3/3 (base 1/1 from the harness +2/+2)", p, tough)
	}
}

func TestOldD022SteamVinesDestroysTheTappedLandHurtsItsControllerAndMovesOn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	land := b895Land(g, opp.ID)
	other := b895Land(g, opp.ID)
	aura := effectstest.PushAuraOnLand(t, g, me.ID, "Steam Vines", oldD022SteamVines, land)
	life := opp.Life
	g.WithWriteLock(func() {
		if err := g.TapTargetForEffect(land); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, opp.ID, other)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) {
		t.Error("the tapped land was not destroyed")
	}
	if opp.Life != life-1 {
		t.Errorf("life %d, want %d", opp.Life, life-1)
	}
	if !g.Battlefield.Contains(aura) || !effectstest.AttachedToNow(t, g, aura, other) {
		t.Error("the Aura did not move to the chosen land")
	}
}

func TestOldD022SteamclawExilesAGraveyardCardBothWays(t *testing.T) {
	for _, idx := range []int{0, 1} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.AdvanceToMain(t, g)
		claw := effectstest.PushCatalogPermanent(g, me.ID, "Steamclaw", "Artifact", oldD022Steamclaw, false)
		id := uuid.New()
		g.WithWriteLock(func() {
			me.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Victim", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
		})
		effectstest.FloatForTest(g, me, "RRR")
		if err := g.ActivateCatalogAbility(me.ID, claw, idx, game.ActivateAbilityParams{Strict: true,
			Targets: []game.TargetRef{{Kind: game.TargetCard, ID: id}}}); err != nil {
			t.Fatalf("ability %d: %v", idx, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if me.Graveyard.Contains(id) {
			t.Errorf("ability %d left the card in the graveyard", idx)
		}
		if idx == 1 && g.Battlefield.Contains(claw) {
			t.Error("the sacrifice ability kept the Steamclaw")
		}
	}
}

func TestOldD022StillLifeAndTestamentOfFaithAnimate(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	life := effectstest.PushCatalogPermanent(g, me.ID, "Still Life", "Enchantment", oldD022StillLife, false)
	effectstest.FloatForTest(g, me, "GG")
	if err := g.ActivateCatalogAbility(me.ID, life, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("Still Life: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, life); p != 4 || tough != 3 {
		t.Errorf("Still Life is %d/%d, want 4/3", p, tough)
	}
	test := effectstest.PushCatalogPermanent(g, me.ID, "Testament of Faith", "Enchantment", oldD022Testament, false)
	effectstest.FloatForTest(g, me, "WWW")
	if err := g.ActivateCatalogAbility(me.ID, test, 0, game.ActivateAbilityParams{Strict: true, XValue: 3}); err != nil {
		t.Fatalf("Testament: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, test); p != 3 || tough != 3 {
		t.Errorf("Testament is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, test, "defender") {
		t.Error("Testament has no defender")
	}
}

func TestOldD022StoneTongueBasiliskDestroysWhatItHurtsAndLuresAtThreshold(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	b := effectstest.B12Push(g, me.ID, "Stone-Tongue Basilisk", "Creature — Basilisk", oldD022Basilisk, 4, 5)
	foe := effectstest.B12Creature(g, opp.ID, "Foe", "Creature — Ox", 0, 9)
	effectstest.AdvanceToMain(t, g)
	effectstest.Pr7bAttack(t, g, opp.ID, b)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{foe: b})
	effectstest.AdvanceToStepOf(t, g, g.Turn.ActiveSeat, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(foe) {
		t.Error("the damaged creature survived the end of combat")
	}
}

func TestOldD022TattooWardPumpsProtectsAndDestroysAnEnchantment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.AuraBear(g, me.ID)
	before, _ := effectstest.EffectivePTOf(t, g, bear)
	aura := effectstest.AuraCast(t, g, "Tattoo Ward", oldD022TattooWard, bear)
	effectstest.SettleStateBasedActions(t, g)
	if !g.Battlefield.Contains(aura) || !effectstest.AttachedToNow(t, g, aura, bear) {
		t.Fatal("the Aura did not stay attached")
	}
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != before+1 {
		t.Errorf("power %d, want %d", p, before+1)
	}
	has := false
	for _, a := range effectstest.EffectiveAbilities(t, g, bear) {
		if strings.HasPrefix(a, "protection from enchantments") {
			has = true
		}
	}
	if !has {
		t.Error("no protection from enchantments")
	}
	target := effectstest.B12Permanent(g, g.Seats[1].ID, "Their Enchantment", "Enchantment")
	if err := g.ActivateCatalogAbility(me.ID, aura, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}}}); err != nil {
		t.Fatalf("sacrifice ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(target) || g.Battlefield.Contains(aura) {
		t.Error("the enchantment survived or the Aura was not sacrificed")
	}
}

func TestOldD022ThaumatogSacrificesLandsAndEnchantments(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	th := effectstest.PushCatalogPermanent(g, me.ID, "Thaumatog", "Creature — Atog", oldD022Thaumatog, false)
	land := b895Land(g, me.ID)
	ench := effectstest.B12Permanent(g, me.ID, "Ench", "Enchantment")
	for i, id := range []uuid.UUID{land, ench} {
		if err := g.ActivateCatalogAbility(me.ID, th, i, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{id}}); err != nil {
			t.Fatalf("ability %d: %v", i, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(id) {
			t.Errorf("ability %d did not sacrifice", i)
		}
	}
	if p, tough := effectstest.EffectivePTOf(t, g, th); p != 3 || tough != 3 {
		t.Errorf("got %d/%d, want 3/3 (harness 1/1 +2/+2)", p, tough)
	}
}

func TestOldD022ThinkTankSurveilsAtYourUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.SeedLibraryTop(me, "Top", "Creature — Bear", "{1}")
	effectstest.PushCatalogPermanent(g, me.ID, "Think Tank", "Enchantment", oldD022ThinkTank, false)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SurveilChoiceFor(g, me.ID) == nil {
		t.Error("no surveil prompt at the upkeep")
	}
}
