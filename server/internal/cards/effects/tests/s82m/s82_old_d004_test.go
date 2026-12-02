package testss82m

import (
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d004_test.go — S82 gap batch d004 (Torment, #5612): each card played
// through the engine.

const (
	oldD004Hypo     = "74c90ddc-4c6e-479d-ad68-b444d3109258"
	oldD004Insid    = "4badd4e0-e5d7-4516-b220-cea2b02c79aa"
	oldD004Sledge   = "defa9b92-4b54-4b00-852e-6c5ec4015643"
	oldD004Champion = "693ddb18-00d2-4784-90a0-701a64195034"
	oldD004Liquify  = "dc9ae094-139f-4f28-9d4e-4d6def765744"
	oldD004Firebeas = "c6ca1f21-3aaf-4a5e-938e-7daed67a9d6e"
	oldD004Teroh    = "fb52dbf1-0cbc-4e1d-8ded-0498b529b4b8"
	oldD004Fiend    = "fb46b300-8a39-40d2-8bc7-31b90c822e22"
	oldD004Monk     = "29c0a904-43e3-44c3-8e00-deea523de8eb"
	oldD004Mortal   = "dc9d1d0c-5310-460a-a3cd-1ff1f4f83c8f"
)

func TestOldD004EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD004Hypo: "Hypochondria", oldD004Insid: "Insidious Dreams", oldD004Sledge: "Kamahl's Sledge",
		oldD004Champion: "Laquatus's Champion", oldD004Liquify: "Liquify", oldD004Firebeas: "Longhorn Firebeast",
		oldD004Teroh: "Major Teroh", oldD004Fiend: "Mesmeric Fiend", oldD004Monk: "Militant Monk", oldD004Mortal: "Mortal Combat",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v name=%q completeness=%s caveats=%v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func oldD004Mana(cost string) string {
	out := ""
	for _, tok := range strings.SplitAfter(cost, "}") {
		if n, err := strconv.Atoi(strings.Trim(tok, "{}")); err == nil {
			tok = strings.Repeat("{C}", n)
		}
		out += tok
	}
	return out
}

func oldD004Activate(t *testing.T, g *game.Game, src uuid.UUID, row int, mana string, p game.ActivateAbilityParams) error {
	t.Helper()
	me := g.Seats[0]
	if mana != "" {
		effectstest.FloatMana(t, g, me, oldD004Mana(mana))
	}
	p.Strict = true
	return g.ActivateCatalogAbility(me.ID, src, row, p)
}

func oldD004Card(id uuid.UUID) []game.TargetRef {
	return []game.TargetRef{{Kind: game.TargetCard, ID: id}}
}

func oldD004Player(id uuid.UUID) []game.TargetRef {
	return []game.TargetRef{{Kind: game.TargetPlayer, ID: id}}
}

func TestOldD004HypochondriaPreventsThreeBothWays(t *testing.T) {
	for row := 0; row < 2; row++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[0]
		hypo := effectstest.B12Push(g, me.ID, "Hypochondria", "Enchantment", oldD004Hypo, 0, 0)
		p := game.ActivateAbilityParams{Targets: oldD004Player(me.ID)}
		if row == 0 {
			p.DiscardIDs = []uuid.UUID{effectstest.HandSpell(me, "Spare", "Sorcery", "")}
		}
		if err := oldD004Activate(t, g, hypo, row, "{W}", p); err != nil {
			t.Fatalf("row %d: %v", row, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if row == 1 && g.Battlefield.Contains(hypo) {
			t.Error("the enchantment was not sacrificed")
		}
		life := me.Life
		effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, oldD004Player(me.ID))
		effectstest.PassPriorityAroundTable(t, g)
		if me.Life != life {
			t.Errorf("row %d: life %d → %d, want all 3 damage prevented", row, life, me.Life)
		}
	}
}

func TestOldD004InsidiousDreamsDiscardsXAndSearchesForXCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.HandSpell(me, "A", "Sorcery", "")
	b := effectstest.HandSpell(me, "B", "Sorcery", "")
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Insidious Dreams", TypeLine: "Instant", OracleID: oldD004Insid, Owner: me.ID, Controller: me.ID})
	lib := me.Library.Size()
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{XValue: 2, DiscardIDs: []uuid.UUID{a, b}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if !me.Graveyard.Contains(a) || !me.Graveyard.Contains(b) {
		t.Error("the X discards were not paid")
	}
	// A discard count other than X is refused.
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	effectstest.AdvanceToMain(t, g2)
	c := effectstest.HandSpell(me2, "C", "Sorcery", "")
	id2 := uuid.New()
	me2.Hand.PushTop(game.Card{InstanceID: id2, Name: "Insidious Dreams", TypeLine: "Instant", OracleID: oldD004Insid, Owner: me2.ID, Controller: me2.ID})
	if err := g2.CastSpell(me2.ID, id2, game.CastSpellParams{Strict: true, XValue: 2, DiscardIDs: []uuid.UUID{c}}); err == nil {
		t.Error("cast with X=2 and one discard")
	}
	// Resolve: the search prompt (any cards) is answered with the first two.
	for i := 0; i < 6; i++ {
		if c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceSearchLibrary, me.ID); c != nil {
			if len(c.SearchCards) < 2 {
				t.Fatalf("the search offers %d cards", len(c.SearchCards))
			}
			if err := g.ResolveSearchLibrary(c.ID, me.ID, c.SearchCards[:2]); err != nil {
				t.Fatalf("search pick: %v", err)
			}
			break
		}
		if g.Stack.Size() == 0 {
			break
		}
		_ = g.PassPriority()
	}
	if me.Library.Size() != lib {
		t.Errorf("library %d → %d, want unchanged: the found cards stay in it, on top", lib, me.Library.Size())
	}
}

func TestOldD004KamahlsSledgeHitsTheControllerAtThreshold(t *testing.T) {
	for _, filled := range []int{6, 7} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
		for i := 0; i < filled; i++ {
			effectstest.PushGraveyardCardTyped(me, "Old Card", "Sorcery")
		}
		life := opp.Life
		effectstest.CastCatalogSpell(t, g, "Kamahl's Sledge", "Sorcery", oldD004Sledge, oldD004Card(ogre))
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(ogre) {
			t.Errorf("%d cards: the Ogre survived 4 damage", filled)
		}
		want := life
		if filled == 7 {
			want = life - 4
		}
		if opp.Life != want {
			t.Errorf("%d cards: the controller's life is %d, want %d", filled, opp.Life, want)
		}
	}
}

