package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rankle, Master of Pranksters — Legendary Creature — Faerie Rogue {2}{B}{B},
// 3/3 (Unknown Event, S82 gap7 f067, #6479):
//
//	"Flying, haste
//	 Whenever Rankle, Master of Pranksters deals combat damage to a player,
//	 choose one at random —
//	 • Each player creates a token that's a copy of Glen Elendra Pranksters.
//	 • Each player creates a token that's a copy of Pyretic Prankster.
//	 • Each player creates a token that's a copy of Spiteful Prankster."
//
// The mode is drawn from the keyed random stream (ADR 0054), so an undo or a restore
// replays the same pick. The named card is read from the card database as the
// copy source (CR 707.2, 111.2): every player, starting with the active player,
// creates a token with its copiable values.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6ffe8059-5506-4df4-9836-6cb507926a55",
		Name:            "Rankle, Master of Pranksters",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Rankle, Master of Pranksters — choose one at random: each player creates a token copy of Glen Elendra Pranksters, Pyretic Prankster or Spiteful Prankster",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					names := []string{"Glen Elendra Pranksters", "Pyretic Prankster", "Spiteful Prankster"}
					ids := make([]uuid.UUID, len(names))
					for i, n := range names {
						ids[i] = uuid.NewSHA1(uuid.NameSpaceOID, []byte("rankle-mode/"+n))
					}
					pick := g.ChooseAtRandomForEffect(effects.RandomDraw(ctx), ids, 1)
					if len(pick) == 0 || game.OutsideCollection == nil {
						return nil
					}
					for i, id := range ids {
						if id != pick[0] {
							continue
						}
						template, ok := game.OutsideCollection.Named(names[i])
						if !ok {
							return nil
						}
						tmpl := effects.TokenCopyTemplateFromCard(template)
						for _, p := range effects.ApnapPlayers(g) {
							if err := effects.CreateTokenCopies(ctx, p, tmpl, 1); err != nil {
								return err
							}
						}
					}
					return nil
				}),
		},
	})
}
