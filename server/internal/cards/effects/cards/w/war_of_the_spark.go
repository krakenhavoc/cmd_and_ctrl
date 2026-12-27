package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// War of the Spark — Enchantment — Saga {3}{B}:
//
//	"(As this Saga enters and after your draw step, add a lore counter.
//	  Sacrifice after III.)
//	 I — Each player may put a planeswalker or Zombie card from War of
//	     the Spark from their hand or graveyard onto the battlefield.
//	 II — Sacrifice any number of creatures and/or planeswalkers. Each
//	      opponent sacrifices that many creatures and/or planeswalkers.
//	 III — Exile up to one target Bolas. Proliferate three times."
//
// "From War of the Spark" is the card's printing (S82 seam S7-10,
// game.Card.PrintedInSet("war")): the printing the deck names (ADR 0192).
// Chapter I asks each player in APNAP order, as Show and Tell does, and
// the chosen cards enter together, each under the player who put it.
// "Bolas" is a planeswalker type (CR 205.3j), so "target Bolas" is a
// permanent with that subtype. Chapter II's edict is the same ability,
// not a reflexive trigger: each opponent sacrifices as many as were
// sacrificed, which can be none.
func init() {
	const name = "War of the Spark"
	chapterTwo := effects.ChapterTrigger(2, effects.SagaChapterLabel(name, 2,
		"sacrifice any number of creatures and/or planeswalkers; each opponent sacrifices that many creatures and/or planeswalkers"),
		warOfTheSparkSacrifice)
	effects.Register(effects.Spec{
		OracleID:     "9bb259d0-09f6-4564-8cd1-73b4d0e5b4fc",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.ChapterTrigger(1, effects.SagaChapterLabel(name, 1,
				"each player may put a planeswalker or Zombie card from War of the Spark from their hand or graveyard onto the battlefield"),
				func(g *game.Game, item *game.StackItem) error {
					return warOfTheSparkAskNext(effects.NewContext(g, item), effects.ApnapPlayers(g), nil)
				}),
			effects.TriggerEdictOf(game.EdictOpponents, chapterTwo),
			effects.ChapterTriggerTargeting(3, effects.SagaChapterLabel(name, 3, "exile up to one target Bolas; proliferate three times"),
				effects.UpToOneTargetPermanent("up to one target Bolas", effects.HasSubtype("Bolas")),
				warOfTheSparkExileAndProliferate),
		},
	})
}

// warOfTheSparkCard is chapter I's "planeswalker or Zombie card from War
// of the Spark".
func warOfTheSparkCard() effects.CardPredicate {
	return effects.And(effects.Or(effects.Planeswalker(), effects.HasSubtype("Zombie")), effects.FromSet("war"))
}

// warOfTheSparkCandidates is what player may put: a matching card in
// their hand or graveyard.
func warOfTheSparkCandidates(g *game.Game, player uuid.UUID) []uuid.UUID {
	p := g.PlayerByIDForEffect(player)
	if p == nil {
		return nil
	}
	match := warOfTheSparkCard()
	var out []uuid.UUID
	for _, pile := range []*game.Zone{p.Hand, p.Graveyard} {
		if pile == nil {
			continue
		}
		for _, c := range pile.Cards {
			if match(g, player, c) {
				out = append(out, c.InstanceID)
			}
		}
	}
	return out
}

// warOfTheSparkAskNext asks the next player, APNAP, who has a candidate;
// once nobody is left it puts every pick onto the battlefield together.
func warOfTheSparkAskNext(ctx *effects.Context, order, picks []uuid.UUID) error {
	g, item := ctx.Game, ctx.Item
	for i, player := range order {
		candidates := warOfTheSparkCandidates(g, player)
		if len(candidates) == 0 {
			continue
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:     player,
			Source:      item.SourceCardID,
			Question:    "War of the Spark — you may put a planeswalker or Zombie card from War of the Spark from your hand or graveyard onto the battlefield",
			Destination: game.ChooseOntoBattlefield, // #8329
			Cards:       candidates,
			Min:         0,
			Max:         1,
			ThenKey:     warOfTheSparkPick,
			Carry:       effects.PackIDLists(order[i+1:], picks),
			Asked:       game.NewAskedItem(item),
		})
		return nil
	}
	entries := make([]game.BatchEntry, 0, len(picks))
	for _, id := range picks {
		z := g.FindCardZoneForEffect(id)
		if z == nil || (z.Kind != game.ZoneHand && z.Kind != game.ZoneGraveyard) {
			continue
		}
		entries = append(entries, game.BatchEntry{CardID: id, From: z.Kind})
	}
	if len(entries) == 0 {
		return nil
	}
	return g.PutOntoBattlefieldTogetherKeyedForEffect(entries, game.ZoneEntryOptions{PutByEnteringPlayer: true}, game.KeyedTail{})
}

