package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c018_test.go — gap batch c018 (S82 OLD, #5569, #5570, #5573, #5574).
// Every card is the real catalog entry played through the engine.

const (
	c018Duel      = "4ade4e30-4008-4931-b88e-605776a96b58"
	c018Creeper   = "00b3971b-5bf7-4a3f-9607-6265f9af9098"
	c018Call      = "db5a4c25-5ae5-4a04-be79-bdee39b9152c"
	c018Thief     = "a32b8502-7427-48a5-a880-14516ff2fe77"
	c018Hussar    = "74fedfc4-3eb7-4845-9d3e-9d5243a0062a"
	c018Muse      = "68d7f338-c6e7-4372-b41c-901e39e08bde"
	c018Magus     = "e6788809-6b34-4701-89af-b422ba35efb2"
	c018Oros      = "454b898f-b134-4d63-ae7b-1e736964cd48"
	c018Prison    = "31caa417-12f7-468b-9f3a-ccfb80e5bc2f"
	c018Righteous = "218f835b-4195-4ee8-a4ef-e5ba58fa5374"
)

func TestS82OldC018EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		c018Duel: "Rivals' Duel", c018Creeper: "Crypt Creeper", c018Call: "Call to the Grave",
		c018Thief: "Master Thief", c018Hussar: "Court Hussar", c018Muse: "Dreamborn Muse",
		c018Magus: "Magus of the Vineyard", c018Oros: "Oros, the Avenger", c018Prison: "Prison Term",
		c018Righteous: "Righteous Cause",
	} {
		effectstest.CmdrB21AssertFull(t, oracle, name)
	}
}

func TestS82OldC018RivalsDuelMakesTwoCreaturesThatShareNoTypeFight(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 3, 3)
	twin := effectstest.B12Creature(g, opp.ID, "Twin", "Creature — Bear", 2, 2)
	elf := effectstest.B12Creature(g, opp.ID, "Elf", "Creature — Elf Warrior", 2, 2)
	effectstest.AdvanceToMain(t, g)
	spell := effectstest.HandCardFull(me, "Rivals' Duel", "Sorcery", "", c018Duel, nil)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.CardTargets(bear, twin)}); err == nil {
		t.Fatal("two Bears were accepted: they share a creature type")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.CardTargets(bear, bear)}); err == nil {
		t.Fatal("one creature was accepted as both targets")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.CardTargets(bear, elf)}); err != nil {
		t.Fatalf("a Bear and an Elf Warrior were refused: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(elf) {
		t.Error("the 2/2 Elf survived 3 damage")
	}
	if !g.Battlefield.Contains(bear) {
		t.Error("the 3/3 Bear died to 2 damage")
	}
	if effectstest.DamageOn(t, g, bear) != 2 {
		t.Errorf("the Bear has %d damage, want 2", effectstest.DamageOn(t, g, bear))
	}
}

func TestS82OldC018RivalsDuelAcceptsTheSecondTargetFirstOnlyIfTheyShareNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	changeling := effectstest.B12Push(g, me.ID, "Shapeshifter", "Creature — Shapeshifter", "", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == changeling {
				g.Battlefield.Cards[i].Keywords = append(g.Battlefield.Cards[i].Keywords, "changeling")
			}
		}
	})
	elf := effectstest.B12Creature(g, opp.ID, "Elf", "Creature — Elf Warrior", 2, 2)
	effectstest.AdvanceToMain(t, g)
	spell := effectstest.HandCardFull(me, "Rivals' Duel", "Sorcery", "", c018Duel, nil)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.CardTargets(changeling, elf)}); err == nil {
		t.Fatal("a changeling and an Elf Warrior were accepted: a changeling shares every creature type")
	}
}

