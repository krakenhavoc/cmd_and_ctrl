package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d093_test.go — S82 OLD gap batch d093 (#5596, Time Spiral): each
// card played from its real catalog entry.

const (
	oldD093AetherWeb       = "97e7778f-971c-4425-8f6d-f4ff3fae000f"
	oldD093AetherflameWall = "6bb24767-687e-4ff6-b7ac-3bf969f4dfeb"
	oldD093AshcoatBear     = "e6d13c0d-23ed-41f5-a726-f18d4bb44c9a"
	oldD093AspectMongoose  = "dcc55415-216e-4e18-83d6-43f301359f84"
	oldD093BenalishCavalry = "0bf619f9-4b19-404c-995f-f23a4b859dd4"
	oldD093BlazingBlade    = "a298b2aa-02e3-422a-8804-861fd6bb1068"
	oldD093BrassGnat       = "7f6ddfa2-31ba-4cb7-83e7-1f099e3e8dc3"
	oldD093CandlesOfLeng   = "a12ac37d-02b8-4b6c-9595-74c42cfecb0a"
	oldD093CastleRaptors   = "6f967951-99d3-4cce-bb26-b60b22bb99b0"
	oldD093CavalryMaster   = "7083dedd-b246-4fe0-b1ca-00c490ed9c6b"
)

func TestOldD093EveryCardIsRegisteredFull(t *testing.T) {
	for name, id := range map[string]string{
		"Aether Web": oldD093AetherWeb, "Aetherflame Wall": oldD093AetherflameWall,
		"Ashcoat Bear": oldD093AshcoatBear, "Aspect of Mongoose": oldD093AspectMongoose,
		"Benalish Cavalry": oldD093BenalishCavalry, "Blazing Blade Askari": oldD093BlazingBlade,
		"Brass Gnat": oldD093BrassGnat, "Candles of Leng": oldD093CandlesOfLeng,
		"Castle Raptors": oldD093CastleRaptors, "Cavalry Master": oldD093CavalryMaster,
	} {
		spec, ok := effects.Lookup(id)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldD093PrintedKeywords(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, tc := range []struct {
		name, typeLine, oracle string
		keywords               []string
	}{
		{"Ashcoat Bear", "Creature — Bear", oldD093AshcoatBear, []string{"flash"}},
		{"Aetherflame Wall", "Creature — Wall", oldD093AetherflameWall, []string{"defender"}},
		{"Benalish Cavalry", "Creature — Human Knight", oldD093BenalishCavalry, []string{"flanking"}},
		{"Blazing Blade Askari", "Creature — Human Knight", oldD093BlazingBlade, []string{"flanking"}},
		{"Brass Gnat", "Artifact Creature — Insect", oldD093BrassGnat, []string{"flying"}},
		{"Castle Raptors", "Creature — Bird Soldier", oldD093CastleRaptors, []string{"flying"}},
	} {
		id := effectstest.PushCatalogPermanent(g, me.ID, tc.name, tc.typeLine, tc.oracle, false)
		for _, kw := range tc.keywords {
			if !effectstest.HasKeywordOnBattlefield(t, g, id, kw) {
				t.Errorf("%s does not have %q", tc.name, kw)
			}
		}
	}
}

// oldD093Flanking counts the flanking instances a permanent has.
func oldD093Flanking(g *game.Game, id uuid.UUID) int {
	n := 0
	g.ReadSnapshot(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID != id {
				continue
			}
			for _, a := range g.Battlefield.Cards[i].Effective().Abilities {
				if a == game.KeywordFlanking {
					n++
				}
			}
		}
	})
	return n
}

func TestOldD093CavalryMasterGivesFlankingToOtherFlankingCreaturesOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	knight := effectstest.PushCatalogPermanent(g, me.ID, "Benalish Cavalry", "Creature — Human Knight", oldD093BenalishCavalry, false)
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Ashcoat Bear", "Creature — Bear", oldD093AshcoatBear, false)
	theirs := effectstest.PushCatalogPermanent(g, opp.ID, "Their Cavalry", "Creature — Human Knight", oldD093BenalishCavalry, false)
	if n := oldD093Flanking(g, knight); n != 1 {
		t.Fatalf("before the Master: flanking instances = %d, want 1", n)
	}
	master := effectstest.PushCatalogPermanent(g, me.ID, "Cavalry Master", "Creature — Human Knight", oldD093CavalryMaster, false)
	if n := oldD093Flanking(g, knight); n != 2 {
		t.Errorf("my other flanking creature: %d instances, want 2", n)
	}
	if n := oldD093Flanking(g, master); n != 1 {
		t.Errorf("the Master: %d instances, want 1 (other creatures only)", n)
	}
	if n := oldD093Flanking(g, bear); n != 0 {
		t.Errorf("a creature without flanking: %d instances, want 0", n)
	}
	if n := oldD093Flanking(g, theirs); n != 1 {
		t.Errorf("an opponent's flanking creature: %d instances, want 1", n)
	}
}

