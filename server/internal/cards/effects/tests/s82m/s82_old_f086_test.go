package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 GAP7 batch f086 (#6479): the Hags of Alchemy Horizons: Baldur's Gate.
// Imoen, Chaotic Trickster was already on develop (the specialize family).

const (
	f086Torment   = "0c595dc4-3692-424e-8699-9e8e663b32cc"
	f086Duress    = "484e8e49-e604-4721-95a4-dd69eb11d4c6"
	f086Legion    = "040cbd08-7c8c-46c4-9ab6-d7ec0c43f9d2"
	f086Weakness  = "051333e4-a826-46e8-a46e-1571078112fc"
	f086MagesDoom = "0a0ea69d-6753-4222-8eee-d2bd73c7ff87"
	f086Nightmare = "4ddb6c2c-876e-4e7c-b97d-90dd3c52930f"
	f086Scoured   = "e6b3028c-5ad6-4802-a414-3084ec02786e"
	f086Syphoned  = "32a9dac0-247e-42d5-bfd3-465043515e12"
	f086Twisted   = "c28fcb1c-3234-4a2a-b43c-737b81219dc8"
	f086HagType   = "Creature — Hag Warlock"
)

func TestF086EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f086Torment:   "Hag of Ceaseless Torment",
		f086Duress:    "Hag of Dark Duress",
		f086Legion:    "Hag of Death's Legion",
		f086Weakness:  "Hag of Inner Weakness",
		f086MagesDoom: "Hag of Mage's Doom",
		f086Nightmare: "Hag of Noxious Nightmares",
		f086Scoured:   "Hag of Scoured Thoughts",
		f086Syphoned:  "Hag of Syphoned Breath",
		f086Twisted:   "Hag of Twisted Visions",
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

// f086ToUpkeep puts the Hag on the battlefield and walks to my upkeep, where its
// trigger is waiting to go on the stack.
func f086ToUpkeep(t *testing.T, g *game.Game, oracle, name string) uuid.UUID {
	t.Helper()
	hag := effectstest.B12Push(g, g.Seats[0].ID, name, f086HagType, oracle, 2, 2)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	return hag
}

func f086Upkeep(t *testing.T, g *game.Game, oracle, name string) uuid.UUID {
	t.Helper()
	hag := f086ToUpkeep(t, g, oracle, name)
	effectstest.PassPriorityAroundTable(t, g)
	return hag
}

func TestF086DeathsLegionMakesASkeletonEachUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	f086Upkeep(t, g, f086Legion, "Hag of Death's Legion")
	n := 0
	g.ReadSnapshot(func() {
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Name == "Skeleton" && c.IsToken() && c.Controller == g.Seats[0].ID {
				n++
			}
		}
	})
	if n != 1 {
		t.Errorf("%d Skeleton tokens, want 1", n)
	}
}

func TestF086SyphonedBreathDrains(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	f086ToUpkeep(t, g, f086Syphoned, "Hag of Syphoned Breath")
	before := effectstest.LifeOfOpponents(g)
	life := me.Life
	effectstest.PassPriorityAroundTable(t, g)
	for i, l := range effectstest.LifeOfOpponents(g) {
		if l != before[i]-2 {
			t.Errorf("opponent %d life %d, want %d", i, l, before[i]-2)
		}
	}
	if me.Life != life+2 {
		t.Errorf("life %d, want %d", me.Life, life+2)
	}
}

func TestF086TwistedVisionsScriesTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	f086Upkeep(t, g, f086Twisted, "Hag of Twisted Visions")
	c := effectstest.ScryChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no scry prompt")
	}
}

func TestF086DarkDuressMakesEachOpponentDiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	f086ToUpkeep(t, g, f086Duress, "Hag of Dark Duress")
	hands := map[uuid.UUID]int{}
	for _, p := range g.Seats[1:] {
		hands[p.ID] = p.Hand.Size()
	}
	effectstest.PassPriorityAroundTable(t, g)
	for i := 0; i < 6; i++ {
		for _, p := range g.Seats[1:] {
			if effectstest.DiscardChoiceFor(g, p.ID) != nil {
				effectstest.DiscardFromHand(t, g, p.ID)
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	for _, p := range g.Seats[1:] {
		if p.Hand.Size() != hands[p.ID]-1 {
			t.Errorf("%s hand %d, want %d", p.Name, p.Hand.Size(), hands[p.ID]-1)
		}
	}
}

func TestF086ScouredThoughtsMillsFiveThenExilesEachOpponentsGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	f086ToUpkeep(t, g, f086Scoured, "Hag of Scoured Thoughts")
	libs := map[uuid.UUID]int{}
	for _, p := range g.Seats[1:] {
		p.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Old Bones", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
		libs[p.ID] = p.Library.Size()
	}
	mine := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: mine, Name: "My Grave Card", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats[1:] {
		if got := p.Library.Size(); got != libs[p.ID]-5 {
			t.Errorf("%s library %d, want %d", p.Name, got, libs[p.ID]-5)
		}
		if got := p.Graveyard.Size(); got != 0 {
			t.Errorf("%s graveyard %d, want 0 (milled cards and old ones exiled)", p.Name, got)
		}
		exiled := 0
		for _, c := range g.Exile.Cards {
			if c.Owner == p.ID {
				exiled++
			}
		}
		if exiled != 6 {
			t.Errorf("%s has %d cards in exile, want 6", p.Name, exiled)
		}
	}
	if !me.Graveyard.Contains(mine) {
		t.Error("my own graveyard was exiled")
	}
}

func TestF086InnerWeaknessShrinksAnOpposingCreatureUntilMyNextTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	ogre := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 5, 5)
	mine := effectstest.B12Creature(g, g.Seats[0].ID, "My Bear", "Creature — Bear", 2, 2)
	effectstest.B12Push(g, g.Seats[0].ID, "Hag of Inner Weakness", f086HagType, f086Weakness, 2, 2)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	if effectstest.LatestPickTarget(g, g.Seats[0].ID) != nil {
		effectstest.PickTriggerTarget(t, g, g.Seats[0].ID, ogre)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, ogre); p != 3 || tough != 4 {
		t.Errorf("Their Ogre is %d/%d, want 3/4", p, tough)
	}
	if p, tough := effectstest.EffectivePTOf(t, g, mine); p != 2 || tough != 2 {
		t.Errorf("My Bear is %d/%d, want 2/2", p, tough)
	}
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if p, tough := effectstest.EffectivePTOf(t, g, ogre); p != 3 || tough != 4 {
		t.Errorf("on their own turn Their Ogre is %d/%d, want 3/4 still", p, tough)
	}
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	if p, tough := effectstest.EffectivePTOf(t, g, ogre); p != 5 || tough != 5 {
		t.Errorf("on my next turn Their Ogre is %d/%d, want 5/5", p, tough)
	}
}

