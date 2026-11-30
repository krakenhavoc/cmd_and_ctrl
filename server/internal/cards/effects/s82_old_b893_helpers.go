package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Arabian Nights, S82 OLD batch 893 (#5641): the helpers more than one card of the
// batch reads, or that a card needs registered as an on-disk key.

// S82OldB893ControlsNontokenPermanentOfColor reports whether `player` controls a nontoken
// permanent that is `color` ("W", "U", ...), read through the layered colours (Jihad).
func S82OldB893ControlsNontokenPermanentOfColor(g *game.Game, player uuid.UUID, color string) bool {
	color = strings.ToUpper(color)
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller != player || c.IsToken() {
			continue
		}
		for _, col := range c.EffectiveColors() {
			if strings.ToUpper(col) == color {
				return true
			}
		}
	}
	return false
}

// S82OldB893UntapPerCreature is "At the beginning of each player's upkeep, that player may choose
// any number of tapped <creatures> they control and pay <cost> for each creature chosen this way.
// If the player does, untap those creatures" (Magnetic Mountain): the player whose upkeep it is
// picks any number of their matching tapped creatures, then pays the sum as one payment.
type S82OldB893UntapPerCreature struct {
	name, perCreature string
	match             CardPredicate
	chosen            game.ChooseCardsThen
	untap             game.PayUnlessElse
}

// NewS82OldB893UntapPerCreature registers the two keyed continuations under keyBase.
// Call it once, from a package-level var.
func NewS82OldB893UntapPerCreature(keyBase, name, perCreature string, match CardPredicate) *S82OldB893UntapPerCreature {
	u := &S82OldB893UntapPerCreature{name: name, perCreature: perCreature, match: match}
	u.untap = PayUnlessBranches("pay-unless/"+keyBase+"-untap",
		func(ctx *Context, ans game.PayUnlessAnswer) error {
			for _, id := range ans.Carry {
				if err := (UntapTarget{Target: id}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		}, nil)
	u.chosen = AskedPick("choose-cards/"+keyBase+"-untap", func(ctx *Context, r game.CardsChosen) error {
		if len(r.Picked) == 0 {
			return nil
		}
		return MayPay{
			Chooser:  r.Chooser,
			Cost:     strings.Repeat(u.perCreature, len(r.Picked)),
			Question: u.name + " — pay " + u.perCreature + " for each chosen creature to untap them?",
			Then:     u.untap,
			Carry:    r.Picked,
		}.Apply(ctx)
	})
	return u
}

// Trigger is the upkeep trigger, for any player's upkeep.
func (u *S82OldB893UntapPerCreature) Trigger(label string) game.TriggeredAbility {
	return AtEachUpkeep(label, func(g *game.Game, item *game.StackItem) error {
		player := TriggeringActor(item)
		if player == uuid.Nil {
			return nil
		}
		var tapped []uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller == player && c.Tapped && u.match(g, player, c) {
				tapped = append(tapped, c.InstanceID)
			}
		}
		if len(tapped) == 0 {
			return nil
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  player,
			Source:   item.SourceCardID,
			Question: u.name + " — choose any number of tapped creatures you control to untap (" + u.perCreature + " for each)",
			Cards:    tapped,
			Min:      0,
			Max:      len(tapped),
			ThenKey:  u.chosen,
			LiveZone: game.ZoneBattlefield,
			Asked:    game.NewAskedItem(item),
		})
		return nil
	})
}

// S82OldB893WindCounters is how many wind counters the Cyclone has: the permanent's own while it is
// on the battlefield, its last-known count once it has left (CR 608.2h).
func S82OldB893WindCounters(g *game.Game, id uuid.UUID) int {
	if c, ok := BattlefieldCardForEffect(g, id); ok {
		return c.Counters["wind"]
	}
	return g.LastKnownCountersForEffect(id)["wind"]
}

// S82OldB893ChosenPlayerAndColor is what "As this enchantment enters, choose a color and an
// opponent" left on the permanent (Jihad): the chosen player and colour, and whether both were made.
func S82OldB893ChosenPlayerAndColor(g *game.Game, source *game.Card) (uuid.UUID, string, bool) {
	player := g.ChosenPlayerOf(source.InstanceID)
	color := g.ChosenColorOf(source.InstanceID)
	return player, color, player != uuid.Nil && color != ""
}

// S82OldB893ChooseColorAndOpponentAsEnters is "As this enchantment enters, choose a color and an
// opponent": the colour first, then the opponent, both stored on the permanent (Jihad).
func S82OldB893ChooseColorAndOpponentAsEnters(name string) func(*game.Card, *Context) error {
	askColor := ChooseColorAsEnters(game.ColorForFilter, name)
	askPlayer := ChoosePlayerAsEnters(name, Opponents)
	return func(card *game.Card, ctx *Context) error {
		if err := askColor(card, ctx); err != nil {
			return err
		}
		return askPlayer(card, ctx)
	}
}
