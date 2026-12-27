package effects

import (
	"slices"
	"sort"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f095_helpers.go — S82 GAP7 batch f095 (#6479): Alchemy cards of
// Aetherdrift, Eldraine, Kamigawa, Innistrad, Kaladesh and Forgotten Realms.

// OldF095CreatureCardsInLibrary is how many creature cards `player` has in
// their library.
func OldF095CreatureCardsInLibrary(g *game.Game, player uuid.UUID) int {
	p := g.PlayerByIDForEffect(player)
	if p == nil || p.Library == nil {
		return 0
	}
	n := 0
	for _, c := range p.Library.Cards {
		if c.IsCreature() {
			n++
		}
	}
	return n
}

// OldF095StairwurmShrinks is "This creature gets -1/-1 for each creature
// card in your library" (Avoided Stairwurm): a layer 7c modifier on itself,
// recomputed whenever a library's size changes (DependsOnLibrarySize), which
// is every change to which cards a library holds.
func OldF095StairwurmShrinks() game.StaticAbility {
	return game.StaticAbility{
		Label:                "This creature gets -1/-1 for each creature card in your library.",
		Layer:                game.Layer7PT,
		SubLayer:             game.SubLayer7C_Modify,
		DependsOnLibrarySize: true,
		AppliesTo:            SelfCreature,
		Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
			n := OldF095CreatureCardsInLibrary(g, source.Controller)
			c.Power -= n
			c.Toughness -= n
		},
	}
}

// OldF095MachinistsDismissalDiscount is "This spell costs {1} less to cast
// for each artifact you control and each artifact card in your hand".
func OldF095MachinistsDismissalDiscount() game.CostModifier {
	return CostsLessEach(func(q game.CostQuery) int {
		n := 0
		for _, c := range q.Game.BattlefieldCardsForEffect() {
			if c.Controller == q.Controller && c.IsArtifact() {
				n++
			}
		}
		if p := q.Game.PlayerByIDForEffect(q.Controller); p != nil && p.Hand != nil {
			for _, c := range p.Hand.Cards {
				if c.InstanceID != q.Card.InstanceID && c.IsArtifact() {
					n++
				}
			}
		}
		return n
	}, "This spell costs {1} less to cast for each artifact you control and each artifact card in your hand")
}

// OldF095HasHybridMana reports whether a mana cost has a hybrid mana symbol
// (CR 107.4e): {W/U}, {2/W} or {G/W/P}, but not the Phyrexian-only {W/P}.
func OldF095HasHybridMana(manaCost string) bool {
	for _, sym := range strings.Split(manaCost, "}") {
		sym = strings.TrimPrefix(sym, "{")
		if !strings.Contains(sym, "/") {
			continue
		}
		if len(sym) == 3 && sym[2] == 'P' {
			continue
		}
		return true
	}
	return false
}

// HybridManaSpell is "a spell with hybrid mana in its mana cost" as a
// CardPredicate (Providence of Night).
func HybridManaSpell(_ *game.Game, _ uuid.UUID, c game.Card) bool {
	return OldF095HasHybridMana(c.ManaCost)
}

// OldF095ClomperVivid is Opulent Clomper's "Vivid — its power and toughness
// are each equal to the number of colors among permanents you control": a
// characteristic-defining ability (CR 604.3, layer 7a).
func OldF095ClomperVivid() game.StaticAbility {
	return game.StaticAbility{
		Label:     "Vivid — This creature's power and toughness are each equal to the number of colors among permanents you control.",
		Layer:     game.Layer7PT,
		SubLayer:  game.SubLayer7A_CDA,
		AppliesTo: SelfCreature,
		Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
			n := len(ColorsAmongPermanentsYouControl(g, source.Controller))
			c.Power, c.Toughness = n, n
		},
	}
}

