package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Raiders' Allegiance — Plane — Ixalan (Unknown Event, S82 #6479):
//
//	"Raid — At the beginning of your second main phase, for each player dealt
//	 combat damage this turn, you get a point counter and create a 2/2 black
//	 Pirate creature token with menace.
//	 Whenever you planeswalk away from here, each player with the most point
//	 counters or tied for the most point counters creates three Treasure
//	 tokens and draws three cards. Then remove all point counters from each
//	 player.
//	 Whenever Chaos ensues, proliferate for each Pirate you control."
//
// A plane (ADR 0216 §6). "Each player dealt combat damage this turn" is read
// off the turn's damage log: one count per distinct player who took more than
// 0 combat damage, whoever dealt it. A point counter is a player counter with
// no rule of its own (CR 122.1), as a rad or ticket counter is. The tie is
// literal: a player with the most counters, or tied for the most, which at a
// table where nobody has any is everybody (each player has the most, zero).
// The chaos ability counts the planar controller's Pirates as it resolves and
// proliferates that many times, each asked once the one before it is answered
// (ProliferateTimesKeyed).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "33ed1120-82b1-4936-b210-2f0323a9401c",
		Name:         "Raiders' Allegiance",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourSecondMainPhase("Raiders' Allegiance — for each player dealt combat damage this turn, you get a point counter and create a 2/2 black Pirate creature token with menace",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					n := len(raidersAllegianceDamagedPlayers(g))
					for range n {
						if err := g.AddPlayerCounterForEffect(item.Controller, "point", 1); err != nil {
							return err
						}
						if err := (effects.CreateToken{Template: effects.TokenCard("2/2 black Pirate with menace"), N: 1}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
			effects.WhenYouPlaneswalkAwayFromThis("Raiders' Allegiance — each player with the most point counters creates three Treasure tokens and draws three cards; then remove all point counters from each player",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var live []*game.Player
					most := 0
					for _, p := range g.Seats {
						if p == nil || p.Eliminated {
							continue
						}
						live = append(live, p)
						most = max(most, p.Counters["point"])
					}
					for _, p := range live {
						if p.Counters["point"] != most {
							continue
						}
						if err := (effects.CreateToken{Controller: p.ID, Template: effects.TreasureToken(), N: 3}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
						if err := g.DrawNForEffect(p.ID, 3); err != nil {
							return err
						}
					}
					for _, p := range live {
						if n := p.Counters["point"]; n > 0 {
							if err := g.AddPlayerCounterForEffect(p.ID, "point", -n); err != nil {
								return err
							}
						}
					}
					return nil
				}),
			effects.WheneverChaosEnsues("Raiders' Allegiance — proliferate for each Pirate you control",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					pirates := 0
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == item.Controller && c.HasSubtype(ctx.TextSubtype("Pirate")) {
							pirates++
						}
					}
					return effects.ProliferateTimesKeyed(g, item.Controller, item.SourceCardID, pirates)
				}),
		},
	})
}

// raidersAllegianceDamagedPlayers is the players dealt combat damage this
// turn, each once, from the turn's damage events.
func raidersAllegianceDamagedPlayers(g *game.Game) []uuid.UUID {
	seen := map[uuid.UUID]bool{}
	var out []uuid.UUID
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind != game.EventDealDamage || !ev.Combat || ev.Amount <= 0 || seen[ev.Target] {
			continue
		}
		if p := g.PlayerByIDForEffect(ev.Target); p != nil {
			seen[ev.Target] = true
			out = append(out, ev.Target)
		}
	}
	return out
}
