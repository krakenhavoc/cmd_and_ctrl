package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b883_test.go — Legends, batch 883 (#5639): counterspells, artifacts,
// token makers, recursion. Each test plays the real catalog entry.

const (
	oldB883Ayesha     = "35e4ed0e-8ce2-4729-a009-0d6be8f47663"
	oldB883Ring       = "468a8c2e-0cc2-4108-809d-42ca1eb25ff2"
	oldB883Rust       = "597ca66c-6bb1-4661-8ed9-8236f546e536"
	oldB883AvoidFate  = "c04dd88f-fb7f-43be-b586-7fc5642073dc"
	oldB883Matrix     = "256cea34-4691-4367-a789-17d15460f664"
	oldB883Gate       = "632f1034-d2ad-432a-a79a-4bd1307be24a"
	oldB883Horse      = "a7887b24-977d-4a40-bb30-4bf467e5dba6"
	oldB883Stangg     = "739eac91-3029-4ce7-9885-0af3ddea472e"
	oldB883Hazezon    = "d298df4e-7b60-4495-9773-cc81954b7dd9"
	oldB883Recall     = "4158f397-4ee4-4f53-90f2-3b64bfe4f9b8"
	oldB883Growth     = "5748ebf1-24e3-499d-ab7c-c2cebd462a24"
	oldB883Pacifism   = "5f5e0b10-c8cf-450c-bfd3-bcb0528ec330"
	oldB883Bolt       = "4457ed35-7c10-48c8-9776-456485fdf070"
	oldB883Pyroclasm  = "e4bcd4ea-e7cd-4471-8f3b-18bb51d3d70c"
	oldB883Aegis      = "0cf78877-bf08-413c-8ecb-8c3265ac1c4a"
	oldB883BearPrefix = "Creature — Bear"
)

func TestOldB883EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB883Ayesha: "Ayesha Tanaka", oldB883Ring: "Ring of Immortals", oldB883Rust: "Rust", oldB883AvoidFate: "Avoid Fate",
		oldB883Matrix: "Mana Matrix", oldB883Gate: "Planar Gate", oldB883Horse: "Bronze Horse", oldB883Stangg: "Stangg",
		oldB883Hazezon: "Hazezon Tamar", oldB883Recall: "Recall",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v; want Full with none", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// oldB883Cast puts a spell in `who`'s hand, floats the mana and casts it.
func oldB883Cast(t *testing.T, g *game.Game, who *game.Player, name, typeLine, oracle, mana string, targets ...uuid.UUID) (uuid.UUID, error) {
	t.Helper()
	id := uuid.New()
	who.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, Owner: who.ID, Controller: who.ID})
	effectstest.AddPool(t, g, who.ID, mana)
	return id, g.CastSpell(who.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(targets...)})
}

func oldB883InZone(z *game.Zone, id uuid.UUID) bool {
	for _, c := range z.Cards {
		if c.InstanceID == id {
			return true
		}
	}
	return false
}

