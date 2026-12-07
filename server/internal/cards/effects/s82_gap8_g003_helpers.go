package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g003_helpers.go — S82 GAP8 batch g003 (#6479): The Bus Runner's token.

// HourCounter is the counter kind The Bus Runner's Desert Vehicle counts down.
const HourCounter = "hour"

// DesertVehicleHourToken is The Bus Runner's "4/4 Desert Vehicle artifact land
// token with crew 2": it has "{T}: Add {C}" and "Whenever this token or a Gamer
// you control becomes tapped, remove an hour counter from this token. Then if it
// has no hour counters on it, each opponent loses 1 life, you gain 1 life, and
// put eight hour counters on this token." No token card was printed for it (see
// knownUnmatchedTokens): the template is what the card's own text says (owner
// answer Q18 (a)).
func DesertVehicleHourToken() game.Card { return TokenFromCatalog(printedDesertVehicleHourToken) }

// printedDesertVehicleHourToken is that token as PRINTED. Its slug is an
// on-disk identity and is never renamed.
func printedDesertVehicleHourToken() TokenTemplate {
	return TokenTemplate{
		Slug: "desert-vehicle-hour-counters",
		Card: game.Card{
			Name:      "Desert Vehicle",
			TypeLine:  "Token Artifact Land — Desert Vehicle",
			Power:     4,
			Toughness: 4,
		},
		Mana: []game.ManaAbilityShape{{
			TapCost:  true,
			Produced: "{C}",
			Label:    "{T}: Add {C}",
		}},
		Activated: []game.ActivatedAbilityShape{crewTokenAbility("Desert Vehicle", 2)},
		Triggered: []game.TriggeredAbility{
			OnAny([]game.EventKind{game.EventTapCard, game.EventAttack}, desertVehicleOrAGamerBecameTapped,
				"Desert Vehicle — remove an hour counter from this token; then if it has no hour counters, each opponent loses 1 life, you gain 1 life, and put eight hour counters on this token",
				desertVehicleHourTick),
		},
		Text: "Crew 2\n{T}: Add {C}.\nWhenever this token or a Gamer you control becomes tapped, remove an hour counter from this token. Then if it has no hour counters on it, each opponent loses 1 life, you gain 1 life, and put eight hour counters on this token.",
	}
}

// desertVehicleOrAGamerBecameTapped is "this token or a Gamer you control
// becomes tapped": a tap by any cost or effect (EventTapCard), or an attack that
// left the attacker tapped (a vigilance attacker did not become tapped), as the
// other became-tapped cards read it.
func desertVehicleOrAGamerBecameTapped(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	switch ev.Kind {
	case game.EventTapCard, game.EventAttack:
	default:
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok {
		return false
	}
	if ev.Kind == game.EventAttack && !c.Tapped {
		return false
	}
	if ev.CardID == source.InstanceID {
		return true
	}
	return c.Controller == source.Controller && c.IsCreature() && c.HasSubtype(source.TextSubtype("Gamer"))
}

// desertVehicleHourTick is the trigger's resolution, on the token only while it is
// still the object that triggered.
func desertVehicleHourTick(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id := item.SourceCardID
	if SourceIsNewObject(g, item) || !OnBattlefield(g, id) {
		return nil
	}
	if err := (AddCounter{Target: id, Kind: HourCounter, N: -1}).Apply(ctx); err != nil {
		return err
	}
	c, ok := g.LookupCardForEffect(id)
	if !ok || c.Counters[HourCounter] > 0 {
		return nil
	}
	if err := EachOpponentLosesLifeNow(g, item, 1); err != nil {
		return err
	}
	if err := (GainLife{Amount: 1}).Apply(ctx); err != nil {
		return err
	}
	return AddCounter{Target: id, Kind: HourCounter, N: 8}.Apply(ctx)
}

// desertVehicleEightHours puts the eight hour counters on the token a creation
// just made ("Put eight hour counters on it"). An on-disk key: never renamed,
// never reused.
var desertVehicleEightHours = CardTail("tail/gap8-g003-bus-runner-eight-hour-counters", func(ctx *Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := (AddCounter{Target: id, Kind: HourCounter, N: 8}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})

// CreateDesertVehicleWithHours is the Bus Runner's "create a 4/4 Desert Vehicle
// artifact land token with crew 2. Put eight hour counters on it."
func CreateDesertVehicleWithHours(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	return g.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: item.Controller,
		Source:     item.SourceCardID,
		Groups:     []game.TokenGroup{{Template: ctx.TextToken(DesertVehicleHourToken()), Count: 1}},
	}, ctx.ItemTail(desertVehicleEightHours))
}

// GoadTheFirstTarget is "goad target creature" for the item's controller: the
// first target still legal as the ability resolves (CR 608.2b), goaded until
// the controller's next turn (CR 701.15).
func GoadTheFirstTarget(g *game.Game, item *game.StackItem) error {
	id, ok := B16FirstLegalTargetCard(NewContext(g, item))
	if !ok {
		return nil
	}
	B33Goad(g, id, item.Controller)
	return nil
}
