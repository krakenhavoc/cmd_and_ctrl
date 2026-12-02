package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap7 batch f042 (#6479). Every test plays the real catalog entry through the engine.

const (
	f042SarahsWings = "b87f22f5-bb31-4cb1-8cfd-95ad32fda892"
	f042Scaled      = "570ab1ea-6fb4-49d9-a33d-f20cafbfc086"
	f042Siege       = "8342aa2f-4506-4851-8c19-e59733bb93a1"
	f042Mizzet      = "6168fab8-ca10-4720-80b3-f910a87a1155"
	f042Slivdrazi   = "59ed4021-bc4b-42ba-944d-78fb7bd94fa1"
	f042Smelt       = "5db492f2-21c0-4eee-843a-509fa0d3a327"
	f042Start       = "48ba332b-36ce-4f1d-893c-a9ef77ffd482"
)

func TestF042CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f042SarahsWings: "Sarah's Wings", f042Scaled: "Scaled Destruction", f042Siege: "Siege Elemental",
		f042Mizzet: "Sliv-Mizzet, Hivemind", f042Slivdrazi: "Slivdrazi Monstrosity",
		f042Smelt: "Smelt", f042Smelt + "#1": "Herd", f042Smelt + "#2": "Saw",
		f042Start: "Start", f042Start + "#1": "Fire",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// f042Split puts a split card of several faces in the active seat's hand and casts one half.
func f042Split(t *testing.T, g *game.Game, oracle string, faces []game.Face, params game.CastSpellParams) uuid.UUID {
	t.Helper()
	id, err := f042SplitErr(t, g, oracle, faces, params)
	if err != nil {
		t.Fatalf("cast %s: %v", faces[params.Face].Name, err)
	}
	return id
}

func f042SplitErr(t *testing.T, g *game.Game, oracle string, faces []game.Face, params game.CastSpellParams) (uuid.UUID, error) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	card := game.Card{InstanceID: uuid.New(), OracleID: oracle, Layout: game.LayoutSplit, Owner: me.ID, Controller: me.ID, Faces: faces}
	card.SetFace(0)
	me.Hand.PushTop(card)
	effectstest.AdvanceToMain(t, g)
	return card.InstanceID, g.CastSpell(me.ID, card.InstanceID, params)
}

func TestF042SarahsWingsGivesACreatureFlyingUntilEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	bear := effectstest.B12Creature(g, g.Seats[0].ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Sarah's Wings", "Tribal Instant — Angel", f042SarahsWings, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, bear, "flying") {
		t.Fatal("the Bear did not gain flying")
	}
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	effectstest.PassPriorityAroundTable(t, g)
	for i := 0; i < 3 && effectstest.HasEffectiveKeyword(t, g, bear, "flying"); i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	if effectstest.HasEffectiveKeyword(t, g, bear, "flying") {
		t.Error("the Bear kept flying past the turn")
	}
}

func TestF042SarahsWingsPlayerWithFlyingIsOnlyHurtByFlyingCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	walker := effectstest.B12Creature(g, opp.ID, "Walker", "Creature — Bear", 3, 3)
	flier := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Flier", TypeLine: "Creature — Bird",
		Keywords: []string{"flying"}, Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	effectstest.CastCatalogSpell(t, g, "Sarah's Wings", "Tribal Instant — Angel", f042SarahsWings, []game.TargetRef{effectstest.PlayerRef(me.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(walker, me.ID, 3); err != nil {
			t.Errorf("damage from the Bear: %v", err)
		}
	})
	if me.Life != life {
		t.Errorf("a creature without flying dealt damage to a player with flying: %d -> %d", life, me.Life)
	}
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(flier, me.ID, 2); err != nil {
			t.Errorf("damage from the flier: %v", err)
		}
	})
	if me.Life != life-2 {
		t.Errorf("a flying creature's damage: life %d -> %d, want -2", life, me.Life)
	}
	// A player who did not gain flying is hurt by the walker as ever.
	oppLife := opp.Life
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(walker, g.Seats[2].ID, 1) })
	if g.Seats[2].Life != oppLife-1 {
		t.Errorf("a player without flying took %d from a Bear", oppLife-g.Seats[2].Life)
	}
}