func TestOldB883AvoidFateCountersOnlyAnInstantOrAuraTargetingYourPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	mine := effectstest.B12Creature(g, me.ID, "My Bear", oldB883BearPrefix, 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", oldB883BearPrefix, 2, 2)

	// An instant aimed at a creature the counterer does not control is no legal target.
	growthTheirs, err := oldB883Cast(t, g, me, "Giant Growth", "Instant", oldB883Growth, "{G}", theirs)
	if err != nil {
		t.Fatalf("cast Giant Growth: %v", err)
	}
	if _, err := oldB883Cast(t, g, me, "Avoid Fate", "Instant", oldB883AvoidFate, "{G}", growthTheirs); err == nil {
		t.Fatal("Avoid Fate targeted a spell that targets a permanent its caster does not control")
	}

	// An instant aimed at my creature is countered.
	growthMine, err := oldB883Cast(t, g, me, "Giant Growth", "Instant", oldB883Growth, "{G}", mine)
	if err != nil {
		t.Fatalf("cast Giant Growth: %v", err)
	}
	if _, err := oldB883Cast(t, g, me, "Avoid Fate", "Instant", oldB883AvoidFate, "{G}", growthMine); err != nil {
		t.Fatalf("Avoid Fate on an instant that targets my creature: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !oldB883InZone(me.Graveyard, growthMine) {
		t.Error("the countered Giant Growth is not in the graveyard")
	}
	if p, _ := effectstest.PtOf(t, g, mine); p != 2 {
		t.Errorf("my Bear is %d power after a countered Giant Growth, want 2", p)
	}
}

func TestOldB883AvoidFateCountersAnAuraSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	mine := effectstest.B12Creature(g, me.ID, "My Bear", oldB883BearPrefix, 2, 2)
	aura, err := oldB883Cast(t, g, me, "Pacifism", "Enchantment — Aura", oldB883Pacifism, "{C}{W}", mine)
	if err != nil {
		t.Fatalf("cast Pacifism: %v", err)
	}
	if _, err := oldB883Cast(t, g, me, "Avoid Fate", "Instant", oldB883AvoidFate, "{G}", aura); err != nil {
		t.Fatalf("Avoid Fate on an Aura that enchants my creature: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(aura) {
		t.Error("the Aura resolved")
	}
}

func TestOldB883RingOfImmortalsCountersForThreeAndATap(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	ring := effectstest.B12Push(g, me.ID, "Ring of Immortals", "Artifact", oldB883Ring, 0, 0)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", oldB883BearPrefix, 2, 2)
	growth, err := oldB883Cast(t, g, me, "Giant Growth", "Instant", oldB883Growth, "{G}", mine)
	if err != nil {
		t.Fatalf("cast Giant Growth: %v", err)
	}
	effectstest.AddPool(t, g, me.ID, "{C}{C}{C}")
	effectstest.Pr7Activate(t, g, me.ID, ring, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(growth)})
	if !oldB883InZone(me.Graveyard, growth) {
		t.Error("Giant Growth was not countered")
	}
	if c, ok := g.LookupCardForEffect(ring); !ok || !c.Tapped {
		t.Error("the Ring did not tap")
	}
}

func TestOldB883RustCountersAnArtifactsAbilityOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	aegis := effectstest.B12Push(g, me.ID, "Aegis of the Meek", "Artifact", oldB883Aegis, 0, 0)
	mite := effectstest.B12Creature(g, me.ID, "Mite", "Creature — Insect", 1, 1)
	effectstest.AddPool(t, g, me.ID, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, aegis, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(mite)}); err != nil {
		t.Fatalf("activate Aegis: %v", err)
	}
	ability := oldB607ActivatedItemOf(g, aegis)
	if ability == uuid.Nil {
		t.Fatal("Aegis's ability is not on the stack")
	}
	if _, err := oldB883Cast(t, g, me, "Rust", "Instant", oldB883Rust, "{G}", ability); err != nil {
		t.Fatalf("Rust on an artifact's ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.PtOf(t, g, mite); p != 1 || th != 1 {
		t.Errorf("the Mite is %d/%d, want 1/1 (Aegis's ability was countered)", p, th)
	}
}

func TestOldB883AyeshaCountersUnlessItsControllerPaysW(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		ayesha := effectstest.B12Push(g, me.ID, "Ayesha Tanaka", "Legendary Creature — Human Artificer", oldB883Ayesha, 2, 2)
		aegis := effectstest.B12Push(g, me.ID, "Aegis of the Meek", "Artifact", oldB883Aegis, 0, 0)
		mite := effectstest.B12Creature(g, me.ID, "Mite", "Creature — Insect", 1, 1)
		effectstest.AddPool(t, g, me.ID, "{C}")
		if err := g.ActivateCatalogAbility(me.ID, aegis, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(mite)}); err != nil {
			t.Fatalf("activate Aegis: %v", err)
		}
		ability := oldB607ActivatedItemOf(g, aegis)
		if err := g.ActivateCatalogAbility(me.ID, ayesha, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(ability)}); err != nil {
			t.Fatalf("activate Ayesha: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if pay {
			effectstest.AddPool(t, g, me.ID, "{W}")
		}
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		p, th := effectstest.PtOf(t, g, mite)
		if pay && (p != 2 || th != 3) {
			t.Errorf("paid: the Mite is %d/%d, want 2/3 (the ability resolved)", p, th)
		}
		if !pay && (p != 1 || th != 1) {
			t.Errorf("declined: the Mite is %d/%d, want 1/1 (the ability was countered)", p, th)
		}
		if !effectstest.HasEffectiveKeyword(t, g, ayesha, game.KeywordBanding) {
			t.Error("Ayesha Tanaka lost banding")
		}
	}
}

