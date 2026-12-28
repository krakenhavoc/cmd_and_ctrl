package testsm

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mana_and_life_payment_test.go — "you may pay {1} and 3 life" is one cost
// (#9749, CR 118.3): Ripples of Undeath, Zoraline, Miara and Purgatory.

const (
	manaLifeConfluenceOracle = "d0ee5bdc-2b69-4b73-9a20-ffcc18783b29"
	manaLifeZoralineOracle   = "5a775f50-20f8-4a8f-868c-8907305bfad6"
	manaLifeMiaraOracle      = "6895d7a2-264b-4731-9294-c02e1e220384"
	manaLifePurgatoryOracle  = "2fb8e100-58a1-4dc6-bc38-ad7f115e3e46"
)

type manaLifeCase struct {
	name, mana string
	exact      string // mana that pays it with none left
	life       int
	// oldKey is the branch a restore point from before #9749 names.
	oldKey string
	// ask stops with the offer open, or where it would be.
	ask func(t *testing.T, setup func(*game.Game, *game.Player)) *game.Game
	// bought reports whether what the cost buys happened.
	bought func(t *testing.T, g *game.Game) bool
}

func manaLifeCases() []manaLifeCase {
	return []manaLifeCase{
		{"Ripples of Undeath", "{1}", "{C}", 3, "pay-unless/ripples-of-undeath-take-one",
			func(t *testing.T, setup func(*game.Game, *game.Player)) *game.Game {
				g := effectstest.NewCatalogGame(t)
				me := g.Seats[0]
				effectstest.PushPermanentForTest(g, me.ID, "Ripples of Undeath", effectstest.RipplesOfUndeathOracle, "Enchantment")
				setup(g, me)
				effectstest.AdvanceToPrecombatMainOf(t, g, 0)
				effectstest.PassPriorityAroundTable(t, g)
				return g
			},
			func(_ *testing.T, g *game.Game) bool {
				return effectstest.LatestChooseCardsFor(g, g.Seats[0].ID) != nil
			}},
		{"Zoraline, Cosmos Caller", "{W}{B}", "{W}{B}", 2, "pay-unless/zoraline-cosmos-caller-return",
			func(t *testing.T, setup func(*game.Game, *game.Player)) *game.Game {
				g := effectstest.NewCatalogGame(t)
				me := g.Seats[0]
				effectstest.AdvanceToMain(t, g)
				relic := game.NewCard("Small Relic", me.ID)
				relic.TypeLine, relic.ManaCost = "Artifact", "{1}"
				me.Graveyard.PushTop(relic)
				setup(g, me)
				effectstest.EnterFromHand(t, g, me.ID, "Zoraline, Cosmos Caller", "Legendary Creature — Bat Cleric", manaLifeZoralineOracle)
				effectstest.PassPriorityAroundTable(t, g)
				return g
			},
			func(_ *testing.T, g *game.Game) bool {
				return effectstest.LatestPickTarget(g, g.Seats[0].ID) != nil
			}},
		{"Miara, Thorn of the Glade", "{1}", "{C}", 1, "pay-unless/miara-draw",
			func(t *testing.T, setup func(*game.Game, *game.Player)) *game.Game {
				g := effectstest.NewCatalogGame(t)
				me := g.Seats[0]
				me.Hand.Cards = nil
				miara := effectstest.PushCatalogPermanent(g, me.ID, "Miara, Thorn of the Glade", "Legendary Creature — Elf Scout", manaLifeMiaraOracle, false)
				setup(g, me)
				effectstest.KillCreature(t, g, me.ID, miara)
				effectstest.PassPriorityAroundTable(t, g)
				return g
			},
			func(_ *testing.T, g *game.Game) bool { return g.Seats[0].Hand.Size() == 1 }},
		{"Purgatory", "{4}", "{C}{C}{C}{C}", 2, "pay-unless/purgatory-return",
			func(t *testing.T, setup func(*game.Game, *game.Player)) *game.Game {
				g := effectstest.NewCatalogGame(t)
				me := g.Seats[0]
				effectstest.AdvanceToMain(t, g)
				effectstest.PushCatalogPermanent(g, me.ID, "Purgatory", "Enchantment", manaLifePurgatoryOracle, false)
				bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
				effectstest.KillCreature(t, g, me.ID, bear)
				effectstest.PassPriorityAroundTable(t, g)
				setup(g, me)
				effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
				effectstest.PassPriorityAroundTable(t, g)
				return g
			},
			func(_ *testing.T, g *game.Game) bool {
				return effectstest.CardsNamed(g, "My Bear", g.Seats[0].ID) == 1
			}},
	}
}

