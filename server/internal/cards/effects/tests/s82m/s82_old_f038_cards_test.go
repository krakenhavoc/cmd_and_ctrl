package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f038_cards_test.go — gap7 batch f038 (S82, #6479), Mystery Booster 2
// playtest cards. Each test plays the real catalog entry.

func f038Full(t *testing.T, oracle, name string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Fatalf("%s is not registered", name)
	}
	if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
	}
}

func f038Active(g *game.Game) *game.Player { return g.Seats[g.Turn.ActiveSeat] }

func f038Opp(g *game.Game) *game.Player { return g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)] }

const (
	f038PrairieOracle    = "60b45aa2-42cb-4eda-bdd6-20128fb0c530"
	f038CharmOracle      = "b5c2b47a-3686-4d51-b9fc-c4a3be55f449"
	f038TitanOracle      = "31f59a3e-a040-451c-999e-1f60cb957c57"
	f038MammothOracle    = "cc8e3f5e-53b6-4376-a44f-d8a650db2c22"
	f038WatercourseOracl = "c11d2241-078f-4f1a-a7c5-d974316f1901"
	f038EnchantOracle    = "c1ad6624-ec54-48ce-b874-528a62e593a9"
	f038EnrollOracle     = "83534e50-0147-4ecc-a703-25ef1dfe4be6"
	f038FrenemyOracle    = "ab438a12-ec35-460d-ab70-b3dd854c4287"
	f038HelixOracle      = "800c258a-cfc4-4a54-a667-065ea8dea69e"
)

func TestF038EnchantedPrairieEntersTappedAndMakesWhiteOrBlue(t *testing.T) {
	f038Full(t, f038PrairieOracle, "Enchanted Prairie")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f038Active(g)
	id := effectstest.TrekB31Enter(t, g, me, game.Card{Name: "Enchanted Prairie", TypeLine: "Enchantment Land", OracleID: f038PrairieOracle})
	if !effectstest.IsTapped(g, id) {
		t.Fatal("the Prairie entered untapped")
	}
	c := effectstest.BattlefieldCardCopy(t, g, id)
	if !c.IsLand() || !c.IsEnchantment() {
		t.Errorf("type line %q, want an enchantment land", c.TypeLine)
	}
	effectstest.UntapForTest(g, id)
	effectstest.TapForMana(t, g, me.ID, id)
	pick := effectstest.LatestChoiceOfKind(g, game.PendingChoiceMana)
	if pick == nil || len(pick.ColorOptions) != 2 {
		t.Fatalf("no choice of two colors: %+v", pick)
	}
	if color := effectstest.ResolveManaPickAnyColor(t, g, me.ID); color != "W" && color != "U" {
		t.Errorf("picked %q, want W or U", color)
	}
}

func f038CastCharm(t *testing.T, g *game.Game, mode int, targets []game.TargetRef) {
	t.Helper()
	me := f038Active(g)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Evil Boros Charm", TypeLine: "Instant", OracleID: f038CharmOracle, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Modes: []int{mode}, Targets: targets}); err != nil {
		t.Fatalf("CastSpell mode %d: %v", mode, err)
	}
}

func TestF038EvilBorosCharmDamagesAndGainsLife(t *testing.T) {
	f038Full(t, f038CharmOracle, "Evil Boros Charm")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f038Active(g), f038Opp(g)
	life, theirs := me.Life, opp.Life
	f038CastCharm(t, g, 0, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID, Mode: 0}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != theirs-2 || me.Life != life+2 {
		t.Errorf("life: opponent %d -> %d, me %d -> %d; want -2 and +2", theirs, opp.Life, life, me.Life)
	}
}

