package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// autotap_tap81_tokens_test.go — tap81. The auto-tapper paying a cast
// with mana tokens (Treasure, Gold, Powerstone) and with permanents that
// sacrifice themselves for mana (Lotus Petal, Wild Cantor), on real
// catalog rows: a token stays when lands pay, Powerstone's mana never
// pays a nonartifact spell, and it does pay an artifact spell.

const (
	tap81LotusPetal = "32e5339e-9e4f-46f8-b305-f9d6d3ba8bb5"
	tap81WildCantor = "24472823-d33c-4d96-add1-233116f6f4f7"
	tap81MindStone  = "c97361b5-af16-4a7b-af85-a429dbaf4ad2"
)

func tap81Token(g *game.Game, me *game.Player, tok game.Card) uuid.UUID {
	tok.InstanceID = uuid.New()
	tok.Owner, tok.Controller = me.ID, me.ID
	g.WithWriteLock(func() { g.Battlefield.PushTop(tok) })
	return tok.InstanceID
}

func tap81Board(t *testing.T, lands ...string) (*game.Game, *game.Player, map[string]uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil; me.Life = 40 })
	ids := map[string]uuid.UUID{}
	for i, n := range lands {
		key := n
		if _, dup := ids[key]; dup {
			key = n + string(rune('0'+i))
		}
		ids[key] = effectstest.PushCatalogPermanent(g, me.ID, n, "Basic Land — "+n, "", false)
	}
	return g, me, ids
}

func tap81Cast(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID) error {
	t.Helper()
	return g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, AutoTap: true})
}

func tap81Present(g *game.Game, id uuid.UUID) bool {
	return effectstest.FindBattlefieldCardByID(g, id) != nil
}

func tap81Untapped(g *game.Game, id uuid.UUID) bool {
	c := effectstest.FindBattlefieldCardByID(g, id)
	return c != nil && !c.Tapped
}

// A Treasure, a Gold, a Lotus Petal and a Wild Cantor each stay when a
// Forest and an Island pay {1}{G}.
func TestTap81SacrificeSourcesStayWhenLandsPay(t *testing.T) {
	for _, tc := range []struct {
		name string
		push func(g *game.Game, me *game.Player) uuid.UUID
	}{
		{"Treasure", func(g *game.Game, me *game.Player) uuid.UUID { return tap81Token(g, me, effects.TreasureToken()) }},
		{"Gold", func(g *game.Game, me *game.Player) uuid.UUID { return tap81Token(g, me, effects.GoldToken()) }},
		{"Lotus Petal", func(g *game.Game, me *game.Player) uuid.UUID {
			return effectstest.PushCatalogPermanent(g, me.ID, "Lotus Petal", "Artifact", tap81LotusPetal, false)
		}},
		{"Wild Cantor", func(g *game.Game, me *game.Player) uuid.UUID {
			return effectstest.PushCatalogPermanent(g, me.ID, "Wild Cantor", "Creature — Faerie", tap81WildCantor, false)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, _ := tap81Board(t, "Forest", "Island")
			src := tc.push(g, me)
			a := effectstest.HandCardOf(g, me, "Test Growth", "Sorcery", "{1}{G}", "")
			if err := tap81Cast(t, g, me, a); err != nil {
				t.Fatalf("{1}{G}: %v", err)
			}
			if !tap81Untapped(g, src) {
				t.Errorf("%s was spent though the lands paid", tc.name)
			}
		})
	}
}

// Gold pays the colour no land makes, and the Forest pays the rest.
func TestTap81GoldPaysTheColourNoLandMakes(t *testing.T) {
	g, me, ids := tap81Board(t, "Forest")
	gold := tap81Token(g, me, effects.GoldToken())
	a := effectstest.HandCardOf(g, me, "Test Study", "Sorcery", "{1}{U}", "")
	if err := tap81Cast(t, g, me, a); err != nil {
		t.Fatalf("{1}{U}: %v", err)
	}
	if tap81Present(g, gold) || tap81Untapped(g, ids["Forest"]) {
		t.Errorf("want Gold sacrificed and Forest tapped")
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool %v left over", me.ManaPool)
	}
}

