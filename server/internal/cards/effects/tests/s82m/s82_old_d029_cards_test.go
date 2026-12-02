package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d029_cards_test.go — S82 gap batch d029 (#5608): Scourge. Every test
// plays the real catalog entry through the engine.

const (
	d029Nefashu     = "9391f8ee-3435-400c-8a50-79a75de18a90"
	d029Parallel    = "2daee7cb-6736-4aa6-9921-0371c1abe69f"
	d029Etchings    = "dddda9a2-dc59-446d-bfc4-3240d12a3654"
	d029Proteus     = "c3acf94e-3adc-4397-a736-3f6072a5967d"
	d029GuildMaster = "1dfaa773-7cd5-4489-9790-661cef4ed6f3"
	d029Recuperate  = "07d7f9d2-5414-4aaf-b6f2-1fedf16c3af7"
	d029Egotist     = "455cbf35-f340-4f1f-a331-5b082c9034ec"
	d029SilverKnt   = "aa7cd6e6-35a6-4c18-9d66-dc2a95206401"
)

func TestS82OldD029EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d029Nefashu: "Nefashu", d029Parallel: "Parallel Thoughts", d029Etchings: "Primitive Etchings",
		d029Proteus: "Proteus Machine", d029GuildMaster: "Raven Guild Master", d029Recuperate: "Recuperate",
		d029Egotist: "Scornful Egotist", d029SilverKnt: "Silver Knight",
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

func TestS82OldD029MorphCostsAreThePrintedOnes(t *testing.T) {
	for _, tc := range []struct{ name, oracle, cost string }{
		{"Proteus Machine", d029Proteus, "{0}"},
		{"Raven Guild Master", d029GuildMaster, "{2}{U}{U}"},
		{"Scornful Egotist", d029Egotist, "{U}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.FaceDown.FaceUpCost != tc.cost || ac.ManaCost != effects.MorphCastCost {
			t.Errorf("%s: morph %+v, want face-up %s", tc.name, ac, tc.cost)
		}
	}
}

func d029Main(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func TestS82OldD029SilverKnightHasFirstStrikeAndProtectionFromRed(t *testing.T) {
	g, me, _ := d029Main(t)
	id := effectstest.B12Push(g, me.ID, "Silver Knight", "Creature — Human Knight", d029SilverKnt, 2, 2)
	for _, kw := range []string{"first strike", "protection from red"} {
		if !effectstest.HasEffectiveKeyword(t, g, id, kw) {
			t.Errorf("no %s", kw)
		}
	}
}

func TestS82OldD029NefashuShrinksUpToFiveCreaturesWhenItAttacks(t *testing.T) {
	g, me, opp := d029Main(t)
	neff := effectstest.B12Push(g, me.ID, "Nefashu", "Creature — Zombie Mutant", d029Nefashu, 5, 3)
	a := effectstest.B12Creature(g, opp.ID, "Bear A", "Creature — Bear", 3, 3)
	b := effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 3, 3)
	c := effectstest.B12Creature(g, opp.ID, "Bear C", "Creature — Bear", 3, 3)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(neff, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt for the attack trigger")
	}
	if err := g.ResolvePickTargets(p.ID, me.ID, effectstest.CardRefs(a, b)); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if pw, tough := effectstest.EffectivePTOf(t, g, id); pw != 2 || tough != 2 {
			t.Errorf("a chosen creature is %d/%d, want 2/2", pw, tough)
		}
	}
	if pw, tough := effectstest.EffectivePTOf(t, g, c); pw != 3 || tough != 3 {
		t.Errorf("the unchosen creature is %d/%d, want 3/3", pw, tough)
	}
}

func TestS82OldD029RavenGuildMasterExilesTenCardsFromThePlayerItHit(t *testing.T) {
	g, me, opp := d029Main(t)
	var cards []game.Card
	for i := 0; i < 15; i++ {
		cards = append(cards, game.Card{Name: "Filler", TypeLine: "Sorcery"})
	}
	effectstest.TrekB40Library(opp, cards...)
	master := effectstest.B12Push(g, me.ID, "Raven Guild Master", "Creature — Human Wizard Mutant", d029GuildMaster, 1, 1)
	effectstest.AttackWith(t, g, opp.ID, master)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(opp.Library.Cards); got != 5 {
		t.Errorf("library holds %d cards, want 5", got)
	}
	n := 0
	for _, c := range g.Exile.Cards {
		if c.Owner == opp.ID && c.Name == "Filler" {
			n++
		}
	}
	if n != 10 {
		t.Errorf("%d cards exiled, want 10", n)
	}
}