func TestOldB883CostReducersTakeGenericOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Mana Matrix", "Artifact", oldB883Matrix, 0, 0)
	effectstest.B12Push(g, me.ID, "Planar Gate", "Artifact", oldB883Gate, 0, 0)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", oldB883BearPrefix, 2, 2)
	// A {4}{R}{R} creature costs {2} less under Planar Gate: {R}{R}{C}{C}, and not less.
	dragon := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: dragon, Name: "Test Dragon", TypeLine: "Creature — Dragon", ManaCost: "{4}{R}{R}", Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID})
	effectstest.AddPool(t, g, me.ID, "{R}{R}{C}")
	if err := g.CastSpell(me.ID, dragon, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("a {4}{R}{R} creature was cast for {R}{R}{C}: Planar Gate takes more than {2}")
	}
	effectstest.AddPool(t, g, me.ID, "{C}")
	if err := g.CastSpell(me.ID, dragon, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("a {4}{R}{R} creature for {R}{R}{C}{C} under Planar Gate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// Pacifism {1}{W} costs {W} under Mana Matrix; Planar Gate does not touch an Aura.
	if _, err := oldB883Cast(t, g, me, "Pacifism", "Enchantment — Aura", oldB883Pacifism, "{W}", mine); err != nil {
		t.Errorf("Pacifism for {W} under Mana Matrix: %v", err)
	}
}

func TestOldB883BronzeHorsePreventsDamageFromSpellsTargetingItOnlyWithAnotherCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	horse := effectstest.B12Push(g, me.ID, "Bronze Horse", "Artifact Creature — Horse", oldB883Horse, 4, 4)
	damaged := func() int {
		c, _ := g.LookupCardForEffect(horse)
		return c.DamageMarked
	}
	// Alone, the Horse takes the damage.
	if _, err := oldB883Cast(t, g, me, "Lightning Bolt", "Instant", oldB883Bolt, "{R}", horse); err != nil {
		t.Fatalf("cast Lightning Bolt: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := damaged(); got != 3 {
		t.Fatalf("alone, the Horse has %d damage, want 3", got)
	}
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, horse).DamageMarked = 0 })
	// With another creature, a spell that targets it deals none.
	effectstest.B12Creature(g, me.ID, "Friend", oldB883BearPrefix, 2, 2)
	if _, err := oldB883Cast(t, g, me, "Lightning Bolt", "Instant", oldB883Bolt, "{R}", horse); err != nil {
		t.Fatalf("cast Lightning Bolt: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := damaged(); got != 0 {
		t.Errorf("with another creature, the Horse has %d damage from a spell that targets it, want 0", got)
	}
	// A spell that does not target it still hurts.
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Pyroclasm", TypeLine: "Sorcery", OracleID: oldB883Pyroclasm, Owner: me.ID, Controller: me.ID})
	effectstest.AddPool(t, g, me.ID, "{C}{R}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast Pyroclasm: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := damaged(); got != 2 {
		t.Errorf("a spell that does not target the Horse left %d damage, want 2", got)
	}
}