// Powerstone's mana can't pay a nonartifact spell (CR 106.6): two Plains
// pay {1}{W} and the Powerstone stays untapped; with one Plains the cast
// is refused rather than paid with it.
func TestTap81PowerstoneNeverPaysANonartifactSpell(t *testing.T) {
	g, me, ids := tap81Board(t, "Plains", "Plains")
	ps := tap81Token(g, me, effects.PowerstoneToken())
	a := effectstest.HandCardOf(g, me, "Test Knight", "Creature — Human Knight", "{1}{W}", "")
	if err := tap81Cast(t, g, me, a); err != nil {
		t.Fatalf("{1}{W}: %v", err)
	}
	if !tap81Untapped(g, ps) {
		t.Error("the Powerstone was tapped for a nonartifact spell")
	}
	for k, id := range ids {
		if tap81Untapped(g, id) {
			t.Errorf("%s untapped; the Plains should pay", k)
		}
	}

	g2, me2, _ := tap81Board(t, "Plains")
	ps2 := tap81Token(g2, me2, effects.PowerstoneToken())
	b := effectstest.HandCardOf(g2, me2, "Test Knight", "Creature — Human Knight", "{1}{W}", "")
	if err := tap81Cast(t, g2, me2, b); err == nil {
		t.Error("{1}{W} was cast from one Plains and a Powerstone")
	}
	if !tap81Untapped(g2, ps2) {
		t.Error("a refused cast tapped the Powerstone")
	}
}

// Powerstone pays an artifact spell's generic, so a land a held card
// needs stays: Powerstone and a Forest pay a {1} artifact beside a held
// {G} with the Powerstone.
func TestTap81PowerstonePaysAnArtifactSpellAndKeepsTheLand(t *testing.T) {
	g, me, ids := tap81Board(t, "Forest")
	ps := tap81Token(g, me, effects.PowerstoneToken())
	effectstest.HandCardOf(g, me, "Test Growth", "Instant", "{G}", "")
	a := effectstest.HandCardOf(g, me, "Test Trinket", "Artifact", "{1}", "")
	if err := tap81Cast(t, g, me, a); err != nil {
		t.Fatalf("{1} artifact: %v", err)
	}
	if tap81Untapped(g, ps) || !tap81Untapped(g, ids["Forest"]) {
		t.Errorf("want the Powerstone tapped and the Forest kept for the held {G}")
	}
}

// With nothing held, Powerstone still pays an artifact's generic before a
// land: its mana pays nothing else this turn but artifacts and abilities.
func TestTap81PowerstonePaysBeforeALandWithNothingHeld(t *testing.T) {
	g, me, ids := tap81Board(t, "Forest")
	ps := tap81Token(g, me, effects.PowerstoneToken())
	a := effectstest.HandCardOf(g, me, "Test Trinket", "Artifact", "{1}", "")
	if err := tap81Cast(t, g, me, a); err != nil {
		t.Fatalf("{1} artifact: %v", err)
	}
	if tap81Untapped(g, ps) || !tap81Untapped(g, ids["Forest"]) {
		t.Errorf("want the Powerstone tapped and the Forest untapped")
	}
}

// Powerstones before a Treasure for an artifact spell: two Powerstones
// and a Treasure pay {2} with the Powerstones.
func TestTap81PowerstonesPayBeforeATreasure(t *testing.T) {
	g, me, _ := tap81Board(t)
	p1 := tap81Token(g, me, effects.PowerstoneToken())
	p2 := tap81Token(g, me, effects.PowerstoneToken())
	tr := tap81Token(g, me, effects.TreasureToken())
	a := effectstest.HandCardOf(g, me, "Test Trinket", "Artifact", "{2}", "")
	if err := tap81Cast(t, g, me, a); err != nil {
		t.Fatalf("{2} artifact: %v", err)
	}
	if !tap81Untapped(g, tr) || tap81Untapped(g, p1) || tap81Untapped(g, p2) {
		t.Errorf("want both Powerstones tapped and the Treasure kept")
	}
}