func TestF042ScaledDestructionDestroysOnlyTheChosenSizes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	small := effectstest.B12Creature(g, opp.ID, "Small", "Creature — Bear", 2, 2)        // 4
	mediumLow := effectstest.B12Creature(g, opp.ID, "Medium", "Creature — Bear", 3, 2)   // 5
	mediumHigh := effectstest.B12Creature(g, opp.ID, "Medium2", "Creature — Bear", 4, 4) // 8
	large := effectstest.B12Creature(g, opp.ID, "Large", "Creature — Bear", 5, 4)        // 9
	effectstest.CastCatalogSpellWithModes(t, g, "Scaled Destruction", "Sorcery", f042Scaled, []int{0, 2})
	effectstest.PassPriorityAroundTable(t, g)
	for name, c := range map[string]struct {
		id   uuid.UUID
		gone bool
	}{"small": {small, true}, "medium (5)": {mediumLow, false}, "medium (8)": {mediumHigh, false}, "large": {large, true}} {
		if has := effectstest.BattlefieldHas(g, c.id); has == c.gone {
			t.Errorf("%s creature on the battlefield = %v, want %v", name, has, !c.gone)
		}
	}
}

func TestF042ScaledDestructionMediumAloneSparesTheRest(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	small := effectstest.B12Creature(g, opp.ID, "Small", "Creature — Bear", 1, 1)
	medium := effectstest.B12Creature(g, opp.ID, "Medium", "Creature — Bear", 4, 4)
	large := effectstest.B12Creature(g, opp.ID, "Large", "Creature — Bear", 6, 6)
	effectstest.CastCatalogSpellWithModes(t, g, "Scaled Destruction", "Sorcery", f042Scaled, []int{1})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldHas(g, medium) || !effectstest.BattlefieldHas(g, small) || !effectstest.BattlefieldHas(g, large) {
		t.Errorf("small %v medium %v large %v after destroying all medium creatures",
			effectstest.BattlefieldHas(g, small), effectstest.BattlefieldHas(g, medium), effectstest.BattlefieldHas(g, large))
	}
}

func TestF042SiegeElementalLetsOnlyTappedCreaturesBlock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	effectstest.B12Push(g, me.ID, "Siege Elemental", "Creature — Elemental", f042Siege, 6, 6)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	untapped := effectstest.B12Creature(g, opp.ID, "Untapped", "Creature — Bear", 2, 2)
	tapped := effectstest.B12Creature(g, opp.ID, "Tapped", "Creature — Bear", 2, 2)
	effectstest.B02bSetTapped(g, tapped, true)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if effectstest.BlockRefusal(t, g, untapped, attacker) == "" {
		t.Error("an untapped creature could block")
	}
	if got := effectstest.BlockRefusal(t, g, tapped, attacker); got != "" {
		t.Errorf("a tapped creature was refused a block: %q", got)
	}
}

// f042Offered reports whether `blocker` appears in any block the seat is offered.
func f042Offered(g *game.Game, seat, blocker uuid.UUID) bool {
	found := false
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		for _, o := range g.BlockOptionsLocked(seat, 8) {
			for _, d := range o.Blocks {
				if d.Blocker == blocker {
					found = true
				}
			}
		}
	})
	return found
}

func TestF042SiegeElementalOffersOnlyTappedCreaturesAsBlockers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	effectstest.B12Push(g, me.ID, "Siege Elemental", "Creature — Elemental", f042Siege, 6, 6)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	untapped := effectstest.B12Creature(g, opp.ID, "Untapped", "Creature — Bear", 2, 2)
	tapped := effectstest.B12Creature(g, opp.ID, "Tapped", "Creature — Bear", 2, 2)
	effectstest.B02bSetTapped(g, tapped, true)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if f042Offered(g, opp.ID, untapped) {
		t.Error("an untapped creature was offered as a blocker")
	}
	if !f042Offered(g, opp.ID, tapped) {
		t.Error("a tapped creature was not offered as a blocker")
	}
	if err := g.DeclareBlocker(tapped, attacker); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	if c := effectstest.FindBattlefieldCardForTest(g, tapped); c == nil || !c.Tapped || len(c.BlockedAttackers()) != 1 {
		t.Errorf("the tapped creature should block and stay tapped: %+v", c)
	}
}

