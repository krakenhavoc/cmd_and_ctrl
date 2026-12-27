package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap batch d100 (Time Spiral, #5596): Skulking Knight, Spectral Force,
// Spike Tiller, Spirit Loop, Sporesower Thallid, Stonebrow, Krosan Hero,
// Stormcloud Djinn, Stronghold Overseer, Temporal Isolation and Thallid
// Germinator.

const (
	d100Knight    = "11e4c731-4212-4aad-891f-fe066ed0436f"
	d100Force     = "271bfde0-6a6f-4bc8-ac0e-d2eff6784463"
	d100Tiller    = "1efe7ed8-4e4a-48db-b1f2-6dfe349b98f5"
	d100Loop      = "6edf5767-10d3-40b0-bfce-daa8633888f6"
	d100Sporesow  = "dd840d84-bc4a-4420-b8ac-99093a5aa253"
	d100Stonebrow = "5f7f553d-ec94-49e5-ba17-68126a94cdbd"
	d100Djinn     = "e0209690-71f1-41f3-860a-a0737edaf1f9"
	d100Overseer  = "bb77b63f-e679-463c-b983-4f2a4ef7bafe"
	d100Isolation = "cb5ab978-d9b1-4f2f-bf3a-5e28e96b9e2e"
	d100Germ      = "262bc269-3e70-46ae-b0a3-5f8030a6971a"
)

func TestD100EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d100Knight: "Skulking Knight", d100Force: "Spectral Force", d100Tiller: "Spike Tiller",
		d100Loop: "Spirit Loop", d100Sporesow: "Sporesower Thallid", d100Stonebrow: "Stonebrow, Krosan Hero",
		d100Djinn: "Stormcloud Djinn", d100Overseer: "Stronghold Overseer", d100Isolation: "Temporal Isolation",
		d100Germ: "Thallid Germinator",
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

func TestD100SkulkingKnightIsSacrificedWhenTargeted(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	knight := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Skulking Knight", d100Knight, "Creature — Zombie Knight", 3, 3))
	if !effectstest.HasKeywordOnBattlefield(t, g, knight, game.KeywordFlanking) {
		t.Error("no flanking")
	}
	effectstest.Batch01OpponentCasts(t, g, opp, "Lightning Bolt", effectstest.LightningBoltOracle, "", effectstest.B16TargetCard(knight))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(knight) {
		t.Error("the Knight is still on the battlefield")
	}
	if !me.Graveyard.Contains(knight) {
		t.Error("the Knight is not in its owner's graveyard")
	}
}

func d100Attack(t *testing.T, g *game.Game, defender uuid.UUID, attackers ...uuid.UUID) {
	t.Helper()
	effectstest.DeclareAttack(t, g, defender, attackers...)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestD100SpectralForceStaysTappedOnlyAgainstADefenderWithoutBlackPermanents(t *testing.T) {
	for _, black := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		force := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Spectral Force", d100Force, "Creature — Elemental Spirit", 8, 8))
		if black {
			effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Black Thing", TypeLine: "Artifact Creature — Golem", Colors: []string{"B"}, Power: 1, Toughness: 1})
		}
		d100Attack(t, g, opp.ID, force)
		effectstest.AdvanceToUpkeepOf(t, g, 0)
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		c := effectstest.FindTestCard(g, force)
		if c == nil {
			t.Fatal("the Force is gone")
		}
		if c.Tapped == black {
			t.Errorf("black permanent %v: tapped after its controller's untap step = %v", black, c.Tapped)
		}
	}
}

func TestD100SpikeTillerEntersWithThreeCountersAndMovesThem(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPool(me, 3)
	effectstest.FillPoolColored(me, "G", 2)
	id := effectstest.HandCardFull(me, "Spike Tiller", "Creature — Spike", "{3}{G}{G}", d100Tiller, []string{"G"})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindTestCard(g, id); c == nil || c.Counters[game.CounterPlusOne] != 3 {
		t.Fatalf("counters %+v, want three +1/+1", c)
	}
	// {2}, remove a counter: a +1/+1 counter on target creature.
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FillPool(me, 2)
	if err := effectstest.InvB1Activate(g, me.ID, id, 0, game.TargetRef{Kind: game.TargetCard, ID: bear}); err != nil {
		t.Fatalf("move: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.PtOf(t, g, bear); p != 3 {
		t.Errorf("the Bear has power %d, want 3", p)
	}
	// {2}, remove a counter: a land becomes a 2/2 creature that's still a land, with a counter.
	land := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Forest", "", "Basic Land — Forest", 0, 0))
	effectstest.FillPool(me, 2)
	if err := effectstest.InvB1Activate(g, me.ID, id, 1, game.TargetRef{Kind: game.TargetCard, ID: land}); err != nil {
		t.Fatalf("animate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	lc := effectstest.ApaLive(g, land)
	if lc == nil || !lc.HasCardType("creature") || !lc.HasCardType("land") {
		t.Fatalf("the land is not a creature that is still a land: %+v", lc)
	}
	if p, th := effectstest.PtOf(t, g, land); p != 3 || th != 3 {
		t.Errorf("the land is %d/%d, want a 2/2 with a +1/+1 counter (3/3)", p, th)
	}
	if got := effectstest.FindTestCard(g, id).Counters[game.CounterPlusOne]; got != 1 {
		t.Errorf("the Tiller has %d counters, want 1", got)
	}
}

func TestD100SpiritLoopGainsLifeAndReturnsToHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	host := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Host", "", "Creature — Elf", 2, 2))
	theirs := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.StCard("Theirs", "", "Creature — Elf", 2, 2))
	effectstest.FillPool(me, 1)
	effectstest.FillPoolColored(me, "W", 1)
	id := effectstest.HandCardFull(me, "Spirit Loop", "Enchantment — Aura", "{1}{W}", d100Loop, []string{"W"})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: theirs}}}); err == nil {
		t.Fatal("enchanted a creature you don't control")
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: host}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(host, opp.ID, 3); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 {
		t.Errorf("life %d → %d, want +3", life, me.Life)
	}
	effectstest.KillCreature(t, g, me.ID, host)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(id) {
		t.Error("the Aura did not return to its owner's hand")
	}
}