// A nonartifact spell beside a Powerstone, a Treasure and two Plains:
// {2}{W} is paid with the Plains and the Treasure, never the Powerstone.
func TestTap81NonartifactSpellUsesTheTreasureNotThePowerstone(t *testing.T) {
	g, me, _ := tap81Board(t, "Plains", "Plains")
	ps := tap81Token(g, me, effects.PowerstoneToken())
	tr := tap81Token(g, me, effects.TreasureToken())
	a := effectstest.HandCardOf(g, me, "Test Knight", "Creature — Human Knight", "{2}{W}", "")
	if err := tap81Cast(t, g, me, a); err != nil {
		t.Fatalf("{2}{W}: %v", err)
	}
	if !tap81Untapped(g, ps) || tap81Present(g, tr) {
		t.Errorf("want the Treasure spent and the Powerstone untapped (pool %v)", me.ManaPool)
	}
}

// Powerstone mana floating in the pool doesn't stop the planner tapping
// lands for a nonartifact spell, and stays in the pool.
func TestTap81FloatingPowerstoneManaIsLeftForANonartifactSpell(t *testing.T) {
	g, me, _ := tap81Board(t, "Plains", "Plains")
	g.WithWriteLock(func() {
		me.ManaPool = game.ManaPool{{Color: "C", Restrictions: []string{game.ManaRestrictNotNonartifactSpell}}}
	})
	a := effectstest.HandCardOf(g, me, "Test Knight", "Creature — Human Knight", "{1}{W}", "")
	if err := tap81Cast(t, g, me, a); err != nil {
		t.Fatalf("{1}{W}: %v", err)
	}
	if me.ManaPool.Total() != 1 {
		t.Errorf("pool %v, want the Powerstone's {C} left", me.ManaPool)
	}
}

// Floating Powerstone mana pays an artifact spell before a land is
// tapped.
func TestTap81FloatingPowerstoneManaPaysAnArtifact(t *testing.T) {
	g, me, ids := tap81Board(t, "Plains")
	g.WithWriteLock(func() {
		me.ManaPool = game.ManaPool{{Color: "C", Restrictions: []string{game.ManaRestrictNotNonartifactSpell}}}
	})
	a := effectstest.HandCardOf(g, me, "Test Trinket", "Artifact", "{1}", "")
	if err := tap81Cast(t, g, me, a); err != nil {
		t.Fatalf("{1} artifact: %v", err)
	}
	if !tap81Untapped(g, ids["Plains"]) || me.ManaPool.Total() != 0 {
		t.Errorf("want the floating {C} spent and the Plains untapped (pool %v)", me.ManaPool)
	}
}

// Guard, the thrift rule (ADR 0136): Forest, Island and a Treasure pay
// {1}{G} beside a held {U}. The lands pay and the Treasure stays. The
// held {U} is still castable, from the Treasure, so cracking it now
// would spend it for nothing.
func TestTap81TreasureIsNotCrackedToKeepAHeldColour(t *testing.T) {
	g, me, _ := tap81Board(t, "Forest", "Island")
	tr := tap81Token(g, me, effects.TreasureToken())
	b := effectstest.HandCardOf(g, me, "Test Study", "Instant", "{U}", "")
	a := effectstest.HandCardOf(g, me, "Test Growth", "Sorcery", "{1}{G}", "")
	if err := tap81Cast(t, g, me, a); err != nil {
		t.Fatalf("{1}{G}: %v", err)
	}
	if !tap81Untapped(g, tr) {
		t.Error("the Treasure was cracked though the lands paid")
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap81Offered(g, me, b) {
		t.Error("the held {U} is not offered with the Treasure left")
	}
}

func tap81Offered(g *game.Game, me *game.Player, card uuid.UUID) bool {
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type == "cast_spell" && m.Source == card {
			return true
		}
	}
	return false
}

