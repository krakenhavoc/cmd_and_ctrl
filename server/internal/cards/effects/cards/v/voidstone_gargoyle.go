package cardsv

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Voidstone Gargoyle — Creature — Gargoyle {3}{W}{W}, 3/3 (Planar Chaos, S82, #5595):
//
//	"Flying
//	 As this creature enters, choose a nonland card name.
//	 Spells with the chosen name can't be cast.
//	 Activated abilities of sources with the chosen name can't be activated."
//
// Meddling Mage's entry choice and cast bar plus Pithing Needle's activation
// bar, with no exemption for mana abilities (this card prints none). The name
// is chosen as it enters (CR 614.12) through the shared card-name prompt and
// matched on every face (CR 201.2b); a land's name bars no spell, and the
// prompt cannot check a typed name against a real card (Pithing Needle's
// caveat), which a paper table does by announcing it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1a1a6548-26ef-49f4-9e6d-b98bea1bd149",
		Name:            "Voidstone Gargoyle",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		AsEnters:        effects.ChooseCardNameAsEnters("Voidstone Gargoyle — choose a nonland card name"),
		CastRestrictions: []game.CastRestriction{{
			Label: "Spells with the chosen name can't be cast.",
			Forbids: func(q game.CastQuery) bool {
				named := strings.TrimSpace(q.Source.ChosenName)
				return named != "" && game.SpellOrLandHasName(q.Card, named)
			},
		}},
		ActivationRestrictions: []game.ActivationRestriction{
			effects.ChosenNameCantActivate("Activated abilities of sources with the chosen name can't be activated.", false),
		},
	})
}
