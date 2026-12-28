package aiseat_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// play_or_cast_among_bot_test.go — #9256 through the real engine, enumerator
// and heuristic: the cards that offer their free casts as they resolve. The
// bot has to cast here or not at all, so each test wants the casts made, not
// only the prompt answered. One spell of each offer needs a target.

func botBolt() game.Card {
	return game.Card{Name: "Lightning Bolt", OracleID: "4457ed35-7c10-48c8-9776-456485fdf070", TypeLine: "Instant", ManaCost: "{R}"}
}

func botWurm() game.Card {
	return game.Card{Name: "Huge Wurm", TypeLine: "Creature — Wurm", ManaCost: "{7}{G}", Power: 8, Toughness: 8}
}

// botPush puts a card in a zone where every seat sees it. Without knowers the
// bot's view of it is blank, and it is priced as nothing in particular.
func botPush(g *game.Game, z *game.Zone, c game.Card) {
	c.AddKnowersAll(seatIDs(g))
	z.PushTop(c)
}

// botMain is a settled two-seat table in the active seat's main phase, with
// that seat's hand empty and a creature on the other side worth a Bolt.
func botMain(t *testing.T, seed uint64) (g *game.Game, me, opp *game.Player, theirs uuid.UUID) {
	t.Helper()
	g = newSettledTable(t, seed)
	me, opp = g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	advanceToStep(t, g, game.StepPrecombatMain)
	me.Hand.Cards = nil
	me.Command.Cards = nil
	theirs = uuid.New()
	botPush(g, g.Battlefield, game.Card{InstanceID: theirs, Name: "Their Bear", TypeLine: "Creature — Bear", Power: 3, Toughness: 3, Owner: opp.ID, Controller: opp.ID})
	return g, me, opp, theirs
}

// botBoltAims checks the Bolt is on the stack, aimed at `want`.
func botBoltAims(t *testing.T, g *game.Game, bolt, want uuid.UUID) {
	t.Helper()
	it := g.StackMeta[bolt]
	if it == nil {
		t.Error("the Bolt was not cast")
	} else if len(it.Targets) != 1 || it.Targets[0].ID != want {
		t.Errorf("the Bolt is aimed at %+v, want their creature", it.Targets)
	}
}

// botStack puts cards on top of p's library, the first of them on top.
func botStack(p *game.Player, cards ...game.Card) []uuid.UUID {
	ids := make([]uuid.UUID, len(cards))
	for i := len(cards) - 1; i >= 0; i-- {
		c := cards[i]
		c.InstanceID, c.Owner, c.Controller = uuid.New(), p.ID, p.ID
		ids[i] = c.InstanceID
		p.Library.PushTop(c)
	}
	return ids
}

