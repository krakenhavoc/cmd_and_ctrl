package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Forecast (CR 702.57): "[activated ability]. Activate only during the upkeep
// step of the card's owner and only once each turn", from the hand, revealing
// the card. Every card that prints one, through the same turns.

type forecastCard struct {
	name, typeLine, oracle, mana string
}

func forecastCards() []forecastCard {
	return []forecastCard{
		{"Govern the Guildless", "Sorcery", "a9a0605d-295a-47e6-9f49-3c82a7ef1e7b", "UU"},
		{"Karlov's Crossbow", "Artifact — Equipment", "2559d821-2c6d-4d58-92e1-fac90ac811b2", ""},
		{"Paladin of Prahv", "Creature — Human Knight", "cd30de8a-87ad-4870-a89f-5745d57ada0a", "WW"},
		{"Piercing Rays", "Sorcery", "8960a213-cb72-4d67-bb4e-bcb1f657b944", "WWW"},
		{"Plumes of Peace", "Enchantment — Aura", "5526dcae-90e8-4102-808d-56c89027898c", "WU"},
		{"Pride of the Clouds", "Creature — Elemental Cat", "7d595158-73a8-4ebf-aac5-0b5193cef9b7", "WUWU"},
		{"Proclamation of Rebirth", "Sorcery", "e1e5592c-3605-4069-89d0-b462dec83516", "WWWWWW"},
		{"Sky Hussar", "Creature — Human Knight", "21b41dd6-bff7-4e3d-aa28-551a30194225", ""},
		{"Skyscribing", "Sorcery", "c3416e6c-ec46-410c-ab80-6e8fdb89f42d", "UUU"},
		{"Spirit en-Dal", "Creature — Spirit", "54730a15-0f03-4064-89dc-24de05117e7c", "WW"},
		{"Steeling Stance", "Instant", "c454d5af-5617-4ddf-a9be-dd7d154b55ad", "W"},
		{"Writ of Passage", "Enchantment — Aura", "1ea7f839-e3b8-4aff-b850-c0a98b06ae14", "UU"},
	}
}

type forecastTable struct {
	t       *testing.T
	g       *game.Game
	c       forecastCard
	index   int
	me, opp *game.Player
	card    uuid.UUID
}

func newForecastTable(t *testing.T, c forecastCard) *forecastTable {
	t.Helper()
	spec, ok := effects.Lookup(c.oracle)
	if !ok || spec.Name != c.name {
		t.Fatalf("%s is registered as %q", c.name, spec.Name)
	}
	b := &forecastTable{t: t, g: effectstest.NewCatalogGame(t), c: c, index: -1}
	for i, a := range spec.Activated {
		if a.Cost.RevealThis {
			b.index = i
		}
	}
	b.me, b.opp = b.g.Seats[0], b.g.Seats[1]
	b.card = b.inHand()
	return b
}

func (b *forecastTable) inHand() uuid.UUID {
	id := uuid.New()
	b.me.Hand.PushTop(game.Card{InstanceID: id, Name: b.c.name, TypeLine: b.c.typeLine, OracleID: b.c.oracle,
		Owner: b.me.ID, Controller: b.me.ID, KnownBy: map[uuid.UUID]bool{b.me.ID: true}})
	return id
}

// forecast activates the card's forecast with everything it needs at hand.
func (b *forecastTable) forecast(id uuid.UUID) error {
	b.t.Helper()
	p := game.ActivateAbilityParams{Strict: true}
	spec, _ := effects.Lookup(b.c.oracle)
	creature := func() uuid.UUID {
		c := effectstest.PushVanillaCreature(b.g, b.me.ID, "Drake", 1, 9)
		b.g.WithWriteLock(func() {
			for i := range b.g.Battlefield.Cards {
				if b.g.Battlefield.Cards[i].InstanceID == c {
					b.g.Battlefield.Cards[i].Colors = []string{"U"}
				}
			}
		})
		return c
	}
	switch {
	case b.c.name == "Sky Hussar":
		p.TapIDs = []uuid.UUID{creature(), creature()}
	case b.c.name == "Proclamation of Rebirth":
		p.Targets = effectstest.CardRefs(effectstest.PtGraveCard(b.me, "Dead Bear", "Creature — Bear"))
	case spec.Activated[b.index].Targets != nil:
		p.Targets = effectstest.CardRefs(creature())
	}
	if b.c.mana != "" {
		effectstest.FloatForTest(b.g, b.me, b.c.mana)
	}
	err := b.g.ActivateCatalogAbility(b.me.ID, id, b.index, p)
	b.g.WithWriteLock(func() { b.me.ManaPool = game.ManaPool{} })
	return err
}

