package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// dualLand is a land whose one row makes either of two colours.
func dualLand(id string, controller int, name string, colours ...string) protocol.CardView {
	c := land(id, controller)
	c.Name, c.TypeLine = name, "Land"
	produced := "{"
	for i, col := range colours {
		if i > 0 {
			produced += "|"
		}
		produced += col
	}
	produced += "}"
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: produced, ColorOptions: [][]string{colours}}}
	return c
}

func keepPrice(t *testing.T, p *heuristic.Policy, v protocol.GameView, spell protocol.CardView) func(id string) float64 {
	t.Helper()
	order := p.ManaKeep(input(0, v))
	if order == nil {
		t.Fatal("ManaKeep is nil with DefaultConfig: every cast is paid by the auto-tapper alone")
	}
	cast := legal.ManaKeepCast{Spell: uuid.MustParse(spell.InstanceID), Mana: spell.ManaCost}
	return func(id string) float64 {
		return order(cast, legal.TargetCandidate{ID: uuid.MustParse(id)})
	}
}

// #6677, esper-control (game 1ef45e90, seq 1045): Murder {1}{B}{B} cast
// with Counterspell {U}{U} in hand, from Plains, Shipwreck Marsh,
// Drowned Catacomb, Path of Ancestry and Scrubland. The auto-tapper paid
// with the Plains and both blue duals and left Path and Scrubland, so
// Counterspell could not be cast. The two blue duals are the ones worth
// keeping: they make blue and the fewest colours.
func TestAHeldCounterspellKeepsTheBlueDualsOutOfMurdersPayment(t *testing.T) {
	plains := manaLand(cardID(1), 0, "Plains", "Basic Land — Plains", "{W}")
	marsh := dualLand(cardID(2), 0, "Shipwreck Marsh", "U", "B")
	catacomb := dualLand(cardID(3), 0, "Drowned Catacomb", "U", "B")
	path := dualLand(cardID(4), 0, "Path of Ancestry", "W", "U", "B")
	scrub := dualLand(cardID(5), 0, "Scrubland", "W", "B")
	murder := spell(cardID(10), 0, "Murder", "{1}{B}{B}")
	counter := spell(cardID(11), 0, "Counterspell", "{U}{U}")
	v := newView([]protocol.PlayerView{newSeat(0, withHand(murder, counter)), newSeat(1)},
		withBattlefield(plains, marsh, catacomb, path, scrub), withTurn(6, 0, "precombat_main"))

	price := keepPrice(t, heuristic.New(), v, murder)
	for _, keep := range []protocol.CardView{marsh, catacomb} {
		for _, spend := range []protocol.CardView{plains, path, scrub} {
			if price(keep.InstanceID) <= price(spend.InstanceID) {
				t.Errorf("%s priced %.2f, not above %s at %.2f: Counterspell's blue would be spent on Murder",
					keep.Name, price(keep.InstanceID), spend.Name, price(spend.InstanceID))
			}
		}
	}
	// Each cast keeps what the OTHER card needs: Murder's generic is the
	// Plains, which Murder's own cast spends and Counterspell's keeps.
	own := keepPrice(t, heuristic.New(), v, counter)
	if price(plains.InstanceID) != 0 || own(plains.InstanceID) <= 0 {
		t.Errorf("Plains priced %.2f for Murder and %.2f for Counterspell; want 0, then kept for Murder",
			price(plains.InstanceID), own(plains.InstanceID))
	}

	off := heuristic.DefaultConfig()
	off.KeepManaSources = false
	if heuristic.NewWithConfig(off).ManaKeep(input(0, v)) != nil {
		t.Error("KeepManaSources off must lock nothing (a nil ManaKeep)")
	}
}

// #6678: with nothing held, a mana creature and a land with an ability
// of its own are worth keeping and a basic is not; a creature whose
// mana is restricted is left to the engine, which spends restricted mana
// first where it may.
func TestACreatureAndAUtilityLandAreKeptOverABasic(t *testing.T) {
	forest := manaLand(cardID(1), 0, "Forest", "Basic Land — Forest", "{G}")
	wolfRun := manaLand(cardID(2), 0, "Kessig Wolf Run", "Land", "{C}")
	wolfRun.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "{X}{R}{G}, {T}: Target creature you control gets +X/+0 and gains trample until end of turn."}}
	myr := creature(cardID(3), 0, "Palladium Myr", 3, 3, func(c *protocol.CardView) {
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{C}{C}"}}
	})
	halfling := creature(cardID(4), 0, "Delighted Halfling", 1, 2, func(c *protocol.CardView) {
		c.ManaAbilities = []protocol.ManaAbilityView{
			{Index: 0, TapCost: true, Produced: "{G}"},
			{Index: 1, TapCost: true, Produced: "{W|U|B|R|G}", ColorOptions: [][]string{{"W", "U", "B", "R", "G"}}, Restrictions: []string{"legendary"}},
		}
	})
	bears := spell(cardID(10), 0, "Grizzly Bears", "{1}{G}")
	bears.TypeLine = "Creature — Bear"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(bears)), newSeat(1)},
		withBattlefield(forest, wolfRun, myr, halfling), withTurn(6, 0, "precombat_main"))

	price := keepPrice(t, heuristic.New(), v, bears)
	if got := price(forest.InstanceID); got != 0 {
		t.Errorf("Forest priced %.2f, want 0: a basic is what pays", got)
	}
	if price(myr.InstanceID) <= 0 || price(wolfRun.InstanceID) <= 0 {
		t.Errorf("Palladium Myr %.2f, Kessig Wolf Run %.2f: both are worth keeping", price(myr.InstanceID), price(wolfRun.InstanceID))
	}
	if price(myr.InstanceID) <= price(wolfRun.InstanceID) {
		t.Errorf("Palladium Myr %.2f not above Kessig Wolf Run %.2f: a body is locked first", price(myr.InstanceID), price(wolfRun.InstanceID))
	}
	if got := price(halfling.InstanceID); got != 0 {
		t.Errorf("Delighted Halfling priced %.2f, want 0: restricted mana is the engine's to spend first", got)
	}
}

// A held card cast without its mana (Flawless Maneuver with a commander
// out) keeps nothing: the Plains pays for Hammer of Nazahn's {4}.
func TestAFreeHeldAnswerKeepsNoMana(t *testing.T) {
	plains := manaLand(cardID(1), 0, "Plains", "Basic Land — Plains", "{W}")
	waste := manaLand(cardID(2), 0, "Wastes", "Basic Land", "{C}")
	maneuver := spell(cardID(10), 0, "Flawless Maneuver", "{2}{W}")
	maneuver.AlternativeCosts = []protocol.AlternativeCostView{{Key: "free_commander", Label: "If you control a commander, you may cast this spell without paying its mana cost."}}
	hammer := spell(cardID(11), 0, "Hammer of Nazahn", "{4}")
	hammer.TypeLine = "Legendary Artifact — Equipment"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(maneuver, hammer)), newSeat(1)},
		withBattlefield(plains, waste), withTurn(6, 0, "precombat_main"))
	price := keepPrice(t, heuristic.New(), v, hammer)
	if got := price(plains.InstanceID); got != 0 {
		t.Errorf("Plains priced %.2f for Hammer, want 0: Flawless Maneuver is cast free", got)
	}
}
