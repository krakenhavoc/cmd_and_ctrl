package cardso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ood Sphere — Plane — Horsehead Nebula (Doctor Who, S82 GAP11 k006, seam
// S11-06, #6479):
//
//	"Song of the Ood — Noncreature spells have convoke. (A player's creatures
//	 can help cast those spells. Each creature they tap while casting a
//	 noncreature spell pays for {1} or one mana of that creature's color.)
//	 Red-Eye — Whenever chaos ensues, for each opponent, goad up to one target
//	 creature that opponent controls. Until your next turn, those creatures
//	 can't become tapped unless they're being declared as attackers."
//
// A plane (ADR 0216 §6). Song of the Ood is a convoke grant (CR 702.51) that
// reaches every player's noncreature spells (GrantedTapCost.EveryCaster),
// read live from the command zone (CR 901.7). Red-Eye (CR 311.7) has one "up
// to one target creature" clause per opponent, each limited to that
// opponent's creatures; each chosen creature still there is goaded by the
// planar controller (CR 701.15) and held by a ModCantBecomeTapped record until
// that player's next turn: no cost can tap it (its own {T} and mana
// abilities, convoke, crew, any "tap an untapped creature" cost) and no
// effect does, but declaring it as an attacker still taps it (CR 508.1f).
//
// No simplification.
func init() {
	red := effects.Targeting(effects.WheneverChaosEnsues("Ood Sphere — for each opponent, goad up to one target creature that opponent controls; until your next turn, those creatures can't become tapped unless they're being declared as attackers",
		oodSphereRedEye), effects.PerOpponentClauses(game.MaxPlayers-1, "creature", effects.Creature()))
	song := effects.SpellsYouCastHaveConvoke("Song of the Ood — Noncreature spells have convoke.", effects.SpellIs(effects.Noncreature()))
	song.EveryCaster = true
	effects.Register(effects.Spec{
		OracleID:        "8bf638e5-8325-48ca-9039-37a19761ef56",
		Name:            "Ood Sphere",
		Completeness:    effects.CompletenessFull,
		GrantedTapCosts: []game.GrantedTapCost{song},
		Triggered:       []game.TriggeredAbility{red},
	})
}

func oodSphereRedEye(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	var chosen []uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard && effects.OnBattlefield(g, t.ID) {
			chosen = append(chosen, t.ID)
		}
	}
	if len(chosen) == 0 {
		return nil
	}
	if err := effects.GoadAndScheduleClear(ctx, chosen); err != nil {
		return err
	}
	g.CantBecomeTappedForEffect(item.SourceCardID, item.Controller, chosen, g.UntilYourNextTurnDuration(item.Controller),
		"Ood Sphere — can't become tapped unless being declared as an attacker until your next turn")
	return nil
}