func (b *forecastTable) must(id uuid.UUID, why string) {
	b.t.Helper()
	if err := b.forecast(id); err != nil {
		b.t.Fatalf("%s: %v", why, err)
	}
}

func (b *forecastTable) refused(id uuid.UUID, why string) {
	b.t.Helper()
	if err := b.forecast(id); err == nil {
		b.t.Fatalf("%s: the forecast was activated", why)
	}
}

func (b *forecastTable) resolve() {
	b.t.Helper()
	effectstest.PassPriorityAroundTable(b.t, b.g)
	for _, c := range append([]*game.PendingChoice(nil), b.g.PendingChoices...) {
		if err := b.g.ResolveColorChoice(c.ID, c.Chooser, "R"); err != nil {
			b.t.Fatalf("answer %s: %v", c.Kind, err)
		}
	}
	if !effectstest.StackFullyEmpty(b.g) {
		b.t.Fatal("the stack did not settle")
	}
}

func eachForecast(t *testing.T, body func(b *forecastTable)) {
	t.Helper()
	for _, c := range forecastCards() {
		t.Run(c.name, func(t *testing.T) { body(newForecastTable(t, c)) })
	}
}

func TestForecastOnlyInYourUpkeepOnceEachTurn(t *testing.T) {
	eachForecast(t, func(b *forecastTable) {
		effectstest.AdvanceToMainOf(b.t, b.g, 0)
		b.refused(b.card, "in your main phase")
		effectstest.AdvanceToStepOf(b.t, b.g, 1, game.StepUpkeep)
		b.refused(b.card, "in an opponent's upkeep")
		effectstest.AdvanceToStepOf(b.t, b.g, 0, game.StepUpkeep)
		b.must(b.card, "in your upkeep")
		b.refused(b.card, "with the first on the stack")
		b.resolve()
		b.refused(b.card, "after the first resolved")
		b.g = effectstest.RestoreThroughJSON(b.t, b.g)
		b.me, b.opp = b.g.Seats[0], b.g.Seats[1]
		b.refused(b.card, "restored in the same upkeep")
		effectstest.AdvanceToStepOf(b.t, b.g, 0, game.StepDraw)
		b.refused(b.card, "in your draw step")
		effectstest.AdvanceToStepOf(b.t, b.g, 1, game.StepUpkeep)
		effectstest.AdvanceToStepOf(b.t, b.g, 0, game.StepUpkeep)
		b.must(b.card, "in your next upkeep")
	})
}

// The card shows as the cost is paid, stays in the hand, and each card counts
// for itself: a second copy, and this one once it has left and come back (CR
// 400.7), have a use of their own.
func TestForecastRevealsTheCardAndCountsPerObject(t *testing.T) {
	eachForecast(t, func(b *forecastTable) {
		second := b.inHand()
		effectstest.AdvanceToMainOf(b.t, b.g, 0)
		effectstest.AdvanceToStepOf(b.t, b.g, 1, game.StepUpkeep)
		effectstest.AdvanceToStepOf(b.t, b.g, 0, game.StepUpkeep)
		known := func(id uuid.UUID) bool {
			for _, c := range b.me.Hand.Cards {
				if c.InstanceID == id {
					return c.IsKnownTo(b.opp.ID)
				}
			}
			b.t.Fatal("the card is not in the hand")
			return false
		}
		b.must(b.card, "the first copy")
		if !known(b.card) || known(second) {
			b.t.Fatalf("the opponent knows the revealed card: %v, the other copy: %v", known(b.card), known(second))
		}
		b.resolve()
		b.must(second, "the second copy")
		b.resolve()
		hand, grave := game.ZoneRef{Kind: game.ZoneHand, Owner: b.me.ID}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: b.me.ID}
		if err := b.g.MoveCardByID(hand, grave, b.card); err != nil {
			b.t.Fatal(err)
		}
		b.refused(b.card, "from the graveyard")
		if err := b.g.MoveCardByID(grave, hand, b.card); err != nil {
			b.t.Fatal(err)
		}
		b.must(b.card, "back in the hand")
		b.resolve()
		b.refused(b.card, "a second time as the new object")
	})
}
