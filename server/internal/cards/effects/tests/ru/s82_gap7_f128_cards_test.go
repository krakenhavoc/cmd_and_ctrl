package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f128_cards_test.go — S82 GAP7 batch f128 (#6479): perpetual
// changes (seam S7-04) of Alchemy: Phyrexia and Alchemy: Outlaws of Thunder
// Junction.

const (
	f128OutfitterOracle = "cbf8d277-35b7-4047-b17e-677a73c874f2"
	f128SlimeOracle     = "36979d7e-81fd-4e23-ac7f-8411524e417a"
	f128RoachOracle     = "4f0bbe85-0893-48ec-bb97-452c750edae3"
	f128RothgaOracle    = "fc10aaa0-8a2c-4ffb-9bdd-0a518616a59a"
	f128PriestOracle    = "4bf31a78-a190-4b18-a8e5-529526b234d7"
	f128AlbiorixOracle  = "eac8af5d-3deb-409b-8519-e9a8c3bbd856"
	f128CactusOracle    = "0b0fe873-78a5-4be9-bc32-a88bb6053f9e"
	f128ApatzecOracle   = "8539dbe6-02f2-4c7a-8caf-8ea4a7934b45"
	f128JessieOracle    = "9c728e66-c065-42af-845f-191f33a31167"
	f128SurvivalOracle  = "e5991685-3bf0-48d4-9f11-8a21f2914c4f"
)

func TestF128EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f128OutfitterOracle: "Kemba's Outfitter", f128SlimeOracle: "Mephidross Slime",
		f128RoachOracle: "Phyresis Roach", f128RothgaOracle: "Rothga, Bonded Engulfer",
		f128PriestOracle: "Seething Skitter-Priest", f128AlbiorixOracle: "Albiorix, Goose Tyrant",
		f128AlbiorixOracle + "#1": "Wild Goose Chase", f128CactusOracle: "Blooming Cactusfolk",
		f128ApatzecOracle: "Emperor Apatzec Intli IV", f128JessieOracle: "Jessie Zane, Fangbringer",
		f128SurvivalOracle: "Prairie Survivalist",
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

func f128HandCard(me *game.Player, name, typeLine, cost string, p, tough int) uuid.UUID {
	c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost, Power: p, Toughness: tough, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(c)
	return c.InstanceID
}

func f128Find(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

// --- Kemba's Outfitter ---------------------------------------------------------

func f128Outfitter(t *testing.T, g *game.Game, me *game.Player, mode int) {
	t.Helper()
	effectstest.CastAndResolveCreature(t, g, "Kemba's Outfitter", "Creature — Cat Artificer", f128OutfitterOracle)
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceModePick, me.ID)
	if c == nil {
		t.Fatalf("no mode prompt: %+v", g.PendingChoices)
	}
	if err := g.ResolveModePick(c.ID, me.ID, []int{mode}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
}

func TestF128OutfitterEquipmentInHandGainsEquipPerpetually(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	blade := f128HandCard(me, "Test Blade", "Artifact — Equipment", "{1}", 0, 0)
	f128HandCard(me, "Test Bear", "Creature — Bear", "{1}", 2, 2)
	f128Outfitter(t, g, me, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, blade)
	effectstest.PassPriorityAroundTable(t, g)
	c := f128Find(g, blade)
	if len(c.Perpetual) != 1 || c.Perpetual[0].Mod.Kind != game.ModGrantAbilities {
		t.Fatalf("the Equipment has perpetual changes %+v, want one ability grant", c.Perpetual)
	}
	if !me.Hand.Contains(blade) {
		t.Error("the Equipment left the hand")
	}
}

func TestF128OutfitterTargetEquipmentOnTheBattlefieldCanEquipForOne(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	blade := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Test Blade", TypeLine: "Artifact — Equipment"})
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	f128Outfitter(t, g, me, 1)
	effectstest.AnswerPickTarget(t, g, blade)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B06AddMana(me, "W")
	if err := g.ActivateCatalogAbility(me.ID, blade, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatalf("equip {1}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := f128Find(g, blade).AttachedTo.ID; got != bear {
		t.Errorf("the Equipment is attached to %v, want the Bear", got)
	}
}

// --- Mephidross Slime ----------------------------------------------------------

func TestF128SlimeConjuresAnotherDoublesBothAndShufflesThemIn(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	slime := effectstest.PushCatalogPermanent(g, me.ID, "Mephidross Slime", "Creature — Phyrexian Ooze", f128SlimeOracle, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == slime {
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = 3, 3
			}
		}
	})
	effectstest.WoeB1Destroy(t, g, slime)
	effectstest.PassPriorityAroundTable(t, g)
	var slimes []game.Card
	for _, c := range me.Library.Cards {
		if c.Name == "Mephidross Slime" {
			slimes = append(slimes, c)
		}
	}
	if len(slimes) != 2 {
		t.Fatalf("%d Mephidross Slime cards in the library, want 2 (the dead one and the conjured one)", len(slimes))
	}
	conjured := 0
	for _, c := range slimes {
		if c.Conjured {
			conjured++
		}
		got := f128Find(g, c.InstanceID)
		if ch := got.Effective(); ch.Power != 6 || ch.Toughness != 6 {
			t.Errorf("%s in the library is %d/%d, want 6/6 (doubled)", got.Name, ch.Power, ch.Toughness)
		}
	}
	if conjured != 1 {
		t.Errorf("%d of them are conjured, want 1", conjured)
	}
	if me.Graveyard.Contains(slime) {
		t.Error("the dead Slime stayed in the graveyard")
	}
}

// --- Phyresis Roach ------------------------------------------------------------

func TestF128RoachGivesEveryInsectToxicEachTimeItConnects(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	roach := effectstest.PushCatalogPermanent(g, me.ID, "Phyresis Roach", "Creature — Phyrexian Insect", f128RoachOracle, false)
	bug := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Bug", TypeLine: "Creature — Insect", Power: 1, Toughness: 1})
	foeBug := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Foe Bug", TypeLine: "Creature — Insect", Power: 1, Toughness: 1})
	handBug := f128HandCard(me, "Hand Bug", "Creature — Insect", "{1}", 1, 1)
	handBear := f128HandCard(me, "Hand Bear", "Creature — Bear", "{1}", 1, 1)
	libBug := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Library Bug", TypeLine: "Creature — Insect", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	gyBug := effectstest.PushGraveyardCardForTest(me, "Grave Bug")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == gyBug {
				me.Graveyard.Cards[i].TypeLine = "Creature — Insect"
			}
		}
	})
	toxic := func(id uuid.UUID) int {
		c := f128Find(g, id)
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneBattlefield {
			// Off the battlefield the card's own keywords are its effective abilities.
			n := 0
			for _, a := range c.Effective().Abilities {
				if v, ok := game.ToxicValue(a); ok {
					n += v
				}
			}
			return n
		}
		return game.ToxicTotal(&c)
	}
	effectstest.DealCombatDamageToPlayer(g, roach, opp.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"battlefield Insect": bug, "Insect in hand": handBug, "Insect in library": libBug, "Insect in graveyard": gyBug} {
		if toxic(id) != 1 {
			t.Errorf("%s has toxic %d, want 1", name, toxic(id))
		}
	}
	if toxic(roach) != 2 {
		t.Errorf("the Roach has toxic %d, want 2 (printed 1, gained 1)", toxic(roach))
	}
	if toxic(foeBug) != 0 || toxic(handBear) != 0 {
		t.Error("an opponent's Insect or a non-Insect gained toxic")
	}
	effectstest.DealCombatDamageToPlayer(g, roach, opp.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if toxic(bug) != 2 {
		t.Errorf("after a second hit the Insect has toxic %d, want 2 (it is cumulative)", toxic(bug))
	}
}

