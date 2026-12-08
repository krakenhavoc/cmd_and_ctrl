package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// upgrade.go — Upgrade (Mystery Booster 2 playtest, S82 GAP10 seam S10-12,
// ADR 0235, #6479): "This creature enters covering another artifact you
// control. If it can't, exile it. Ignore the artifact it's covering.
// Anywhere this card goes, cards underneath it also go. It has haste."
//
// "Enters covering" is an as-enters choice (CR 614.1c, ADR 0170): the
// entering creature's controller names another artifact they control while
// the entry is paused, and that artifact goes underneath the creature
// (game.CoverWithForEffect: it leaves the battlefield for the pile with no
// zone change a rule sees, so every rule ignores it). The pile then rides
// every zone change of the card (Card.Underneath). With no other artifact to
// cover, the replacement's decline branch exiles the creature instead of
// letting it enter. The haste is the card's PrintedKeywords.

// Upgrade is the replacement row for one card's upgrade.
func Upgrade(name string) game.ReplacementEffect {
	r := AsEntersChoosePermanents(name,
		name+" — upgrade: it enters covering another artifact you control",
		&game.EntryCardChoice{
			Action:  game.EntryCardChoose,
			Matches: func(c game.Card) bool { return c.IsArtifact() },
			Min:     1,
			Max:     1,
			Then:    upgradeCover,
		})
	r.RowLabel = name + " — upgrade: it enters covering another artifact you control; if it can't, it is exiled"
	// "If it can't, exile it."
	r.Replace = func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
		ev.NewZone = game.ZoneExile
		ev.NewZoneOwner = uuid.Nil
		return nil
	}
	return r
}

// upgradeCover puts the named artifact underneath the entering creature.
func upgradeCover(g *game.Game, ev *game.ReplacementEvent, picked []uuid.UUID) error {
	for _, id := range picked {
		g.CoverWithForEffect(ev.CardID, id)
	}
	return nil
}
