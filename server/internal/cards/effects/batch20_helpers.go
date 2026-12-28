package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// batch20_helpers.go — the shared bodies behind the card-coverage
// roadmap's batch 20 (#313, `edhrec_rank` 2133–2234). Own file per
// the #231 convention; every package-level name carries the b20
// prefix because other batches land beside this one.
//
// What is NOT here, because main already had it: "this permanent
// enters" is b06SelfETB, "a creature you control entered" is
// enteredUnderYourControl, the artifact count is
// b15ArtifactsControlled, the creature count is
// b04CreaturesControlled, "sacrifice an artifact" is
// b10SacrificeAnArtifact, the Zombie lord is TribalAnthem, the
// looter is lootOne, "target creature card in a graveyard" is
// targetCreatureInAnyGraveyard, the DMU dual and the Guildgate are
// rows in their cycle tables, and the 3/3 Beast / 2/2 Zombie /
// Treasure templates live in tokens.go.

// --- token templates ---------------------------------------------

// b20GolemToken is one of Triplicate Titan's three 3/3 colorless
// Golem artifact creatures, each carrying exactly one of the Titan's
// keywords.
func B20GolemToken(keyword string) game.Card {
	return game.Card{
		Name:      "Golem",
		TypeLine:  "Token Artifact Creature — Golem",
		Power:     3,
		Toughness: 3,
		Keywords:  []string{keyword},
	}
}

// --- trigger conditions ------------------------------------------

// b20LandPlayed reports whether ev is a land PLAY (CR 305.1) —
// Horn of Greed's "whenever a player plays a land" for any player,
// and the land half of Prosper's "whenever you play a card from
// exile". Since #1326 the engine stamps the distinction itself
// (Event.Played, CR 305.4) on the settled entry, from whichever zone
// it was played: hand, exile (an impulse grant) or a graveyard (a
// Crucible grant) all set it, and every "put" path — a fetchland, a
// reanimation, a flickered or returned land — leaves it false. No
// zone-origin guess and no land-drop-tally arithmetic needed any
// more; both are gone along with the ambiguity they could not always
// resolve (Horn of Greed's and Prosper's caveats).
func B20LandPlayed(ev game.Event, g *game.Game) bool {
	if ev.Kind != game.EventZoneMove || ev.NewZone != game.ZoneBattlefield || !ev.Played {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsLand()
}

// b20PlayedACardFromExile is Prosper's Pact Boon: the source's
// controller cast a spell from exile (EventCast stamps the origin in
// OldZone, the Appa shape) or played a land from exile
// (b20LandPlayed with an exile origin).
func B20PlayedACardFromExile(ev game.Event, source *game.Card, g *game.Game) bool {
	return ev.Actor == source.Controller && ACardWasPlayedFromExile(ev, g)
}

// aCardWasPlayedFromExile is the same read for ANY player — Rocco,
// Street Chef's "whenever a player plays a land from exile or casts a
// spell from exile" (#2559).
func ACardWasPlayedFromExile(ev game.Event, g *game.Game) bool {
	if ev.OldZone != game.ZoneExile {
		return false
	}
	return ev.Kind == game.EventCast || B20LandPlayed(ev, g)
}

// b20ArtifactEntered is Grinding Station's "whenever an artifact
// enters" — any artifact, under anyone's control, the Station itself
// included.
func B20ArtifactEntered(ev game.Event, g *game.Game) bool {
	if ev.Kind != game.EventETB || ev.CardID == uuid.Nil {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsArtifact()
}

// B20LandTappedForMana is Manabarbs' "whenever a player taps a land for
// mana": a mana ability of a land with {T} in its cost resolved and made
// mana (EventManaAbilityResolved, which the manual activation, the answered
// colour pick and the auto-tapper all announce). A mana ability with no {T}
// does not tap the land for mana, nor does one that made none: "To tap a
// land for mana is to activate one of that land's mana abilities that has
// {T} in its activation cost and produces mana as it resolves" (Burning
// Earth's 2013-07-01 ruling). A Gaea's Cradle with no creatures is not. A
// land the same cost sacrificed (Crystal Vein) was still tapped for
// mana, so it is read as it was on the battlefield.
func B20LandTappedForMana(ev game.Event, g *game.Game) bool {
	_, ok := LandTappedForMana(ev, g)
	return ok
}

// LandTappedForMana is B20LandTappedForMana with the land, as it was when
// it was tapped, for a trigger that reads more about it (Burning Earth's
// "nonbasic", Scald's "Island").
func LandTappedForMana(ev game.Event, g *game.Game) (game.Card, bool) {
	if ev.Actor == uuid.Nil {
		return game.Card{}, false
	}
	c, ok := g.PermanentTappedForManaForEffect(ev)
	return c, ok && c.IsLand()
}

// --- statics -----------------------------------------------------

// b20JetmirClause is one line of Jetmir, Nexus of Revels: "Creatures
// you control get +1/+0 and have <keyword> as long as you control
// <threshold> or more creatures." Two statics — the layer 7c bonus
// and the layer 6 grant — sharing one condition, read live on every
// recompute so the third creature entering (or the seventh leaving)
// moves the line at once. Jetmir counts himself, as printed.
func B20JetmirClause(threshold int, keyword string) []game.StaticAbility {
	applies := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target.IsCreature() && target.Controller == source.Controller &&
			B04CreaturesControlled(g, source.Controller) >= threshold
	}
	return []game.StaticAbility{
		{
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: applies,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Power++
			},
		},
		{
			Layer:     game.Layer6Ability,
			AppliesTo: applies,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				for _, k := range c.Abilities {
					if k == keyword {
						return
					}
				}
				c.Abilities = append(c.Abilities, keyword)
			},
		},
	}
}