// --- Rothga, Bonded Engulfer ---------------------------------------------------

func TestF128RothgaBoonGrowsTheNextCreatureSpellByItsPower(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.EnterFromHand(t, g, me.ID, "Rothga, Bonded Engulfer", "Legendary Creature — Phyrexian Beast", f128RothgaOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if em := g.EmblemsForPlayer(me.ID); len(em) != 1 || em[0].Label != "Rothga, Bonded Engulfer boon" {
		t.Fatalf("emblems %+v, want the Rothga boon", em)
	}
	bear := f128HandCard(me, "Test Bear", "Creature — Bear", "{0}", 3, 2)
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := f128Find(g, bear)
	if ch := c.Effective(); ch.Power != 6 || ch.Toughness != 5 {
		t.Errorf("the Bear is %d/%d, want 6/5 (+3/+3, X is its power)", ch.Power, ch.Toughness)
	}
	if em := g.EmblemsForPlayer(me.ID); len(em) != 0 {
		t.Errorf("the boon is still there: %+v", em)
	}
	// It is the card's own: back in the hand it is still 6/5.
	f115Bounce(t, g, me, bear)
	if ch := f128Find(g, bear).Effective(); ch.Power != 6 {
		t.Errorf("in hand the Bear has power %d, want 6", ch.Power)
	}
}

// --- Seething Skitter-Priest ---------------------------------------------------

func TestF128PriestGivesCreaturesAMiteOnDeath(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	inHand := f128HandCard(me, "Hand Bear", "Creature — Bear", "{0}", 2, 2)
	spell := f128HandCard(me, "Hand Spell", "Instant", "{1}", 0, 0)
	effectstest.EnterFromHand(t, g, me.ID, "Seething Skitter-Priest", "Creature — Phyrexian Cleric", f128PriestOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if len(f128Find(g, inHand).Perpetual) != 1 {
		t.Error("the creature card in hand did not gain the ability")
	}
	if len(f128Find(g, spell).Perpetual) != 0 {
		t.Error("an instant in hand gained it")
	}
	effectstest.WoeB1Destroy(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountBattlefieldNamed(g, me.ID, "Phyrexian Mite"); got != 1 {
		t.Fatalf("%d Phyrexian Mites after the Bear died, want 1", got)
	}
	// The hand creature, once it is a permanent, has it too.
	if err := g.CastSpell(me.ID, inHand, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.WoeB1Destroy(t, g, inHand)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountBattlefieldNamed(g, me.ID, "Phyrexian Mite"); got != 2 {
		t.Errorf("%d Phyrexian Mites after the second creature died, want 2", got)
	}
}

// --- Albiorix, Goose Tyrant // Wild Goose Chase --------------------------------

func TestF128AlbiorixGrowsWhenYouSacrificeATokenEvenInExile(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	goose := effectstest.PushCatalogPermanent(g, me.ID, "Albiorix, Goose Tyrant", "Legendary Creature — Bird", f128AlbiorixOracle, false)
	plain := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	tok := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1})
	sac := func(id uuid.UUID) {
		g.WithWriteLock(func() {
			if err := g.SacrificePermanentForEffect(id); err != nil {
				t.Errorf("sacrifice: %v", err)
			}
		})
		effectstest.PassPriorityAroundTable(t, g)
	}
	sac(plain)
	if n := len(f128Find(g, goose).Perpetual); n != 0 {
		t.Fatalf("sacrificing a nontoken gave %d perpetual changes", n)
	}
	sac(tok)
	if n := len(f128Find(g, goose).Perpetual); n != 1 {
		t.Fatalf("sacrificing a token gave %d perpetual changes, want 1", n)
	}
}

func TestF128WildGooseChaseDrawsTwoDiscardsTwoAndMakesAFoodThenTheCardGrowsInExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, id := effectstest.HobA6HandAdventure(t, g, f128AlbiorixOracle,
		effectstest.HobA6Face("Albiorix, Goose Tyrant", "Legendary Creature — Bird", "{1}{G}{U}", 3, 3, "G", "U"),
		effectstest.HobA6Face("Wild Goose Chase", "Instant — Adventure", "{G}{U}", 0, 0, "G", "U"))
	for i := 0; i < 4; i++ {
		me.Library.PushTop(game.NewCard("Filler", me.ID))
	}
	effectstest.B06AddMana(me, "G", "U")
	effectstest.HobA6MustCast(t, g, me, id, 1, nil)
	var two []uuid.UUID
	for _, c := range me.Hand.Cards {
		if len(two) < 2 {
			two = append(two, c.InstanceID)
		}
	}
	effectstest.AnswerChooseCards(t, g, me.ID, two...)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountBattlefieldNamed(g, me.ID, "Food"); got != 1 {
		t.Errorf("%d Food tokens, want 1", got)
	}
	if got := len(me.Graveyard.Cards); got < 2 {
		t.Errorf("%d cards in the graveyard, want the two discards", got)
	}
	effectstest.HobA6WentOnAnAdventure(t, g, id)
	// On its adventure the card is in exile, and still triggers.
	tok := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1})
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(tok); err != nil {
			t.Errorf("sacrifice: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f128Find(g, id).Perpetual); n != 1 {
		t.Errorf("in exile the card has %d perpetual changes, want 1", n)
	}
}