func TestS82OldC018CryptCreeperSacrificesToExileAGraveyardCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	creeper := effectstest.B12Push(g, me.ID, "Crypt Creeper", "Creature — Zombie", c018Creeper, 2, 1)
	target := uuid.New()
	opp.Graveyard.PushTop(game.Card{InstanceID: target, Name: "Old", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	effectstest.AdvanceToMain(t, g)
	effectstest.B16Activate(t, g, me.ID, creeper, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(creeper) {
		t.Error("the Creeper was not sacrificed")
	}
	if !g.Exile.Contains(target) || opp.Graveyard.Contains(target) {
		t.Error("the targeted graveyard card was not exiled")
	}
}

func TestS82OldC018CallToTheGraveMakesEachUpkeepPlayerSacrificeANonZombie(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Call to the Grave", "Enchantment", c018Call, 0, 0)
	zombie := effectstest.B12Creature(g, opp.ID, "Zombie", "Creature — Zombie", 2, 2)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the opponent's only non-Zombie creature was not sacrificed")
	}
	if !g.Battlefield.Contains(zombie) {
		t.Error("the Zombie was sacrificed")
	}
	if !g.Battlefield.Contains(mine) {
		t.Error("the controller lost a creature on another player's upkeep")
	}
}

func TestS82OldC018CallToTheGraveLeavesAPlayerWithOnlyZombiesAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Call to the Grave", "Enchantment", c018Call, 0, 0)
	zombie := effectstest.B12Creature(g, opp.ID, "Zombie", "Creature — Zombie", 2, 2)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(zombie) {
		t.Error("a Zombie was sacrificed")
	}
}

func TestS82OldC018CallToTheGraveSacrificesItselfAtTheEndStepWhenNoCreaturesRemain(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	call := effectstest.B12Push(g, me.ID, "Call to the Grave", "Enchantment", c018Call, 0, 0)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(call) {
		t.Error("the enchantment stayed with no creatures on the battlefield")
	}
}

func TestS82OldC018CallToTheGraveStaysWhileACreatureIsOnTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	call := effectstest.B12Push(g, me.ID, "Call to the Grave", "Enchantment", c018Call, 0, 0)
	effectstest.B12Creature(g, me.ID, "Zombie", "Creature — Zombie", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(call) {
		t.Error("the enchantment was sacrificed with a creature on the battlefield")
	}
}

func TestS82OldC018MasterThiefStealsAnArtifactWhileYouControlIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	rock := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	thief := effectstest.CastAndResolveCreature(t, g, "Master Thief", "Creature — Human Rogue", c018Thief)
	effectstest.PickCard(t, g, me.ID, rock)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ControllerOf(t, g, rock); got != me.ID {
		t.Fatalf("the artifact is controlled by %v, want the Thief's controller", got)
	}
	if effectstest.ControllerOf(t, g, bear) != opp.ID {
		t.Error("a creature changed hands")
	}
	// Losing control of the Thief, not only losing the Thief, ends it.
	g.WithWriteLock(func() {
		g.GainControlForEffect(uuid.New(), thief, opp.ID, game.IndefiniteDuration(), "test — take the Thief")
	})
	if got := effectstest.ControllerOf(t, g, rock); got != opp.ID {
		t.Errorf("the Thief changed hands and the artifact stayed: controller %v", got)
	}
}

func TestS82OldC018MasterThiefGivesTheArtifactBackWhenItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	rock := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	thief := effectstest.CastAndResolveCreature(t, g, "Master Thief", "Creature — Human Rogue", c018Thief)
	effectstest.PickCard(t, g, me.ID, rock)
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(thief) })
	if got := effectstest.ControllerOf(t, g, rock); got != opp.ID {
		t.Errorf("the Thief died and the artifact stayed: controller %v, want %v", got, opp.ID)
	}
}

func c018CastHussar(t *testing.T, mana ...string) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaMana(me, mana...)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Court Hussar", TypeLine: "Creature — Vedalken Knight", ManaCost: "{2}{U}",
			OracleID: c018Hussar, Power: 1, Toughness: 3, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	return g, me, id
}