// --- effect bodies -----------------------------------------------

// b20TutorOnETB is the Trinket Mage shape — "When this creature
// enters, you may search your library for a <pred> card, reveal it,
// put it into your hand, then shuffle" — for Fierce Empath and
// Tribute Mage. "You may" is the search prompt's decline; the pick is
// revealed and goes to hand.
func B20TutorOnETB(label, reason string, pred func(game.Card) bool) game.TriggeredAbility {
	return WhenThisEnters(label, func(g *game.Game, item *game.StackItem) error {
		return SearchLibrary{
			Player:    item.Controller,
			Predicate: pred,
			Dest:      game.ZoneHand,
			Limit:     1,
			Reveal:    true,
			Shuffle:   true,
			Optional:  true,
			Reason:    reason,
		}.Apply(NewContext(g, item))
	})
}

// b20ExileTopUntilEndOfNextTurn is Prosper's Mystic Arcanum: "exile
// the top card of your library. Until the end of your next turn, you
// may play that card." — b19ExileTopTwoUntilEndOfNextTurn (Reckless
// Impulse) generalised to N cards, and the same one-line duration
// since #945: ADR 0063's `UntilEndOfYourNextTurnDuration` is the
// printed clause, keyed on the controller's seat-turn count rather
// than on the shared round number. Every card that uses it exiles ONE
// card (Prosper, Cori Mountain Monastery, Gila Courser, Gundabad
// Opportunist), so it is an Effect as it stands.
func B20ExileTopUntilEndOfNextTurn(g *game.Game, item *game.StackItem) error {
	controller := item.Controller
	_, err := g.ExileTopWithPermissionForEffect(controller, controller, 1, game.CastPermission{
		Duration: g.UntilEndOfYourNextTurnDuration(controller),
	})
	return err
}

// b20EachPlayerDrawsAndGainsOne is Kwain's activation: each player MAY
// draw a card, then each player who drew gains 1 life. The question
// goes to each player in APNAP order (CR 101.4), eliminated seats
// skipped; each yes draws at once, and the life comes after the last
// answer. A player with no library may say yes (and loses to it,
// CR 704.5b) but did not draw a card, so gains nothing.
func B20EachPlayerDrawsAndGainsOne(g *game.Game, item *game.StackItem) error {
	return B20KwainAsk(NewContext(g, item), ApnapPlayers(g), nil)
}

func B20KwainAsk(ctx *Context, order, drew []uuid.UUID) error {
	if len(order) == 0 {
		for _, id := range drew {
			if err := (GainLife{Player: id, Amount: 1}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	}
	who, rest := order[0], order[1:]
	if p := ctx.Game.PlayerByIDForEffect(who); p == nil || p.Eliminated {
		return B20KwainAsk(ctx, rest, drew)
	}
	return MayChoice{
		Player:   who,
		Question: "Kwain, Itinerant Meddler — draw a card?",
		Draws:    1,
		Then:     B20KwainAnswer,
		// The players who have drawn so far, then the ones still to ask.
		Carry: append(append([]uuid.UUID(nil), drew...), rest...),
		Word:  strconv.Itoa(len(drew)),
	}.Apply(ctx)
}

// b20KwainAnswer is one player's answer to Kwain's "draw a card?": on a yes
// they draw (and are counted if they did), either way the next player is
// asked. The prompt carries the players who have drawn (the first Word of
// them) and the ones still to ask. Registered in init because the answer
// asks the next player through b20KwainAsk, which names it. Keyed (#4291).
var B20KwainAnswer game.ConfirmThen

func init() {
	B20KwainAnswer = MayAnswer("confirm/kwain-draw", func(ctx *Context, r game.ConfirmAnswer) error {
		n := WordInt(r)
		if n > len(r.Carry) {
			n = len(r.Carry)
		}
		drew, rest := append([]uuid.UUID(nil), r.Carry[:n]...), r.Carry[n:]
		if !r.Accepted {
			return B20KwainAsk(ctx, rest, drew)
		}
		who := r.Chooser
		p := ctx.Game.PlayerByIDForEffect(who)
		got := p != nil && p.Library != nil && p.Library.Size() > 0
		if err := (DrawCards{Player: who, N: 1}).Apply(ctx); err != nil {
			return err
		}
		if got {
			drew = append(drew, who)
		}
		return B20KwainAsk(ctx, rest, drew)
	})
}