// The move list doesn't offer a nonartifact spell that only a Powerstone
// would complete, and does offer an artifact one.
func TestTap81MoveListReadsPowerstonesRestriction(t *testing.T) {
	g, me, _ := tap81Board(t, "Plains")
	tap81Token(g, me, effects.PowerstoneToken())
	knight := effectstest.HandCardOf(g, me, "Test Knight", "Creature — Human Knight", "{1}{W}", "")
	golem := effectstest.HandCardOf(g, me, "Test Golem", "Artifact Creature — Golem", "{1}{W}", "")
	if tap81Offered(g, me, knight) {
		t.Error("a {1}{W} creature is offered from a Plains and a Powerstone")
	}
	if !tap81Offered(g, me, golem) {
		t.Error("a {1}{W} artifact creature is not offered from a Plains and a Powerstone")
	}
}

// The held-card judge doesn't count a Powerstone for a held nonartifact
// card. Forest, Island, Plains and a Powerstone pay {1}{G} beside a held
// {1}{U} creature and a held {W}: no payment keeps the {1}{U} (only the
// Island and a land would), so the Island pays and the Plains stays for
// the {W}.
func TestTap81HeldJudgeDoesNotCountAPowerstoneForANonartifactCard(t *testing.T) {
	g, me, ids := tap81Board(t, "Forest", "Island", "Plains")
	tap81Token(g, me, effects.PowerstoneToken())
	effectstest.HandCardOf(g, me, "Test Drake", "Creature — Drake", "{1}{U}", "")
	effectstest.HandCardOf(g, me, "Test Ward", "Instant", "{W}", "")
	a := effectstest.HandCardOf(g, me, "Test Growth", "Sorcery", "{1}{G}", "")
	if err := tap81Cast(t, g, me, a); err != nil {
		t.Fatalf("{1}{G}: %v", err)
	}
	if !tap81Untapped(g, ids["Plains"]) {
		t.Errorf("the Plains was tapped; the held {W} needs it (Island untapped %v)", tap81Untapped(g, ids["Island"]))
	}
}

// An activation isn't a nonartifact spell, so Powerstone mana pays it
// (CR 106.6 restricts only the cast): Mind Stone's {1} draw beside a
// Forest and a Powerstone is paid with the Powerstone.
func TestTap81PowerstonePaysAnActivation(t *testing.T) {
	g, me, ids := tap81Board(t, "Forest")
	ps := tap81Token(g, me, effects.PowerstoneToken())
	stone := effectstest.PushCatalogPermanent(g, me.ID, "Mind Stone", "Artifact", tap81MindStone, false)
	if err := g.ActivateCatalogAbility(me.ID, stone, 0, game.ActivateAbilityParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Mind Stone's draw: %v", err)
	}
	if tap81Untapped(g, ps) || !tap81Untapped(g, ids["Forest"]) {
		t.Errorf("want the Powerstone tapped and the Forest untapped (Powerstone untapped %v)", tap81Untapped(g, ps))
	}
}

const (
	tap81JeweledLotus  = "23216e59-f147-4bb7-a698-12777c2f8584"
	tap81AshnodsAltar  = "4d18bcba-a346-445e-a182-6cc30b7e066d"
	tap81SkirkProspect = "c18013e4-0b99-44e3-a2b2-027ace68723a"
)

// A {1}{R} artifact beside a Powerstone, a Treasure and a Mountain: the
// Powerstone pays the {1}, the Mountain the {R}, and the Treasure stays.
func TestTap81PowerstoneAndALandPayAnArtifactBeforeATreasure(t *testing.T) {
	g, me, ids := tap81Board(t, "Mountain")
	ps := tap81Token(g, me, effects.PowerstoneToken())
	tr := tap81Token(g, me, effects.TreasureToken())
	a := effectstest.HandCardOf(g, me, "Test Rig", "Artifact", "{1}{R}", "")
	if err := tap81Cast(t, g, me, a); err != nil {
		t.Fatalf("{1}{R} artifact: %v", err)
	}
	if !tap81Untapped(g, tr) || tap81Untapped(g, ps) || tap81Untapped(g, ids["Mountain"]) {
		t.Errorf("want Powerstone and Mountain tapped, Treasure kept")
	}
}