func manaLifeEmperion(g *game.Game, owner uuid.UUID) {
	effectstest.PushCatalogPermanent(g, owner, "Platinum Emperion", "Artifact Creature — Golem", effectstest.PlatinumEmperionOracle, false)
}

// manaLifePayMove is the enumerator's "pay" for the open offer, nil when it
// lists none.
func manaLifePayMove(t *testing.T, g *game.Game, chooser uuid.UUID) *legal.Move {
	t.Helper()
	for _, m := range legal.EnumerateFor(g, chooser) {
		var p struct {
			Apply *bool `json:"apply"`
		}
		if m.Kind == legal.KindChoice && json.Unmarshal(m.Params, &p) == nil && p.Apply != nil && *p.Apply {
			return &m
		}
	}
	return nil
}

func TestManaAndLifeAreOneOffer(t *testing.T) {
	for _, tc := range manaLifeCases() {
		t.Run(tc.name, func(t *testing.T) {
			g := tc.ask(t, func(*game.Game, *game.Player) {})
			me := g.Seats[0]
			ask := effectstest.PayUnlessFor(g, me.ID)
			if ask == nil {
				t.Fatal("no offer")
			}
			if ask.PayCost != tc.mana || ask.LifeCost != tc.life {
				t.Errorf("offer costs %q and %d life, want %q and %d", ask.PayCost, ask.LifeCost, tc.mana, tc.life)
			}
			if manaLifePayMove(t, g, me.ID) != nil {
				t.Error("paying is listed with no mana to pay with")
			}

			g = effectstest.RestoreRoundTrip(t, g, true)
			me = g.Seats[0]
			effectstest.FloatMana(t, g, me, tc.exact)
			move := manaLifePayMove(t, g, me.ID)
			if move == nil || move.Cost == nil || move.Cost.Life != tc.life {
				t.Errorf("listed move %+v, want one priced at %d life", move, tc.life)
			}
			view := protocol.ViewOfGameFor(g, me.ID.String()).PendingChoices
			if len(view) != 1 || view[0].LifeCost != tc.life || view[0].PayCost != tc.mana {
				t.Errorf("the client is not sent %q and %d life as the price", tc.mana, tc.life)
			}
			life := me.Life
			effectstest.AnswerPayUnless(t, g, me.ID, true)
			if me.Life != life-tc.life || me.ManaPool.Total() != 0 || !tc.bought(t, g) {
				t.Errorf("life %d -> %d, %d mana left, bought %v; want %d life, no mana, bought",
					life, me.Life, me.ManaPool.Total(), tc.bought(t, g), tc.life)
			}
		})
	}
}

// CR 119.8: a player who can't pay life can't pay the cost, so isn't asked.
func TestManaAndLifeIsNotOfferedUnderALifeLock(t *testing.T) {
	for _, tc := range manaLifeCases() {
		t.Run(tc.name, func(t *testing.T) {
			g := tc.ask(t, func(g *game.Game, me *game.Player) { manaLifeEmperion(g, me.ID) })
			if ask := effectstest.PayUnlessFor(g, g.Seats[0].ID); ask != nil {
				t.Errorf("offered %q to a player who can't pay life", ask.Reason)
			}
			if tc.bought(t, g) {
				t.Error("the cost wasn't paid and still bought something")
			}
		})
	}
}

// A lock that arrives while the offer is open takes no mana.
func TestManaAndLifeTakesNoManaWhenTheLifeFails(t *testing.T) {
	for _, tc := range manaLifeCases() {
		t.Run(tc.name, func(t *testing.T) {
			g := tc.ask(t, func(*game.Game, *game.Player) {})
			me := g.Seats[0]
			effectstest.FloatMana(t, g, me, "{W}{B}{B}{B}")
			manaLifeEmperion(g, me.ID)
			life := me.Life
			effectstest.AnswerPayUnless(t, g, me.ID, true)
			if me.ManaPool.Total() != 4 || me.Life != life || tc.bought(t, g) {
				t.Errorf("%d mana left, life %d -> %d, bought %v; want nothing paid or bought", me.ManaPool.Total(), life, me.Life, tc.bought(t, g))
			}
		})
	}
}

