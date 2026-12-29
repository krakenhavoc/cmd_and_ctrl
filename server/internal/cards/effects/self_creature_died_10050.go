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

// ThisDiedAsCreature is "this creature dies" (#10050, trig165): ThisDied,
// for a source that went to a graveyard as a creature as it last existed
// (CR 700.4, CR 603.10a). The "this creature" half of a closure that also
// watches other creatures dying reads it, so the row can declare
// LeaveWatch.Creature.
func ThisDiedAsCreature(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return selfDiedAsCreature(ev, source, g)
}