// Jeweled Lotus's mana pays only your commander: a {1}{R} that isn't one
// is refused beside the Lotus and a Mountain, and the Lotus stays.
func TestTap81JeweledLotusPaysNothingButTheCommander(t *testing.T) {
	g, me, _ := tap81Board(t, "Mountain")
	lotus := effectstest.PushCatalogPermanent(g, me.ID, "Jeweled Lotus", "Artifact", tap81JeweledLotus, false)
	a := effectstest.HandCardOf(g, me, "Test Goblin", "Creature — Goblin", "{1}{R}", "")
	if err := tap81Cast(t, g, me, a); err == nil {
		t.Error("{1}{R} was cast with Jeweled Lotus's mana")
	}
	if !tap81Present(g, lotus) {
		t.Error("the Lotus was sacrificed for a spell it can't pay")
	}
}

// The commander, {3}{R}, from Jeweled Lotus and a Mountain.
func TestTap81JeweledLotusPaysTheCommander(t *testing.T) {
	g, me, _ := tap81Board(t, "Mountain")
	lotus := effectstest.PushCatalogPermanent(g, me.ID, "Jeweled Lotus", "Artifact", tap81JeweledLotus, false)
	cmdr := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: cmdr, Name: "Kiki", TypeLine: "Legendary Creature — Goblin", ManaCost: "{3}{R}",
			IsCommander: true, Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	})
	if err := tap81Cast(t, g, me, cmdr); err != nil {
		t.Fatalf("commander {3}{R}: %v", err)
	}
	if tap81Present(g, lotus) {
		t.Error("the Lotus wasn't sacrificed")
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool %v left", me.ManaPool)
	}
}

// The auto-tapper never sacrifices another creature for mana: Ashnod's
// Altar and Skirk Prospector beside a creature and a Forest don't pay a
// {2}{G}; the cast is refused and the creature stays.
func TestTap81NoOtherPermanentIsSacrificedForMana(t *testing.T) {
	for _, tc := range []struct{ name, typeLine, oracle string }{
		{"Ashnod's Altar", "Artifact", tap81AshnodsAltar},
		{"Skirk Prospector", "Creature — Goblin", tap81SkirkProspect},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, _ := tap81Board(t, "Forest")
			effectstest.PushCatalogPermanent(g, me.ID, tc.name, tc.typeLine, tc.oracle, false)
			fodder := effectstest.PushCatalogPermanent(g, me.ID, "Goblin Fodder", "Creature — Goblin", "", false)
			a := effectstest.HandCardOf(g, me, "Test Growth", "Sorcery", "{1}{G}", "")
			err := tap81Cast(t, g, me, a)
			if !tap81Present(g, fodder) {
				t.Errorf("the auto-tapper sacrificed a creature for mana (cast err %v)", err)
			}
		})
	}
}

// --- #9110: a Powerstone funds a Signet ---

const tap81DimirSignet = "7d881c57-0bd9-4c57-aa4a-b10808b86143"

func tap81SignetBoard(t *testing.T, lands ...string) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g, me, _ := tap81Board(t, lands...)
	ps := tap81Token(g, me, effects.PowerstoneToken())
	signet := effectstest.PushCatalogPermanent(g, me.ID, "Dimir Signet", "Artifact", tap81DimirSignet, false)
	return g, me, ps, signet
}