// --- Blooming Cactusfolk -------------------------------------------------------

func TestF128CactusfolkMakesNonlandCardsInHandCostLessEachEndStep(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Blooming Cactusfolk", "Creature — Plant Druid", f128CactusOracle, false)
	spell := f128HandCard(me, "Pricey Bear", "Creature — Bear", "{3}{G}", 2, 2)
	land := f128HandCard(me, "Test Forest", "Basic Land — Forest", "", 0, 0)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if len(f128Find(g, spell).Perpetual) != 1 || len(f128Find(g, land).Perpetual) != 0 {
		t.Fatalf("grants: spell %d, land %d; want 1 and 0", len(f128Find(g, spell).Perpetual), len(f128Find(g, land).Perpetual))
	}
	// {3}{G} now costs {2}{G}: three mana pay for it.
	effectstest.AdvanceToMainOf(t, g, g.Turn.ActiveSeat)
	if g.Turn.ActiveSeat != indexOfSeat(g, me.ID) {
		effectstest.AdvanceToMainOf(t, g, indexOfSeat(g, me.ID))
	}
	effectstest.B06AddMana(me, "G", "G", "G")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("the spell should cost {2}{G}: %v", err)
	}
}

// --- Emperor Apatzec Intli IV --------------------------------------------------

func TestF128ApatzecReadsEachSizeOfTheCreatureThatEntered(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Emperor Apatzec Intli IV", "Legendary Creature — Human Noble", f128ApatzecOracle, false)
	for i := 0; i < 5; i++ {
		me.Library.PushTop(game.NewCard("Filler Land", me.ID))
	}
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Library Beast", TypeLine: "Creature — Beast", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	// Power 4, toughness 1, mana value 0: haste only.
	small := f128HandCard(me, "Glass Cannon", "Creature — Test", "", 4, 1)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, small); err != nil {
		t.Fatalf("enter: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	handBefore := me.Hand.Size()
	if !effectstest.EffectiveAbilitiesContain(t, g, small, "haste") {
		t.Error("the creature with power 4 did not gain haste")
	}
	// A 4/4 with mana value 4 enters: haste, 4 life, and a seek.
	big := game.Card{InstanceID: uuid.New(), Name: "Big Dino", TypeLine: "Creature — Dinosaur", ManaCost: "{2}{G}{G}", Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(big)
	handBefore++
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, big.InstanceID); err != nil {
		t.Fatalf("enter: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+4 {
		t.Errorf("life %d, want %d", me.Life, life+4)
	}
	if !effectstest.EffectiveAbilitiesContain(t, g, big.InstanceID, "haste") {
		t.Error("the 4/4 did not gain haste")
	}
	if me.Hand.Size() != handBefore {
		// big left the hand (-1) and a seek put a creature card there (+1).
		t.Errorf("hand size %d, want %d (the Dino left, a creature was sought)", me.Hand.Size(), handBefore)
	}
}

// --- Jessie Zane, Fangbringer --------------------------------------------------

func TestF128JessieConjuresAViperIntoTheTopSixThatDrawsOnEnter(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	for i := 0; i < 10; i++ {
		me.Library.PushTop(game.NewCard("Filler", me.ID))
	}
	effectstest.EnterFromHand(t, g, me.ID, "Jessie Zane, Fangbringer", "Legendary Creature — Human Assassin", f128JessieOracle)
	effectstest.PassPriorityAroundTable(t, g)
	idx := -1
	var viper game.Card
	for i := len(me.Library.Cards) - 1; i >= 0; i-- {
		if me.Library.Cards[i].Name == "Ambush Viper" {
			idx = len(me.Library.Cards) - 1 - i
			viper = me.Library.Cards[i]
		}
	}
	if idx < 0 || idx > 5 {
		t.Fatalf("the Viper is %d cards down, want within the top six", idx)
	}
	if !viper.Conjured || len(viper.Perpetual) != 1 {
		t.Errorf("the Viper: conjured %v, perpetual %d, want conjured with one grant", viper.Conjured, len(viper.Perpetual))
	}
	// A Snake spell cast also conjures one.
	snake := f128HandCard(me, "Test Snake", "Creature — Snake", "{0}", 1, 1)
	if err := g.CastSpell(me.ID, snake, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range me.Library.Cards {
		if c.Name == "Ambush Viper" {
			n++
		}
	}
	if n != 2 {
		t.Errorf("%d Ambush Vipers in the library after a Snake spell, want 2", n)
	}
}

// --- Prairie Survivalist -------------------------------------------------------

func TestF128SurvivalistPumpsATargetAndACreatureCardInHand(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Prairie Survivalist", "Creature — Human Scout", f128SurvivalOracle, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	inHand := f128HandCard(me, "Hand Bear", "Creature — Bear", "{1}", 2, 2)
	effectstest.AdvanceToStepOf(t, g, g.Turn.ActiveSeat, game.StepBeginCombat)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, inHand)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.EffectivePower(t, g, bear); p != 3 {
		t.Errorf("the Bear has power %d, want 3", p)
	}
	if got := f128Find(g, inHand).Effective().Power; got != 3 {
		t.Errorf("the creature card in hand has power %d, want 3", got)
	}
}
