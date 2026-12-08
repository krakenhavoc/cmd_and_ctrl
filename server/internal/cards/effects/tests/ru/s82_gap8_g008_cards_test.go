package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g008_cards_test.go — S82 GAP8 seam S8-02 (#6479): the cards whose
// grants work from a graveyard or exile.

const (
	g008KamiOracle    = "d6ad0500-2dae-4467-8ecb-194ad41b12b6"
	g008PhoenixOracle = "79b3bf2d-4608-43cb-8954-3620f3058dc4"
	g008TawnosOracle  = "6be1555e-6af9-400c-88b0-81e2be4429df"
	g008FallajiOracle = "665b00cb-1dac-4b6b-8d5a-7af14275df93"
	g008ArtisanOracle = "8fd27f65-fe92-481e-be22-39e67c01ec9b"
)

func TestG008EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		g008KamiOracle: "Kami of Mourning", g008PhoenixOracle: "Forgeborn Phoenix",
		g008TawnosOracle: "Tawnos Endures", g008FallajiOracle: "Fallaji Antiquarian",
		g008ArtisanOracle: "Sibsig's Artisan",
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

func g008Graveyard(p *game.Player, name, cost string) uuid.UUID {
	c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear", ManaCost: cost, Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID}
	p.Graveyard.PushTop(c)
	return c.InstanceID
}

func g008Kill(t *testing.T, g *game.Game, id uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(id); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
}

func TestG008KamiReturnsTheCardWhenAGreaterCreatureDies(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	cheap := g008Graveyard(me, "Cheap", "{1}")
	effectstest.CastAndResolveCreature(t, g, "Kami of Mourning", "Creature — Spirit", g008KamiOracle)
	effectstest.AnswerPickTarget(t, g, cheap)
	effectstest.PassPriorityAroundTable(t, g)
	if g006Grants(g, cheap) != 1 {
		t.Fatal("the graveyard card did not gain the trigger")
	}
	small := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Small", TypeLine: "Creature — Rat", ManaCost: "{B}", Power: 1, Toughness: 1})
	g008Kill(t, g, small)
	if !me.Graveyard.Contains(cheap) {
		t.Fatal("a creature with the same mana value returned the card")
	}
	big := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Big", TypeLine: "Creature — Ogre", ManaCost: "{2}{B}", Power: 3, Toughness: 3})
	g008Kill(t, g, big)
	c, on := effectstest.BattlefieldCard(g, cheap)
	if !on || !c.Tapped {
		t.Errorf("the card is on the battlefield %v, tapped %v; want both", on, c.Tapped)
	}
}

func TestG008KamiCanGiveItToACreatureOnTheBattlefield(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}", Power: 2, Toughness: 2})
	effectstest.CastAndResolveCreature(t, g, "Kami of Mourning", "Creature — Spirit", g008KamiOracle)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	big := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Big", TypeLine: "Creature — Ogre", ManaCost: "{2}{B}", Power: 3, Toughness: 3})
	g008Kill(t, g, big)
	if !g.Battlefield.Contains(bear) {
		t.Fatal("the Bear left the battlefield")
	}
	g008Kill(t, g, bear)
	if !me.Graveyard.Contains(bear) {
		t.Fatal("the Bear is not in the graveyard")
	}
	big2 := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Big", TypeLine: "Creature — Ogre", ManaCost: "{2}{B}", Power: 3, Toughness: 3})
	g008Kill(t, g, big2)
	if !g.Battlefield.Contains(bear) {
		t.Error("the Bear did not return from the graveyard")
	}
}

func TestG008PhoenixGainsAReturnThatAnEquippedCreatureTriggers(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	phoenix := effectstest.PushCatalogPermanent(g, me.ID, "Forgeborn Phoenix", "Artifact Creature — Equipment Phoenix", g008PhoenixOracle, false)
	g008Kill(t, g, phoenix)
	if !me.Graveyard.Contains(phoenix) || g006Grants(g, phoenix) != 1 {
		t.Fatalf("in graveyard %v, grants %d", me.Graveyard.Contains(phoenix), g006Grants(g, phoenix))
	}
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(phoenix) {
		t.Fatal("an unequipped creature's damage returned it")
	}
	sword := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Sword", TypeLine: "Artifact — Equipment"})
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == sword {
				g.Battlefield.Cards[i].AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: bear}
			}
		}
	})
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	c, on := effectstest.BattlefieldCard(g, phoenix)
	if !on || !c.Tapped {
		t.Errorf("the Phoenix is on the battlefield %v, tapped %v; want both", on, c.Tapped)
	}
}

