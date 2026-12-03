package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f120_cards_test.go — S82 GAP7 batch f120 (#6479): perpetual
// changes (seam S7-04): Alchemy cards of Dominaria United and Duskmourn.

const (
	f120ReturnerOracle = "d8ef2c24-1620-42a4-a2ba-884623e089a4"
	f120NiambiOracle   = "9b92bca3-5600-4c75-a756-86a46e14530a"
	f120PullOracle     = "f640230f-0ccb-46a5-8178-d37baf77f45a"
	f120ReezugOracle   = "d13b0316-5bc9-454b-b84f-42eae605da2e"
	f120ChariotOracle  = "0d078613-354a-4252-b42d-fdf0d1964065"
	f120ContingOracle  = "ecf0f7f7-6940-4618-9a13-ca4ae09694e3"
	f120TianaOracle    = "b34fc81a-ac7b-4c11-bb43-a99cc6a39b8e"
	f120RoomOracle     = "52963d93-a90c-41a6-984d-fbc49ebfb20a"
	f120HousemeldOracl = "903dbd51-674d-476e-b074-2954f74f435c"
)

func TestF120EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f120ReturnerOracle: "Diminished Returner", f120NiambiOracle: "Niambi, Beloved Protector",
		f120PullOracle: "Pull of the Mist Moon", f120ReezugOracle: "Reezug, the Bonecobbler",
		f120ChariotOracle: "Smogbelcher Chariot", f120ContingOracle: "Teferi's Contingency",
		f120TianaOracle: "Tiana, Angelic Mechanic", f120RoomOracle: "Crude Abattoir // Unsavory Kitchen",
		f120HousemeldOracl: "Housemeld",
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

func f120Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func TestF120DiminishedReturnerComesBackSmallerUntilToughnessOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Diminished Returner", TypeLine: "Creature — Phyrexian Skeleton", OracleID: f120ReturnerOracle, ManaCost: "{1}{B}{B}", Power: 4, Toughness: 3, Owner: me.ID, Controller: me.ID})
	for want := 2; want >= 1; want-- {
		effectstest.B06AddMana(me, "B", "B")
		if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("activate (toughness should be %d): %v", want+1, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		c, ok := effectstest.BattlefieldCard(g, id)
		if !ok {
			t.Fatalf("the Returner did not return (want %d toughness)", want)
		}
		if !c.Tapped {
			t.Error("the Returner entered untapped")
		}
		if got := f120Card(g, id).CurrentToughness(); got != want {
			t.Fatalf("toughness %d, want %d", got, want)
		}
		if want > 1 {
			if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, id); err != nil {
				t.Fatal(err)
			}
		}
	}
	// Toughness 1 now: it can't be activated from the graveyard again.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, id); err != nil {
		t.Fatal(err)
	}
	effectstest.B06AddMana(me, "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("activated with toughness 1")
	}
}

func TestF120ReezugTurnsACreatureCardIntoAnArtifactAndLetsYouCastIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	reezug := effectstest.B12Push(g, me.ID, "Reezug, the Bonecobbler", "Legendary Creature — Spirit Artificer", f120ReezugOracle, 1, 3)
	bear := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: bear, Name: "Grave Bear", TypeLine: "Creature — Bear", ManaCost: "{1}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	if err := g.ActivateCatalogAbility(me.ID, reezug, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if types := f120Card(g, bear).Effective().Types; !slices.Equal(types, []string{"Artifact"}) {
		t.Fatalf("the card is %v, want only an artifact", types)
	}
	effectstest.B06AddMana(me, "C")
	if err := effectstest.CondZoneCastFromGraveyard(g, me, bear); err != nil {
		t.Fatalf("cast it from the graveyard: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got, ok := effectstest.BattlefieldCard(g, bear); !ok || !got.IsArtifact() {
		t.Error("the card did not resolve as an artifact")
	}
}

