package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d091_cards_test.go — S82 gap batch d091 (#5594): Future Sight.
// Every test plays the real catalog entry through the engine.

const (
	d091Sliversmith = "244443f0-c92b-4640-88b6-308b0312c8be"
	d091SnakeCult   = "b6a64b19-e312-4e98-91bd-3bedca84eed3"
	d091Golem       = "0544de10-b409-469b-ae96-b88e9452f26f"
	d091Sparkspit   = "0fbec99f-0e49-4211-a06e-edd783cf47da"
	d091Ouphe       = "13979fb6-91ba-4dd2-9bb9-8dbc7307d433"
	d091EnDal       = "54730a15-0f03-4064-89dc-24de05117e7c"
	d091Sporoloth   = "071e15b5-6d21-4695-9ad0-69f40eb8f4ef"
	d091Swarm       = "8b33d890-7d67-44a8-a253-e2b171d7ca9d"
	d091Possession  = "112df1e4-01aa-4e01-b56f-b5ae519c87fd"
	d091Meteor      = "6cf5edd6-1ca2-46a5-83b4-7ddff590ef96"
)

func TestS82OldD091EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d091Sliversmith: "Sliversmith", d091SnakeCult: "Snake Cult Initiation", d091Golem: "Soultether Golem",
		d091Sparkspit: "Sparkspitter", d091Ouphe: "Spellwild Ouphe", d091EnDal: "Spirit en-Dal",
		d091Sporoloth: "Sporoloth Ancient", d091Swarm: "Sprout Swarm", d091Possession: "Take Possession",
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

func d091Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func d091Give(g *game.Game, p *game.Player, colors ...string) {
	g.WithWriteLock(func() { p.ManaPool.AddMana(effectstest.ManaTokens(colors...)...) })
}

func d091Attach(g *game.Game, owner uuid.UUID, name, oracle string, host uuid.UUID) uuid.UUID {
	aura := effectstest.PushCatalogPermanent(g, owner, name, "Enchantment — Aura", oracle, false)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, aura).AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: host}
	})
	return aura
}

func d091FindByName(g *game.Game, name string) uuid.UUID {
	var id uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == name {
				id = c.InstanceID
			}
		}
	})
	return id
}

func TestS82OldD091SliversmithMakesAMetallicSliver(t *testing.T) {
	g, me, _ := d091Table(t)
	smith := effectstest.PushCatalogPermanent(g, me.ID, "Sliversmith", "Artifact Creature — Spellshaper", d091Sliversmith, false)
	pitch := effectstest.HandSpell(me, "Pitch", "Sorcery", "")
	d091Give(g, me, "C")
	effectstest.B16Activate(t, g, me.ID, smith, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{pitch}})
	effectstest.PassPriorityAroundTable(t, g)
	sliver := d091FindByName(g, "Metallic Sliver")
	if sliver == uuid.Nil {
		t.Fatal("no Metallic Sliver token")
	}
	c := effectstest.LayeredCard(t, g, sliver)
	if !c.IsCreature() || !c.IsArtifact() || !c.HasSubtype("Sliver") || len(c.Colors) != 0 {
		t.Errorf("the token is %q %v, want a colorless Sliver artifact creature", c.TypeLine, c.Colors)
	}
	if p, tough := effectstest.EffectivePower(t, g, sliver), effectstest.EffectiveToughness(t, g, sliver); p != 1 || tough != 1 {
		t.Errorf("the token is %d/%d, want 1/1", p, tough)
	}
}

func TestS82OldD091SnakeCultInitiationGivesPoisonousThree(t *testing.T) {
	g, me, opp := d091Table(t)
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Bear", 2, 2)
	d091Attach(g, me.ID, "Snake Cult Initiation", d091SnakeCult, host)
	effectstest.Pr7bAttack(t, g, opp.ID, host)
	effectstest.Pr7bDamageStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Poison != 3 {
		t.Errorf("the defending player has %d poison counters, want 3", opp.Poison)
	}
}