func TestD100SporesowerThallidPutsASporeOnEachFungusYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	sower := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Sporesower Thallid", d100Sporesow, "Creature — Fungus", 4, 4))
	mine := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Other Fungus", "", "Creature — Fungus", 1, 1))
	bear := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Bear", "", "Creature — Bear", 2, 2))
	theirs := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.StCard("Their Fungus", "", "Creature — Fungus", 1, 1))
	effectstest.BeginUpkeep(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	for id, want := range map[uuid.UUID]int{sower: 1, mine: 1, bear: 0, theirs: 0} {
		if got := effectstest.FindTestCard(g, id).Counters["spore"]; got != want {
			t.Errorf("%v has %d spore counters, want %d", id, got, want)
		}
	}
	// Three spore counters make a Saproling.
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(sower, "spore", 2); err != nil {
			t.Fatal(err)
		}
	})
	if err := effectstest.InvB1Activate(g, me.ID, sower, 0); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Saproling" && c.Controller == me.ID {
			found = true
		}
	}
	if !found {
		t.Error("no Saproling")
	}
}

func TestD100StonebrowPumpsEachAttackingTramplerYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	stone := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Stonebrow, Krosan Hero", d100Stonebrow, "Legendary Creature — Centaur Warrior", 4, 4))
	trampler := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Rhino", TypeLine: "Creature — Rhino", Keywords: []string{"trample"}, Power: 3, Toughness: 3})
	plain := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Plain", "", "Creature — Bear", 2, 2))
	d100Attack(t, g, opp.ID, stone, trampler, plain)
	for id, want := range map[uuid.UUID]int{stone: 6, trampler: 5, plain: 2} {
		if p, _ := effectstest.PtOf(t, g, id); p != want {
			t.Errorf("%v has power %d, want %d", id, p, want)
		}
	}
}