func TestS82OldD029RecuperateGainsSixOrPreventsSix(t *testing.T) {
	g, me, _ := d029Main(t)
	life := me.Life
	effectstest.CastCatalogSpellWithModesTargets(t, g, d029Recuperate, []int{0}, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+6 {
		t.Errorf("life %d, want %d", me.Life, life+6)
	}
}

func TestS82OldD029RecuperateShieldsACreatureFromSix(t *testing.T) {
	g, me, _ := d029Main(t)
	bear := effectstest.PushBear(g, me.ID, "Shielded Bear", 10)
	effectstest.CastCatalogSpellWithModesTargets(t, g, d029Recuperate, []int{1}, effectstest.CardRefs(bear))
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(uuid.New(), bear, 7) })
	if got := effectstest.DamageMarkedOn(g, bear); got != 1 {
		t.Errorf("7 into a 6-point shield marked %d, want 1", got)
	}
}

func TestS82OldD029PrimitiveEtchingsRevealsTheFirstDrawAndDrawsOnACreature(t *testing.T) {
	// The active player has drawn for the turn already; the other seat has not.
	g, _, me := d029Main(t)
	effectstest.BfCardWithOracle(g, me, "Primitive Etchings", "Enchantment", d029Etchings)
	ids := effectstest.TrekB40Library(me,
		game.Card{Name: "Bear", TypeLine: "Creature — Bear"},
		game.Card{Name: "Second", TypeLine: "Sorcery"},
		game.Card{Name: "Third", TypeLine: "Sorcery"},
	)
	effectstest.DrawN(g, me, 1)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range ids[:2] {
		if !me.Hand.Contains(id) {
			t.Errorf("card %s is not in hand: a revealed creature draws one more", id)
		}
	}
	if me.Hand.Contains(ids[2]) {
		t.Error("the extra draw was revealed and drew again")
	}
}

func TestS82OldD029PrimitiveEtchingsDrawsNothingOnANoncreature(t *testing.T) {
	g, _, me := d029Main(t)
	effectstest.BfCardWithOracle(g, me, "Primitive Etchings", "Enchantment", d029Etchings)
	ids := effectstest.TrekB40Library(me,
		game.Card{Name: "Bolt", TypeLine: "Instant"},
		game.Card{Name: "Second", TypeLine: "Sorcery"},
	)
	effectstest.DrawN(g, me, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[1]) {
		t.Error("a revealed noncreature card drew another card")
	}
}

func TestS82OldD029ParallelThoughtsExilesSevenFaceDownAndReplacesADraw(t *testing.T) {
	g, me, _ := d029Main(t)
	var cards []game.Card
	for i := 0; i < 9; i++ {
		cards = append(cards, game.Card{Name: "Filler", TypeLine: "Sorcery"})
	}
	ids := effectstest.TrekB40Library(me, cards...)
	pt := effectstest.B12PlayFromHand(t, g, "Parallel Thoughts", "Enchantment", d029Parallel, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, ids[:7]...)
	effectstest.PassPriorityAroundTable(t, g)
	ref, ok := func() (game.ObjectRef, bool) {
		var r game.ObjectRef
		var ok bool
		g.WithWriteLock(func() { r, ok = g.PermanentRefForEffect(pt) })
		return r, ok
	}()
	if !ok {
		t.Fatal("Parallel Thoughts is not on the battlefield")
	}
	pile := 0
	g.WithWriteLock(func() { pile = len(g.ExiledWithForEffect(game.PermissionCardRef(ref))) })
	if pile != 7 {
		t.Fatalf("the pile holds %d cards, want 7", pile)
	}
	hand := len(me.Hand.Cards)
	_ = g.DrawCard(me.ID)
	effectstest.AnswerOptional(t, g, me, true)
	if got := len(me.Hand.Cards); got != hand+1 {
		t.Errorf("hand %d, want %d", got, hand+1)
	}
	g.WithWriteLock(func() { pile = len(g.ExiledWithForEffect(game.PermissionCardRef(ref))) })
	if pile != 6 {
		t.Errorf("the pile holds %d cards after taking one, want 6", pile)
	}
	if len(me.Library.Cards) != 2 {
		t.Errorf("the library holds %d cards, want 2: the replaced draw drew nothing from it", len(me.Library.Cards))
	}
}

func TestS82OldD029ProteusMachineBecomesTheChosenTypeWhenTurnedFaceUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.CastWithAltCost(t, g, "Proteus Machine", "Artifact Creature — Shapeshifter", d029Proteus, "morph")
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindCardAnywhere(t, g, id); !c.FaceDownIsPermanent() {
		t.Fatal("did not enter face down")
	}
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up for {0}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCardByID(g, id)
	if !ok {
		t.Fatal("not on the battlefield")
	}
	subs := game.EffectiveOf(&c).Subtypes
	if len(subs) != 1 || subs[0] != "Elf" {
		t.Errorf("creature types %v, want [Elf]", subs)
	}
}