func TestF042SiegeElementalLeavingRestoresTheOrdinaryRule(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	siege := effectstest.B12Push(g, me.ID, "Siege Elemental", "Creature — Elemental", f042Siege, 6, 6)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	untapped := effectstest.B12Creature(g, opp.ID, "Untapped", "Creature — Bear", 2, 2)
	effectstest.KillCreature(t, g, me.ID, siege)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if got := effectstest.BlockRefusal(t, g, untapped, attacker); got != "" {
		t.Errorf("an untapped creature was refused a block without a Siege Elemental: %q", got)
	}
}

func TestF042SlivMizzetGivesSliversFlyingAndADrawOutlet(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Sliv-Mizzet, Hivemind", "Legendary Creature — Dragon Sliver", f042Mizzet, 4, 4)
	mine := effectstest.B12Creature(g, me.ID, "Plain Sliver", "Creature — Sliver", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Sliver", "Creature — Sliver", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, mine, "flying") {
		t.Error("my Sliver lacks flying")
	}
	if effectstest.HasEffectiveKeyword(t, g, theirs, "flying") || effectstest.HasEffectiveKeyword(t, g, bear, "flying") {
		t.Error("a Sliver I don't control, or a non-Sliver, has flying")
	}
	effectstest.SeedLibrary(me, "A", "B", "C")
	hand := me.Hand.Size()
	life := opp.Life
	effectstest.B16Activate(t, g, me.ID, mine, 0, game.ActivateAbilityParams{})
	// Two Slivers of mine have the ping (Sliv-Mizzet and the plain one); each asks for a target.
	for i := 0; i < 2; i++ {
		effectstest.AnswerTriggerTargets2(t, g, me.ID, opp.ID)
	}
	effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
	for i := 0; i < 3; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if got := me.Hand.Size() - hand; got != 1 {
		t.Errorf("drew %d cards, want 1", got)
	}
	if got := life - opp.Life; got != 2 {
		t.Errorf("the opponent lost %d life, want 2 (one ping from each of my two Slivers)", got)
	}
}

func TestF042SlivdraziMakesEldraziSliversColorlessWithAnnihilator(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Slivdrazi Monstrosity",
		TypeLine: "Legendary Creature — Sliver Eldrazi", OracleID: f042Slivdrazi, Power: 8, Toughness: 8,
		Colors: []string{"W", "U", "B", "R", "G"}, Owner: me.ID, Controller: me.ID})
	drone := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Drone",
		TypeLine: "Creature — Eldrazi Drone", Colors: []string{"G"}, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	sliver := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Green Sliver",
		TypeLine: "Creature — Sliver", Colors: []string{"G"}, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Sliver",
		TypeLine: "Creature — Sliver", Colors: []string{"G"}, Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	effectstest.AdvanceToMain(t, g)
	for name, id := range map[string]uuid.UUID{"the Eldrazi Drone": drone, "my Sliver": sliver} {
		c := effectstest.FindBattlefieldCardByID(g, id)
		if c == nil {
			t.Fatalf("%s is gone", name)
		}
		var subtypes, colors []string
		g.ReadSnapshot(func() { ch := c.Effective(); subtypes, colors = ch.Subtypes, ch.Colors })
		hasSliver := false
		for _, s := range subtypes {
			hasSliver = hasSliver || s == "Sliver"
		}
		if !hasSliver || len(colors) != 0 {
			t.Errorf("%s: subtypes %v colors %v, want a colorless Sliver", name, subtypes, colors)
		}
		if !effectstest.HasEffectiveKeyword(t, g, id, "annihilator 1") {
			t.Errorf("%s lacks annihilator 1", name)
		}
	}
	if c := effectstest.FindBattlefieldCardByID(g, theirs); c != nil {
		var colors []string
		g.ReadSnapshot(func() { colors = c.Effective().Colors })
		if len(colors) == 0 || effectstest.HasEffectiveKeyword(t, g, theirs, "annihilator 1") {
			t.Errorf("an opponent's Sliver was changed: colors %v", colors)
		}
	}
}

