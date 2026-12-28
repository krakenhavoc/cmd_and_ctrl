package cardsth

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Miniaturizer — Legendary Creature — Human Artificer {4}{W}, 5/5
// (Unknown Event, S82 GAP9 h019, S9-10, #6479):
//
//	"When The Miniaturizer enters the battlefield, soospect up to one
//	 target creature. (It gains first strike and can't block. This is
//	 different than suspecting.)
//	 {4}{W}, Exile a creature card from your graveyard: Create a token
//	 that's a copy of the exiled card, except it's an Equipment artifact
//	 token instead of a creature. Its equip cost is equal to its mana
//	 cost, and it has "Equipped creature gets +X/+X, where X is this
//	 card's power.""
//
// Soospect is what its reminder text says, with no end: the creature gains
// first strike and can't block for as long as it is that object (an
// indefinite effect pinned to it, CR 611.2a, 400.7). It is no designation,
// so nothing that reads "suspected" sees it.
//
// The token is Back from the Brink's copy of the card exiled as the cost
// (Context.Exiled) with a copy exception (CR 707.9b): its card types
// become Artifact and its subtypes Equipment, supertypes kept (a
// legendary card's token is legendary), and an ability grant (CR 707.9a)
// carries the equip ability, whose mana is the token's own mana cost
// (ItsManaCost, the granted-row cost Cursecloth Wrappings' embalm uses),
// and "Equipped creature gets +X/+X", X the token's power: the copied
// card's printed power, which the copy keeps in its copiable values.
//
// No simplification.
const miniaturizerGrant = "the-miniaturizer/equipment"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "68f61e52-a00e-493a-b2b4-fc87bc85b3e7",
		Name:         "The Miniaturizer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("The Miniaturizer — soospect up to one target creature", miniaturizerSoospect),
				effects.TargetCreature("up to one target creature").WithCount(0, 1)),
		},
		Grants: []effects.AbilityGrant{{
			Key:  miniaturizerGrant,
			Text: "Equipped creature gets +X/+X, where X is this card's power. Equip — pay a cost equal to its mana cost.",
			Static: []game.StaticAbility{{
				Label:     "Equipped creature gets +X/+X, where X is this card's power.",
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7C_Modify,
				AppliesTo: effects.AttachedToSource,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					if source != nil {
						c.Power += source.Power
						c.Toughness += source.Power
					}
				},
			}},
			Activated: []effects.ActivatedAbility{effects.EquipPayingAbility("Equip — pay a cost equal to its mana cost", effects.ItsManaCost())},
		}},
		Activated: []effects.ActivatedAbility{{
			Label: "{4}{W}, Exile a creature card from your graveyard: Create a token that's a copy of the exiled card, except it's an Equipment artifact token instead of a creature.",
			Cost: effects.Plus(effects.ManaCost("{4}{W}"), game.AbilityCost{
				ExileCards: effects.ExileCardsFromGraveyard(1, "a creature card", func(c game.Card) bool { return c.IsCreature() }),
			}),
			// A noncreature token: it answers nothing (ADR 0142).
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, id := range ctx.Exiled() {
					return effects.CreateTokenCopy{Copy: id, N: 1, Except: MiniaturizerEquipmentCopy}.Apply(ctx)
				}
				return nil
			},
		}},
	})
}

// miniaturizerSoospect gives the target first strike and "can't block"
// for as long as it is that object.
func miniaturizerSoospect(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if err := (effects.ScopedEffectFor{
			Target:   t.ID,
			Mods:     []game.Mod{game.AddKeywordsMod("first strike"), game.AddRestrictionsMod(game.CantBlock)},
			Duration: g.PinnedTo(game.IndefiniteDuration(), t.ID),
			Label:    "The Miniaturizer — soospected: first strike and can't block",
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// MiniaturizerEquipmentCopy is the token copy's exception: "it's an
// Equipment artifact token instead of a creature", with the granted equip
// ability and bonus. Every face is retyped, so a transforming token is an
// Equipment on either face.
func MiniaturizerEquipmentCopy(t *game.Card) {
	t.TypeLine = miniaturizerRetype(t.TypeLine)
	for i := range t.Faces {
		if t.Layout == game.LayoutPrepare && i > 0 {
			break // a prepare spell takes no exception (CR 722.3c)
		}
		t.Faces[i].TypeLine = miniaturizerRetype(t.Faces[i].TypeLine)
	}
	key := game.GrantKey(miniaturizerGrant)
	for _, k := range t.GrantedAbilities {
		if k == key {
			return
		}
	}
	t.GrantedAbilities = append(t.GrantedAbilities, key)
}

// miniaturizerRetype keeps a type line's supertypes and makes it an
// Artifact — Equipment.
func miniaturizerRetype(line string) string {
	supers, _, _ := game.ParseTypeLine(line)
	return strings.Join(append(append([]string(nil), supers...), "Artifact"), " ") + " — Equipment"
}