func TestF038EvilBorosCharmMakesALifelinkHasteSpirit(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f038Active(g)
	f038CastCharm(t, g, 2, nil)
	effectstest.PassPriorityAroundTable(t, g)
	sp := effectstest.S46Tokens(g, me.ID, "Spirit")
	if len(sp) != 1 {
		t.Fatalf("%d Spirits, want 1", len(sp))
	}
	for _, kw := range []string{"lifelink", "haste"} {
		if !effectstest.HasKeywordOf(g, sp[0].InstanceID, kw) {
			t.Errorf("the Spirit lacks %s", kw)
		}
	}
	if p, tough := effectstest.PtOf(t, g, sp[0].InstanceID); p != 1 || tough != 1 {
		t.Errorf("the Spirit is %d/%d", p, tough)
	}
}

func TestF038EvilBorosCharmPumpsOnlyUnblockedAttackers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f038Active(g), f038Opp(g)
	blocked := effectstest.B12Creature(g, me.ID, "Blocked Ogre", "Creature — Ogre", 3, 3)
	free := effectstest.B12Creature(g, me.ID, "Free Ogre", "Creature — Ogre", 3, 3)
	idle := effectstest.B12Creature(g, me.ID, "Idle Ogre", "Creature — Ogre", 3, 3)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 9)
	effectstest.DeclareAttack(t, g, opp.ID, blocked, free)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(wall, blocked); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.LockInCombatDeclaration(t, g)
	f038CastCharm(t, g, 1, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for name, want := range map[string]struct {
		id uuid.UUID
		p  int
	}{"blocked": {blocked, 3}, "unblocked": {free, 4}, "not attacking": {idle, 3}} {
		if p, _ := effectstest.PtOf(t, g, want.id); p != want.p {
			t.Errorf("%s attacker has power %d, want %d", name, p, want.p)
		}
	}
}

func TestF038CyclopeanTitanDeathMakesTwoLandsSwampsAndExilesIt(t *testing.T) {
	f038Full(t, f038TitanOracle, "Cyclopean Titan")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f038Active(g), f038Opp(g)
	titan := effectstest.TrekB31Enter(t, g, me, game.Card{Name: "Cyclopean Titan", TypeLine: "Creature — Zombie Giant",
		OracleID: f038TitanOracle, ManaCost: "{4}{B}{B}{B}{B}", Power: 8, Toughness: 4})
	forest := effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	island := effectstest.PushCatalogPermanent(g, opp.ID, "Island", "Basic Land — Island", "", false)
	third := effectstest.PushCatalogPermanent(g, opp.ID, "Mountain", "Basic Land — Mountain", "", false)
	effectstest.KillCreature(t, g, me.ID, titan)
	g.RunStateChecksForTest()
	effectstest.PickTargetRefs(t, g, me.ID, nil,
		game.TargetRef{Kind: game.TargetCard, ID: forest}, game.TargetRef{Kind: game.TargetCard, ID: island})
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"Forest": forest, "Island": island} {
		c := effectstest.BattlefieldCardCopy(t, g, id)
		if !c.HasSubtype("Swamp") || c.HasSubtype("Forest") || c.HasSubtype("Island") {
			t.Errorf("the %s is %q, want a Swamp", name, c.TypeLine)
		}
	}
	if c := effectstest.BattlefieldCardCopy(t, g, third); c.HasSubtype("Swamp") {
		t.Error("an untargeted land became a Swamp")
	}
	if me.Graveyard.Contains(titan) {
		t.Error("the Titan is still in the graveyard")
	}
}

func TestF038CyclopeanTitanTapsACreatureThenReturnsToHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f038Active(g), f038Opp(g)
	titan := effectstest.PushCatalogPermanent(g, me.ID, "Cyclopean Titan", "Creature — Zombie Giant", f038TitanOracle, false)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, titan, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear), Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsTapped(g, bear) {
		t.Error("the Bear is not tapped")
	}
	if effects.OnBattlefield(g, titan) || !me.Hand.Contains(titan) {
		t.Error("the Titan did not return to its owner's hand")
	}
}

