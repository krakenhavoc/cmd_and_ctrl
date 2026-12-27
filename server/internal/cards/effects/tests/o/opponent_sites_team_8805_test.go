package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// opponent_sites_team_8805_test.go — #8805: the sites that read a seat, an
// event's player, an owner or a restriction ask whether that player is an
// opponent (CR 102.3), so none of them counts a teammate. The clauses that
// print "another player" or "not your turn" still do.

// eachOtherSeat8805 runs `act` against every seat but the active one, each
// on a fresh table, at the three kinds of table. At the Emperor table a pair
// out of each other's range of influence (CR 801) is left out: neither can
// affect the other, opponent or not.
func eachOtherSeat8805(t *testing.T, act func(t *testing.T, g *game.Game, me, them *game.Player, theirs uuid.UUID)) {
	tables8732(t, func(t *testing.T, g *game.Game, _ map[uuid.UUID]uuid.UUID) {
		on := true
		patch := game.SettingsPatch{}
		switch {
		case len(g.Seats) == game.EmperorSeats:
			patch.Emperor = &on
		case g.TeamsInPlay():
			patch.TwoHeadedGiant = &on
		}
		mates := 0
		for i := 1; i < len(g.Seats); i++ {
			g, bears := table8732(t, len(g.Seats), patch)
			me := g.Seats[g.Turn.ActiveSeat]
			them := g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)]
			if !g.WithinInfluenceLocked(me.ID, them.ID) || !g.WithinInfluenceLocked(them.ID, me.ID) {
				continue
			}
			if g.AreTeammates(me.ID, them.ID) {
				mates++
			}
			act(t, g, me, them, bears[them.ID])
		}
		if g.TeamsInPlay() != (mates > 0) {
			t.Fatalf("%d teammates seen", mates)
		}
	})
}

// One row for the package: its answer keys register once.
var rhystic8805 = effects.RhysticTrigger("x", "test/8805-decline", "test/8805-draw")

type when8805 = func(game.Event, *game.Card, game.Characteristic, *game.Game) bool

func short8805(f func(game.Event, *game.Card, *game.Game) bool) when8805 {
	return func(ev game.Event, src *game.Card, _ game.Characteristic, g *game.Game) bool { return f(ev, src, g) }
}

// fires8805 reports whether the condition matches any event logged this
// turn from index `from` on.
func fires8805(g *game.Game, src *game.Card, from int, when when8805) bool {
	for _, ev := range g.EventsThisTurn()[from:] {
		if when(ev, src, game.Characteristic{}, g) {
			return true
		}
	}
	return false
}

