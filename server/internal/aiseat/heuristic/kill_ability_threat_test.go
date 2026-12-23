package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestKillReadsAbilityThreat pins #7641's Config.KillReadsAbilityThreat: a
// blocker whose ability can destroy a permanent of the bot's is worth more
// dead than the same body without it, and only when the threat is real.
func TestKillReadsAbilityThreat(t *testing.T) {
	me := uuid.MustParse("00000000-0000-0000-0000-000000000001").String()
	them := uuid.MustParse("00000000-0000-0000-0000-000000000002").String()
	const label = "{1}, Sacrifice this creature: Destroy target artifact or enchantment."

	price := func(on bool, edit func(blk, rock *protocol.CardView, row *protocol.ActivatedAbilityView)) float64 {
		cfg := DefaultConfig()
		cfg.KillReadsAbilityThreat = on
		row := protocol.ActivatedAbilityView{Label: label, SacrificeSelf: true, ManaCost: "{1}",
			LegalTargets: &protocol.LegalTargetsView{Cards: []string{"rock"}}}
		blk := protocol.CardView{InstanceID: "blk", Name: "Blocker", Owner: them, Controller: them,
			TypeLine: "Creature — Human Soldier", ManaCost: "{1}{W}", Power: 3, Toughness: 1, KnownByYou: true}
		rock := protocol.CardView{InstanceID: "rock", Name: "Rock", Owner: me, Controller: me,
			TypeLine: "Artifact", ManaCost: "{4}", KnownByYou: true}
		plains := protocol.CardView{InstanceID: "plains", Name: "Plains", Owner: them, Controller: them, Tapped: true,
			TypeLine: "Basic Land — Plains", KnownByYou: true,
			ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: "{W}"}}}
		edit(&blk, &rock, &row)
		blk.ActivatedAbilities = []protocol.ActivatedAbilityView{row}
		view := protocol.GameView{
			State:       "active",
			Seats:       []protocol.PlayerView{{ID: me, Seat: 0, Life: 40}, {ID: them, Seat: 1, Life: 40}},
			Battlefield: protocol.ZoneView{Kind: "battlefield", Count: 3, Cards: []protocol.CardView{blk, rock, plains}},
			Turn:        protocol.TurnView{Seq: 1, Number: 1, Step: "combat_damage"},
		}
		st := NewWithConfig(cfg).newState(aiseat.Input{View: view, Seat: uuid.MustParse(me)})
		return st.blockerKillValue(cfg, st.bf["blk"])
	}

	type edit = func(blk, rock *protocol.CardView, row *protocol.ActivatedAbilityView)
	threat := edit(func(_, _ *protocol.CardView, _ *protocol.ActivatedAbilityView) {})
	if on, off := price(true, threat), price(false, threat); on <= off {
		t.Errorf("a threatened artifact: %.2f with the switch, %.2f without; want more", on, off)
	}
	for name, e := range map[string]edit{
		"nothing of the bot's to destroy": func(_, rock *protocol.CardView, _ *protocol.ActivatedAbilityView) { rock.Controller = them },
		"an indestructible artifact": func(_, rock *protocol.CardView, _ *protocol.ActivatedAbilityView) {
			rock.Abilities = []string{"indestructible"}
		},
		"an indestructible blocker": func(blk, _ *protocol.CardView, _ *protocol.ActivatedAbilityView) {
			blk.Abilities = []string{"indestructible"}
		},
		"a row that can't be activated": func(_, _ *protocol.CardView, r *protocol.ActivatedAbilityView) { r.CantActivate = "no" },
		"a cost out of reach":           func(_, _ *protocol.CardView, r *protocol.ActivatedAbilityView) { r.ManaCost = "{5}" },
		"an ability that destroys nothing": func(_, _ *protocol.CardView, r *protocol.ActivatedAbilityView) {
			r.Label = "{1}, Sacrifice this creature: Tap target artifact."
		},
	} {
		if on, off := price(true, e), price(false, e); on != off {
			t.Errorf("%s: %.2f with the switch, %.2f without; want the same", name, on, off)
		}
	}
}