// Powerstone mana may pay the Signet's {1} (CR 106.6 restricts only a
// nonartifact cast), so a Powerstone and Dimir Signet pay a {U}{B}
// creature. The move list offers it and the preview lists both.
func TestTap81PowerstoneFundsASignetForANonartifactSpell(t *testing.T) {
	g, me, ps, signet := tap81SignetBoard(t)
	a := effectstest.HandCardOf(g, me, "Test Rogue", "Creature — Human Rogue", "{U}{B}", "")
	if !tap81Offered(g, me, a) {
		t.Error("the move list doesn't offer a {U}{B} creature from a Powerstone and Dimir Signet")
	}
	plan, ok := g.AutoTapPlanToppingUp(me.ID, effectstest.MustCost(t, "{U}{B}"), 0, game.ManaSpendForCast(game.Card{TypeLine: "Creature — Human Rogue", ManaCost: "{U}{B}"}), nil, 0)
	if !ok || len(plan) != 2 {
		t.Errorf("preview %+v ok %v, want the Powerstone and the Signet", plan, ok)
	}
	if err := tap81Cast(t, g, me, a); err != nil {
		t.Fatalf("{U}{B} from a Powerstone and Dimir Signet: %v", err)
	}
	if tap81Untapped(g, ps) || tap81Untapped(g, signet) {
		t.Error("want the Powerstone and the Signet tapped")
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool %v left", me.ManaPool)
	}
}

// With an Island beside them, a {1}{U}{B} creature: the Island pays the
// {1} and the Powerstone funds the Signet.
func TestTap81PowerstoneFundsASignetBesideALand(t *testing.T) {
	g, me, ps, _ := tap81SignetBoard(t, "Island")
	a := effectstest.HandCardOf(g, me, "Test Rogue", "Creature — Human Rogue", "{1}{U}{B}", "")
	if err := tap81Cast(t, g, me, a); err != nil {
		t.Fatalf("{1}{U}{B}: %v", err)
	}
	if tap81Untapped(g, ps) {
		t.Error("the Powerstone was left untapped")
	}
}

// For an artifact spell the Signet's mana pays it: {2} and {1}{U}
// artifacts from a Powerstone and Dimir Signet.
func TestTap81PowerstoneFundsASignetForAnArtifact(t *testing.T) {
	for _, cost := range []string{"{2}", "{1}{U}"} {
		g, me, _, _ := tap81SignetBoard(t)
		a := effectstest.HandCardOf(g, me, "Test Rig", "Artifact", cost, "")
		if err := tap81Cast(t, g, me, a); err != nil {
			t.Errorf("%s artifact: %v", cost, err)
		}
	}
}

// Guard: the Powerstone never pays the spell itself. A {U}{B}{1}
// creature beside a Powerstone and the Signet stays refused (the Signet
// makes two of its three mana), and nothing is tapped.
func TestTap81PowerstoneFundingNeverPaysTheSpell(t *testing.T) {
	g, me, ps, signet := tap81SignetBoard(t)
	a := effectstest.HandCardOf(g, me, "Test Rogue", "Creature — Human Rogue", "{1}{U}{B}", "")
	if tap81Offered(g, me, a) {
		t.Error("a {1}{U}{B} creature is offered from a Powerstone and a Signet")
	}
	if err := tap81Cast(t, g, me, a); err == nil {
		t.Error("{1}{U}{B} was cast with the Powerstone's mana")
	}
	if !tap81Untapped(g, ps) || !tap81Untapped(g, signet) {
		t.Error("a refused cast tapped a source")
	}
}

// Guard: a plan the costed planner already found is unchanged. An
// Island and the Signet pay {U}{B} beside a Powerstone, as before: the
// Island funds the Signet.
func TestTap81IslandStillFundsTheSignetBesideAPowerstone(t *testing.T) {
	g, me, ps, _ := tap81SignetBoard(t, "Island")
	a := effectstest.HandCardOf(g, me, "Test Rogue", "Creature — Human Rogue", "{U}{B}", "")
	if err := tap81Cast(t, g, me, a); err != nil {
		t.Fatalf("{U}{B}: %v", err)
	}
	if !tap81Untapped(g, ps) {
		t.Error("the Powerstone was tapped where the Island already funded the Signet")
	}
}