// OldF095ClomperUpkeep is Opulent Clomper's upkeep trigger: "if this creature
// isn't all colors, it becomes a random color that it isn't in addition to
// its other colors". The condition is read as it triggers and again as it
// resolves (CR 603.4); the pick is one of the colors it lacks from the keyed
// random stream, and the added color has no stated duration (CR 611.2a).
func OldF095ClomperUpkeep() game.TriggeredAbility {
	lacks := func(g *game.Game, id uuid.UUID) []string {
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			return nil
		}
		var out []string
		for _, col := range []string{"W", "U", "B", "R", "G"} {
			if !c.HasColor(col) {
				out = append(out, col)
			}
		}
		return out
	}
	t := AtYourUpkeep("Opulent Clomper — it becomes a random color it isn't",
		func(g *game.Game, item *game.StackItem) error {
			if SourceIsNewObject(g, item) || !OnBattlefield(g, item.SourceCardID) {
				return nil
			}
			missing := lacks(g, item.SourceCardID)
			if len(missing) == 0 {
				return nil
			}
			i := g.ChooseIndexAtRandomForEffect(game.RandomDraw{Player: item.Controller, Source: item.SourceCardID}, len(missing))
			if i < 0 {
				return nil
			}
			return ScopedEffectFor{
				Target:   item.SourceCardID,
				Mods:     []game.Mod{game.AddColorsMod(missing[i])},
				Duration: game.IndefiniteDuration(),
				Label:    "Opulent Clomper — becomes a random color it isn't",
			}.Apply(NewContext(g, item))
		})
	was := t.AppliesTo
	t.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		if was != nil && !was(ev, source, lki, g) {
			return false
		}
		return len(lacks(g, source.InstanceID)) > 0
	}
	return t
}

// OldF095MostPrevalentCreatureType is "the most prevalent creature type" in
// `player`'s library (Banescale Serpent): each card counts once for every
// creature type it has, a changeling for every type (CR 702.73a), and types
// tied for most prevalent are settled by a draw from the keyed pick stream
// (SeekMostPrevalentCreatureType's reading). "" when the library holds no
// creature type.
func OldF095MostPrevalentCreatureType(g *game.Game, player uuid.UUID, d game.RandomDraw) string {
	p := g.PlayerByIDForEffect(player)
	if p == nil || p.Library == nil {
		return ""
	}
	counts := map[string]int{}
	best := 0
	for i := range p.Library.Cards {
		for _, t := range game.CreatureTypesOf(&p.Library.Cards[i]) {
			counts[t]++
			best = max(best, counts[t])
		}
	}
	if best == 0 {
		return ""
	}
	var tied []string
	for t, n := range counts {
		if n == best {
			tied = append(tied, t)
		}
	}
	sort.Strings(tied)
	if len(tied) == 1 {
		return tied[0]
	}
	return tied[g.ChooseIndexAtRandomForEffect(d, len(tied))]
}

// OldF095SerpentNotesTypes is Banescale Serpent's "as this creature enters,
// for each opponent, note the most prevalent creature type in their library":
// the notes are the distinct types, in seat order, joined by a comma on the
// permanent's named-tribe slot, where the protection static reads them.
func OldF095SerpentNotesTypes(card *game.Card, ctx *Context) error {
	var noted []string
	for _, opp := range ctx.Game.Seats {
		if opp == nil || !ctx.Game.IsOpponent(card.Controller, opp.ID) || opp.Eliminated {
			continue
		}
		t := OldF095MostPrevalentCreatureType(ctx.Game, opp.ID, game.RandomDraw{Player: card.Controller, Source: card.InstanceID})
		if t != "" && !slices.Contains(noted, t) {
			noted = append(noted, t)
		}
	}
	joined := strings.Join(noted, ",")
	card.NamedTribe = joined
	ctx.Game.SetNamedTribeForEffect(card.InstanceID, joined)
	return nil
}

// OldF095SerpentProtection is "This creature has protection from each of the
// noted creature types": a layer-6 grant of protection from creatures of each
// noted type, read off the permanent as it is now.
func OldF095SerpentProtection() game.StaticAbility {
	return game.StaticAbility{
		Label: "This creature has protection from each of the noted creature types.",
		Layer: game.Layer6Ability,
		AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target.InstanceID == source.InstanceID && source.NamedTribe != ""
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
			for _, t := range strings.Split(source.NamedTribe, ",") {
				if t != "" {
					AppendKeywordsTo(c, []string{game.ProtectionFromCreaturesOfType(t)})
				}
			}
		},
	}
}
