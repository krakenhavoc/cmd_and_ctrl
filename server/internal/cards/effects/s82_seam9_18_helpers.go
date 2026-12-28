package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_18_helpers.go — shared pieces of the GAP9 one-offs seam S9-18
// (combat; batch h030, #6479).

// WhenAnOpponentDefeatsThisControlPoint is a Control Point battle's "When
// an opponent defeats this, exile it, then put it onto the battlefield
// under that player's control" (Occupation of Kulrath, Occupation of
// Llanowar). The defeater is the player whose damage or effect removed
// the last defense counter (game.BattleDefeaterOf); the trigger fires
// only when that player is an opponent of the battle's controller. The
// effect runs after the CR 704.5v/w move has put the battle in its
// owner's graveyard: the card is exiled from there, then put onto the
// battlefield under the defeater's control, with `defense` defense
// counters when it is above zero ("with 4 defense counters") and its
// printed defense otherwise (CR 310.4b). A card that has left the
// graveyard by then stays where it is.
func WhenAnOpponentDefeatsThisControlPoint(label string, defense int) game.TriggeredAbility {
	return On(game.EventBattleDefeated, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if !Self(ev, source, game.Characteristic{}, g) {
			return false
		}
		return controlPointOpponent(g, source.Controller, game.BattleDefeaterOf(ev))
	}, label, func(g *game.Game, item *game.StackItem) error {
		battle := item.SourceCardID
		if item.Trigger == nil {
			return nil
		}
		who := game.BattleDefeaterOf(item.Trigger.Event)
		if !controlPointOpponent(g, item.Controller, who) {
			return nil
		}
		if z := g.FindCardZoneForEffect(battle); z == nil || z.Kind != game.ZoneGraveyard {
			return nil
		}
		if err := g.ExileCardForEffect(battle); err != nil {
			return nil
		}
		if defense > 0 {
			return g.ReturnFromExileWithCountersKeyedForEffect(battle, who, false, map[string]int{game.CounterDefense: defense}, game.KeyedTail{})
		}
		_, err := g.ReturnFromExileToBattlefieldForEffect(battle, who, false)
		return err
	})
}

// controlPointOpponent reports whether `who` is an opponent of `controller`
// still in the game.
func controlPointOpponent(g *game.Game, controller, who uuid.UUID) bool {
	if who == uuid.Nil || !g.IsOpponent(controller, who) {
		return false
	}
	p := g.PlayerByIDForEffect(who)
	return p != nil && !p.Eliminated
}

// Battlebond is "Battlebond (You may pair this creature with an unpaired
// battle you control when either enters the battlefield. They remain
// paired for as long as you control both of them.)" (Azra Matchthrower):
// two triggered abilities, as soulbond's are (CR 702.95a), pairing
// through game.PairBattlebondForEffect.
func Battlebond(cardName string) []game.TriggeredAbility {
	return []game.TriggeredAbility{
		WhenThisEntersIf(battlebondThisEntered, cardName+" — battlebond: pair it with an unpaired battle you control", battlebondPairThis),
		On(game.EventETB, battlebondBattleEntered, cardName+" — battlebond: pair it with the battle that entered", battlebondPairEntered),
	}
}

func battlebondThisEntered(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.CardID != source.InstanceID {
		return false
	}
	return len(battlebondBattles(g, source.Controller, source.InstanceID)) > 0
}

func battlebondBattleEntered(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := EnteredUnderYourControl(ev, source, g, true)
	if !ok || !c.IsBattle() {
		return false
	}
	return g.CanPairBattlebondForEffect(source.Controller, source.InstanceID, c.InstanceID)
}

// battlebondBattles is what `self` may be paired with now.
func battlebondBattles(g *game.Game, controller, self uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, id := range g.UnpairedBattlesForEffect(controller) {
		if g.CanPairBattlebondForEffect(controller, self, id) {
			out = append(out, id)
		}
	}
	return out
}

func battlebondPairThis(g *game.Game, item *game.StackItem) error {
	if SourceIsNewObject(g, item) {
		return nil
	}
	return battlebondAsk(g, item, "Battlebond — pair "+soulbondName(g, item.SourceCardID)+" with an unpaired battle you control?",
		battlebondBattles(g, item.Controller, item.SourceCardID))
}

func battlebondPairEntered(g *game.Game, item *game.StackItem) error {
	entered := item.Trigger.Event.CardID
	if !NewContext(g, item).TriggerSubjectHere(entered) || SourceIsNewObject(g, item) || !g.CanPairBattlebondForEffect(item.Controller, item.SourceCardID, entered) {
		return nil
	}
	return battlebondAsk(g, item, "Battlebond — pair "+soulbondName(g, item.SourceCardID)+" with "+soulbondName(g, entered)+"?",
		[]uuid.UUID{entered})
}

func battlebondAsk(g *game.Game, item *game.StackItem, question string, battles []uuid.UUID) error {
	if len(battles) == 0 {
		return nil
	}
	return ChoosePermanents{
		Question: question,
		Candidates: func(*game.Game, uuid.UUID) ([]uuid.UUID, int, int) {
			return battles, 0, 1
		},
		Keyed: battlebondPicked,
		Carry: []uuid.UUID{item.SourceCardID},
	}.Apply(NewContext(g, item))
}

// battlebondPicked pairs the battlebond creature (the run's carry) with
// the battle chosen, if both are still unpaired and the ability's
// controller still controls both. An on-disk key.
var battlebondPicked = RegisterPermanentsPick("battlebond/pair", PermanentsDef{
	ThenRun: func(ctx *Context, picked game.PromptedPicks, r game.RunDone) error {
		cards := picked.Cards()
		if len(cards) == 0 || len(r.Carry) == 0 {
			return nil
		}
		ctx.Game.PairBattlebondForEffect(ctx.Controller(), r.Carry[0], cards[0])
		return nil
	},
})

// PairedPermanentsHave is "As long as <this> is paired with a battle,
// each of those permanents has '<ability>'": PairedCreaturesHave's grant,
// read for a battlebond pair.
func PairedPermanentsHave(label string, keys ...string) game.StaticAbility {
	ab := GrantAbilities(pairedWithSource, keys...)
	ab.Label = label
	return ab
}

// WheneverThisIsDealtCombatDamage is "Whenever this permanent is dealt
// combat damage, <effect>": once for all the combat damage dealt to it at
// the same time (CR 510.2), however many sources dealt it.
func WheneverThisIsDealtCombatDamage(label string, effect Effect) game.TriggeredAbility {
	t := On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return ev.Combat && ev.Amount > 0 && ev.Target == source.InstanceID
	}, label, effect)
	t.OncePerBatch = true
	return t
}