func TestD100StormcloudDjinnBlocksOnlyFliersAndFiresBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	djinn := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.StCard("Stormcloud Djinn", d100Djinn, "Creature — Djinn", 3, 3))
	walker := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Walker", "", "Creature — Bear", 2, 2))
	flier := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Flier", TypeLine: "Creature — Bird", Keywords: []string{"flying"}, Power: 1, Toughness: 1})
	effectstest.BrAttack(t, g, walker, flier)
	if err := g.DeclareBlocker(djinn, walker); err == nil {
		t.Error("the Djinn blocked a creature without flying")
	}
	if err := g.DeclareBlocker(djinn, flier); err != nil {
		t.Errorf("the Djinn could not block a flier: %v", err)
	}
}

func TestD100StormcloudDjinnPumpsItselfAndHurtsYou(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	djinn := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Stormcloud Djinn", d100Djinn, "Creature — Djinn", 3, 3))
	effectstest.FillPoolColored(me, "R", 2)
	life := me.Life
	if err := effectstest.InvB1Activate(g, me.ID, djinn, 0); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.PtOf(t, g, djinn); p != 5 || th != 3 {
		t.Errorf("the Djinn is %d/%d, want 5/3", p, th)
	}
	if me.Life != life-1 {
		t.Errorf("life %d → %d, want 1 damage to you", life, me.Life)
	}
}

func TestD100StrongholdOverseerSwingsShadowAndNonShadowCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	overseer := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Stronghold Overseer", OracleID: d100Overseer, TypeLine: "Creature — Demon", Power: 5, Toughness: 5})
	shade := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Shade", TypeLine: "Creature — Shade", Keywords: []string{"shadow"}, Power: 1, Toughness: 1})
	bear := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Bear", "", "Creature — Bear", 2, 2))
	theirs := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.StCard("Theirs", "", "Creature — Bear", 2, 2))
	effectstest.FillPoolColored(me, "B", 2)
	if err := effectstest.InvB1Activate(g, me.ID, overseer, 0); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for id, want := range map[uuid.UUID][2]int{overseer: {6, 5}, shade: {2, 1}, bear: {1, 2}, theirs: {1, 2}} {
		if p, th := effectstest.PtOf(t, g, id); p != want[0] || th != want[1] {
			t.Errorf("%v is %d/%d, want %d/%d", id, p, th, want[0], want[1])
		}
	}
}

func TestD100TemporalIsolationGivesShadowAndPreventsItsDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	host := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.StCard("Host", "", "Creature — Elf", 2, 2))
	effectstest.FillPool(me, 1)
	effectstest.FillPoolColored(me, "W", 1)
	id := effectstest.HandCardFull(me, "Temporal Isolation", "Enchantment — Aura", "{1}{W}", d100Isolation, []string{"W"})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: host}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOnBattlefield(t, g, host, "shadow") {
		t.Error("the enchanted creature has no shadow")
	}
	life := me.Life
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(host, me.ID, 3); err != nil {
			t.Fatal(err)
		}
	})
	if me.Life != life {
		t.Errorf("the enchanted creature dealt %d damage, want none", life-me.Life)
	}
	spec, _ := effects.Lookup(d100Isolation)
	hasFlash := false
	for _, k := range spec.PrintedKeywords {
		if k == "flash" {
			hasFlash = true
		}
	}
	if !hasFlash {
		t.Error("no flash")
	}
}

func TestD100ThallidGerminatorSacrificesASaprolingToPump(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	germ := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Thallid Germinator", d100Germ, "Creature — Fungus", 2, 2))
	sap := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Saproling", TypeLine: "Token Creature — Saproling", Power: 1, Toughness: 1})
	bear := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Bear", "", "Creature — Bear", 2, 2))
	if err := g.ActivateCatalogAbility(me.ID, germ, 1, game.ActivateAbilityParams{Strict: true,
		SacrificeIDs: []uuid.UUID{sap}, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(sap) {
		t.Error("the Saproling was not sacrificed")
	}
	if p, th := effectstest.PtOf(t, g, bear); p != 3 || th != 3 {
		t.Errorf("the Bear is %d/%d, want 3/3", p, th)
	}
	effectstest.BeginUpkeep(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.FindTestCard(g, germ).Counters["spore"]; got != 1 {
		t.Errorf("%d spore counters, want 1", got)
	}
}