// Improvisation Capstone: any number of spells from among the exiled cards.
func TestHeuristicCastsEveryGoodSpellOfAnAnyNumberOffer(t *testing.T) {
	g, me, _, theirs := botMain(t, 92561)
	ids := botStack(me, botBolt(), botWurm())
	spell := game.Card{InstanceID: uuid.New(), Name: "Improvisation Capstone", OracleID: "fd4f0315-567a-4cc5-bc7e-88a9d2cee910",
		TypeLine: "Sorcery — Lesson", ManaCost: "{5}{R}{R}", Owner: me.ID, Controller: me.ID}
	botPush(g, me.Hand, spell)
	if err := g.CastSpell(me.ID, spell.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	botPassUntilOwed(t, g, me.ID)
	taken := driveChoices(t, g, heuristic.New(), me.ID, 6)
	for i, id := range ids {
		if !g.Stack.Contains(id) {
			t.Errorf("spell %d was not cast: the bot took %v", i, taken)
		}
	}
	botBoltAims(t, g, ids[0], theirs)
	if g.ResolutionPaused() {
		t.Error("the resolution is still held")
	}
}

// With only its own creature on the battlefield, the bot does not aim the free
// Bolt at it (#9349).
func TestHeuristicSparesItsOwnCreatureFromAFreeBolt(t *testing.T) {
	g, me, _, bear := botMain(t, 92561)
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.InstanceID == bear {
			c.Owner, c.Controller = me.ID, me.ID
		}
	}
	ids := botStack(me, botBolt(), botWurm())
	spell := game.Card{InstanceID: uuid.New(), Name: "Improvisation Capstone", OracleID: "fd4f0315-567a-4cc5-bc7e-88a9d2cee910",
		TypeLine: "Sorcery — Lesson", ManaCost: "{5}{R}{R}", Owner: me.ID, Controller: me.ID}
	botPush(g, me.Hand, spell)
	if err := g.CastSpell(me.ID, spell.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	botPassUntilOwed(t, g, me.ID)
	taken := driveChoices(t, g, heuristic.New(), me.ID, 6)
	if !g.Stack.Contains(ids[1]) {
		t.Errorf("the creature was not cast: the bot took %v", taken)
	}
	if it := g.StackMeta[ids[0]]; it != nil && len(it.Targets) == 1 && it.Targets[0].ID == bear {
		t.Errorf("the bot aimed the Bolt at its own creature: it took %v", taken)
	}
	if g.ResolutionPaused() {
		t.Error("the resolution is still held")
	}
}

// Gix: a land and spells from among the exiled cards, in one offer.
func TestHeuristicPlaysTheLandAndCastsTheSpells(t *testing.T) {
	g, me, opp, theirs := botMain(t, 92562)
	ids := botStack(opp, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"}, botBolt(), botWurm())
	gix := uuid.New()
	botPush(g, g.Battlefield, game.Card{InstanceID: gix, Name: "Gix, Yawgmoth Praetor", OracleID: "928d977e-cff0-4e0e-83bb-16d73a754f35",
		TypeLine: "Legendary Creature — Phyrexian Praetor", Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	var fodder []uuid.UUID
	for range ids {
		c := game.Card{InstanceID: uuid.New(), Name: "Fodder", TypeLine: "Sorcery", ManaCost: "{2}", Owner: me.ID, Controller: me.ID}
		botPush(g, me.Hand, c)
		fodder = append(fodder, c.InstanceID)
	}
	for range 7 {
		me.ManaPool.AddMana(game.ManaToken{Color: "B"})
	}
	if err := g.ActivateCatalogAbility(me.ID, gix, 0, game.ActivateAbilityParams{XValue: len(ids), DiscardIDs: fodder,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	botPassUntilOwed(t, g, me.ID)
	taken := driveChoices(t, g, heuristic.New(), me.ID, 8)
	if !g.Battlefield.Contains(ids[0]) {
		t.Errorf("the land was not played: the bot took %v", taken)
	}
	for _, id := range ids[1:] {
		if !g.Stack.Contains(id) {
			t.Errorf("a spell was not cast: the bot took %v", taken)
		}
	}
	botBoltAims(t, g, ids[1], theirs)
	if g.ResolutionPaused() {
		t.Error("the resolution is still held")
	}
}

// Malcolm: the one discarded card.
func TestHeuristicCastsMalcolmsDiscardedCard(t *testing.T) {
	for _, card := range []game.Card{botBolt(), botWurm()} {
		t.Run(card.Name, func(t *testing.T) {
			g, me, opp, theirs := botMain(t, 92563)
			malcolm := uuid.New()
			botPush(g, g.Battlefield, game.Card{InstanceID: malcolm, Name: "Malcolm, Alluring Scoundrel", OracleID: "3bba3b36-f8d7-4fd6-892a-797226210b6e",
				TypeLine: "Legendary Creature — Siren Pirate", Power: 2, Toughness: 1, Owner: me.ID, Controller: me.ID,
				Counters: map[string]int{"chorus": 3}})
			card.InstanceID, card.Owner, card.Controller = uuid.New(), me.ID, me.ID
			botPush(g, me.Hand, card)
			advanceToStep(t, g, game.StepDeclareAttackers)
			if err := g.DeclareAttacker(malcolm, opp.ID); err != nil {
				t.Fatalf("DeclareAttacker: %v", err)
			}
			botPassUntilOwed(t, g, me.ID)
			var discard *game.PendingChoice
			for _, c := range g.PendingChoices {
				if c.Chooser == me.ID {
					discard = c
				}
			}
			if err := g.ResolveChooseCards(discard.ID, me.ID, []uuid.UUID{card.InstanceID}); err != nil {
				t.Fatalf("discard: %v (%+v)", err, discard)
			}
			botAnswersTheDoor(t, g, me.ID, game.MayCastKeywordFreeCast)
			if !g.Stack.Contains(card.InstanceID) {
				t.Error("the bot left a good free spell in the graveyard")
			}
			if card.Name == "Lightning Bolt" {
				botBoltAims(t, g, card.InstanceID, theirs)
			}
		})
	}
}
