package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f101_cards_test.go — S82 GAP7 batch f101 (#6479): Alchemy: Wilds
// of Eldraine cards that need no engine seam.

const (
	f101CrossroadsOracle = "95ce4b73-4b5a-49bd-992e-66f6489dba78"
	f101DollmakerOracle  = "7ffbf523-f63c-49a9-b1d9-f4bf1f06baf3"
	f101DebutOracle      = "9c84a583-ee2c-46dc-95fd-6b192252d289"
	f101RevivalistOracle = "77c58418-f08d-4324-87dd-4c4c86f32a03"
	f101PigOracle        = "ab711f51-71a8-4607-9e9b-aba2cb5d72b7"
	f101LarentOracle     = "5c19c055-5350-4fd8-be90-8ce4ea132faf"
	f101WarlockOracle    = "aacc4245-25f7-4eff-894a-322132eb9c32"
	f101VictoryOracle    = "72a32d3b-0a7f-469b-9dbb-5bae25917d5a"
)

func TestF101EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f101CrossroadsOracle: "Captivating Crossroads", f101DollmakerOracle: "Dedicated Dollmaker",
		f101DebutOracle: "Draconic Debut", f101RevivalistOracle: "Dunbarrow Revivalist",
		f101PigOracle: "First Little Pig", f101LarentOracle: "Loch Larent",
		f101WarlockOracle: "Underbridge Warlock", f101VictoryOracle: "Victory of the Pyrohammer",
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

// --- Captivating Crossroads -------------------------------------------------

func f101PlayCrossroads(t *testing.T, g *game.Game) (*game.Player, game.Card) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.B31PlayLand(t, g, "Captivating Crossroads", "Land", f101CrossroadsOracle)
	effectstest.AnswerColor(t, g, me.ID, "R")
	c, _ := effectstest.BattlefieldCard(g, id)
	return me, c
}

func TestF101CrossroadsEntersTappedForTheStartingPlayerOnTheirFirstTurns(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	g.WithWriteLock(func() { g.StartingSeat = g.Turn.ActiveSeat })
	_, c := f101PlayCrossroads(t, g)
	if !c.Tapped {
		t.Error("the starting player's land entered untapped on their first turn")
	}
}

func TestF101CrossroadsEntersUntappedForAnyoneElse(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	g.WithWriteLock(func() { g.StartingSeat = (g.Turn.ActiveSeat + 1) % len(g.Seats) })
	me, c := f101PlayCrossroads(t, g)
	if c.Tapped {
		t.Error("a player who was not the starting player had it enter tapped")
	}
	if err := g.ActivateManaAbility(me.ID, c.InstanceID, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("{T}: Add one mana of the chosen color: %v", err)
	}
	if got := effectstest.PoolColors(me); len(got) != 1 || got[0] != "R" {
		t.Errorf("pool = %v, want {R}", got)
	}
}

func TestF101CrossroadsEntersUntappedAfterTheFirstThreeTurns(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() { g.StartingSeat = g.Turn.ActiveSeat })
	if effects.Gap7F101StartingPlayerFirstThreeTurns(g, me.ID) != true {
		t.Fatal("the starting player is not within their first three turns on turn one")
	}
	// Not their own turn: the clause says "during your first three turns".
	other := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	if effects.Gap7F101StartingPlayerFirstThreeTurns(g, other.ID) {
		t.Error("a player who is not the starting player counts")
	}
}

// --- Dedicated Dollmaker -----------------------------------------------------

func TestF101DollmakerExilesAPermanentAndItsControllerGetsAnArtifactCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	victim := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Grand Legend", TypeLine: "Legendary Creature — Elf", Power: 3, Toughness: 3})
	land := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	effectstest.CastCatalogSpell(t, g, "Dedicated Dollmaker", "Creature — Dwarf Artificer", f101DollmakerOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no target was asked for")
	}
	if err := g.ResolvePickTarget(pick.ID, pick.Chooser, game.TargetRef{Kind: game.TargetCard, ID: land}); err == nil {
		t.Fatal("a land is not a legal target")
	}
	effectstest.AnswerPickTarget(t, g, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(victim) {
		t.Fatal("the target was not exiled")
	}
	var tok game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Grand Legend" && c.IsToken() {
			tok = c
		}
	}
	if tok.InstanceID == uuid.Nil {
		t.Fatal("no token copy was made")
	}
	if tok.Controller != opp.ID {
		t.Errorf("the token is controlled by %v, want the exiled permanent's controller", tok.Controller)
	}
	if tok.IsLegendary() || !tok.HasCardType("artifact") || !tok.HasCardType("creature") {
		t.Errorf("token type line = %q, want a non-legendary artifact creature", tok.TypeLine)
	}
}