func TestF120TeferisContingencyTaxesEveryNamesakeInTheControllersZones(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMainForCost(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	mk := func(zone *game.Zone, name string) uuid.UUID {
		id := uuid.New()
		zone.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Instant", ManaCost: "{R}", Owner: me.ID, Controller: me.ID})
		return id
	}
	hand, lib, grave := mk(me.Hand, "Lightning Bolt"), mk(me.Library, "Lightning Bolt"), mk(me.Graveyard, "Lightning Bolt")
	other := mk(me.Hand, "Shock")
	oppBolt := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: oppBolt, Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", Owner: opp.ID, Controller: opp.ID})
	effectstest.CastCatalogSpell(t, g, "Teferi's Contingency", "Instant", f120ContingOracle, []game.TargetRef{{Kind: game.TargetCard, ID: bolt}})
	effectstest.PassPriorityAroundTable(t, g)
	tax := func(id uuid.UUID) bool {
		for _, p := range f120Card(g, id).Perpetual {
			if p.Mod.Kind == game.ModPerpetualCostMore && p.Mod.Amount == 2 {
				return true
			}
		}
		return false
	}
	for name, id := range map[string]uuid.UUID{"hand": hand, "library": lib, "graveyard": grave, "the countered spell": bolt} {
		if !tax(id) {
			t.Errorf("the Lightning Bolt in %s was not taxed", name)
		}
	}
	for name, id := range map[string]uuid.UUID{"a differently named card": other, "another player's Bolt": oppBolt} {
		if tax(id) {
			t.Errorf("%s was taxed", name)
		}
	}
	if price := effectstest.PriceInHand(t, g, me, "Lightning Bolt", "Instant", "{R}"); price != 1 {
		t.Errorf("a fresh Bolt costs %d, want its printed 1", price)
	}
}

func TestF120TianaGivesTheCrewedVehiclePlusOnePower(t *testing.T) {
	s := effectstest.NewCrewScene(t)
	g := s.G
	tiana := effectstest.B12Push(g, s.Me.ID, "Tiana, Angelic Mechanic", "Legendary Creature — Angel Artificer", f120TianaOracle, 3, 2)
	plain := s.PushCreature("Plain Bear", "Creature — Bear", 3, 3)
	wagon := s.PushVehicle("Smogbelcher Chariot", f120ChariotOracle, 3, 3)
	s.CrewAndResolve(t, wagon, 0, plain)
	effectstest.PassPriorityAroundTable(t, g)
	if dp, _ := f120Card(g, wagon).PerpetualPTDelta(); dp != 0 {
		t.Fatalf("a nonlegendary creature crewed and the Vehicle got %+d/+0", dp)
	}
	other := s.PushVehicle("Smogbelcher Chariot", f120ChariotOracle, 3, 3)
	s.CrewAndResolve(t, other, 0, tiana)
	effectstest.PassPriorityAroundTable(t, g)
	if dp, dt := f120Card(g, other).PerpetualPTDelta(); dp != 1 || dt != 0 {
		t.Errorf("the Vehicle Tiana crewed got %+d/%+d, want +1/+0", dp, dt)
	}
	legend := s.PushCreature("Legendary Bear", "Legendary Creature — Bear", 3, 3)
	third := s.PushVehicle("Smogbelcher Chariot", f120ChariotOracle, 3, 3)
	s.CrewAndResolve(t, third, 0, legend)
	effectstest.PassPriorityAroundTable(t, g)
	if dp, _ := f120Card(g, third).PerpetualPTDelta(); dp != 1 {
		t.Errorf("the Vehicle another legendary creature crewed got %+d/+0, want +1/+0", dp)
	}
}

func TestF120SmogbelcherChariotGivesACrewmemberAKeywordOfYourChoice(t *testing.T) {
	s := effectstest.NewCrewScene(t)
	g := s.G
	chariot := effectstest.B12Push(g, s.Me.ID, "Smogbelcher Chariot", "Artifact — Vehicle", f120ChariotOracle, 3, 3)
	crew := s.PushCreature("Crew Bear", "Creature — Bear", 3, 3)
	idle := s.PushCreature("Idle Bear", "Creature — Bear", 2, 2)
	s.CrewAndResolve(t, chariot, 0, crew)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(chariot, s.Opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AnswerPickTarget(t, g, crew)
	effectstest.PassPriorityAroundTable(t, g)
	if pick := effectstest.PendingOfKind(g, game.PendingChoiceOptionPick); pick == nil {
		t.Fatal("no keyword choice was offered")
	}
	effectstest.AnswerOptionPick(t, g, s.Me.ID, 2)
	if kw := f120Card(g, crew).PerpetualKeywords; !slices.Contains(kw, "lifelink") {
		t.Errorf("the crewmember has perpetual keywords %v, want lifelink", kw)
	}
	if kw := f120Card(g, idle).PerpetualKeywords; len(kw) != 0 {
		t.Errorf("a creature that did not crew changed: %v", kw)
	}
}

func f120Hand(me *game.Player) {
	for me.Hand.Size() > 0 {
		_, _ = me.Hand.PopTop()
	}
}

func f120RoomCard(owner uuid.UUID) game.Card {
	c := game.Card{
		InstanceID: uuid.New(), OracleID: f120RoomOracle, Owner: owner, Controller: owner,
		Layout: game.LayoutSplit,
		Faces: []game.Face{
			{Name: "Crude Abattoir", TypeLine: "Enchantment — Room", ManaCost: "{R}"},
			{Name: "Unsavory Kitchen", TypeLine: "Enchantment — Room", ManaCost: "{2}{R}"},
		},
	}
	c.SettleImported()
	return c
}

func f120Settle(t *testing.T, g *game.Game, chooser uuid.UUID) {
	t.Helper()
	for i := 0; i < 4; i++ {
		effectstest.AnswerAnyPendingTargetPrompts(t, g)
		effectstest.SettleOrdering(t, g, chooser)
	}
}

func TestF120UnsavoryKitchenPumpsAHandCreatureWhenYourSourceDealsNoncombatDamageToACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	f120Hand(me)
	bear := effectstest.HandCardFull(me, "Hand Bear", "Creature — Bear", "{2}", "", nil)
	imp := effectstest.B12Creature(g, opp.ID, "Imp", "Creature — Imp", 2, 4)
	room := f120RoomCard(me.ID)
	me.Hand.PushTop(room)
	effectstest.B06AddMana(me, "R", "R", "R")
	// Cast the right half first: the Kitchen is unlocked, the Abattoir is not.
	if err := g.CastSpell(me.ID, room.InstanceID, game.CastSpellParams{Face: 1}); err != nil {
		t.Fatalf("cast the Kitchen: %v", err)
	}
	f120Settle(t, g, me.ID)
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, []game.TargetRef{{Kind: game.TargetCard, ID: imp}})
	effectstest.PassPriorityAroundTable(t, g)
	f120Settle(t, g, me.ID)
	if pick := effectstest.ChooseCardsChoiceFor(g, me.ID); pick != nil {
		effectstest.AnswerChooseCards(t, g, me.ID, bear)
	}
	c := f120Card(g, bear)
	if dp, _ := c.PerpetualPTDelta(); dp != 2 {
		t.Errorf("the hand creature got %+d power, want +2", dp)
	}
	if !slices.Contains(c.PerpetualKeywords, "haste") {
		t.Errorf("perpetual keywords %v, want haste", c.PerpetualKeywords)
	}
}

