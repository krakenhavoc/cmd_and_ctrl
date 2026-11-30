package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b871_test.go — S82 OLD batch 871 (Legends: pump and combat tricks,
// #5639), each card driven through the real cast and activation paths.

const (
	oldb871Wonder    = "10889b44-d031-413c-a8c4-d6c13c400e01"
	oldb871Ghosts    = "1b3bbd3c-f5ef-4940-82a2-d36f4d148b9a"
	oldb871Voices    = "3485109b-251f-4bef-a069-308031f47912"
	oldb871Taskmstr  = "372f2534-25dc-4ff3-9891-31ee42b33345"
	oldb871Gypsies   = "37c49483-bef6-47c6-9354-ead8560d48da"
	oldb871Rohgahh   = "44412804-aa69-4e62-b118-123741d91914"
	oldb871BloodLust = "55a253f9-f44d-4898-af83-fea68b7b279d"
	oldb871RapidFire = "63c7248e-a7a2-4e32-b4d2-55dbc63e51e5"
	oldb871Guardians = "78171447-1bc8-4588-b427-5b82701324c5"
)

func TestOldB871EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldb871Wonder: "Wall of Wonder", oldb871Ghosts: "Ghosts of the Damned", oldb871Voices: "Angelic Voices",
		oldb871Taskmstr: "Kobold Taskmaster", oldb871Gypsies: "Pradesh Gypsies", oldb871Rohgahh: "Rohgahh of Kher Keep",
		oldb871BloodLust: "Blood Lust", oldb871RapidFire: "Rapid Fire", oldb871Guardians: "Ivory Guardians",
	} {
		effectstest.CmdrB21AssertFull(t, oracle, name)
	}
}

func oldb871Size(t *testing.T, g *game.Game, id uuid.UUID, p, tough int) {
	t.Helper()
	if gp, gt := effectstest.PtOf(t, g, id); gp != p || gt != tough {
		t.Errorf("creature is %d/%d, want %d/%d", gp, gt, p, tough)
	}
}

// oldb871Push puts a creature with the given colors on the battlefield.
func oldb871Push(g *game.Game, owner uuid.UUID, name, typeLine string, p, tough int, colors ...string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, Power: p, Toughness: tough,
		Colors: colors, Owner: owner, Controller: owner,
	})
}

// oldb871Catalog puts a catalog creature on the battlefield with its printed
// size (a catalog push has none).
func oldb871Catalog(g *game.Game, owner uuid.UUID, name, typeLine, oracle string, p, tough int) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle,
		Power: p, Toughness: tough, Owner: owner, Controller: owner,
	})
}

func TestOldB871WallOfWonderPumpsAndMayAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	wall := oldb871Catalog(g, me.ID, "Wall of Wonder", "Creature — Wall", oldb871Wonder, 1, 5)
	effectstest.AdvanceToMain(t, g)
	oldb871Size(t, g, wall, 1, 5)
	effectstest.PayMana(t, g, me, "{U}{U}{U}{U}")
	if err := g.ActivateCatalogAbility(me.ID, wall, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activating: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	oldb871Size(t, g, wall, 5, 1)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(wall, opp.ID); err != nil {
		t.Errorf("the activated Wall of Wonder could not attack: %v", err)
	}
}

func TestOldB871WallOfWonderCantAttackWithoutTheAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	wall := oldb871Catalog(g, me.ID, "Wall of Wonder", "Creature — Wall", oldb871Wonder, 1, 5)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(wall, opp.ID); err == nil {
		t.Error("a defender attacked")
	}
}

