package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f275_helpers.go — GAP7 batch f275 (#6479).

// CreateTokenCopyOfRandomOneOf is "choose one of the following cards at random
// and create a token that's a copy of it" (The Scholar of Seas, The Wise
// Sable): one of `oracleIDs` is drawn from the keyed pick stream (ADR 0054, so
// an undo or a restore replays the same card), its printed template is read
// from the catalog, as Princess Snowfall's Seven Dwarves is, and the
// controller gets a token with those printed values (CR 707.2). The
// named cards are catalog cards, so the token's abilities all work. With no
// card pool installed (a bare engine) or an id the catalog lacks, nothing is
// created.
func CreateTokenCopyOfRandomOneOf(ctx *Context, oracleIDs []string) error {
	if game.CatalogCardPool == nil || len(oracleIDs) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(oracleIDs))
	for _, o := range oracleIDs {
		ids = append(ids, uuid.MustParse(o))
	}
	pick := ctx.Game.ChooseAtRandomForEffect(RandomDraw(ctx), ids, 1)[0]
	tmpl, ok := game.CatalogCardPool.CatalogCardTemplate(pick.String())
	if !ok {
		return nil
	}
	return CreateTokenCopies(ctx, ctx.Controller(), TokenCopyTemplateFromCard(tmpl), 1)
}