func TestF120UnsavoryKitchenIgnoresCombatDamageAndPlayers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	f120Hand(me)
	bear := effectstest.HandCardFull(me, "Hand Bear", "Creature — Bear", "{2}", "", nil)
	room := f120RoomCard(me.ID)
	me.Hand.PushTop(room)
	effectstest.B06AddMana(me, "R", "R", "R")
	if err := g.CastSpell(me.ID, room.InstanceID, game.CastSpellParams{Face: 1}); err != nil {
		t.Fatalf("cast the Kitchen: %v", err)
	}
	f120Settle(t, g, me.ID)
	// Damage to a player is not damage to a creature.
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	f120Settle(t, g, me.ID)
	if pick := effectstest.ChooseCardsChoiceFor(g, me.ID); pick != nil {
		t.Fatal("damage to a player triggered the Kitchen")
	}
	if dp, _ := f120Card(g, bear).PerpetualPTDelta(); dp != 0 {
		t.Errorf("the hand creature changed (%+d)", dp)
	}
}

func TestF120CrudeAbattoirDealsTwoDamageWhenItIsUnlocked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	imp := effectstest.B12Creature(g, opp.ID, "Imp", "Creature — Imp", 2, 2)
	room := f120RoomCard(me.ID)
	me.Hand.PushTop(room)
	effectstest.B06AddMana(me, "R")
	if err := g.CastSpell(me.ID, room.InstanceID, game.CastSpellParams{Face: 0}); err != nil {
		t.Fatalf("cast the Abattoir: %v", err)
	}
	f120Settle(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	_, ok := effectstest.BattlefieldCard(g, imp)
	if ok {
		t.Error("the 2/2 survived 2 damage from the Abattoir")
	}
}

func TestF120HousemeldExilesAsAnEnchantmentAndReturnsAtYourNextEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMainForCost(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ogre := effectstest.B12Push(g, opp.ID, "Ogre", "Creature — Ogre", "", 4, 4)
	effectstest.CastCatalogSpell(t, g, "Housemeld", "Sorcery", f120HousemeldOracl, []game.TargetRef{{Kind: game.TargetCard, ID: ogre}})
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(ogre) {
		t.Fatal("the Ogre was not exiled")
	}
	if types := f120Card(g, ogre).Effective().Types; !slices.Equal(types, []string{"Enchantment"}) {
		t.Fatalf("the exiled card is %v, want only an enchantment", types)
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	var back uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Ogre" {
			back = c.InstanceID
		}
	}
	if back == uuid.Nil {
		t.Fatal("the card did not come back at the end step")
	}
	got := f120Card(g, back)
	if got.Controller != me.ID {
		t.Errorf("it returned under %v's control, want the caster's", got.Controller)
	}
	if types := got.Effective().Types; !slices.Equal(types, []string{"Enchantment"}) {
		t.Errorf("it came back as %v, want only an enchantment", types)
	}
}

