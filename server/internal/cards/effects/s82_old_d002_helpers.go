package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d002_helpers.go — S82 gap batch d002 (Torment, #5612).

// S82OldD002VandalUpkeep is Cephalid Vandal's "At the beginning of your upkeep,
// put a shred counter on this creature. Then mill a card for each shred counter
// on this creature": the counter first, then the count read as it is now.
func S82OldD002VandalUpkeep(g *game.Game, item *game.StackItem) error {
	if !SourceIsStillThisPermanent(g, item) {
		return nil
	}
	ctx := NewContext(g, item)
	if err := (AddCounter{Target: item.SourceCardID, Kind: "shred", N: 1}).Apply(ctx); err != nil {
		return err
	}
	c, ok := g.LookupCardForEffect(item.SourceCardID)
	if !ok {
		return nil
	}
	return MillCards{N: c.Counters["shred"]}.Apply(ctx)
}

// S82OldD002FirecatFlips is Crazed Firecat's "flip a coin until you lose a flip.
// Put a +1/+1 counter on this creature for each flip you won": one called flip
// at a time, each won flip asking the next, and the first lost flip ending the
// chain and putting the counters on the Firecat (if it is still the permanent
// the trigger came from).
func S82OldD002FirecatFlips(question string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if item.Controller == uuid.Nil {
			return nil
		}
		s82OldD002FirecatFlip(g, item.Controller, item.SourceCardID, question, 0, game.NewAskedItem(item))
		return nil
	}
}

func s82OldD002FirecatFlip(g *game.Game, flipper, source uuid.UUID, question string, wins int, asked *game.AskedItem) {
	g.FlipCoinForEffect(game.CoinFlipSpec{
		Flipper:  flipper,
		Source:   source,
		Question: question,
		Wins:     wins,
		ThenKey:  s82OldD002FirecatFlipped,
		Words:    []string{question},
		Asked:    asked,
	})
}

// s82OldD002FirecatFlipped is the settled call: a won flip asks the next, the
// first lost one puts the counters on. An on-disk key, registered in init
// because its body queues itself.
var s82OldD002FirecatFlipped game.CoinFlipThen

func init() {
	s82OldD002FirecatFlipped = CoinFlipThen("coin-flip/s82-old-d002-crazed-firecat", func(ctx *Context, r game.CoinFlipped) error {
		if WonFirstFlip(r) {
			s82OldD002FirecatFlip(ctx.Game, r.Flipper, r.Source, CarriedWord(r.Words, 0), r.Wins+1, game.NewAskedItem(r.Asked))
			return nil
		}
		if r.Wins == 0 || ctx.Item == nil || !SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
			return nil
		}
		return AddCounter{Target: ctx.Source(), Kind: game.CounterPlusOne, N: r.Wins}.Apply(ctx)
	})
}

// S82OldD002CleansingMeditation is "Destroy all enchantments. Threshold — If
// there are seven or more cards in your graveyard, instead destroy all
// enchantments, then return all cards in your graveyard destroyed this way to
// the battlefield." Threshold is read as the spell resolves, before anything is
// destroyed.
func S82OldD002CleansingMeditation(_ *game.StackItem, ctx *Context) error {
	d := DestroyAllMatching{Match: Enchantment()}
	if FraThresholdMet(ctx.Game, ctx.Controller()) {
		d.ThenTail = ctx.Tail(S82OldD002CleansingMeditationReturn)
	}
	return d.Apply(ctx)
}

// S82OldD002CleansingMeditationReturn is the "then": the destroyed permanents
// that are now cards in the spell's controller's graveyard (a token is gone, a
// card that was exiled or went elsewhere instead was not destroyed, and a card
// in another player's graveyard is not "your graveyard") enter the battlefield
// together. An on-disk key.
var S82OldD002CleansingMeditationReturn = MassTail("mass/s82-old-d002-cleansing-meditation-return",
	func(ctx *Context, swept []game.Card, _ int) error {
		p := ctx.PlayerByID(ctx.Controller())
		if p == nil || p.Graveyard == nil {
			return nil
		}
		var ids []uuid.UUID
		for _, c := range swept {
			if c.IsToken() {
				continue
			}
			for _, gc := range p.Graveyard.Cards {
				if gc.InstanceID == c.InstanceID {
					ids = append(ids, c.InstanceID)
					break
				}
			}
		}
		if len(ids) == 0 {
			return nil
		}
		return ReturnFromGraveyardTogether{Targets: ids}.Apply(ctx)
	})

// S82OldD002DawnOfTheDeadReanimate is Dawn of the Dead's second upkeep trigger
// body: the still-legal target creature card returns to the battlefield, gains
// haste until end of turn, and is exiled at the beginning of the next end step.
func S82OldD002DawnOfTheDeadReanimate(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	var id uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			id = t.ID
			break
		}
	}
	if id == uuid.Nil {
		return nil
	}
	if err := (ReturnFromGraveyard{Target: id, Dest: game.ZoneBattlefield}).Apply(ctx); err != nil {
		return err
	}
	if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneBattlefield {
		return nil
	}
	if err := (GrantKeywordUntilEOT{
		Target:   id,
		Keywords: []string{"haste"},
		Label:    "Dawn of the Dead — the returned creature gains haste until end of turn",
	}).Apply(ctx); err != nil {
		return err
	}
	return ScheduleDelayedTrigger{
		Label: "Dawn of the Dead — exile the returned creature",
		Cards: []uuid.UUID{id},
		Body:  ExileListedCardsBody,
	}.Apply(ctx)
}