func TestG008TawnosExilesAndTheCardGrowsAndMayReturnOnItsOwnersUpkeep(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	ogre := effectstest.PushVanillaCreature(g, opp.ID, "Ogre", 3, 3)
	effectstest.CastCatalogSpell(t, g, "Tawnos Endures", "Instant", g008TawnosOracle, []game.TargetRef{{Kind: game.TargetCard, ID: ogre}})
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(ogre) {
		t.Fatal("not exiled")
	}
	for i := 0; i < 200 && !g008ConfirmOpen(g, opp.ID); i++ {
		if g.Stack.Size() > 0 {
			_ = g.PassPriority()
			continue
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	if g.Turn.ActiveSeat != indexOfSeat(g, opp.ID) || g.Turn.Step != game.StepUpkeep {
		t.Fatalf("the prompt came at seat %d step %s, want the owner's upkeep", g.Turn.ActiveSeat, g.Turn.Step)
	}
	if p, _ := f129Find(g, ogre).PerpetualPTDelta(); p != 1 {
		t.Fatalf("perpetual power %d, want +1", p)
	}
	// Declined: it stays exiled, and grows again on its owner's next upkeep only.
	effectstest.AnswerConfirmFor(t, g, opp, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(ogre) {
		t.Fatal("declined, it left exile")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, indexOfSeat(g, me.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := f129Find(g, ogre).PerpetualPTDelta(); p != 1 {
		t.Fatalf("it grew on my upkeep (perpetual power %d)", p)
	}
	for i := 0; i < 200 && !g008ConfirmOpen(g, opp.ID); i++ {
		if g.Stack.Size() > 0 {
			_ = g.PassPriority()
			continue
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	if !g008ConfirmOpen(g, opp.ID) {
		pw, _ := f129Find(g, ogre).PerpetualPTDelta()
		t.Fatalf("no second prompt: seat %d step %s, exiled %v, perpetual %d", g.Turn.ActiveSeat, g.Turn.Step, g.Exile.Contains(ogre), pw)
	}
	effectstest.AnswerConfirmFor(t, g, opp, true)
	effectstest.PassPriorityAroundTable(t, g)
	var c game.Card
	on := false
	for _, b := range g.Battlefield.Cards {
		if b.Name == "Ogre" {
			c, on = b, true
		}
	}
	if !on || c.Controller != opp.ID || c.Effective().Power != 5 {
		t.Errorf("on %v, controller is owner %v, power %d; want a 5/5 under its owner", on, c.Controller == opp.ID, c.Effective().Power)
	}
}

func TestG008FallajiPutsAnUnearthableDuplicateInTheGraveyard(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	ogre := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Ogre", TypeLine: "Creature — Ogre", ManaCost: "{4}{R}", Power: 5, Toughness: 5})
	effectstest.CastAndResolveCreature(t, g, "Fallaji Antiquarian", "Creature — Human Artificer", g008FallajiOracle)
	effectstest.AnswerPickTarget(t, g, ogre)
	effectstest.PassPriorityAroundTable(t, g)
	var dup uuid.UUID
	for _, c := range me.Graveyard.Cards {
		if c.Name == "Ogre" {
			dup = c.InstanceID
		}
	}
	if dup == uuid.Nil || g006Grants(g, dup) != 1 {
		t.Fatal("no duplicate with unearth in the graveyard")
	}
	effectstest.AdvanceToMainOf(t, g, indexOfSeat(g, me.ID))
	effectstest.B06AddMana(me, "R", "C")
	if err := g.ActivateCatalogAbility(me.ID, dup, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("unearth: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(dup) || !effectstest.HasKeywordOnBattlefield(t, g, dup, "haste") {
		t.Error("the duplicate was not unearthed with haste")
	}
}

func TestG008ArtisanRenewsAndTheCreatureGainsTheRenew(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	artisan := game.Card{InstanceID: uuid.New(), Name: "Sibsig's Artisan", TypeLine: "Creature — Human Artificer", OracleID: g008ArtisanOracle, ManaCost: "{1}{B}", Power: 3, Toughness: 2, Owner: me.ID, Controller: me.ID}
	me.Graveyard.PushTop(artisan)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.B06AddMana(me, "B", "B", "C")
	if err := g.ActivateCatalogAbility(me.ID, artisan.InstanceID, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatalf("renew: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, bear); c.Counters[game.CounterPlusOne] != 3 {
		t.Fatalf("the Bear has %d counters, want 3", c.Counters[game.CounterPlusOne])
	}
	g008Kill(t, g, bear)
	other := effectstest.PushVanillaCreature(g, me.ID, "Other", 1, 1)
	effectstest.AdvanceToMainOf(t, g, indexOfSeat(g, me.ID))
	effectstest.B06AddMana(me, "B", "B", "C")
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: other}}}); err != nil {
		t.Fatalf("the Bear's renew from the graveyard: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(bear) {
		t.Error("the Bear was not exiled to pay")
	}
	if c, _ := effectstest.BattlefieldCard(g, other); c.Counters[game.CounterPlusOne] != 3 || g006Grants(g, other) != 1 {
		t.Errorf("the other creature has %d counters and %d grants, want 3 and 1", c.Counters[game.CounterPlusOne], g006Grants(g, other))
	}
}

func g008ConfirmOpen(g *game.Game, chooser uuid.UUID) bool {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceConfirm && c.Chooser == chooser {
			return true
		}
	}
	return false
}

const (
	g008BrittleOracle = "4c095e91-b6ab-417f-94f3-684e64259f97"
	g008FarmingOracle = "4c3ff272-5b0b-40dc-a585-9d52598c1e1b"
)

func TestG008BrittleAndFarmingAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{g008BrittleOracle: "Brittle Blast", g008FarmingOracle: "Vigorous Farming"} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v", name, ok)
		}
	}
}

func TestG008BrittleBlastExilesWhatWouldDieOnTheOpponentsSide(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	ogre := effectstest.PushVanillaCreature(g, opp.ID, "Ogre", 4, 4)
	other := effectstest.PushVanillaCreature(g, opp.ID, "Other", 2, 2)
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Brittle Blast", "Instant", g008BrittleOracle, []game.TargetRef{{Kind: game.TargetCard, ID: ogre}})
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(ogre) {
		t.Error("the target died instead of being exiled")
	}
	if g006Grants(g, other) != 1 || g006Grants(g, mine) != 0 {
		t.Errorf("grants: other %d, mine %d; want 1, 0", g006Grants(g, other), g006Grants(g, mine))
	}
	g008Kill(t, g, other)
	if !g.Exile.Contains(other) {
		t.Error("the other creature died instead of being exiled")
	}
	g008Kill(t, g, mine)
	if !me.Graveyard.Contains(mine) {
		t.Error("my creature did not die normally")
	}
}

func TestG008VigorousFarmingGivesTheTopLandAnExtraGreen(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Vigorous Farming", "Enchantment", g008FarmingOracle, false)
	deep := game.Card{InstanceID: uuid.New(), Name: "Deep Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID}
	top := game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID}
	me.Library.PushTop(deep)
	me.Library.PushTop(top)
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Spell", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if g006Grants(g, top.InstanceID) != 1 || g006Grants(g, deep.InstanceID) != 0 {
		t.Fatalf("grants: top land %d, deeper land %d; want 1, 0", g006Grants(g, top.InstanceID), g006Grants(g, deep.InstanceID))
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneLibrary, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, top.InstanceID); err != nil {
		t.Fatal(err)
	}
	effectstest.TapForMana(t, g, me.ID, top.InstanceID)
	if n := effectstest.PoolSize(g, me.ID); n != 2 {
		t.Errorf("the land made %d mana, want 2", n)
	}
}

func TestG008VigorousFarmingMakesYourLandsEnterUntapped(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Vigorous Farming", "Enchantment", g008FarmingOracle, false)
	land := game.Card{InstanceID: uuid.New(), Name: "Tapland", TypeLine: "Land", OracleID: "", Owner: me.ID, Controller: me.ID}
	land.Perpetual = []game.PerpetualMod{{Mod: game.GrantAbilitiesMod("boareskyr-tollkeeper/enters-tapped"), Timestamp: 1}}
	me.Hand.PushTop(land)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, land.InstanceID); err != nil {
		t.Fatal(err)
	}
	if c, _ := effectstest.BattlefieldCard(g, land.InstanceID); c.Tapped {
		t.Error("my land entered tapped")
	}
}