// c018Drive settles the stack, answering the Hussar's look with `pick` and any
// order prompt with the order offered, until nothing is left to answer.
func c018Drive(t *testing.T, g *game.Game, me *game.Player, pick uuid.UUID) {
	t.Helper()
	for i := 0; i < 30; i++ {
		if p := effectstest.TriggerOrderPromptFor(g, me.ID); p != nil {
			if err := g.ResolveTriggerOrder(p.ID, me.ID, append([]uuid.UUID(nil), p.TriggerOrderIDs...)); err != nil {
				t.Fatalf("ResolveTriggerOrder: %v", err)
			}
			continue
		}
		if c := effectstest.ChooseCardsChoiceFor(g, me.ID); c != nil {
			effectstest.AnswerChooseCards(t, g, me.ID, pick)
			continue
		}
		if order := effectstest.PutInLibraryChoiceFor(g, me.ID); order != nil {
			if err := g.ResolvePutInLibrary(order.ID, me.ID, order.ScryCards, nil); err != nil {
				t.Fatalf("ResolvePutInLibrary: %v", err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	t.Fatal("the stack never settled")
}

func TestS82OldC018CourtHussarLooksAtThreeTakesOneAndKeepsItWithWhiteSpent(t *testing.T) {
	g, me, id := c018CastHussar(t, "U", "W", "C")
	third := effectstest.PushLibraryTyped(me, "Third", "Sorcery")
	second := effectstest.PushLibraryTyped(me, "Second", "Sorcery")
	first := effectstest.PushLibraryTyped(me, "First", "Sorcery")
	c018Drive(t, g, me, second)
	if !me.Hand.Contains(second) || me.Hand.Contains(first) || me.Hand.Contains(third) {
		t.Error("exactly the chosen card of the top three should reach the hand")
	}
	if !g.Battlefield.Contains(id) {
		t.Error("{W} was spent but the Hussar was sacrificed")
	}
	if !effectstest.HasEffectiveKeyword(t, g, id, "vigilance") {
		t.Error("Court Hussar lost vigilance")
	}
}

func TestS82OldC018CourtHussarIsSacrificedWithoutWhiteButStillLooks(t *testing.T) {
	g, me, id := c018CastHussar(t, "U", "C", "C")
	effectstest.PushLibraryTyped(me, "Third", "Sorcery")
	effectstest.PushLibraryTyped(me, "Second", "Sorcery")
	first := effectstest.PushLibraryTyped(me, "First", "Sorcery")
	c018Drive(t, g, me, first)
	if g.Battlefield.Contains(id) || !me.Graveyard.Contains(id) {
		t.Error("no {W} was spent but the Hussar was not sacrificed")
	}
	if !me.Hand.Contains(first) {
		t.Error("the look still happens when the Hussar is sacrificed")
	}
}

func TestS82OldC018DreambornMuseMillsEachUpkeepPlayerTheirHandSize(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	effectstest.B12Push(g, g.Seats[0].ID, "Dreamborn Muse", "Creature — Spirit", c018Muse, 2, 2)
	for i := 0; i < 30; i++ {
		effectstest.SeedLibraryTop(opp, "Filler", "Sorcery", "")
	}
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	hand := opp.Hand.Size()
	lib := opp.Library.Size()
	gy := opp.Graveyard.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if hand == 0 {
		t.Fatal("the opponent has an empty hand: the test proves nothing")
	}
	if opp.Library.Size() != lib-hand || opp.Graveyard.Size() != gy+hand {
		t.Errorf("library %d graveyard %d, want %d and %d (milled %d, their hand size)",
			opp.Library.Size(), opp.Graveyard.Size(), lib-hand, gy+hand, hand)
	}
}

func TestS82OldC018DreambornMuseMillsNothingWithAnEmptyHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	effectstest.B12Push(g, g.Seats[0].ID, "Dreamborn Muse", "Creature — Spirit", c018Muse, 2, 2)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	for opp.Hand.Size() > 0 {
		_, _ = opp.Hand.PopTop()
	}
	gy := opp.Graveyard.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Graveyard.Size() != gy {
		t.Errorf("graveyard %d, want %d: an empty hand mills nothing", opp.Graveyard.Size(), gy)
	}
}

func TestS82OldC018MagusOfTheVineyardGivesEveryPlayerGGAtTheirFirstMain(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	effectstest.B12Push(g, g.Seats[0].ID, "Magus of the Vineyard", "Creature — Human Wizard", c018Magus, 1, 1)
	effectstest.AdvanceToMainOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if got := opp.ManaPool.Total(); got != 2 {
		t.Errorf("the opponent's pool holds %d mana, want {G}{G}", got)
	}
	if got := g.Seats[0].ManaPool.Total(); got != 0 {
		t.Errorf("the Magus's controller holds %d mana on another player's turn, want 0", got)
	}
}

func TestS82OldC018OrosDealsThreeToEachNonwhiteCreatureWhenYouPay(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	oros := effectstest.B12Push(g, me.ID, "Oros, the Avenger", "Legendary Creature — Dragon", c018Oros, 6, 6)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == oros {
				g.Battlefield.Cards[i].Colors = []string{"R", "W", "B"}
			}
		}
	})
	green := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Green", TypeLine: "Creature — Bear", Power: 2, Toughness: 3, Colors: []string{"G"}})
	white := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "White", TypeLine: "Creature — Soldier", Power: 2, Toughness: 3, Colors: []string{"W"}})
	colorless := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Golem", TypeLine: "Artifact Creature — Golem", Power: 4, Toughness: 4})
	effectstest.AttackWith(t, g, opp.ID, oros)
	effectstest.ApaMana(me, "W", "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(green) {
		t.Error("the green 2/3 survived 3 damage")
	}
	if !g.Battlefield.Contains(white) {
		t.Error("a white creature was dealt damage")
	}
	if !g.Battlefield.Contains(oros) {
		t.Error("Oros (red, white and black) was dealt damage")
	}
	if !g.Battlefield.Contains(colorless) {
		t.Error("the colorless 4/4 died to 3 damage")
	}
	if effectstest.DamageOn(t, g, colorless) != 3 {
		t.Errorf("the colorless creature has %d damage, want 3", effectstest.DamageOn(t, g, colorless))
	}
}