func TestF042SlivdraziMakesASacrificableEldraziSliverToken(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	mons := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Slivdrazi Monstrosity",
		TypeLine: "Legendary Creature — Sliver Eldrazi", OracleID: f042Slivdrazi, Power: 8, Toughness: 8, Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CCC")
	effectstest.B16Activate(t, g, me.ID, mons, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	token := effectstest.FindBattlefieldByName(g, "Eldrazi Sliver")
	if token == uuid.Nil {
		t.Fatal("no Eldrazi Sliver token")
	}
	if p, to := effectstest.EffectivePTOf(t, g, token); p != 1 || to != 1 {
		t.Errorf("the token is %d/%d, want 1/1", p, to)
	}
	if !effectstest.HasEffectiveKeyword(t, g, token, "annihilator 1") {
		t.Error("the token is a Sliver and lacks annihilator 1")
	}
	pool := me.ManaPool.Total()
	if err := g.ActivateManaAbility(me.ID, token, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("sacrifice the token for mana: %v", err)
	}
	if me.ManaPool.Total() != pool+1 {
		t.Errorf("pool %d -> %d, want +1", pool, me.ManaPool.Total())
	}
	if effectstest.BattlefieldHas(g, token) {
		t.Error("the token was not sacrificed")
	}
}

var f042SmeltFaces = []game.Face{
	{Name: "Smelt", TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"}},
	{Name: "Herd", TypeLine: "Sorcery", ManaCost: "{5}{G}", Colors: []string{"G"}},
	{Name: "Saw", TypeLine: "Sorcery", ManaCost: "{1}{B}", Colors: []string{"B"}},
}

func TestF042SmeltDestroysAnArtifactAndOnlyAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	gizmo := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Gizmo", TypeLine: "Artifact", Owner: opp.ID, Controller: opp.ID})
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, g.Seats[0], "R")
	if _, err := f042SplitErr(t, g, f042Smelt, f042SmeltFaces, game.CastSpellParams{Strict: true, Face: 0, Targets: effectstest.CardTarget(bear)}); err == nil {
		t.Fatal("Smelt targeted a nonartifact creature")
	}
	f042Split(t, g, f042Smelt, f042SmeltFaces, game.CastSpellParams{Strict: true, Face: 0, Targets: effectstest.CardTarget(gizmo)})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldHas(g, gizmo) {
		t.Error("the artifact survived Smelt")
	}
}

func TestF042HerdMakesThreeElk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CCCCCG")
	f042Split(t, g, f042Smelt, f042SmeltFaces, game.CastSpellParams{Strict: true, Face: 1})
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Elk"); n != 3 {
		t.Errorf("%d Elk tokens, want 3", n)
	}
}

func TestF042SawGivesTheCreaturesControllerTwoHalves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CB")
	f042Split(t, g, f042Smelt, f042SmeltFaces, game.CastSpellParams{Strict: true, Face: 2, Targets: effectstest.CardTarget(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldHas(g, bear) {
		t.Error("the Bear survived Saw")
	}
	if n, _ := effectstest.CountTokensNamed(g, opp.ID, "Half"); n != 2 {
		t.Errorf("the creature's controller got %d Half tokens, want 2", n)
	}
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Half"); n != 0 {
		t.Errorf("the caster got %d Half tokens", n)
	}
}

var f042StartFaces = []game.Face{
	{Name: "Start", TypeLine: "Instant", ManaCost: "{2}{W}", Colors: []string{"W"}},
	{Name: "Fire", TypeLine: "Instant", ManaCost: "{1}{R}", Colors: []string{"R"}},
}

func TestF042StartMakesTwoVigilantWarriors(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CCW")
	f042Split(t, g, f042Start, f042StartFaces, game.CastSpellParams{Strict: true, Face: 0})
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Warrior"); n != 2 {
		t.Fatalf("%d Warrior tokens, want 2", n)
	}
	w := effectstest.FindBattlefieldByName(g, "Warrior")
	if !effectstest.HasEffectiveKeyword(t, g, w, "vigilance") {
		t.Error("a Warrior token lacks vigilance")
	}
}

func TestF042FireDividesTwoDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Creature(g, opp.ID, "A", "Creature — Wall", 0, 30)
	life := opp.Life
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CR")
	f042Split(t, g, f042Start, f042StartFaces, game.CastSpellParams{
		Strict: true, Face: 1, Targets: []game.TargetRef{effectstest.CardRefs(a)[0], effectstest.PlayerRef(opp.ID)},
		Distribution: map[uuid.UUID]int{a: 1, opp.ID: 1},
	})
	effectstest.PassPriorityAroundTable(t, g)
	if da := effectstest.E2Card(t, g, a).DamageMarked; da != 1 {
		t.Errorf("the creature took %d, want 1", da)
	}
	if opp.Life != life-1 {
		t.Errorf("the player lost %d life, want 1", life-opp.Life)
	}
}