func TestOldD093CastleRaptorsGetToughnessOnlyWhileUntapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	raptors := effectstest.PushCatalogPermanent(g, me.ID, "Castle Raptors", "Creature — Bird Soldier", oldD093CastleRaptors, false)
	// The importer-less catalog push gives the printed 3/3 via the seed.
	_, base := effectstest.EffectivePTOf(t, g, raptors)
	effectstest.ArnTap(t, g, raptors)
	_, tapped := effectstest.EffectivePTOf(t, g, raptors)
	if base-tapped != 2 {
		t.Errorf("untapped toughness %d, tapped %d: want a difference of 2", base, tapped)
	}
	g.WithWriteLock(func() {
		if err := g.UntapTargetForEffect(raptors); err != nil {
			t.Fatal(err)
		}
	})
	if _, again := effectstest.EffectivePTOf(t, g, raptors); again != base {
		t.Errorf("untapped again: toughness %d, want %d", again, base)
	}
}

func TestOldD093AetherflameWallFirebreathes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	wall := effectstest.PushCatalogPermanent(g, me.ID, "Aetherflame Wall", "Creature — Wall", oldD093AetherflameWall, false)
	p0, _ := effectstest.EffectivePTOf(t, g, wall)
	effectstest.ApaMana(me, "R")
	effectstest.ApaActivate(t, g, me, wall, 0, game.ActivateAbilityParams{})
	if p1, _ := effectstest.EffectivePTOf(t, g, wall); p1 != p0+1 {
		t.Errorf("power %d -> %d, want +1", p0, p1)
	}
}

func TestOldD093AetherflameWallBlocksCreaturesWithShadow(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	shade := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Shade", TypeLine: "Creature — Shade", Power: 2, Toughness: 2, Keywords: []string{"shadow"}})
	wall := effectstest.PushCatalogPermanent(g, opp.ID, "Aetherflame Wall", "Creature — Wall", oldD093AetherflameWall, false)
	other := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Other Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 4})
	effectstest.DeclareAttack(t, g, opp.ID, shade)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(other, shade); err == nil {
		t.Error("a creature without the waiver blocked a creature with shadow")
	}
	if err := g.DeclareBlocker(wall, shade); err != nil {
		t.Errorf("the Wall could not block a creature with shadow: %v", err)
	}
}

func TestOldD093AetherWebPumpsGrantsReachAndWaivesShadowForItsHost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	shade := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Shade", TypeLine: "Creature — Shade", Power: 2, Toughness: 2, Keywords: []string{"shadow"}})
	host := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Host", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	other := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Other", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	web := effectstest.PushCatalogPermanent(g, opp.ID, "Aether Web", "Enchantment — Aura", oldD093AetherWeb, false)
	g.WithWriteLock(func() {
		if err := g.AttachForEffect(web, game.TargetRef{Kind: game.TargetCard, ID: host}); err != nil {
			t.Fatalf("AttachForEffect: %v", err)
		}
	})
	if p, tough := effectstest.EffectivePTOf(t, g, host); p != 3 || tough != 3 {
		t.Errorf("enchanted creature is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, host, "reach") {
		t.Error("enchanted creature has no reach")
	}
	if effectstest.HasKeywordOnBattlefield(t, g, host, "shadow") {
		t.Error("the Aura granted shadow")
	}
	effectstest.DeclareAttack(t, g, opp.ID, shade)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(other, shade); err == nil {
		t.Error("a creature the Aura is not on blocked a creature with shadow")
	}
	if err := g.DeclareBlocker(host, shade); err != nil {
		t.Errorf("the enchanted creature could not block a creature with shadow: %v", err)
	}
}