func TestS82OldC018OrosDealsNothingWhenYouDeclineToPay(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	oros := effectstest.B12Push(g, me.ID, "Oros, the Avenger", "Legendary Creature — Dragon", c018Oros, 6, 6)
	green := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Green", TypeLine: "Creature — Bear", Power: 2, Toughness: 3, Colors: []string{"G"}})
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, oros).Keywords = append(effectstest.FindBattlefieldCardForTest(g, oros).Keywords, "flying")
	})
	effectstest.AttackWith(t, g, opp.ID, oros)
	effectstest.ApaMana(me, "W", "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(green) {
		t.Error("the green creature died though the payment was declined")
	}
}

func TestS82OldC018PrisonTermStopsTheHostAndMovesToANewOpposingCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Bear", 2, 2)
	aura := effectstest.AuraCast(t, g, "Prison Term", c018Prison, host)
	if !g.Battlefield.Contains(aura) {
		t.Fatal("the Aura did not enter")
	}
	r := effectstest.AuraRestrictions(t, g, host)
	if r&game.CantAttackOrBlock != game.CantAttackOrBlock || r&game.CantActivate == 0 {
		t.Errorf("the host's restrictions are %v, want it unable to attack, block or activate", r)
	}
	// A creature an opponent controls entering: the Aura may move to it.
	incoming := effectstest.EnterCreature(t, g, opp.ID, "Newcomer", 2, 2)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if h := effects.AttachedHostFor(g, aura); h == nil || h.InstanceID != incoming {
		t.Errorf("the Aura is not attached to the creature that entered (%v)", h)
	}
	if r := effectstest.AuraRestrictions(t, g, incoming); r&game.CantAttackOrBlock != game.CantAttackOrBlock {
		t.Error("the new host is not restricted")
	}
	if r := effectstest.AuraRestrictions(t, g, host); r&game.CantAttackOrBlock != 0 {
		t.Error("the old host is still restricted")
	}
}

func TestS82OldC018RighteousCauseGainsOneLifePerAttackingCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Righteous Cause", "Enchantment", c018Righteous, 0, 0)
	a := effectstest.B12Creature(g, me.ID, "A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "B", "Creature — Bear", 2, 2)
	c := effectstest.B12Creature(g, me.ID, "C", "Creature — Bear", 2, 2)
	life := me.Life
	effectstest.DeclareAttack(t, g, opp.ID, a, b, c)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 {
		t.Errorf("life %d, want %d (one per attacking creature)", me.Life, life+3)
	}
}
