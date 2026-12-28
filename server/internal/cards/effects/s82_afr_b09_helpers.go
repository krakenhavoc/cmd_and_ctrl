package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82AfrB09PackTactics is the shape of every pack tactics card (CR 207.2c: an
// ability word with no rules meaning of its own): "Whenever this creature
// attacks, if you attacked with creatures with total power 6 or greater this
// combat, <effect>". The total power is read as the attack is declared, and
// never again. The "if" (CR 603.4) is about the attack that was made, so it
// stays true whatever happens to the attackers: the set's release notes
// (2021-07-09) say the ability resolves even if they leave the battlefield or
// their total power falls below 6.
func S82AfrB09PackTactics(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return ev.CardID == source.InstanceID && ev.Actor == source.Controller &&
			PackTacticsAttackingPower(g, source.Controller) >= 6
	}, label, effect)
}