func TestS82OldD091SoultetherGolemVanishesUnlessAnotherCreatureEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	golem := effectstest.CastHoldCreature(t, g, "Soultether Golem", "Artifact Creature — Golem", d091Golem, 3, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effects.CounterCountOn(g, golem, game.CounterTime); got != 1 {
		t.Fatalf("%d time counters on entering, want 1", got)
	}
	effectstest.CastHoldCreature(t, g, "Bear", "Creature — Bear", "", 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effects.CounterCountOn(g, golem, game.CounterTime); got != 2 {
		t.Fatalf("%d time counters after another creature entered, want 2", got)
	}
	_ = me
	effectstest.AdvanceToUpkeepOfSeat(t, g, g.Turn.ActiveSeat)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effects.CounterCountOn(g, golem, game.CounterTime); got != 1 {
		t.Errorf("%d time counters after the upkeep, want 1", got)
	}
}

func TestS82OldD091SparkspitterMakesASparkElementalThatIsSacrificedAtTheEndStep(t *testing.T) {
	g, me, _ := d091Table(t)
	spitter := effectstest.PushCatalogPermanent(g, me.ID, "Sparkspitter", "Creature — Elemental Spellshaper", d091Sparkspit, false)
	pitch := effectstest.HandSpell(me, "Pitch", "Sorcery", "")
	d091Give(g, me, "R")
	effectstest.B16Activate(t, g, me.ID, spitter, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{pitch}})
	effectstest.PassPriorityAroundTable(t, g)
	token := d091FindByName(g, "Spark Elemental")
	if token == uuid.Nil {
		t.Fatal("no Spark Elemental token")
	}
	if p, tough := effectstest.EffectivePower(t, g, token), effectstest.EffectiveToughness(t, g, token); p != 3 || tough != 1 {
		t.Errorf("the token is %d/%d, want 3/1", p, tough)
	}
	for _, kw := range []string{"trample", "haste"} {
		if !effectstest.HasEffectiveKeyword(t, g, token, kw) {
			t.Errorf("the token has no %s", kw)
		}
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if d091FindByName(g, "Spark Elemental") != uuid.Nil {
		t.Error("the Spark Elemental survived the end step")
	}
}

func TestS82OldD091SpellwildOupheMakesSpellsThatTargetItCostTwoLess(t *testing.T) {
	g, me, _ := d091Table(t)
	ouphe := effectstest.PushCatalogPermanent(g, me.ID, "Spellwild Ouphe", "Creature — Ouphe", d091Ouphe, false)
	other := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 9)
	meteor := func() uuid.UUID {
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Shivan Meteor", TypeLine: "Sorcery", OracleID: d091Meteor, ManaCost: "{1}{R}{R}", Owner: me.ID, Controller: me.ID})
		return id
	}
	d091Give(g, me, "R", "R")
	if err := g.CastSpell(me.ID, meteor(), game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(other)}); err == nil {
		t.Fatal("cast a {1}{R}{R} spell with {R}{R} against a creature that is not the Ouphe")
	}
	if err := g.CastSpell(me.ID, meteor(), game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(ouphe)}); err != nil {
		t.Fatalf("a spell that targets the Ouphe did not cost {2} less: %v", err)
	}
}

func TestS82OldD091SpiritEnDalForecastGivesShadowOnlyInYourUpkeepOncePerTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	card := effectstest.HandCardForTest(me, "Spirit en-Dal", "Creature — Spirit", d091EnDal)
	d091Give(g, me, "W", "W", "W", "W")
	if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("forecast was activated outside the upkeep")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, g.Turn.ActiveSeat)
	d091Give(g, me, "W", "W", "W", "W")
	if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("forecast in the upkeep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, bear, "shadow") {
		t.Error("the target did not gain shadow")
	}
	if !me.Hand.Contains(card) {
		t.Error("the revealed card left the hand")
	}
	if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Error("forecast was activated twice in one turn")
	}
}

func TestS82OldD091SporolothAncientGrantsEveryCreatureTheSaprolingAbility(t *testing.T) {
	g, me, _ := d091Table(t)
	ancient := effectstest.PushCatalogPermanent(g, me.ID, "Sporoloth Ancient", "Creature — Fungus", d091Sporoloth, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, ancient).Counters = map[string]int{"spore": 2}
	})
	if idx, _ := effectstest.GrantedActivatedIndex(t, g, bear); idx < 0 {
		t.Fatal("another creature you control has no granted ability")
	}
	idx, ref := effectstest.GrantedActivatedIndex(t, g, ancient)
	if idx < 0 {
		t.Fatal("the Ancient has no granted ability")
	}
	effectstest.B16Activate(t, g, me.ID, ancient, idx, game.ActivateAbilityParams{Ref: ref})
	effectstest.PassPriorityAroundTable(t, g)
	if d091FindByName(g, "Saproling") == uuid.Nil {
		t.Error("no Saproling token")
	}
	if got := effects.CounterCountOn(g, ancient, "spore"); got != 0 {
		t.Errorf("%d spore counters left, want 0", got)
	}
}

func TestS82OldD091SproutSwarmConvokesAndBuysBack(t *testing.T) {
	g, me, _ := d091Table(t)
	elves := []uuid.UUID{
		effectstest.B16Creature(g, me.ID, "Elf One", "Creature — Elf", 1, 1, "G"),
		effectstest.B16Creature(g, me.ID, "Elf Two", "Creature — Elf", 1, 1, "G"),
	}
	swarm := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: swarm, Name: "Sprout Swarm", TypeLine: "Instant", OracleID: d091Swarm, ManaCost: "{1}{G}", Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, swarm, game.CastSpellParams{Strict: true, TapIDs: elves[:1]}); err == nil {
		t.Fatal("cast {1}{G} by tapping one creature")
	}
	d091Give(g, me, "C", "C", "C")
	if err := g.CastSpell(me.ID, swarm, game.CastSpellParams{Strict: true, TapIDs: elves, OptionalCosts: []int{0}}); err != nil {
		t.Fatalf("cast with convoke and buyback: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if d091FindByName(g, "Saproling") == uuid.Nil {
		t.Error("no Saproling token")
	}
	if !me.Hand.Contains(swarm) {
		t.Error("buyback did not return Sprout Swarm to hand")
	}
}

func TestS82OldD091TakePossessionStealsAnyPermanent(t *testing.T) {
	g, me, opp := d091Table(t)
	rock := effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact")
	aura := d091Attach(g, me.ID, "Take Possession", d091Possession, rock)
	_ = aura
	if c := effectstest.LayeredCard(t, g, rock); c.Controller != me.ID {
		t.Errorf("the enchanted artifact is controlled by %s, want its Aura's controller", c.Controller)
	}
}