func TestF086NoxiousNightmaresGivesMenaceToWarlocksIControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	hag := effectstest.B12Push(g, me.ID, "Hag of Noxious Nightmares", f086HagType, f086Nightmare, 2, 2)
	warlock := effectstest.B12Creature(g, me.ID, "Warlock", "Creature — Human Warlock", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Warlock", "Creature — Human Warlock", 1, 1)
	for id, want := range map[uuid.UUID]bool{hag: true, warlock: true, bear: false, theirs: false} {
		if got := effectstest.HasEffectiveKeyword(t, g, id, "menace"); got != want {
			t.Errorf("%v has menace = %v, want %v", id, got, want)
		}
	}
}

func TestF086MagesDoomGivesWardToWarlocksIControl(t *testing.T) {
	g, me, opp, _ := effectstest.WardTable(t, "Hag of Mage's Doom", f086HagType, f086MagesDoom)
	warlock := effectstest.PushCatalogPermanent(g, me.ID, "Warlock", "Creature — Human Warlock", "", false)
	for _, victim := range []uuid.UUID{effectstest.FindBattlefieldByName(g, "Hag of Mage's Doom"), warlock} {
		blade := effectstest.CastAtWardedCreature(t, g, opp, victim)
		life := opp.Life
		prompt := effectstest.PassUntilConfirmFor(t, g, opp.ID)
		if prompt == nil {
			t.Fatalf("no ward prompt for %v", victim)
		}
		if prompt.LifeCost != 2 {
			t.Errorf("ward asks %d life, want 2", prompt.LifeCost)
		}
		if err := g.ResolveConfirm(prompt.ID, opp.ID, false); err != nil {
			t.Fatalf("decline: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(victim) || !opp.Graveyard.Contains(blade) || opp.Life != life {
			t.Error("declining the ward must counter the spell and cost nothing")
		}
	}
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	effectstest.CastAtWardedCreature(t, g, opp, bear)
	if prompt := effectstest.PassUntilConfirmFor(t, g, opp.ID); prompt != nil {
		t.Error("a non-Warlock has ward")
	}
}

func TestF086CeaselessTormentAsksEachOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	f086ToUpkeep(t, g, f086Torment, "Hag of Ceaseless Torment")
	before := effectstest.LifeOfOpponents(g)
	effectstest.PassPriorityAroundTable(t, g)
	// Each opponent in turn is asked: lose 3 life (the first option) or pay.
	for i := 0; i < len(g.Seats)-1; i++ {
		var asked bool
		for _, p := range g.Seats[1:] {
			if effectstest.LatestOptionPickFor(g, p.ID) != nil {
				effectstest.AnswerOptionPick(t, g, p.ID, 0)
				asked = true
				break
			}
		}
		if !asked {
			t.Fatalf("opponent question %d was not asked", i)
		}
	}
	for i, l := range effectstest.LifeOfOpponents(g) {
		if l != before[i]-3 {
			t.Errorf("opponent %d life %d, want %d", i, l, before[i]-3)
		}
	}
}

func TestF086CeaselessTormentLetsAnOpponentDiscardInstead(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	f086ToUpkeep(t, g, f086Torment, "Hag of Ceaseless Torment")
	life := opp.Life
	hand := opp.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	// Walk the questions: seat 1 picks the discard (its third option), the rest lose life.
	for i := 0; i < len(g.Seats)-1; i++ {
		for _, p := range g.Seats[1:] {
			c := effectstest.LatestOptionPickFor(g, p.ID)
			if c == nil {
				continue
			}
			pick := 0
			if p.ID == opp.ID {
				for j, o := range c.PickOptions {
					if o.Label == "Discard a card" {
						pick = j
					}
				}
			}
			effectstest.AnswerOptionPick(t, g, p.ID, pick)
			break
		}
		if effectstest.DiscardChoiceFor(g, opp.ID) != nil {
			effectstest.DiscardFromHand(t, g, opp.ID)
		}
	}
	if opp.Life != life {
		t.Errorf("the discarding opponent lost life: %d -> %d", life, opp.Life)
	}
	if opp.Hand.Size() != hand-1 {
		t.Errorf("hand %d, want %d", opp.Hand.Size(), hand-1)
	}
}