func TestOldD093AspectOfMongooseGivesShroudAndReturnsToHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	aura := effectstest.AuraCast(t, g, "Aspect of Mongoose", oldD093AspectMongoose, bear)
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "shroud") {
		t.Fatal("the enchanted creature has no shroud")
	}
	if err := g.MoveCardByID(
		game.ZoneRef{Kind: game.ZoneBattlefield},
		game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID},
		bear,
	); err != nil {
		t.Fatalf("MoveCardByID: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(aura) || me.Graveyard.Contains(aura) {
		t.Fatal("the Aura is still on the battlefield or in the graveyard")
	}
	if !me.Hand.Contains(aura) {
		t.Error("the Aura did not return to its owner's hand")
	}
}

func TestOldD093BlazingBladeAskariBecomesColorless(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	askari := effectstest.PushCatalogPermanent(g, me.ID, "Blazing Blade Askari", "Creature — Human Knight", oldD093BlazingBlade, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == askari {
				g.Battlefield.Cards[i].Colors = []string{"R"}
			}
		}
	})
	effectstest.ApaMana(me, "C", "C")
	effectstest.ApaActivate(t, g, me, askari, 0, game.ActivateAbilityParams{})
	var colors []string
	g.ReadSnapshot(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == askari {
				colors = g.Battlefield.Cards[i].Effective().Colors
			}
		}
	})
	if len(colors) != 0 {
		t.Errorf("colors after the ability = %v, want none", colors)
	}
}

func TestOldD093BrassGnatStaysTappedUnlessItsControllerPays(t *testing.T) {
	for _, pay := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		owner := g.Seats[1]
		gnat := effectstest.B12Push(g, owner.ID, "Brass Gnat", "Artifact Creature — Insect", oldD093BrassGnat, 1, 1)
		effectstest.ArnTap(t, g, gnat)
		effectstest.AdvanceToUpkeepOf(t, g, 1)
		if !effectstest.ArnTapped(t, g, gnat) {
			t.Fatal("Brass Gnat untapped in its controller's untap step")
		}
		if effectstest.TriggerOnStack(g, gnat) == nil {
			t.Fatal("no upkeep trigger")
		}
		effectstest.PassPriorityAroundTable(t, g)
		if pay {
			effectstest.ApaMana(owner, "C")
		}
		effectstest.AnswerPayUnless(t, g, owner.ID, pay)
		if untapped := !effectstest.ArnTapped(t, g, gnat); untapped != pay {
			t.Errorf("pay=%v: untapped = %v", pay, untapped)
		}
	}
}

func TestOldD093CandlesOfLengDrawsOrBinsAMatchingTopCard(t *testing.T) {
	for _, match := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		candles := effectstest.PushCatalogPermanent(g, me.ID, "Candles of Leng", "Artifact", oldD093CandlesOfLeng, false)
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Grizzly Bears", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
		name := "Runeclaw Bear"
		if match {
			name = "Grizzly Bears"
		}
		top := effectstest.SeedLibraryTop(me, name, "Creature — Bear", "{1}{G}")
		handBefore, gyBefore := me.Hand.Size(), me.Graveyard.Size()
		effectstest.ApaMana(me, "C", "C", "C", "C")
		effectstest.ApaActivate(t, g, me, candles, 0, game.ActivateAbilityParams{})
		if match {
			if !me.Graveyard.Contains(top) || me.Graveyard.Size() != gyBefore+1 {
				t.Error("a matching top card was not put into the graveyard")
			}
			if me.Hand.Size() != handBefore {
				t.Errorf("hand %d -> %d, want no draw", handBefore, me.Hand.Size())
			}
		} else {
			if !me.Hand.Contains(top) || me.Hand.Size() != handBefore+1 {
				t.Error("a non-matching top card was not drawn")
			}
			if me.Graveyard.Size() != gyBefore {
				t.Error("the graveyard changed on a draw")
			}
		}
		if !oldD093Tapped(t, g, candles) {
			t.Error("Candles of Leng did not tap to pay its cost")
		}
	}
}

func oldD093Tapped(t *testing.T, g *game.Game, id uuid.UUID) bool {
	return effectstest.ArnTapped(t, g, id)
}