// warOfTheSparkPick is one player's chapter-I pick answered. An on-disk
// key: never renamed, never reused.
var warOfTheSparkPick game.ChooseCardsThen

func init() {
	warOfTheSparkPick = effects.AskedPick("choose-cards/war-of-the-spark-pick", func(ctx *effects.Context, r game.CardsChosen) error {
		lists := effects.UnpackIDLists(r.Carry)
		for len(lists) < 2 {
			lists = append(lists, nil)
		}
		rest, picks := lists[0], lists[1]
		return warOfTheSparkAskNext(ctx, rest, append(append([]uuid.UUID(nil), picks...), r.Picked...))
	})
}

// creatureOrPlaneswalker is "creatures and/or planeswalkers".
func creatureOrPlaneswalker() effects.CardPredicate {
	return effects.Or(effects.Creature(), effects.Planeswalker())
}

// warOfTheSparkSacrifice is chapter II's first sentence: the controller
// chooses any number of their creatures and planeswalkers.
func warOfTheSparkSacrifice(g *game.Game, item *game.StackItem) error {
	match := creatureOrPlaneswalker()
	return effects.ChoosePermanents{
		Question: "War of the Spark — sacrifice any number of creatures and/or planeswalkers",
		Keyed:    warOfTheSparkSacrificed,
		Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
			var out []uuid.UUID
			for _, c := range g.BattlefieldCardsForEffect() {
				if c.Controller == of && match(g, of, c) {
					out = append(out, c.InstanceID)
				}
			}
			if len(out) == 0 {
				return nil, 0, 0
			}
			return out, 0, len(out)
		},
	}.Apply(effects.NewContext(g, item))
}

// warOfTheSparkSacrificed sacrifices the picks, then each opponent,
// APNAP from the active player, sacrifices that many creatures and/or
// planeswalkers. An on-disk key: never renamed, never reused.
var warOfTheSparkSacrificed = effects.RegisterPermanentsPick("prompt-run/war-of-the-spark-sacrifice", effects.PermanentsDef{
	Sacrifice: true,
	Then: func(ctx *effects.Context, picked game.PromptedPicks) error {
		n := picked.Count()
		if n == 0 {
			return nil
		}
		g, item := ctx.Game, ctx.Item
		var asks []uuid.UUID
		if seats := len(g.Seats); seats > 0 {
			start := g.Turn.ActiveSeat
			for i := 0; i < seats; i++ {
				p := g.Seats[g.SeatInTurnOrderForEffect(start, i)]
				if p == nil || p.Eliminated || !g.IsOpponent(item.Controller, p.ID) {
					continue
				}
				for k := 0; k < n; k++ {
					asks = append(asks, p.ID)
				}
			}
		}
		g.PlayersSacrificeForEffect(item.SourceCardID, asks,
			effects.SacrificeSpec("a creature or planeswalker", creatureOrPlaneswalker()), "Sacrifice a creature or planeswalker")
		return nil
	},
})

// warOfTheSparkExileAndProliferate is chapter III: exile the target Bolas
// if it is still legal, then proliferate three times, each asked once the
// one before it is answered.
func warOfTheSparkExileAndProliferate(g *game.Game, item *game.StackItem) error {
	if err := (effects.ExileChosenTarget{}).Apply(effects.NewContext(g, item)); err != nil {
		return err
	}
	return effects.ProliferateTimesKeyed(g, item.Controller, item.SourceCardID, 3)
}