func TestOldB883StanggAndItsTwinAnswerForEachOther(t *testing.T) {
	enter := func(t *testing.T) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		stangg := effectstest.CastCatalogSpell(t, g, "Stangg", "Legendary Creature — Human Warrior", oldB883Stangg, nil)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		var twin uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Name == "Stangg Twin" {
				twin = c.InstanceID
			}
		}
		if twin == uuid.Nil || !g.Battlefield.Contains(stangg) {
			t.Fatalf("Stangg on the battlefield %v, Twin made %v", g.Battlefield.Contains(stangg), twin != uuid.Nil)
		}
		if c, _ := g.LookupCardForEffect(twin); !c.IsLegendary() || !c.IsToken() || c.Controller != me.ID {
			t.Errorf("the Twin is not a legendary token you control: %+v", c)
		}
		if p, th := effectstest.PtOf(t, g, twin); p != 3 || th != 4 {
			t.Errorf("the Twin is %d/%d, want 3/4", p, th)
		}
		return g, me, stangg, twin
	}
	t.Run("the Twin leaving sacrifices Stangg", func(t *testing.T) {
		g, _, stangg, twin := enter(t)
		g.WithWriteLock(func() {
			if err := g.DestroyPermanentForEffect(twin, game.DestroyOptions{}); err != nil {
				t.Fatal(err)
			}
		})
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(stangg) {
			t.Error("Stangg stayed after its token left")
		}
	})
	t.Run("Stangg leaving exiles the Twin", func(t *testing.T) {
		g, _, stangg, twin := enter(t)
		g.WithWriteLock(func() {
			if err := g.DestroyPermanentForEffect(stangg, game.DestroyOptions{}); err != nil {
				t.Fatal(err)
			}
		})
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(twin) {
			t.Error("the Twin stayed after Stangg left")
		}
	})
}

func TestOldB883HazezonMakesSandWarriorsAtYourNextUpkeepAndExilesThemWhenItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	mySeat := g.Turn.ActiveSeat
	me := g.Seats[mySeat]
	for i := 0; i < 3; i++ {
		effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	}
	hazezon := effectstest.CastCatalogSpell(t, g, "Hazezon Tamar", "Legendary Creature — Human Warrior", oldB883Hazezon, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	sand := func() []uuid.UUID {
		var out []uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Name == "Sand Warrior" {
				out = append(out, c.InstanceID)
			}
		}
		return out
	}
	if len(sand()) != 0 {
		t.Fatal("tokens were made before the next upkeep")
	}
	// A fourth land arrives before the upkeep: X counts the lands at that time.
	effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	effectstest.AdvanceToUpkeepOf(t, g, mySeat)
	effectstest.PassPriorityAroundTable(t, g)
	warriors := sand()
	if len(warriors) != 4 {
		t.Fatalf("%d Sand Warriors at my next upkeep, want 4 (the lands I control then)", len(warriors))
	}
	if c, _ := g.LookupCardForEffect(warriors[0]); !c.HasColor("R") || !c.HasColor("G") || !c.HasColor("W") {
		t.Error("a Sand Warrior is not red, green and white")
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(hazezon, game.DestroyOptions{}); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if len(sand()) != 0 {
		t.Errorf("%d Sand Warriors stayed after Hazezon left", len(sand()))
	}
}

func TestOldB883RecallDiscardsThenReturnsThatManyAndExilesItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	for len(me.Hand.Cards) > 0 {
		me.Hand.Cards = me.Hand.Cards[1:]
	}
	h1 := oldB883HandCard(me, "Hand One", "Sorcery")
	h2 := oldB883HandCard(me, "Hand Two", "Sorcery")
	oldB883HandCard(me, "Hand Three", "Sorcery")
	old := effectstest.PushGraveyardCardTyped(me, "Old Card", "Sorcery")
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Recall", TypeLine: "Sorcery", OracleID: oldB883Recall, ManaCost: "{X}{X}{U}", Owner: me.ID, Controller: me.ID})
	effectstest.AddPool(t, g, me.ID, "{U}{C}{C}{C}{C}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 2}); err != nil {
		t.Fatalf("cast Recall for X=2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, h1, h2)
	effectstest.AnswerChooseCards(t, g, me.ID, h1, old)
	effectstest.PassPriorityAroundTable(t, g)
	if !oldB883InZone(me.Hand, h1) || !oldB883InZone(me.Hand, old) {
		t.Error("the two chosen graveyard cards are not in hand")
	}
	if oldB883InZone(me.Hand, h2) || !oldB883InZone(me.Graveyard, h2) {
		t.Error("the other discarded card did not stay in the graveyard")
	}
	if !effectstest.InExile(g, id) || oldB883InZone(me.Graveyard, id) {
		t.Error("Recall was not exiled")
	}
}

func oldB883HandCard(p *game.Player, name, typeLine string) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Owner: p.ID, Controller: p.ID})
	return id
}