func TestOldD004LaquatusChampionDrainsThenReturnsTheLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	life := opp.Life
	champ := effectstest.CastAndResolveCreature(t, g, "Laquatus's Champion", "Creature — Nightmare Horror", oldD004Champion)
	if p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoicePickTarget, me.ID); p != nil {
		if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
			t.Fatalf("pick: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-6 {
		t.Fatalf("life %d, want %d", opp.Life, life-6)
	}
	effectstest.P1Destroy(t, g, champ)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life {
		t.Errorf("life %d after it left, want %d", opp.Life, life)
	}
}

func TestOldD004LiquifyCountersAndExilesALowSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, oldD004Player(opp.ID))
	effectstest.CastCatalogSpell(t, g, "Liquify", "Instant", oldD004Liquify, oldD004Card(bolt))
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ZoneOf(g, bolt) != game.ZoneExile {
		t.Errorf("the countered Bolt is in %q, want exile", effectstest.ZoneOf(g, bolt))
	}
	if opp.Life != 40 {
		t.Errorf("the opponent took damage: %d", opp.Life)
	}
}

func TestOldD004LonghornFirebeastIsSacrificedOnlyIfAnOpponentTakesFive(t *testing.T) {
	for _, taken := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.CastCatalogSpell(t, g, "Longhorn Firebeast", "Creature — Elemental Ox Beast", oldD004Firebeas, nil)
		effectstest.PassPriorityAroundTable(t, g)
		who := uuid.Nil
		if taken {
			who = opp.ID
		}
		before := opp.Life
		effectstest.AppAnswerWith(t, g, effectstest.AppOnly(who))
		beast := effectstest.BattlefieldIDNamed(g, me.ID, "Longhorn Firebeast")
		if taken && (beast != uuid.Nil || opp.Life != before-5) {
			t.Errorf("taken: on battlefield %v, life %d → %d; want it gone and -5", beast != uuid.Nil, before, opp.Life)
		}
		if !taken && (beast == uuid.Nil || opp.Life != before) {
			t.Errorf("declined: on battlefield %v, life %d → %d; want it kept", beast != uuid.Nil, before, opp.Life)
		}
	}
}