// Mana Confluence's own life comes on top of the 3: the move list and the
// answer agree on whether both can be paid, and a refusal takes neither.
func TestManaAndLifeCountsTheLifeTheManaCosts(t *testing.T) {
	ripples := manaLifeCases()[0]
	for _, tc := range []struct {
		life int
		pays bool
	}{
		{3, false},
		{4, false}, // the auto-tapper never pays a player's last life
		{5, true},
	} {
		var land uuid.UUID
		g := ripples.ask(t, func(g *game.Game, me *game.Player) {
			land = effectstest.PushCatalogPermanent(g, me.ID, "Mana Confluence", "Land", manaLifeConfluenceOracle, false)
			me.Life = tc.life
		})
		me := g.Seats[0]
		if effectstest.PayUnlessFor(g, me.ID) == nil {
			t.Fatalf("life %d: no offer", tc.life)
		}
		if listed := manaLifePayMove(t, g, me.ID) != nil; listed != tc.pays {
			t.Errorf("life %d: paying listed = %v, want %v", tc.life, listed, tc.pays)
		}
		effectstest.AnswerPayUnless(t, g, me.ID, true)
		want := tc.life
		if tc.pays {
			want = tc.life - 4
		}
		if me.Life != want || effectstest.B16Tapped(t, g, land) != tc.pays || ripples.bought(t, g) != tc.pays {
			t.Errorf("life %d -> %d (want %d), land tapped %v, bought %v; want both %v",
				tc.life, me.Life, want, effectstest.B16Tapped(t, g, land), ripples.bought(t, g), tc.pays)
		}
	}
}

// At exactly 4 life the player may still tap the land first and pay the last
// 3 (CR 119.4), so the offer stays open.
func TestManaAndLifeCanBePaidWithTheLandTappedByHand(t *testing.T) {
	ripples := manaLifeCases()[0]
	var land uuid.UUID
	g := ripples.ask(t, func(g *game.Game, me *game.Player) {
		land = effectstest.PushCatalogPermanent(g, me.ID, "Mana Confluence", "Land", manaLifeConfluenceOracle, false)
		me.Life = 4
	})
	me := g.Seats[0]
	if err := g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatal(err)
	}
	if c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceMana, me.ID); c != nil {
		if err := g.ResolveManaChoice(c.ID, me.ID, "B"); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	if me.Life != 0 {
		t.Errorf("life %d, want 0: 1 for the mana and 3 for the cost", me.Life)
	}
}

// A restore point from before #9749 holds an offer of the mana alone, whose
// paid branch still owes the life.
func TestAnOfferFromBeforeTheLifeJoinedItStillCostsTheLife(t *testing.T) {
	for _, tc := range manaLifeCases() {
		t.Run(tc.name, func(t *testing.T) {
			g := tc.ask(t, func(*game.Game, *game.Player) {})
			snap := g.CaptureSnapshot()
			for i := range snap.PendingChoices {
				snap.PendingChoices[i].LifeCost = 0
				snap.PendingChoices[i].PickThen = tc.oldKey
			}
			g = effectstest.RestoreRoundTripFrom(t, snap)
			me := g.Seats[0]
			effectstest.FloatMana(t, g, me, "{W}{B}{B}{B}")
			life := me.Life
			effectstest.AnswerPayUnless(t, g, me.ID, true)
			if me.Life != life-tc.life || !tc.bought(t, g) {
				t.Errorf("life %d -> %d, bought %v; want %d paid and bought", life, me.Life, tc.bought(t, g), tc.life)
			}
		})
	}
}

// The same old offer, when the life can't be paid any more: the mana is spent,
// nothing is bought, and it is not an engine error.
func TestAnOfferFromBeforeTheLifeJoinedItBuysNothingUnderALifeLock(t *testing.T) {
	for _, tc := range manaLifeCases() {
		t.Run(tc.name, func(t *testing.T) {
			g := tc.ask(t, func(*game.Game, *game.Player) {})
			snap := g.CaptureSnapshot()
			for i := range snap.PendingChoices {
				snap.PendingChoices[i].LifeCost = 0
				snap.PendingChoices[i].PickThen = tc.oldKey
			}
			g = effectstest.RestoreRoundTripFrom(t, snap)
			me := g.Seats[0]
			effectstest.FloatMana(t, g, me, "{W}{B}{B}{B}")
			manaLifeEmperion(g, me.ID)
			life, from := me.Life, len(g.Events)
			effectstest.AnswerPayUnless(t, g, me.ID, true)
			if me.Life != life || tc.bought(t, g) {
				t.Errorf("life %d -> %d, bought %v; want nothing", life, me.Life, tc.bought(t, g))
			}
			for _, ev := range g.Events[from:] {
				if ev.Kind == game.EventEffectError {
					t.Errorf("effect error: %s", ev.ErrorMsg)
				}
			}
		})
	}
}