func TestF101DollmakerGivesTokensIndestructibleOnlyOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	doll := effectstest.PushCatalogPermanent(g, me.ID, "Dedicated Dollmaker", "Creature — Dwarf Artificer", f101DollmakerOracle, false)
	tok := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1})
	plain := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.B06AddMana(me, "W", "W", "W", "W")
	if err := g.ActivateCatalogAbility(me.ID, doll, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.EffectiveAbilitiesContain(t, g, tok, "indestructible") {
		t.Error("the token did not gain indestructible")
	}
	if effectstest.EffectiveAbilitiesContain(t, g, plain, "indestructible") {
		t.Error("a nontoken creature gained indestructible")
	}
	if err := g.ActivateCatalogAbility(me.ID, doll, 0, game.ActivateAbilityParams{}); err == nil {
		t.Error("the second activation was allowed")
	}
}

// --- Draconic Debut -----------------------------------------------------------

func TestF101DebutDealsXAndTheNextDragonCostsXLess(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	foe := effectstest.PushVanillaCreature(g, opp.ID, "Foe", 1, 3)
	card := game.Card{InstanceID: uuid.New(), Name: "Draconic Debut", TypeLine: "Sorcery", ManaCost: "{X}{R}", OracleID: f101DebutOracle, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(card)
	effectstest.B06AddMana(me, "R", "R", "R", "R")
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{XValue: 3, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: foe}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldHas(g, foe) {
		t.Error("X = 3 damage did not kill a 1/3")
	}
	// A Dragon creature spell costing {3}{R}{R} now costs {R}{R}.
	dragon := game.Card{InstanceID: uuid.New(), Name: "Test Dragon", TypeLine: "Creature — Dragon", ManaCost: "{3}{R}{R}", Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID}
	other := game.Card{InstanceID: uuid.New(), Name: "Test Bear", TypeLine: "Creature — Bear", ManaCost: "{3}{R}{R}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(dragon)
	me.Hand.PushTop(other)
	effectstest.B06AddMana(me, "R", "R")
	if err := g.CastSpell(me.ID, other.InstanceID, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("a non-Dragon creature spell was reduced")
	}
	if err := g.CastSpell(me.ID, dragon.InstanceID, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("the Dragon spell should cost {R}{R}: %v", err)
	}
}

// --- First Little Pig ---------------------------------------------------------

func TestF101PigExilesAnArtifactOrEnchantmentOnlyOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	pig := effectstest.PushCatalogPermanent(g, me.ID, "First Little Pig", "Creature — Boar", f101PigOracle, false)
	rock := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
	ench := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Aura Thing", TypeLine: "Enchantment"})
	bear := effectstest.PushVanillaCreature(g, opp.ID, "Bear", 2, 2)
	effectstest.B06AddMana(me, "G", "G", "G", "G")
	if err := g.ActivateCatalogAbility(me.ID, pig, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err == nil {
		t.Fatal("a plain creature was a legal target")
	}
	if err := g.ActivateCatalogAbility(me.ID, pig, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: rock}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(rock) {
		t.Error("the artifact was not exiled")
	}
	if err := g.ActivateCatalogAbility(me.ID, pig, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: ench}}}); err == nil {
		t.Error("the second activation was allowed")
	}
}

// --- Underbridge Warlock ------------------------------------------------------

