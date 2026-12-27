package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gapB91FirstHistoricSpellThisTurn is "the first historic spell you cast each
// turn" as a spell filter (CR 700.6): the spell is historic and the caster
// cast no historic spell this turn. The cast tally is read, which counts each
// spell as it became cast (CR 601.2i) and does not hold the one being priced.
func GapB91FirstHistoricSpellThisTurn(g *game.Game, caster uuid.UUID, spell game.Card) bool {
	return B09IsHistoric(spell) && g.CastTallyFor(caster).Historic == 0
}

// gapB91ExileTheChosenTarget is "exile target <thing>" as a whole trigger body
// (Atraxi Warden's entry, Archon of Justice's death): the first target still
// legal as the ability resolves is exiled (CR 608.2b).
func GapB91ExileTheChosenTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return ExileTarget{Target: id}.Apply(ctx)
}
