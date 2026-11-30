package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// S82 seam restriction-bit-space (#5458) — Angel of Jubilation: "Players
// can't pay life or sacrifice creatures to cast spells or activate
// abilities." CR 101.2: "can't" beats "can"; CR 118.3: an unpayable cost
// can't be paid; CR 601.2h and CR 602.2b: the costs of casting and
// activating; CR 605.1a: a mana ability is an activated ability.

const angelOfJubilationOracle = "36c2fc4c-7d8b-47c2-91c3-e356df60b219"

func angelOfJubilationFor(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Angel of Jubilation", OracleID: angelOfJubilationOracle,
		TypeLine: "Creature — Angel", ManaCost: "{1}{W}{W}{W}", Colors: []string{"W"}, Power: 3, Toughness: 3,
		Owner: owner, Controller: owner,
	})
}

func angelOfJubilationRemove(t *testing.T, g *game.Game, id uuid.UUID) {
	t.Helper()
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneExile}, id); err != nil {
		t.Fatalf("removing the Angel: %v", err)
	}
}

func angelOfJubilationOffersActivation(g *game.Game, seat, source uuid.UUID) bool {
	for _, m := range legal.EnumerateFor(g, seat) {
		if m.Kind == legal.KindActivate && m.Source == source {
			return true
		}
	}
	return false
}

func TestAngelOfJubilationIsCompleteWithNoCaveat(t *testing.T) {
	spec, ok := effects.Lookup(angelOfJubilationOracle)
	if !ok {
		t.Fatal("Angel of Jubilation is not in the catalog")
	}
	if spec.Name != "Angel of Jubilation" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %v, caveats %v; want Full with none", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// "Other nonblack creatures you control get +1/+1": not the Angel, not a
// black creature, not an opponent's.
func TestAngelOfJubilationPumpsOtherNonblackCreaturesYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	angel := angelOfJubilationFor(g, me.ID)
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bear",
		TypeLine: "Creature — Bear", Colors: []string{"G"}, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	zombie := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Zombie",
		TypeLine: "Creature — Zombie", Colors: []string{"B"}, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Bear",
		TypeLine: "Creature — Bear", Colors: []string{"G"}, Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	for _, c := range []struct {
		id   uuid.UUID
		name string
		p, t int
	}{{angel, "the Angel", 3, 3}, {bear, "a green creature you control", 3, 3}, {zombie, "a black creature", 2, 2}, {theirs, "an opponent's creature", 2, 2}} {
		if p, tough := effectstest.PtOf(t, g, c.id); p != c.p || tough != c.t {
			t.Errorf("%s is %d/%d, want %d/%d", c.name, p, tough, c.p, c.t)
		}
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, angel, "flying") {
		t.Error("the Angel has no flying")
	}
}

// A sacrifice-a-creature activation (Viscera Seer) is neither accepted nor
// offered under an opponent's Angel, and works again once it is gone.
func TestAngelOfJubilationStopsSacrificingACreatureToActivate(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	seer := effectstest.PushCatalogPermanent(g, me.ID, "Viscera Seer", "Creature — Vampire Wizard", effectstest.VisceraSeerOracle, false)
	fodder := effectstest.PushCatalogPermanent(g, me.ID, "Fodder", "Creature — Human", "", false)
	effectstest.SeedLibrary(me, "Top", "Second")
	angel := angelOfJubilationFor(g, opp.ID)

	if err := g.ActivateCatalogAbility(me.ID, seer, 0, game.ActivateAbilityParams{
		Strict: true, SacrificeIDs: []uuid.UUID{fodder},
	}); err == nil {
		t.Fatal("Viscera Seer sacrificed a creature under the Angel")
	}
	if _, ok := effectstest.BattlefieldCard(g, fodder); !ok {
		t.Fatal("the refused activation sacrificed the creature")
	}
	if angelOfJubilationOffersActivation(g, me.ID, seer) {
		t.Error("the enumerator offers Viscera Seer's sacrifice under the Angel")
	}

	angelOfJubilationRemove(t, g, angel)
	if !angelOfJubilationOffersActivation(g, me.ID, seer) {
		t.Error("with the Angel gone the enumerator does not offer Viscera Seer")
	}
	if err := g.ActivateCatalogAbility(me.ID, seer, 0, game.ActivateAbilityParams{
		Strict: true, SacrificeIDs: []uuid.UUID{fodder},
	}); err != nil {
		t.Fatalf("with the Angel gone Viscera Seer is refused: %v", err)
	}
}