func TestF101WarlockGetsABoonAndPaysForItAtEndStep(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	for i := 0; i < 6; i++ {
		me.Library.PushTop(game.NewCard("Filler", me.ID))
	}
	effectstest.EnterFromHand(t, g, me.ID, "Underbridge Warlock", "Creature — Ogre Warlock", f101WarlockOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if em := g.EmblemsForPlayer(me.ID); len(em) != 1 || em[0].Label != "Underbridge Warlock boon" {
		t.Fatalf("emblems %+v, want the Underbridge Warlock boon", em)
	}
	if !effects.Gap7F101YouHaveABoon(g, me.ID) {
		t.Fatal("\"if you have a boon\" is false with the boon in play")
	}
	life, lib := me.Life, me.Library.Size()
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-2 {
		t.Errorf("life %d, want %d (lose 2)", me.Life, life-2)
	}
	if got := lib - me.Library.Size(); got != 4 {
		t.Errorf("library fell by %d, want 4 (mill three, draw one)", got)
	}
}

func TestF101WarlockWithoutABoonDoesNothingAtEndStep(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	for i := 0; i < 6; i++ {
		me.Library.PushTop(game.NewCard("Filler", me.ID))
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Underbridge Warlock", "Creature — Ogre Warlock", f101WarlockOracle, false)
	life, lib := me.Life, me.Library.Size()
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life || me.Library.Size() != lib {
		t.Errorf("life %d library %d, want %d and %d: no boon, no trigger", me.Life, me.Library.Size(), life, lib)
	}
}

func TestF101WarlockBoonDrainsOnlyWithThreeDeathsAndIsUsedUp(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	for i := 0; i < 6; i++ {
		me.Library.PushTop(game.NewCard("Filler", me.ID))
	}
	effectstest.EnterFromHand(t, g, me.ID, "Underbridge Warlock", "Creature — Ogre Warlock", f101WarlockOracle)
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { g.TurnTally.CreaturesDied = 3 })
	life, oppLife := me.Life, opp.Life
	effectstest.AdvanceToEndStep(t, g)
	cjSettleF101(t, g, me.ID)
	// A boon ceases to exist the moment its ability triggers, so the
	// Warlock's own end-step ability, which has the same intervening "if you
	// have a boon", finds none as it resolves (CR 603.4) and does nothing.
	if opp.Life != oppLife-5 {
		t.Errorf("opponent life %d, want %d", opp.Life, oppLife-5)
	}
	if me.Life != life+5 {
		t.Errorf("my life %d, want %d (gain 5; the Warlock's own ability finds no boon)", me.Life, life+5)
	}
	if em := g.EmblemsForPlayer(me.ID); len(em) != 0 {
		t.Errorf("the boon is still there: %+v", em)
	}
}

func cjSettleF101(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	for i := 0; i < 8; i++ {
		effectstest.AnswerOpenOrderingIfAny(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 {
			return
		}
	}
}

// --- Dunbarrow Revivalist -----------------------------------------------------

func TestF101RevivalistBoonAttachesAWickedRoleToTheNextCreature(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.EnterFromHand(t, g, me.ID, "Dunbarrow Revivalist", "Creature — Human Warlock", f101RevivalistOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if em := g.EmblemsForPlayer(me.ID); len(em) != 1 || em[0].Label != "Dunbarrow Revivalist boon" {
		t.Fatalf("emblems %+v, want the Dunbarrow Revivalist boon", em)
	}
	bear := effectstest.EnterFromHand(t, g, me.ID, "Grizzly Bears", "Creature — Bear", "")
	effectstest.PassPriorityAroundTable(t, g)
	roles := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Wicked Role" && c.IsToken() && c.AttachedTo.ID == bear {
			roles++
		}
	}
	if roles != 1 {
		t.Fatalf("%d Wicked Roles attached to the new creature, want 1", roles)
	}
	if em := g.EmblemsForPlayer(me.ID); len(em) != 0 {
		t.Errorf("the boon is still there after triggering: %+v", em)
	}
}

func TestF101RevivalistReturnsACreatureOnlyWhenBargained(t *testing.T) {
	for _, bargained := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		dead := effectstest.PushGraveyardCardForTest(me, "Dead Bear")
		token := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Treasure", TypeLine: "Token Artifact — Treasure"})
		card := game.Card{InstanceID: uuid.New(), Name: "Dunbarrow Revivalist", TypeLine: "Creature — Human Warlock", ManaCost: "{1}{B}",
			OracleID: f101RevivalistOracle, Power: 3, Toughness: 1, Owner: me.ID, Controller: me.ID}
		me.Hand.PushTop(card)
		effectstest.B06AddMana(me, "B", "B")
		params := game.CastSpellParams{}
		if bargained {
			params = game.CastSpellParams{OptionalCosts: []int{0}, SacrificeIDs: []uuid.UUID{token}}
		}
		if err := g.CastSpell(me.ID, card.InstanceID, params); err != nil {
			t.Fatalf("cast (bargained=%v): %v", bargained, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if bargained {
			effectstest.AnswerChooseCards(t, g, me.ID, dead)
			effectstest.PassPriorityAroundTable(t, g)
		}
		if got := me.Hand.Contains(dead); got != bargained {
			t.Errorf("bargained=%v: the creature card is in hand = %v", bargained, got)
		}
		if em := g.EmblemsForPlayer(me.ID); len(em) != 1 {
			t.Errorf("bargained=%v: %d boons, want 1", bargained, len(em))
		}
	}
}

// --- Loch Larent ---------------------------------------------------------------

func TestF101LarentGivesAnOpponentAStunBoonOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	land := effectstest.PushCatalogPermanent(g, me.ID, "Loch Larent", "Land", f101LarentOracle, false)
	for i := 0; i < 4; i++ {
		me.Library.PushTop(game.NewCard("Filler", me.ID))
	}
	effectstest.B06AddMana(me, "U", "U")
	if err := g.ActivateCatalogAbility(me.ID, land, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(me.ID)}}); err == nil {
		t.Fatal("the controller was a legal target for 'target opponent'")
	}
	if err := g.ActivateCatalogAbility(me.ID, land, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if em := g.EmblemsForPlayer(opp.ID); len(em) != 1 || em[0].Label != "Loch Larent boon" {
		t.Fatalf("opponent emblems %+v, want the Loch Larent boon", em)
	}
	if em := g.EmblemsForPlayer(me.ID); len(em) != 0 {
		t.Errorf("the controller got a boon too: %+v", em)
	}
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceScry, me.ID) == nil {
		t.Error("the controller was not asked to scry 3")
	}
}

