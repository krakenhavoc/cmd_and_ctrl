package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// self_creature_died_10050.go — the "this creature" half of "whenever this
// creature or another <creature> dies" (#10050, trig156).

// selfDiedAsCreature reports the source itself dying: it went from the
// battlefield to a graveyard as a creature, as it last existed there
// (CR 700.4, CR 603.10a). A source that left as a noncreature didn't die.
// Its half of the row then sees only creatures leave, so the row can
// declare LeaveWatch.Creature.
func selfDiedAsCreature(ev game.Event, source *game.Card, g *game.Game) bool {
	if !CardDied(ev, source) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && LeftAsType(ev, c, "creature")
}