func TestOldD004MajorTerohExilesEveryBlackCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	teroh := effectstest.B12Push(g, me.ID, "Major Teroh", "Legendary Creature — Bird Soldier", oldD004Teroh, 2, 3)
	effectstest.AssertKeywords(t, g, teroh, "flying")
	black := effectstest.B12Creature(g, opp.ID, "Black", "Creature — Zombie", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Black", "Creature — Zombie", 2, 2)
	green := effectstest.B12Creature(g, opp.ID, "Green", "Creature — Bear", 2, 2)
	for id, c := range map[uuid.UUID]string{black: "B", mine: "B", green: "G"} {
		id, c := id, c
		g.WithWriteLock(func() {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == id {
					g.Battlefield.Cards[i].Colors = []string{c}
				}
			}
		})
	}
	if err := oldD004Activate(t, g, teroh, 0, "{3}{W}{W}", game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ZoneOf(g, black) != game.ZoneExile || effectstest.ZoneOf(g, mine) != game.ZoneExile {
		t.Error("a black creature was not exiled")
	}
	if !g.Battlefield.Contains(green) {
		t.Error("the green creature was exiled")
	}
}

func TestOldD004MesmericFiendTakesANonlandCardAndGivesItBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() { opp.Hand.Cards = nil })
	spell := effectstest.HandSpell(opp, "Spell", "Sorcery", "")
	land := effectstest.HandSpell(opp, "Island", "Basic Land — Island", "")
	fiend := effectstest.CastAndResolveCreature(t, g, "Mesmeric Fiend", "Creature — Nightmare Horror", oldD004Fiend)
	if p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoicePickTarget, me.ID); p != nil {
		if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
			t.Fatalf("pick: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.OpenVariant(t, g)
	if effectstest.HasID(c.DiscardOptions, land) {
		t.Error("a land was offered")
	}
	if err := g.ResolvePendingChoice(c.ID, me.ID, []uuid.UUID{spell}); err != nil {
		t.Fatalf("choose: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, spell) || !opp.Hand.Contains(land) {
		t.Fatalf("the spell is in %q and the land in the hand=%v; want the spell exiled, the land kept", effectstest.ZoneOf(g, spell), opp.Hand.Contains(land))
	}
	effectstest.P1Destroy(t, g, fiend)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Hand.Contains(spell) && effectstest.ZoneOf(g, spell) == game.ZoneExile {
		t.Error("the exiled card did not come back when the Fiend left")
	}
}

func TestOldD004MilitantMonkPreventsOneDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	monk := effectstest.B12Push(g, me.ID, "Militant Monk", "Creature — Human Monk Cleric", oldD004Monk, 2, 1)
	effectstest.AssertKeywords(t, g, monk, "vigilance")
	if err := oldD004Activate(t, g, monk, 0, "", game.ActivateAbilityParams{Targets: oldD004Player(me.ID)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, oldD004Player(me.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-2 {
		t.Errorf("life %d → %d, want 2 of the 3 damage dealt", life, me.Life)
	}
}

func TestOldD004MortalCombatWinsAtTwentyCreatureCards(t *testing.T) {
	for _, n := range []int{19, 20} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.B12Push(g, me.ID, "Mortal Combat", "Enchantment", oldD004Mortal, 0, 0)
		for i := 0; i < n; i++ {
			effectstest.PushGraveyardCardTyped(me, "Corpse", "Creature — Zombie")
		}
		effectstest.WalkToUpkeepOfSeat0(t, g)
		_ = g.PassPriority()
		effectstest.PassPriorityAroundTable(t, g)
		won := g.Outcome != nil
		if won != (n == 20) {
			t.Errorf("%d creature cards: game over=%v", n, won)
		}
	}
}