func TestEventSitesSkipATeammate(t *testing.T) {
	eachOtherSeat8805(t, func(t *testing.T, g *game.Game, me, them *game.Player, theirs uuid.UUID) {
		opponent := g.IsOpponent(me.ID, them.ID)
		mine := bear8732(g, me.ID, 2)
		relic := uuid.New()
		g.WithWriteLock(func() {
			g.Battlefield.PushTop(game.Card{InstanceID: relic, Name: "Relic", TypeLine: "Artifact", Owner: them.ID, Controller: them.ID})
			them.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Old Bear", TypeLine: "Creature — Bear", Owner: them.ID})
			src := &game.Card{InstanceID: mine, Name: "Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID}
			check := func(name string, from int, when when8805, want bool) {
				t.Helper()
				if got := fires8805(g, src, from, when); got != want {
					t.Errorf("%s: seat %s (opponent: %v) fires %v, want %v", name, them.Name, opponent, got, want)
				}
			}
			at := func(act func() error) int {
				t.Helper()
				n := len(g.EventsThisTurn())
				if err := act(); err != nil {
					t.Fatal(err)
				}
				return n
			}

			n := at(func() error { return g.DealDamageToPlayerForEffect(mine, them.ID, 2) })
			check("dealt noncombat damage", n, effects.AnOpponentWasDealtNoncombatDamage, opponent)
			check("a source damaged an opponent", n, effects.SourceYouControlDamagedAnOpponent, opponent)
			check("a source damaged another player", n, effects.SourceYouControlDamagedAnotherPlayer, true)
			check("an opponent lost life", n, func(ev game.Event, src *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, ok := effects.B04OpponentLostLife(ev, src.Controller, g)
				return ok
			}, opponent)
			if got := effects.F154AnOpponentWasDealtDamageThisTurn(g, me.ID); got != opponent {
				t.Errorf("an opponent was dealt damage this turn: %v, want %v", got, opponent)
			}

			n = at(func() error { return g.DealDamageToPlayerForEffect(theirs, me.ID, 1) })
			check("a source an opponent controls damaged you", n, effects.ASourceAnOpponentControlsDealtDamageToYou, opponent)

			n = at(func() error { return g.DestroyPermanentForEffect(theirs) })
			check("a creature an opponent controls died", n, short8805(effects.B33OpponentsCreatureDied), opponent)
			check("the same, nontoken", n, short8805(effects.B33OpponentsNontokenCreatureDied), opponent)
			check("the same, the S82 row", n, effects.S82OldB100OpponentsCreatureDied, opponent)
			check("a card into an opponent's graveyard", n, effects.S82OldB256CardPutIntoAnOpponentsGraveyard, opponent)

			n = at(func() error { return g.DestroyPermanentForEffect(relic) })
			check("an artifact into an opponent's graveyard", n, short8805(effects.B38ArtifactPutIntoAnOpponentsGraveyard), opponent)
			check("an artifact an opponent controls died", n, effects.S82MomB14OpponentArtifactPutIntoGraveyard, opponent)

			for _, c := range []struct {
				name string
				ev   game.Event
				when when8805
			}{
				{"Rhystic Study's cast", game.Event{Kind: game.EventCast, Actor: them.ID, CardID: uuid.New()},
					rhystic8805.AppliesTo},
				{"a player attacked an opponent", game.Event{Kind: game.EventAttack, Actor: me.ID, CardID: mine, Target: them.ID},
					effects.SocB3APlayerAttackedYourOpponent},
				{"an attacker attacked an opponent", game.Event{Kind: game.EventAttack, Actor: me.ID, CardID: mine, Target: them.ID},
					effects.GapB195AnAttackerAttackedOneOfYourOpponents},
				{"your creature targeted by an opponent", game.Event{Kind: game.EventBecomesTarget, Actor: them.ID, CardID: mine},
					effects.MacoYourCreatureTargetedByAnOpponent},
				{"ward", game.Event{Kind: game.EventBecomesTarget, Actor: them.ID, CardID: mine, StackItemID: uuid.New()},
					effects.Ward(effects.WardMana("{2}"), "ward {2}").AppliesTo},
				{"an opponent made you discard", game.Event{Kind: game.EventDiscardCard, Actor: me.ID, Cause: game.MoveCauseEffect, CauseController: them.ID},
					effects.DiscardedByAnOpponent(false)},
			} {
				if got := c.when(c.ev, src, game.Characteristic{}, g); got != opponent {
					t.Errorf("%s: seat %s (opponent: %v) fires %v", c.name, them.Name, opponent, got)
				}
			}
		})
	})
}

func TestSeatWalksAndRestrictionsSkipATeammate(t *testing.T) {
	eachOtherSeat8805(t, func(t *testing.T, g *game.Game, me, them *game.Player, theirs uuid.UUID) {
		opponent := g.IsOpponent(me.ID, them.ID)
		grave := effectstest.PushGraveyardPermanent(them, "Relic", "Artifact", "{1}")
		g.WithWriteLock(func() {
			g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Island", TypeLine: "Basic Land — Island", Owner: them.ID, Controller: them.ID})
			g.Exile.PushTop(game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", Owner: them.ID})
			src := game.Card{InstanceID: uuid.New(), Name: "x", TypeLine: "Enchantment", Owner: me.ID, Controller: me.ID}
			card := game.Card{InstanceID: uuid.New(), Name: "Bolt", TypeLine: "Instant", Owner: them.ID, Controller: them.ID}
			in := func(ids []uuid.UUID, id uuid.UUID) bool {
				for _, x := range ids {
					if x == id {
						return true
					}
				}
				return false
			}
			item := &game.StackItem{ID: uuid.New(), Controller: me.ID}
			ctx := effects.NewContext(g, item)
			for _, c := range []struct {
				name      string
				got, want bool
			}{
				{"an opponent controls more lands", effects.AnOpponentHasMoreLands(g, me.ID), opponent},
				{"cards your opponents own in exile", len(effects.OldB305OpponentExileCards(g, me.ID)) == 1, opponent},
				{"a card an opponent owns", effects.OldB621OpponentOwns()(g, me.ID, card), opponent},
				{"an opponent's graveyard", in(g.SpecCandidatesForEffect(me.ID,
					effects.TargetCardInGraveyard("x", effects.OldB621OpponentOwns())).Cards, grave), opponent},
				{"an opponent has a card in their graveyard",
					effects.AnOpponentHasCardsInGraveyardAtLeast(1)(game.CostQuery{Game: g, Controller: me.ID}), opponent},
				{"an opponent's spell", effects.OpponentsSpell()(game.CostQuery{Game: g, Controller: them.ID, Source: src}), opponent},
				{"your opponents can't cast", effects.OpponentsCantCast("x", nil).Forbids(
					game.CastQuery{Game: g, Controller: them.ID, Card: card, Source: src}), opponent},
				{"your opponents can't target", effects.OpponentsCantTarget("x", nil).Forbids(
					game.TargetingQuery{Game: g, Controller: them.ID, Card: card, Source: src}), opponent},
				{"each opponent in turn order", in(effects.OpponentsInTurnOrderAfter(ctx, me.ID), them.ID), opponent},
				{"each other player in turn order", in(effects.OtherPlayersInTurnOrderAfter(ctx, me.ID), them.ID), true},
				{"choose an opponent", in(effects.Opponents.Seats(ctx, me.ID), them.ID), opponent},
				{"choose another player", in(effects.OtherPlayers.Seats(ctx, me.ID), them.ID), true},
				{"choose another player offers the chooser", in(effects.OtherPlayers.Seats(ctx, me.ID), me.ID), false},
				{"another target player", in(g.SpecCandidatesForEffect(me.ID,
					effects.TargetPlayer("x", effects.AnotherPlayer())).Players, them.ID), true},
				{"each other player", in(ctx.OtherPlayers(), them.ID), true},
				{"during each opponent's untap step", effects.UntapDuringEachOpponentsUntapStep("x", nil).AppliesTo(g, &src, them.ID), opponent},
				{"during each opponent's draw step", effects.DrawDuringEachOpponentsDrawStep("x", 1).AppliesTo(g, &src, them.ID), opponent},
				{"during each other player's untap step", effects.EachOtherPlayersUntapStep(g, &src, them.ID), true},
				// The active seat is me: is it an opponent's turn for them?
				{"during an opponent's turn", effects.DuringAnOpponentsTurn()(g, them.ID, uuid.Nil), opponent},
			} {
				if c.got != c.want {
					t.Errorf("%s: seat %s (opponent: %v) = %v, want %v", c.name, them.Name, opponent, c.got, c.want)
				}
			}
		})
	})
}

// Goading: "all creatures you don't control" (Disrupt Decorum) reaches a
// teammate's creature, "all creatures your opponents control" does not.
func TestGoadAllReadsTheirWords(t *testing.T) {
	for _, c := range []struct {
		name  string
		goad  func(*game.StackItem, *effects.Context) error
		mates bool
	}{
		{"you don't control", effects.GoadAllCreaturesYouDontControl, true},
		{"your opponents control", effects.GoadAllCreaturesYourOpponentsControl, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			eachOtherSeat8805(t, func(t *testing.T, g *game.Game, me, them *game.Player, theirs uuid.UUID) {
				g.WithWriteLock(func() {
					item := &game.StackItem{ID: uuid.New(), Controller: me.ID}
					if err := c.goad(item, effects.NewContext(g, item)); err != nil {
						t.Fatal(err)
					}
					b, _ := g.LookupCardForEffect(theirs)
					want := c.mates || g.IsOpponent(me.ID, them.ID)
					if got := len(b.Goads) > 0; got != want {
						t.Errorf("seat %s's creature goaded: %v, want %v", them.Name, got, want)
					}
				})
			})
		})
	}
}

// Syphon Soul prints "each other player": the teammate is dealt damage too.
func TestSyphonSoulReachesATeammate(t *testing.T) {
	tables8732(t, func(t *testing.T, g *game.Game, _ map[uuid.UUID]uuid.UUID) {
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.CastInPlace(t, g, me.ID, "Syphon Soul", "d47e55a6-7a16-4ed9-a94b-f1575588ee9e")
		effectstest.ResolveTopOfStack(t, g)
		g.WithWriteLock(func() {
			hit := map[uuid.UUID]bool{}
			for _, ev := range g.EventsThisTurn() {
				if ev.Kind == game.EventDealDamage {
					hit[ev.Target] = true
				}
			}
			for _, p := range g.Seats {
				if want := p.ID != me.ID && g.WithinInfluenceLocked(me.ID, p.ID); hit[p.ID] != want {
					t.Errorf("seat %s dealt damage: %v, want %v", p.Name, hit[p.ID], want)
				}
			}
		})
	})
}