func TestF120NiambiReturnsADeadCreatureWithAGrantedDrawTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	f120Hand(me)
	victim := effectstest.B12Push(g, me.ID, "Fallen Hero", "Creature — Human", "", 5, 5)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(victim) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(victim) {
		t.Fatal("the creature is not in the graveyard")
	}
	effectstest.CastCatalogSpell(t, g, "Niambi, Beloved Protector", "Legendary Creature — Human Cleric", f120NiambiOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, victim)
	effectstest.PassPriorityAroundTable(t, g)
	var back uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Fallen Hero" {
			back = c.InstanceID
		}
	}
	if back == uuid.Nil {
		t.Fatal("the creature did not return")
	}
	if c := f120Card(g, back); len(c.Perpetual) != 1 || c.Perpetual[0].Mod.Kind != game.ModGrantAbilities {
		t.Fatalf("perpetual changes %+v, want the granted trigger", c.Perpetual)
	}
	hand := me.Hand.Size()
	for i := 0; i < 2; i++ {
		effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, []game.TargetRef{{Kind: game.TargetCard, ID: back}})
		effectstest.PassPriorityAroundTable(t, g)
	}
	if got := me.Hand.Size() - hand; got != 1 {
		t.Errorf("drew %d cards over two targetings in one turn, want 1", got)
	}
	_ = opp
}

func TestF120PullOfTheMistMoonKickedGivesAHandPermanentAnEntersExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	f120Hand(me)
	first := effectstest.B12Push(g, opp.ID, "First Relic", "Artifact", "", 0, 0)
	second := effectstest.B12Push(g, opp.ID, "Second Relic", "Artifact", "", 0, 0)
	golem := effectstest.HandCardFull(me, "Hand Golem", "Artifact Creature — Golem", "{1}", "", nil)
	effectstest.FloatMana(t, g, me, "{W}{W}{C}{U}{C}")
	if _, err := effectstest.CastWithTapParams(t, g, "Pull of the Mist Moon", "Enchantment", "{1}{W}{W}", f120PullOracle, game.CastSpellParams{OptionalCosts: []int{0}}); err != nil {
		t.Fatalf("cast kicked: %v", err)
	}
	for i := 0; i < 12 && effectstest.ChooseCardsChoiceFor(g, me.ID) == nil; i++ {
		if ch := effectstest.PendingOfKind(g, game.PendingChoiceTriggerOrder); ch != nil {
			if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, ch.TriggerOrderIDs); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if effectstest.PendingOfKind(g, game.PendingChoicePickTarget) != nil {
			effectstest.AnswerAnyPendingTargetPrompts(t, g)
			continue
		}
		if effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
			break
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil || len(pick.ChooseCards) != 1 || pick.ChooseCards[0] != golem {
		t.Logf("stack %d pending %d", g.Stack.Size(), len(g.PendingTriggers))
		for _, c := range g.PendingChoices {
			t.Logf("choice %v %q", c.Kind, c.Reason)
		}
		t.Fatalf("pick = %+v, want only the Golem", pick)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, golem)
	effectstest.PassPriorityAroundTable(t, g)
	exiled := 0
	for _, id := range []uuid.UUID{first, second} {
		if _, ok := effectstest.BattlefieldCard(g, id); !ok {
			exiled++
		}
	}
	if exiled != 1 {
		t.Fatalf("%d relics were exiled by the Pull, want 1", exiled)
	}
	if c := f120Card(g, golem); len(c.Perpetual) != 1 || c.Perpetual[0].Mod.Kind != game.ModGrantAbilities {
		t.Fatalf("the Golem has perpetual changes %+v, want the granted ability", c.Perpetual)
	}
	// Cast the Golem: the granted ability exiles another nonland permanent.
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.CastSpell(me.ID, golem, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the Golem: %v", err)
	}
	f120Settle(t, g, me.ID)
	for _, id := range []uuid.UUID{first, second} {
		if _, ok := effectstest.BattlefieldCard(g, id); ok {
			t.Error("a relic is still on the battlefield: the granted enters ability did not exile the second one")
		}
	}
	_ = opp
}