// A spell with a sacrifice-a-creature additional cost (Village Rites) can't
// be cast.
func TestAngelOfJubilationStopsACreatureSacrificeAdditionalCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	fodder := effectstest.PushCatalogPermanent(g, me.ID, "Fodder", "Creature — Human", "", false)
	angelOfJubilationFor(g, me.ID)
	hand := me.Hand.Size()
	if _, err := effectstest.TryCastWithSacrifice(g, "Village Rites", "Instant", effectstest.VillageRitesOracle, []uuid.UUID{fodder}); err == nil {
		t.Fatal("Village Rites was cast by sacrificing a creature under the Angel")
	}
	if _, ok := effectstest.BattlefieldCard(g, fodder); !ok {
		t.Error("the refused cast sacrificed the creature")
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("the refused cast left the hand at %d, want %d", me.Hand.Size(), hand+1)
	}
}

// Only creatures are named: a Treasure is still sacrificed for mana and
// Evolving Wilds still works, while Mana Confluence's "Pay 1 life" can't be
// paid (a mana ability is an activated ability, CR 605.1a).
func TestAngelOfJubilationLetsNoncreaturesBeSacrificedButStopsManaLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	treasure := effectstest.PushTreasure(g, me)
	confluence := effectstest.SeedPermanentWithOracle(g, me.ID, "Mana Confluence", "Land", effectstest.ManaConfluenceOracle)
	wilds := effectstest.PushCatalogPermanent(g, me.ID, "Evolving Wilds", "Land", effectstest.EvolvingWildsOracle, false)
	effectstest.StapleLibraryCard(me, "Forest", "Basic Land — Forest")
	angel := angelOfJubilationFor(g, me.ID)

	life := me.Life
	if err := g.ActivateManaAbility(me.ID, confluence, 0, game.ManaAbilityParams{Colors: []string{"G"}}); err == nil {
		t.Error("Mana Confluence paid 1 life under the Angel")
	}
	if me.Life != life {
		t.Errorf("the refused Mana Confluence cost %d life", life-me.Life)
	}
	if err := g.ActivateManaAbility(me.ID, treasure, 0, game.ManaAbilityParams{Colors: []string{"G"}}); err != nil {
		t.Errorf("a Treasure is no creature and was refused under the Angel: %v", err)
	}
	if !angelOfJubilationOffersActivation(g, me.ID, wilds) {
		t.Error("the enumerator does not offer Evolving Wilds under the Angel")
	}

	angelOfJubilationRemove(t, g, angel)
	if err := g.ActivateManaAbility(me.ID, confluence, 0, game.ManaAbilityParams{Colors: []string{"G"}}); err != nil {
		t.Fatalf("with the Angel gone Mana Confluence is refused: %v", err)
	}
}

// The life half on a cast: Snuff Out's "pay 4 life" alternative cost is
// neither offered nor accepted.
func TestAngelOfJubilationStopsPayingLifeToCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	snuff := effectstest.VisibleHandCard(me, "Snuff Out", "Instant", "{3}{B}", effectstest.SnuffOutOracle, []string{"B"})
	effectstest.FreeSpellPermanent(g, me.ID, "Swamp", "Basic Land — Swamp")
	bear := effectstest.FreeSpellPermanent(g, them.ID, "Grizzly Bears", "Creature — Bear")
	angelOfJubilationFor(g, them.ID)
	if keys := effectstest.OfferedKeys(t, g, me, snuff); effectstest.HasKey(keys, "pay_life") {
		t.Errorf("under the Angel the pay_life offer is still shown: %v", keys)
	}
	life := me.Life
	if err := g.CastSpell(me.ID, snuff, game.CastSpellParams{
		Strict: true, AlternativeCost: "pay_life", Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}},
	}); err == nil {
		t.Error("Snuff Out was cast for 4 life under the Angel")
	}
	if me.Life != life {
		t.Errorf("the refused cast cost %d life", life-me.Life)
	}
}