func TestOldB871GhostsOfTheDamnedShrinksATargetsPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ghosts := oldb871Catalog(g, me.ID, "Ghosts of the Damned", "Creature — Spirit", oldb871Ghosts, 0, 2)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.ActivateOn(t, g, me.ID, ghosts, 0, bear); err != nil {
		t.Fatalf("activating: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	oldb871Size(t, g, bear, 1, 2)
	if !effectstest.IsTapped(g, ghosts) {
		t.Error("the {T} cost did not tap Ghosts of the Damned")
	}
}

func TestOldB871PradeshGypsiesNeedsManaAndTap(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	gypsies := oldb871Catalog(g, me.ID, "Pradesh Gypsies", "Creature — Human Nomad", oldb871Gypsies, 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 3, 3)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, gypsies, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err == nil {
		t.Fatal("activated without paying {1}{G}")
	}
	effectstest.PayMana(t, g, me, "{G}{G}")
	if err := effectstest.ActivateOn(t, g, me.ID, gypsies, 0, bear); err != nil {
		t.Fatalf("activating: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	oldb871Size(t, g, bear, 1, 3)
}

func TestOldB871AngelicVoicesNeedsOnlyArtifactOrWhiteCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Angelic Voices", "Enchantment", oldb871Voices, false)
	knight := oldb871Push(g, me.ID, "Knight", "Creature — Knight", 2, 2, "W")
	golem := oldb871Push(g, me.ID, "Golem", "Artifact Creature — Golem", 3, 3)
	oldb871Size(t, g, knight, 3, 3)
	oldb871Size(t, g, golem, 4, 4)
	bear := oldb871Push(g, me.ID, "Bear", "Creature — Bear", 2, 2, "G")
	oldb871Size(t, g, knight, 2, 2)
	oldb871Size(t, g, bear, 2, 2)
	// An opponent's nonwhite creature doesn't matter, and isn't pumped.
	g.WithWriteLock(func() { _ = g.ExileCardForEffect(bear) })
	theirs := oldb871Push(g, g.Seats[1].ID, "Theirs", "Creature — Bear", 2, 2, "G")
	oldb871Size(t, g, knight, 3, 3)
	oldb871Size(t, g, theirs, 2, 2)
}

func TestOldB871KoboldTaskmasterPumpsOtherKoboldsYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	master := oldb871Catalog(g, me.ID, "Kobold Taskmaster", "Creature — Kobold", oldb871Taskmstr, 1, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Kobold", "Creature — Kobold", 1, 1)
	other := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Kobold", "Creature — Kobold", 1, 1)
	oldb871Size(t, g, master, 1, 2)
	oldb871Size(t, g, mine, 2, 1)
	oldb871Size(t, g, other, 1, 1)
	oldb871Size(t, g, theirs, 1, 1)
}

func TestOldB871RohgahhPayingKeepsEverything(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	rohgahh := oldb871Catalog(g, me.ID, "Rohgahh of Kher Keep", "Legendary Creature — Kobold", oldb871Rohgahh, 5, 5)
	kobolds := effectstest.B12Creature(g, me.ID, "Kobolds of Kher Keep", "Creature — Kobold", 0, 1)
	oldb871Size(t, g, kobolds, 2, 3)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PayMana(t, g, me, "{R}{R}{R}")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{rohgahh, kobolds} {
		if oldb774Controller(g, id) != me.ID {
			t.Error("a creature changed hands though the cost was paid")
		}
	}
}

func TestOldB871RohgahhNotPayingTapsThemAndGivesThemToAnOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	rohgahh := oldb871Catalog(g, me.ID, "Rohgahh of Kher Keep", "Legendary Creature — Kobold", oldb871Rohgahh, 5, 5)
	mine := effectstest.B12Creature(g, me.ID, "Kobolds of Kher Keep", "Creature — Kobold", 0, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Kobolds of Kher Keep", "Creature — Kobold", 0, 1)
	bystander := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{rohgahh, mine, theirs} {
		if oldb774Controller(g, id) != opp.ID {
			t.Errorf("creature %v is not controlled by the opponent", id)
		}
		if !effectstest.IsTapped(g, id) {
			t.Errorf("creature %v is untapped", id)
		}
	}
	if oldb774Controller(g, bystander) != me.ID {
		t.Error("an unrelated creature changed hands")
	}
}

func TestOldB871BloodLustLeavesAToughnessOneCreatureAlive(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	small := effectstest.B12Creature(g, opp.ID, "Small", "Creature — Bear", 2, 3)
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Ogre", 3, 6)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Blood Lust", "Instant", oldb871BloodLust, []game.TargetRef{{Kind: game.TargetCard, ID: small}})
	effectstest.PassPriorityAroundTable(t, g)
	oldb871Size(t, g, small, 6, 1)
	effectstest.CastCatalogSpell(t, g, "Blood Lust", "Instant", oldb871BloodLust, []game.TargetRef{{Kind: game.TargetCard, ID: big}})
	effectstest.PassPriorityAroundTable(t, g)
	oldb871Size(t, g, big, 7, 2)
}

func TestOldB871BloodLustKillsNothingWithToughnessOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	tiny := effectstest.B12Creature(g, opp.ID, "Tiny", "Creature — Insect", 1, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Blood Lust", "Instant", oldb871BloodLust, []game.TargetRef{{Kind: game.TargetCard, ID: tiny}})
	effectstest.PassPriorityAroundTable(t, g)
	oldb871Size(t, g, tiny, 5, 1)
}

func TestOldB871RapidFireGrantsFirstStrikeAndRampage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Rapid Fire", "Instant", oldb871RapidFire, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "first strike") {
		t.Error("no first strike")
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "rampage 2") {
		t.Error("no rampage 2")
	}
}