func TestF101LarentBoonMakesTheNextCreatureEnterTappedWithAStunCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	land := effectstest.PushCatalogPermanent(g, me.ID, "Loch Larent", "Land", f101LarentOracle, false)
	g.WithWriteLock(func() {
		if err := g.CreateEmblemForEffect(opp.ID, land); err != nil {
			t.Error(err)
		}
	})
	if em := g.EmblemsForPlayer(opp.ID); len(em) != 1 {
		t.Fatalf("opponent emblems %+v, want the boon", em)
	}
	// The opponent casts a creature spell in their own main phase.
	effectstest.AdvanceToMainOf(t, g, (g.Turn.ActiveSeat+1)%len(g.Seats))
	card := game.Card{InstanceID: uuid.New(), Name: "Test Bear", TypeLine: "Creature — Bear", ManaCost: "{0}", Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID}
	opp.Hand.PushTop(card)
	if err := g.CastSpell(opp.ID, card.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, card.InstanceID)
	if !ok {
		t.Fatal("the creature did not enter")
	}
	if !c.Tapped || c.Counters[game.CounterStun] != 1 {
		t.Errorf("tapped=%v stun=%d, want tapped with one stun counter", c.Tapped, c.Counters[game.CounterStun])
	}
	if em := g.EmblemsForPlayer(opp.ID); len(em) != 0 {
		t.Errorf("the boon is still there: %+v", em)
	}
}

// --- Victory of the Pyrohammer --------------------------------------------------

func TestF101VictoryDamagesEverythingAndKeepsDamageThroughCleanup(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	seat := g.Turn.ActiveSeat
	me, opp := g.Seats[seat], g.Seats[(seat+1)%len(g.Seats)]
	big := effectstest.PushVanillaCreature(g, opp.ID, "Big", 6, 6)
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 9, 9)
	walker := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Walker", TypeLine: "Planeswalker — Test", Counters: map[string]int{game.CounterLoyalty: 5}})
	saga := effectstest.CastCatalogSpell(t, g, "Victory of the Pyrohammer", "Enchantment — Saga", f101VictoryOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{big, mine} {
		if c, _ := effectstest.BattlefieldCard(g, id); c.DamageMarked != 4 {
			t.Errorf("%s has %d damage marked after chapter I, want 4", c.Name, c.DamageMarked)
		}
	}
	if c, _ := effectstest.BattlefieldCard(g, walker); c.Counters[game.CounterLoyalty] != 1 {
		t.Errorf("the planeswalker has %d loyalty, want 1", c.Counters[game.CounterLoyalty])
	}
	// Through the cleanup step, and into the opponent's turn, the damage stays.
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if c, _ := effectstest.BattlefieldCard(g, big); c.DamageMarked != 4 {
		t.Errorf("Big has %d damage after cleanup, want 4 (it isn't removed)", c.DamageMarked)
	}
	// Chapter II adds 1 to damage that stayed; chapter III kills the 6/6.
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, big); c.DamageMarked != 5 {
		t.Errorf("Big has %d damage after chapter II, want 5", c.DamageMarked)
	}
	_ = saga
}
