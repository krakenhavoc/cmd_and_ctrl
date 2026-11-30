package cardsr

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Raiding Party — Enchantment {2}{R} (Fallen Empires, #5637):
//
//	"This enchantment can't be the target of white spells or abilities from
//	 white sources.
//	 Sacrifice an Orc: Each player may tap any number of untapped white
//	 creatures they control. For each creature tapped this way, that player
//	 chooses up to two Plains. Then destroy all Plains that weren't chosen
//	 this way by any player."
//
// The first line is Suq'Ata Firewalker's restriction (CantBeTargetedByColor).
// The ability is two rounds of choices in APNAP order (CR 101.4): first each
// player chooses any number of their untapped white creatures, and those are
// tapped; then each player who tapped N creatures chooses up to 2N Plains,
// any player's, each Plains once (ADR 0230: one object per slot). Then every
// Plains no player chose is destroyed at once.
//
// No simplification.
// raidingPartyWords are "white" and "Plains" as Raiding Party's text reads
// now (CR 612.2: a text-changing effect may have changed either).
func raidingPartyWords(g *game.Game, source uuid.UUID) (white, plains string) {
	if c, ok := g.LookupCardForEffect(source); ok {
		return c.TextColor("W"), c.TextSubtype("Plains")
	}
	src := game.Card{}
	return src.TextColor("W"), src.TextSubtype("Plains")
}

func raidingPartyWhiteUntapped(g *game.Game, seat uuid.UUID, white string) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range effects.LayeredPermanentsControlledBy(g, seat) {
		if c.IsCreature() && !c.Tapped && slices.Contains(c.EffectiveColors(), white) {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

func raidingPartyPlains(g *game.Game, plains string) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if lc, ok := g.LookupCardForEffect(c.InstanceID); ok && lc.HasSubtype(plains) {
			out = append(out, lc.InstanceID)
		}
	}
	return out
}

// raidingPartyTapped taps what each player chose, then asks the Plains
// round. An on-disk key.
var raidingPartyTapped = game.RegisterPromptRunThen("prompt-run/raiding-party-tap", func(g *game.Game, r game.RunDone) error {
	_, word := raidingPartyWords(g, r.Source)
	plains := raidingPartyPlains(g, word)
	var legs []game.ChooseCardsPrompt
	for _, pick := range r.Picks() {
		tapped := 0
		for _, id := range pick.Cards {
			if c, ok := g.LookupCardForEffect(id); ok && !c.Tapped {
				if err := g.TapTargetForEffect(id); err != nil {
					return err
				}
				tapped++
			}
		}
		if tapped == 0 || len(plains) == 0 {
			continue
		}
		legs = append(legs, game.ChooseCardsPrompt{
			Chooser:  pick.Seat,
			Source:   r.Source,
			Question: "Raiding Party — choose up to two Plains for each creature you tapped; every Plains no player chooses is destroyed",
			Cards:    plains,
			Min:      0,
			Max:      min(2*tapped, len(plains)),
			Zone:     game.ZoneBattlefield,
		})
	}
	if len(legs) == 0 {
		return raidingPartyDestroy(g, r.Source, nil)
	}
	return g.ChoosePermanentsInOrderKeyedForEffect(legs, raidingPartyChosen, r.Source, game.RunData{})
})

// raidingPartyChosen destroys every Plains no player chose. An on-disk key.
var raidingPartyChosen = game.RegisterPromptRunThen("prompt-run/raiding-party-plains", func(g *game.Game, r game.RunDone) error {
	return raidingPartyDestroy(g, r.Source, r.Picks().Cards())
})

func raidingPartyDestroy(g *game.Game, source uuid.UUID, chosen []uuid.UUID) error {
	_, plains := raidingPartyWords(g, source)
	var doomed []uuid.UUID
	for _, id := range raidingPartyPlains(g, plains) {
		if !slices.Contains(chosen, id) {
			doomed = append(doomed, id)
		}
	}
	if len(doomed) == 0 {
		return nil
	}
	return g.DestroyPermanentsKeyedForEffect(doomed, game.KeyedTail{})
}

func init() {
	effects.Register(effects.Spec{
		OracleID:     "1d9b8859-14e3-4bbe-ad92-916b25a37b31",
		Name:         "Raiding Party",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.CantBeTargetedByColor("W", "This enchantment can't be the target of white spells or abilities from white sources."),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice an Orc: Each player may tap any number of untapped white creatures they control. For each creature tapped this way, that player chooses up to two Plains. Then destroy all Plains that weren't chosen this way by any player.",
			Purpose: game.Purpose{Answers: game.AnswerRemove | game.AnswerSacOutlet},
			Cost:    game.AbilityCost{SacrificeOther: effects.SacrificeSpec("an Orc", effects.OfCreatureType("Orc"))},
			Effect: func(g *game.Game, item *game.StackItem) error {
				white, _ := raidingPartyWords(g, item.SourceCardID)
				var legs []game.ChooseCardsPrompt
				for _, seat := range effects.ApnapLivingSeats(g) {
					ids := raidingPartyWhiteUntapped(g, seat, white)
					if len(ids) == 0 {
						continue
					}
					legs = append(legs, game.ChooseCardsPrompt{
						Chooser:  seat,
						Source:   item.SourceCardID,
						Question: "Raiding Party — tap any number of your untapped white creatures; for each, you choose up to two Plains to save",
						Cards:    ids,
						Min:      0,
						Max:      len(ids),
						Zone:     game.ZoneBattlefield,
					})
				}
				if len(legs) == 0 {
					return raidingPartyDestroy(g, item.SourceCardID, nil)
				}
				return g.ChoosePermanentsInOrderKeyedForEffect(legs, raidingPartyTapped, item.SourceCardID, game.RunData{})
			},
		}},
	})
}
