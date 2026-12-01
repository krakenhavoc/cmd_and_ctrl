package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b884_helpers.go — shared pieces of S82 OLD batch 884 (Antiquities, #5640).

// OldB884AntiquitiesNames is CR 206.3b's list of names originally printed in the
// Antiquities expansion, which exactly one card refers to: Golgothian Sylex.
// Copied from the pinned Comprehensive Rules (September 25, 2026 edition), in the
// rule's order.
var OldB884AntiquitiesNames = []string{
	"Amulet of Kroog",
	"Argivian Archaeologist",
	"Argivian Blacksmith",
	"Argothian Pixies",
	"Argothian Treefolk",
	"Armageddon Clock",
	"Artifact Blast",
	"Artifact Possession",
	"Artifact Ward",
	"Ashnod’s Altar",
	"Ashnod’s Battle Gear",
	"Ashnod’s Transmogrant",
	"Atog",
	"Battering Ram",
	"Bronze Tablet",
	"Candelabra of Tawnos",
	"Circle of Protection: Artifacts",
	"Citanul Druid",
	"Clay Statue",
	"Clockwork Avian",
	"Colossus of Sardia",
	"Coral Helm",
	"Crumble",
	"Cursed Rack",
	"Damping Field",
	"Detonate",
	"Drafna’s Restoration",
	"Dragon Engine",
	"Dwarven Weaponsmith",
	"Energy Flux",
	"Feldon’s Cane",
	"Gaea’s Avenger",
	"Gate to Phyrexia",
	"Goblin Artisans",
	"Golgothian Sylex",
	"Grapeshot Catapult",
	"Haunting Wind",
	"Hurkyl’s Recall",
	"Ivory Tower",
	"Jalum Tome",
	"Martyrs of Korlis",
	"Mightstone",
	"Millstone",
	"Mishra’s Factory",
	"Mishra’s War Machine",
	"Mishra’s Workshop",
	"Obelisk of Undoing",
	"Onulet",
	"Orcish Mechanics",
	"Ornithopter",
	"Phyrexian Gremlins",
	"Power Artifact",
	"Powerleech",
	"Priest of Yawgmoth",
	"Primal Clay",
	"The Rack",
	"Rakalite",
	"Reconstruction",
	"Reverse Polarity",
	"Rocket Launcher",
	"Sage of Lat-Nam",
	"Shapeshifter",
	"Shatterstorm",
	"Staff of Zegon",
	"Strip Mine",
	"Su-Chi",
	"Tablet of Epityr",
	"Tawnos’s Coffin",
	"Tawnos’s Wand",
	"Tawnos’s Weaponry",
	"Tetravus",
	"Titania’s Song",
	"Transmute Artifact",
	"Triskelion",
	"Urza’s Avenger",
	"Urza’s Chalice",
	"Urza’s Mine",
	"Urza’s Miter",
	"Urza’s Power Plant",
	"Urza’s Tower",
	"Wall of Spears",
	"Weakstone",
	"Xenic Poltergeist",
	"Yawgmoth Demon",
	"Yotian Soldier",
}

var oldB884AntiquitiesFolded = func() map[string]bool {
	m := make(map[string]bool, len(OldB884AntiquitiesNames))
	for _, n := range OldB884AntiquitiesNames {
		m[oldB884FoldName(n)] = true
	}
	return m
}()

// oldB884FoldName reads a card name with the straight apostrophe the catalog
// uses and the curly one the rules text prints as the same letter.
func oldB884FoldName(name string) string {
	return strings.ToLower(strings.ReplaceAll(name, "\u2019", "'"))
}

// OldB884IsAntiquitiesName reports whether `name` is a name originally printed
// in Antiquities (CR 206.3b).
func OldB884IsAntiquitiesName(name string) bool {
	return oldB884AntiquitiesFolded[oldB884FoldName(name)]
}

// OldB884GolgothianSylex is "Each nontoken permanent with a name originally
// printed in the Antiquities expansion is sacrificed by its controller": every
// such permanent, whoever controls it (Sylex itself is on the list), is sacrificed
// by its own controller as one group. A token is not a card with a printed name
// (CR 111.4), so it is left alone.
func OldB884GolgothianSylex(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	var ids []uuid.UUID
	for _, c := range MatchingBattlefield(ctx, And(Not(IsTokenPredicate()), oldB884AntiquitiesPermanent)) {
		ids = append(ids, c.InstanceID)
	}
	for _, id := range ids {
		if err := (SacrificePermanent{Target: id}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}

func oldB884AntiquitiesPermanent(_ *game.Game, _ uuid.UUID, c game.Card) bool {
	return OldB884IsAntiquitiesName(c.Name)
}

// OldB884RakaliteReturns is "Prevent the next 1 damage that would be dealt to any
// target this turn. Return this artifact to its owner's hand at the beginning of
// the next end step." The shield goes on the target if it is still legal; the
// delayed return is pinned to the Rakalite that activated, if it is still that
// object on the battlefield when the end step comes (CR 603.7c).
func OldB884RakaliteReturns(g *game.Game, item *game.StackItem) error {
	if err := PreventNextOneDamageToTheTarget("Rakalite")(g, item); err != nil {
		return err
	}
	ctx := NewContext(g, item)
	self, ok := ctx.SourceRef()
	if !ok || !OnBattlefield(g, self.ID) {
		return nil
	}
	return ScheduleDelayedTrigger{
		At:     game.StepEnd,
		Label:  "Rakalite — return it to its owner's hand",
		Cards:  []uuid.UUID{self.ID},
		Body:   oldB884ReturnTheObjectToHandBody,
		Params: game.EffectParams{Object: self},
	}.Apply(ctx)
}

// oldB884ReturnTheObjectToHandBody is the delayed "return this artifact to its
// owner's hand": the object named, if it is still that object on the
// battlefield (CR 603.7c). An on-disk key.
var oldB884ReturnTheObjectToHandBody = game.DelayedBody("bounce/old-b884-the-object", func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
	c, ok := g.LookupCardForEffect(p.Object.ID)
	if !ok || c.ObjectEpoch != p.Object.Epoch || !OnBattlefield(g, p.Object.ID) {
		return nil
	}
	return BounceToHand{Target: p.Object.ID}.Apply(NewContext(g, item))
})

// OldB884XTargetLands is "X target lands" (Candelabra of Tawnos): exactly X
// distinct lands, X announced with the activation (CR 602.2b).
func OldB884XTargetLands() *game.TargetSpec {
	spec := TargetPermanent("X target lands", Land())
	spec.CountFromX = true
	return spec
}

// OldB884ProducedPerSacrificedManaValue is "Add an amount of {<color>} equal to
// the sacrificed artifact's mana value" (Priest of Yawgmoth): the total mana value
// of the permanents the cost sacrificed, each as it last existed on the
// battlefield (CR 608.2h). A token that is no copy has mana value 0.
func OldB884ProducedPerSacrificedManaValue(color string) func(*game.Game, uuid.UUID, uuid.UUID, game.PaidCost) game.ManaOutput {
	return func(g *game.Game, _, _ uuid.UUID, paid game.PaidCost) game.ManaOutput {
		n := 0
		for _, ref := range paid.SacrificedObjects {
			if info, ok := g.PermanentForEffect(ref); ok {
				n += info.ManaValue
			}
		}
		return game.ManaOutput{Amount: game.ManaAmount{Options: []string{color}, N: n}}
	}
}