func TestF038DomesticatedMammothEntersWithAPacifismTokenAttached(t *testing.T) {
	f038Full(t, f038MammothOracle, "Domesticated Mammoth")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f038Active(g)
	mammoth := effectstest.TrekB31Enter(t, g, me, game.Card{Name: "Domesticated Mammoth", TypeLine: "Snow Creature — Mammoth",
		OracleID: f038MammothOracle, ManaCost: "{1}{G}", Power: 5, Toughness: 4})
	// No stack, no window: the token was part of the entry.
	if g.Stack.Size() != 0 {
		t.Fatalf("%d items on the stack after the Mammoth entered", g.Stack.Size())
	}
	pac := effectstest.S46Tokens(g, me.ID, "Pacifism")
	if len(pac) != 1 {
		t.Fatalf("%d Pacifism tokens, want 1", len(pac))
	}
	if !pac[0].IsAura() || !pac[0].IsAttachedTo(mammoth) {
		t.Errorf("the token (%q) is not an Aura attached to the Mammoth", pac[0].TypeLine)
	}
	if err := g.DeclareAttacker(mammoth, f038Opp(g).ID); err == nil {
		t.Error("the pacified Mammoth attacked")
	}
}

func TestF038DomesticatedWatercourseEntersTappedAndBecomesAnEquipment(t *testing.T) {
	f038Full(t, f038WatercourseOracl, "Domesticated Watercourse")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f038Active(g)
	land := effectstest.TrekB31Enter(t, g, me, game.Card{Name: "Domesticated Watercourse", TypeLine: "Land", OracleID: f038WatercourseOracl})
	if !effectstest.IsTapped(g, land) {
		t.Fatal("it entered untapped")
	}
	effectstest.UntapForTest(g, land)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FloatMana(t, g, me, "{U}{B}")
	if err := g.ActivateCatalogAbility(me.ID, land, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate the animation: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.BattlefieldCardCopy(t, g, land)
	if c.IsLand() || !c.IsArtifact() || !c.HasSubtype("Equipment") {
		t.Fatalf("it is %q, want an Equipment artifact and no longer a land", c.TypeLine)
	}
	// Equip {2} (the granted ability) attaches it to a creature.
	effectstest.FloatMana(t, g, me, "{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, land, 1, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear), Strict: true}); err != nil {
		t.Fatalf("equip: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.BattlefieldCardCopy(t, g, land).IsAttachedTo(bear) {
		t.Fatal("the Watercourse is not attached to the Bear")
	}
	// The draw trigger: the equipped creature connects with a player.
	handBefore := me.Hand.Size()
	effectstest.AttackWith(t, g, f038Opp(g).ID, bear)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != handBefore+1 {
		t.Errorf("hand %d -> %d, want one card drawn", handBefore, me.Hand.Size())
	}
	// Until end of turn only: next turn it is a land again.
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToUpkeepOf(t, g, (seat+1)%len(g.Seats))
	if c := effectstest.BattlefieldCardCopy(t, g, land); !c.IsLand() || c.HasSubtype("Equipment") {
		t.Errorf("after the turn it is %q, want a land", c.TypeLine)
	}
}

func TestF038EnchantmentizeMakesACreatureAnEnchantment(t *testing.T) {
	f038Full(t, f038EnchantOracle, "Enchantmentize")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f038Active(g), f038Opp(g)
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Walking Wall", TypeLine: "Artifact Creature — Wall",
		Power: 0, Toughness: 4, Keywords: []string{"defender"}, Owner: opp.ID, Controller: opp.ID})
	effectstest.Enchant(t, g, "Enchantmentize", f038EnchantOracle, bear)
	c := effectstest.BattlefieldCardCopy(t, g, bear)
	if c.IsCreature() || c.IsArtifact() || !c.IsEnchantment() {
		t.Errorf("the permanent is %q, want only an enchantment", c.TypeLine)
	}
	if c.HasSubtype("Wall") {
		t.Error("it kept its creature type")
	}
	if !effectstest.HasKeywordOf(g, bear, "defender") {
		t.Error("it lost its abilities (it still has them)")
	}
	_ = me
}