func TestOldB871RapidFireKeepsAnExistingRampage(t *testing.T) {
	const rampager = "test-s82-old-b871-rampager"
	effectstest.RegisterForTest(t, effects.Spec{OracleID: rampager, Name: "Rampager", PrintedKeywords: []string{"rampage 3"}})
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	r := effectstest.PushCatalogPermanent(g, me.ID, "Rampager", "Creature — Beast", rampager, false)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Rapid Fire", "Instant", oldb871RapidFire, []game.TargetRef{{Kind: game.TargetCard, ID: r}})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasKeywordOnBattlefield(t, g, r, "rampage 2") {
		t.Error("a creature that already had rampage gained rampage 2")
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, r, "first strike") {
		t.Error("no first strike")
	}
}

// oldb871CastNow casts a card from the active seat's hand in the current step.
func oldb871CastNow(g *game.Game, name, typeLine, oracle string, targets []game.TargetRef) error {
	active := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	active.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, Owner: active.ID, Controller: active.ID})
	return g.CastSpell(active.ID, id, game.CastSpellParams{Targets: targets})
}

func TestOldB871RapidFireCantBeCastAfterBlockers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	atk := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	blk := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(atk, opp.ID); err != nil {
		t.Fatal(err)
	}
	target := []game.TargetRef{{Kind: game.TargetCard, ID: atk}}
	if err := oldb871CastNow(g, "Rapid Fire", "Instant", oldb871RapidFire, target); err != nil {
		t.Fatalf("Rapid Fire in the declare attackers step: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(blk, atk); err != nil {
		t.Fatal(err)
	}
	if err := oldb871CastNow(g, "Rapid Fire", "Instant", oldb871RapidFire, target); err == nil {
		t.Error("Rapid Fire was cast after blockers were declared")
	}
}

func TestOldB871IvoryGuardiansGrowWhileAnOpponentControlsANontokenRedPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	guard := oldb871Catalog(g, me.ID, "Ivory Guardians", "Creature — Giant Cleric", oldb871Guardians, 3, 3)
	oldb871Size(t, g, guard, 3, 3)
	if !effectstest.HasKeywordOnBattlefield(t, g, guard, "protection from red") {
		t.Error("no protection from red")
	}
	oldb871Push(g, opp.ID, "Red Token", "Token Creature — Goblin", 1, 1, "R")
	oldb871Size(t, g, guard, 3, 3)
	oldb871Push(g, me.ID, "My Red", "Creature — Goblin", 1, 1, "R")
	oldb871Size(t, g, guard, 3, 3)
	oldb871Push(g, opp.ID, "Their Red", "Creature — Goblin", 1, 1, "R")
	oldb871Size(t, g, guard, 4, 4)
}
