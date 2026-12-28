package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Waffle Hovel — Plane — Atlanta (Unknown Event playtest; S82 GAP9 seam
// S9-02, batch h008, #6479):
//
//	"Whenever you attack and whenever a creature you control fights, create
//	 a Food token.
//	 {5}: Target creature you control fights target creature an opponent
//	 controls.
//	 When you planeswalk away from here, each player who controls the most
//	 Food tokens draws two cards."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The first
// ability is one trigger watching two events: an attack declaration by you
// (once per declaration, Bagel Valley's shape) and each fight a creature you
// control takes part in (one EventFight per fighter, Foe-Razer Regent's
// reading, so two of your creatures fighting each other is two Foods). The
// {5} ability is the plane's activated ability, which functions from the
// command zone (CR 311.4, seam S9-02) and only its planar controller may
// activate (CR 901.6). The planeswalk-away trigger counts Food tokens as it
// resolves; every player tied for the most draws, all of them when nobody
// has a Food (each controls the most, zero).
//
// No simplification.
func init() {
	const name = "Waffle Hovel"
	food := effects.OncePerBatch(effects.OnAny([]game.EventKind{game.EventAttack, game.EventFight},
		func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			if ev.Kind == game.EventAttack {
				return effects.AttackDeclaredByYou(ev, source.Controller)
			}
			return ev.Actor == source.Controller
		},
		name+" — create a Food token",
		effects.Do(effects.CreateToken{Template: effects.FoodToken(), N: 1})))
	food.BatchKey = func(ev game.Event, _ *game.Card, _ *game.Game) string {
		if ev.Kind == game.EventAttack {
			return "attack"
		}
		return "fight:" + ev.CardID.String()
	}
	effects.Register(effects.Spec{
		OracleID:     "5ed0c26d-3801-497e-92aa-49627e0625a1",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			food,
			effects.WhenYouPlaneswalkAwayFromThis(name+" — each player who controls the most Food tokens draws two cards",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, p := range waffleHovelMostFood(g, item.Controller) {
						if err := (effects.DrawCards{Player: p, N: 2}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label: "{5}: Target creature you control fights target creature an opponent controls.",
			// CR 311.4: a face-up plane's activated ability functions from
			// the command zone (S9-02).
			Zones: []game.ZoneKind{game.ZoneCommand},
			Cost:  effects.ManaCost("{5}"),
			Targets: effects.Clauses(
				effects.TargetCreature("target creature you control", effects.YouControl()),
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
			),
			Effect: effects.SlotZeroFightsSlotOne,
		}},
	})
}

// waffleHovelMostFood is every player still in the game who
// controls at least as many Food tokens as each other such player, in seat
// order (Waffle Hovel). With no Food anywhere, that is every player. A
// Food token is read as the trigger's controller reads it (S82 GAP12, Bin
// Chicken).
func waffleHovelMostFood(g *game.Game, asker uuid.UUID) []uuid.UUID {
	counts := map[uuid.UUID]int{}
	var order []uuid.UUID
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated {
			counts[p.ID] = 0
			order = append(order, p.ID)
		}
	}
	for _, c := range g.BattlefieldCardsForEffect() {
		if !g.SeesForEffect(asker, &c) {
			continue
		}
		if _, in := counts[c.Controller]; in && c.IsToken() && effects.FoodFor(g, asker, c) {
			counts[c.Controller]++
		}
	}
	most := 0
	for _, n := range counts {
		most = max(most, n)
	}
	var out []uuid.UUID
	for _, id := range order {
		if counts[id] == most {
			out = append(out, id)
		}
	}
	return out
}
