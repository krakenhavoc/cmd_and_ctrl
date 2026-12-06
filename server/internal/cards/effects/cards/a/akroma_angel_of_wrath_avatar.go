package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Akroma, Angel of Wrath Avatar — Vanguard (MTGO Vanguard, hand +1, life +7):
//
//	"Whenever a creature you control enters, it gains two abilities chosen
//	 at random from among flying, first strike, trample, haste, protection
//	 from black, protection from red, and vigilance."
//
// A triggered ability of a vanguard (CR 902.7, ADR 0232). Two different
// abilities are drawn from the keyed pick stream (a restore replays them);
// the creature keeps them with no duration (CR 611.2a), for as long as it
// is that object (CR 400.7). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "eaa10dee-89da-43eb-b339-1cf59e488344",
		Name:         "Akroma, Angel of Wrath Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.CreatureEnteredUnderYourControl,
				"Akroma, Angel of Wrath Avatar — that creature gains two abilities chosen at random from among flying, first strike, trample, haste, protection from black, protection from red, and vigilance",
				akromaAvatarGrant),
		},
	})
}

var akromaAvatarPool = []string{"flying", "first strike", "trample", "haste", "protection from black", "protection from red", "vigilance"}

func akromaAvatarGrant(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	id := item.Trigger.Event.CardID
	if !effects.OnBattlefield(g, id) {
		return nil
	}
	ctx := effects.NewContext(g, item)
	pool := append([]string(nil), akromaAvatarPool...)
	var chosen []string
	for range 2 {
		i := g.ChooseIndexAtRandomForEffect(effects.RandomDraw(ctx), len(pool))
		chosen = append(chosen, pool[i])
		pool = append(pool[:i], pool[i+1:]...)
	}
	return effects.ScopedEffectFor{
		Target:   id,
		Mods:     []game.Mod{game.AddKeywordsMod(chosen...)},
		Duration: g.PinnedTo(game.IndefiniteDuration(), id),
		Label:    "Akroma, Angel of Wrath Avatar — it gains " + chosen[0] + " and " + chosen[1],
	}.Apply(ctx)
}
