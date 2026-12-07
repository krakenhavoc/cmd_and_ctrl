package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mysterious Planet — Plane — Sothera System (Unknown Event playtest; S82
// GAP9 seam S9-02, batch h008, #6479):
//
//	"Station (Tap another creature you control: Put charge counters equal to
//	 its power on this Planet. Station only as a sorcery.)
//	 6+: Whenever you attack a player, create a Lander token. (It's an
//	 artifact with "{2}, {T}, Sacrifice this token: Search your library for a
//	 basic land card, put it onto the battlefield tapped, then shuffle.")
//	 Whenever chaos ensues, put a +1/+1 counter on each creature you control.
//	 Untap those creatures."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. Station is
// the plane's activated ability, which functions from the command zone
// (CR 311.4, seam S9-02), activated by the planar controller as a sorcery
// (CR 702.184a): the cost is station's own (TapAnotherUntapped), and the
// counters go on the face-up plane through
// PutCountersOnFaceUpPlanarCardForEffect, since the planar zones are
// outside the card index. The tapped creature's power is read as the
// ability resolves (CR 608.2h), as station's is. A plane is not a
// permanent (CR 311.2), so a static about stationing permanents (Tapestry
// Warden) or counters put on permanents (Doubling Season) does not reach
// it, and a plane planeswalked away from is a new object whose counters
// are gone (CR 901.7a). If it is planeswalked away from before the
// ability resolves, nothing is put on it.
//
// The "6+" row is a triggered ability that functions while the plane has
// six or more charge counters (CR 721.2, read as the attack is declared):
// "whenever you attack a player" is one trigger per player attacked in a
// declaration (Bitter Work's CR 603.2c reading). The Lander is the printed
// Lander token. The chaos ability counts the creatures you control as it
// resolves and untaps each that got a counter.
//
// No simplification.
func init() {
	const name = "Mysterious Planet"
	effects.Register(effects.Spec{
		OracleID:     "a6139356-cb6d-4e49-83d3-9688aaee8596",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatchPerPlayer(effects.On(game.EventAttack,
				func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					return source.Counters[game.CounterCharge] >= 6 && effects.B16YouAttackedAPlayer(ev, source, g)
				},
				name+" — create a Lander token (6+ charge counters)",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateToken{Controller: item.Controller, Template: effects.B16LanderToken(), N: 1}.Apply(effects.NewContext(g, item))
				})),
			effects.WheneverChaosEnsues(name+" — put a +1/+1 counter on each creature you control, then untap those creatures",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var ids []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == item.Controller && c.IsCreature() {
							ids = append(ids, c.InstanceID)
						}
					}
					member := ctx.AsGroupMember()
					for _, id := range ids {
						if err := (effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}).Apply(member); err != nil {
							return err
						}
					}
					for _, id := range ids {
						if err := (effects.UntapTarget{Target: id}).Apply(member); err != nil {
							return err
						}
					}
					return nil
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label: "Station (Tap another creature you control: Put charge counters equal to its power on this Planet. Station only as a sorcery.)",
			// CR 311.4: a face-up plane's activated ability functions from
			// the command zone (S9-02).
			Zones:        []game.ZoneKind{game.ZoneCommand},
			Cost:         effects.TapAnotherUntapped("another untapped creature you control", effects.Creature()),
			SorcerySpeed: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				power, ok := effects.NewContext(g, item).TappedPower()
				if !ok || power <= 0 {
					return nil
				}
				g.PutCountersOnFaceUpPlanarCardForEffect(item.SourceCardID, game.CounterCharge, power)
				return nil
			},
		}},
	})
}
