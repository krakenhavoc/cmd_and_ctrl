package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// graveyard_return_commander_test.go — #9411: a commander put from a graveyard
// into its owner's hand or library may go to the command zone instead
// (CR 903.9b), and the rest of the spell waits for the answer.

const (
	regrowthOracle         = "e6e4a8bd-5c40-4654-8de1-0da9afed90fd"
	learnFromThePastOracle = "f325fd7a-dcae-4892-adf5-de9893a23ac5"
	vengefulRebirthOracle  = "522297b1-493a-4c62-a82a-3017c44183e8"
)

func graveyardCard(p *game.Player, name string, commander bool) uuid.UUID {
	id := uuid.New()
	p.Graveyard.PushTop(game.Card{
		InstanceID: id, Name: name, TypeLine: "Legendary Creature — Elf", ManaCost: "{2}{G}",
		Power: 3, Toughness: 3, Owner: p.ID, Controller: p.ID, IsCommander: commander,
	})
	return id
}

// wantCommanderAt checks the commander is in the command zone when its owner
// took the offer, and in `other` when they did not.
func wantCommanderAt(t *testing.T, g *game.Game, id uuid.UUID, home bool, other game.ZoneKind) {
	t.Helper()
	want := other
	if home {
		want = game.ZoneCommand
	}
	g.WithWriteLock(func() {
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != want {
			t.Errorf("home=%v: the commander is in %+v, want %s", home, z, want)
		}
	})
}

func TestRegrowthOnACommanderOffersTheCommandZone(t *testing.T) {
	for _, home := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		cmdr := graveyardCard(me, "Boss", true)
		effectstest.CastCatalogSpell(t, g, "Regrowth", "Sorcery", regrowthOracle,
			[]game.TargetRef{{Kind: game.TargetCard, ID: cmdr}})
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerOptional(t, g, me, home)
		wantCommanderAt(t, g, cmdr, home, game.ZoneHand)
	}
}

// Every card returns, each of two commanders is asked about, and "exile
// Praetor's Counsel" and "no maximum hand size" follow the answers.
func TestPraetorsCounselAsksForEachCommander(t *testing.T) {
	for _, home := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		first, plain, second := graveyardCard(me, "Boss", true), graveyardCard(me, "Elf", false), graveyardCard(me, "Partner", true)
		spell := effectstest.CastCatalogSpell(t, g, "Praetor's Counsel", "Sorcery", praetorsCounselOracle, nil)
		effectstest.PassPriorityAroundTable(t, g)
		for i := 0; i < 2; i++ {
			if g.Exile.Contains(spell) || me.MaxHandSize == game.NoMaxHandSize {
				t.Errorf("home=%v: the spell went on before answer %d", home, i+1)
			}
			effectstest.AnswerOptional(t, g, me, home)
		}
		wantCommanderAt(t, g, first, home, game.ZoneHand)
		wantCommanderAt(t, g, second, home, game.ZoneHand)
		if !me.Hand.Contains(plain) {
			t.Errorf("home=%v: the other card is not in hand", home)
		}
		if !g.Exile.Contains(spell) || me.MaxHandSize != game.NoMaxHandSize {
			t.Errorf("home=%v: exiled %v, max hand size %d", home, g.Exile.Contains(spell), me.MaxHandSize)
		}
	}
}

// "Shuffle their graveyard into their library", then draw: the draw waits.
func TestShuffleGraveyardInThenDrawWaitsForTheCommander(t *testing.T) {
	for _, home := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		cmdr, plain := graveyardCard(me, "Boss", true), graveyardCard(me, "Elf", false)
		effectstest.CastCatalogSpell(t, g, "Learn from the Past", "Instant", learnFromThePastOracle,
			[]game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}})
		hand := me.Hand.Size()
		effectstest.PassPriorityAroundTable(t, g)
		if me.Hand.Size() != hand {
			t.Errorf("home=%v: the card was drawn before the answer", home)
		}
		effectstest.AnswerOptional(t, g, me, home)
		if me.Hand.Size() != hand+1 {
			t.Errorf("home=%v: hand %d after the answer, want %d", home, me.Hand.Size(), hand+1)
		}
		if me.Graveyard.Contains(cmdr) || me.Graveyard.Contains(plain) {
			t.Errorf("home=%v: a card is still in the graveyard", home)
		}
		if home != me.Command.Contains(cmdr) {
			t.Errorf("home=%v: in the command zone %v", home, me.Command.Contains(cmdr))
		}
	}
}

// "If you return a nonland card to your hand this way": one put into the
// command zone was not, so no damage is dealt.
func TestVengefulRebirthCountsOnlyACardThatReachedTheHand(t *testing.T) {
	for _, home := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, foe := g.Seats[0], g.Seats[1]
		cmdr := graveyardCard(me, "Boss", true)
		effectstest.CastCatalogSpell(t, g, "Vengeful Rebirth", "Sorcery", vengefulRebirthOracle, []game.TargetRef{
			{Kind: game.TargetCard, ID: cmdr}, {Kind: game.TargetPlayer, ID: foe.ID}})
		life := foe.Life
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerOptional(t, g, me, home)
		want := life - 3
		if home {
			want = life
		}
		if foe.Life != want {
			t.Errorf("home=%v: life %d, want %d", home, foe.Life, want)
		}
		wantCommanderAt(t, g, cmdr, home, game.ZoneHand)
	}
}

// An ordinary card asks nobody, and the damage still follows its return.
func TestVengefulRebirthDealsDamageForAnOrdinaryCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, foe := g.Seats[0], g.Seats[1]
	card := graveyardCard(me, "Elf", false)
	effectstest.CastCatalogSpell(t, g, "Vengeful Rebirth", "Sorcery", vengefulRebirthOracle, []game.TargetRef{
		{Kind: game.TargetCard, ID: card}, {Kind: game.TargetPlayer, ID: foe.ID}})
	life := foe.Life
	effectstest.PassPriorityAroundTable(t, g)
	if foe.Life != life-3 || !me.Hand.Contains(card) {
		t.Errorf("life %d, want %d; in hand %v", foe.Life, life-3, me.Hand.Contains(card))
	}
}

// A commander with dredge: the replaced draw is finished either way.
func TestDredgingACommanderOffersTheCommandZone(t *testing.T) {
	for _, home := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		imp := effectstest.GyCardWithOracle(me, "Stinkweed Imp", "Creature — Imp", effectstest.StinkweedImpOracle)
		me.Graveyard.Cards[me.Graveyard.Size()-1].IsCommander = true
		library := me.Library.Size()
		effectstest.DrawN(g, me, 2)
		effectstest.AnswerOptional(t, g, me, true) // dredge
		effectstest.AnswerOptional(t, g, me, home)
		wantCommanderAt(t, g, imp, home, game.ZoneHand)
		if got := me.Library.Size(); got != library-6 {
			t.Errorf("home=%v: library %d, want %d (five milled, then the second draw)", home, got, library-6)
		}
	}
}