func TestF038EnchantmentizeKeepsAnAurasSubtypeOnAnEnchantmentHost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f038Active(g)
	saga := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Test Saga", TypeLine: "Enchantment Creature — Saga Bear",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	effectstest.Enchant(t, g, "Enchantmentize", f038EnchantOracle, saga)
	c := effectstest.BattlefieldCardCopy(t, g, saga)
	if c.IsCreature() || !c.IsEnchantment() || !c.HasSubtype("Saga") || c.HasSubtype("Bear") {
		t.Errorf("the permanent is %q, want an Enchantment — Saga", c.TypeLine)
	}
}

func f038CastAt(t *testing.T, g *game.Game, p *game.Player, name, typeLine, cost, oracle, pool string, target game.TargetRef) error {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, p, pool)
	id := effectstest.HandCardOf(g, p, name, typeLine, cost, oracle)
	return g.CastSpell(p.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{target}})
}

func TestF038EnrollInTheCoalitionMakesYouTheFlagbearerOpponentsMustTarget(t *testing.T) {
	f038Full(t, f038EnrollOracle, "Enroll in the Coalition")
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Enroll in the Coalition", "Enchantment", f038EnrollOracle, false)
	other := g.Seats[2]
	if err := f038CastAt(t, g, opp, "Slaying Fire", "Instant", "{2}{R}", effectstest.SlayingFireOracle, "CCR",
		game.TargetRef{Kind: game.TargetPlayer, ID: other.ID}); err == nil {
		t.Fatal("an opponent's spell targeted another player while a Flagbearer player was available")
	}
	if err := f038CastAt(t, g, opp, "Slaying Fire", "Instant", "{2}{R}", effectstest.SlayingFireOracle, "CCR",
		game.TargetRef{Kind: game.TargetPlayer, ID: me.ID}); err != nil {
		t.Fatalf("targeting the Flagbearer player: %v", err)
	}
}

func TestF038EnrollInTheCoalitionDoesNotBindItsOwnController(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Enroll in the Coalition", "Enchantment", f038EnrollOracle, false)
	if err := f038CastAt(t, g, me, "Slaying Fire", "Instant", "{2}{R}", effectstest.SlayingFireOracle, "CCR",
		game.TargetRef{Kind: game.TargetPlayer, ID: g.Seats[2].ID}); err != nil {
		t.Fatalf("the controller's own spell was bound: %v", err)
	}
}

func TestF038EnrollInTheCoalitionWithoutItThereIsNoBar(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	if err := f038CastAt(t, g, opp, "Slaying Fire", "Instant", "{2}{R}", effectstest.SlayingFireOracle, "CCR",
		game.TargetRef{Kind: game.TargetPlayer, ID: g.Seats[2].ID}); err != nil {
		t.Fatalf("no Enroll on the table, yet: %v", err)
	}
}

func TestF038FrenemyOfTheGuildpactStopsEnemyColoredSpellsOnly(t *testing.T) {
	f038Full(t, f038FrenemyOracle, "Frenemy of the Guildpact")
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	frenemy := effectstest.PushCatalogPermanent(g, me.ID, "Frenemy of the Guildpact", "Creature — Spirit", f038FrenemyOracle, false)
	target := game.TargetRef{Kind: game.TargetCard, ID: frenemy}
	// Lightning Helix is red-white: an enemy pair.
	if err := f038CastAt(t, g, opp, "Lightning Helix", "Instant", "{R}{W}", f038HelixOracle, "RW", target); err == nil {
		t.Fatal("a red-white spell targeted the Frenemy")
	}
	// Slaying Fire is mono-red.
	if err := f038CastAt(t, g, opp, "Slaying Fire", "Instant", "{2}{R}", effectstest.SlayingFireOracle, "CCR", target); err != nil {
		t.Fatalf("a mono-red spell could not target the Frenemy: %v", err)
	}
}
