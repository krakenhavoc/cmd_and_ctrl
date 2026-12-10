package game

import (
	"fmt"
	"reflect"
	"strings"
)

// ability_row_labels_slots.go — #3133: the wording of the structured
// slots #2410 left on their generic fallbacks. Each reads the entry's
// own fields, so every card that declares one gains wording at once.

// legendRuleExemptionRows words CardDef.LegendRuleExemptions.
func legendRuleExemptionRows(v reflect.Value) []string {
	exemptions, _ := v.Interface().([]LegendRuleExemption)
	out := make([]string, 0, len(exemptions))
	for _, e := range exemptions {
		switch e.Whose {
		case LegendRuleExemptEveryone:
			out = append(out, "The legend rule doesn't apply.")
		case LegendRuleExemptYourCreatures:
			out = append(out, "The legend rule doesn't apply to creatures you control.")
		case LegendRuleExemptNamedPair, LegendRuleExemptYourCreatureTokens, LegendRuleExemptYourCommanders:
			out = append(out, e.Label)
		default:
			out = append(out, "The legend rule doesn't apply to permanents you control.")
		}
	}
	return out
}

// unpreventableDamageRows words CardDef.DamageCantBePrevented.
func unpreventableDamageRows(v reflect.Value) []string {
	statics, _ := v.Interface().([]UnpreventableDamageStatic)
	out := make([]string, 0, len(statics))
	for _, s := range statics {
		switch s.Scope {
		case UnpreventableByThis:
			out = append(out, "Damage dealt by this creature can't be prevented.")
		case UnpreventableCombat:
			out = append(out, "Combat damage can't be prevented.")
		case UnpreventableCombatByYourCreatures:
			out = append(out, "Combat damage dealt by creatures you control can't be prevented.")
		default:
			out = append(out, "Damage can't be prevented.")
		}
	}
	return out
}

// anyColorSpendRows words CardDef.AnyColorSpend. A grant narrowed to
// some payments (Covers is a closure the row cannot read) keeps the
// clause the card printed.
func anyColorSpendRows(v reflect.Value) []string {
	statics, _ := v.Interface().([]AnyColorSpendStatic)
	out := make([]string, 0, len(statics))
	for _, s := range statics {
		who := "You may"
		if s.Whose == AnyColorSpendEveryPlayer {
			who = "Players may"
		}
		switch {
		case s.From != "" && s.To != "":
			out = append(out, fmt.Sprintf("%s spend %s mana as though it were %s mana.", who, manaColorWords[s.From], manaColorWords[s.To]))
		case s.From != "" && s.OthersOnlyColorless:
			out = append(out, fmt.Sprintf("%s spend %s mana as though it were mana of any color. %s spend other mana only as though it were colorless mana.", who, manaColorWords[s.From], who))
		case s.Covers != nil && strings.TrimSpace(s.Label) != "":
			out = append(out, strings.TrimSpace(s.Label))
		case s.Covers != nil:
			out = append(out, who+" spend mana as though it were mana of any color on some costs.")
		default:
			out = append(out, who+" spend mana as though it were mana of any color.")
		}
	}
	return out
}

var manaColorWords = map[string]string{
	"W": "white", "U": "blue", "B": "black", "R": "red", "G": "green", "C": "colorless",
}

// manaPoolRows words CardDef.ManaPool.
func manaPoolRows(v reflect.Value) []string {
	statics, _ := v.Interface().([]ManaPoolStatic)
	out := make([]string, 0, len(statics))
	for _, s := range statics {
		who, would := "You", "you would"
		if s.Players == ManaPoolEachPlayer {
			who, would = "Players", "a player would"
		}
		if s.Kind == ManaPoolBecomesColorless {
			out = append(out, fmt.Sprintf("If %s lose unspent mana as steps and phases end, it becomes colorless instead.", would))
			continue
		}
		if s.Kind == ManaPoolLosesLife {
			out = append(out, "A player losing unspent mana causes that player to lose that much life.")
			continue
		}
		if s.Kind == ManaPoolBecomesBlack {
			out = append(out, fmt.Sprintf("If %s lose unspent mana, that mana becomes black instead.", would))
			continue
		}
		if s.Kind == ManaPoolBecomesRed {
			out = append(out, fmt.Sprintf("If %s lose unspent mana, that mana becomes red instead.", would))
			continue
		}
		var words []string
		for _, c := range s.Colors {
			if w, ok := manaColorWords[c]; ok {
				words = append(words, w)
			}
		}
		kind := "mana"
		if len(words) > 0 {
			kind = strings.Join(words, " and ") + " mana"
		}
		out = append(out, fmt.Sprintf("%s don't lose unspent %s as steps and phases end.", who, kind))
	}
	return out
}

// grantedAlternativeCostRow words one CardDef.GrantedAlternativeCosts
// entry; the row walk applies its door gate first.
func grantedAlternativeCostRow(e reflect.Value) string {
	gr, _ := e.Interface().(GrantedAlternativeCost)
	return gr.rowLabel()
}

// rowLabel reads the offer's price, the spells it reaches and the zones
// it is limited to.
func (gr GrantedAlternativeCost) rowLabel() string {
	subject := "spells"
	switch {
	case gr.Spells.CreatureOnly:
		subject = "creature spells"
	case gr.Spells.NonLandPermanentOnly:
		subject = "permanent spells"
	}
	if gr.SpellsText != "" {
		subject = gr.SpellsText
	}
	o := gr.Offer
	if o.Key == AltCostKeyGrantedMiracle {
		// The granted keyword, in the printed words: Molecule Man's
		// "Nonland cards …", or the card's own subject (Lorehold, the
		// Historian's "Each instant and sorcery card in your hand").
		if gr.PricedAtManaCost && gr.SpellsText != "" {
			// Aminatou, Veil Piercer: the price is the card's own cost less.
			return fmt.Sprintf("%s has miracle. Its miracle cost is equal to its mana cost reduced by {%d}.",
				gr.SpellsText, gr.ManaCostReducedBy)
		}
		if gr.SpellsText != "" {
			return gr.SpellsText + " has miracle " + o.ManaCost + "."
		}
		return "Nonland cards in your hand have miracle " + o.ManaCost + "."
	}
	if o.Key == GrantedAltCostEvoke {
		// #5428, Ashling, the Limitless: the granted keyword, in the
		// printed words.
		from := ""
		if len(gr.Zones) == 1 && gr.Zones[0] == ZoneHand {
			from = " from your hand"
		}
		return upperFirst(subject) + " you cast" + from + " gain evoke " + o.ManaCost + " as you cast them."
	}
	if o.Key == GrantedAltCostBlitzFixed {
		// The Caldaia: the granted keyword with its printed cost.
		from := ""
		if len(gr.Zones) == 1 && gr.Zones[0] == ZoneHand {
			from = " from your hand"
		}
		return upperFirst(subject) + " you cast" + from + " have blitz " + o.ManaCost + "."
	}
	if o.Key == GrantedAltCostSpectacle {
		// Falko, Showoff Pilot: the granted keyword with the price read
		// off each card. SpellsText is the printed subject, any "as long
		// as" clause included.
		return fmt.Sprintf("%s have spectacle. Their spectacle cost is equal to their mana cost minus {%d}.",
			gr.SpellsText, gr.ManaCostReducedBy)
	}
	if o.Key == GrantedAltCostBlitz {
		// #5667, Henzie "Toolbox" Torre: the granted keyword, in the
		// printed words.
		with := ""
		if gr.MinManaValue != nil {
			with = fmt.Sprintf(" with mana value %d or greater", *gr.MinManaValue)
		}
		return "Each " + strings.TrimSuffix(subject, "s") + " you cast" + with + " has blitz. The blitz cost is equal to its mana cost."
	}
	if o.ReturnToHand != nil && o.Sacrifice == nil {
		// Peter Parker // Amazing Spider-Man: web-slinging, granted.
		// SpellsText is the singular noun phrase ("legendary spell that's
		// one or more colors").
		return "Each " + subject + " you cast has web-slinging " + o.ManaCost + "."
	}
	if gr.PricedAtManaCost || o.Sacrifice != nil {
		return "Each " + strings.TrimSuffix(subject, "s") + " you cast can be cast by sacrificing a creature, reducing its cost by that creature's mana value."
	}
	fromHand := len(gr.Zones) == 1 && gr.Zones[0] == ZoneHand
	fromExile := len(gr.Zones) == 1 && gr.Zones[0] == ZoneExile
	var limit string
	if gr.Spells.NotOwnedByHolder {
		limit = " that you don't own"
	}
	switch {
	case gr.MaxManaValue != nil:
		limit += fmt.Sprintf(" with mana value %d or less", *gr.MaxManaValue)
	case (gr.MaxManaValueFunc != nil || gr.MaxManaValueOfSource != nil) && gr.MaxManaValueText != "":
		limit += " with mana value less than or equal to " + gr.MaxManaValueText
	}
	if fromHand {
		limit += " from your hand"
	}
	if fromExile {
		limit += " from exile"
	}
	var price string
	switch {
	case o.ManaCost != "":
		price = "pay " + o.ManaCost
	case o.Energy == 1:
		price = "pay {E}"
	case o.Energy > 1:
		price = fmt.Sprintf("pay %d {E}", o.Energy)
	}
	var s string
	switch {
	case gr.LifeEqualToManaValue:
		s = "You may cast " + subject + limit + " by paying life equal to their mana value rather than paying their mana costs."
	case gr.PricedAtManaValue:
		s = "You may pay {X} rather than pay the mana cost for " + subject + " you cast" + limit + ", where X is that spell's mana value."
	case price == "":
		s = "You may cast " + subject + limit + " without paying their mana costs."
	default:
		s = "You may " + price + " rather than pay the mana cost for " + subject + " you cast" + limit + "."
	}
	if o.AsThoughFlash {
		s += " Spells cast this way can be cast as though they had flash."
	}
	// #3174: the once-each-turn limit and the "your turn" clause lead
	// the sentence, as printed.
	switch {
	case gr.EveryPlayer && gr.FirstSpellOnOwnTurn && price == "":
		s = "The first spell each player casts during each of their turns may be cast without paying its mana cost."
	case gr.OnceEachTurn && gr.YourTurnOnly:
		s = "Once during each of your turns, you" + strings.TrimPrefix(s, "You")
	case gr.OnceEachTurn:
		s = "Once each turn, you" + strings.TrimPrefix(s, "You")
	case gr.YourTurnOnly:
		s = "During your turn, you" + strings.TrimPrefix(s, "You")
	}
	return s
}
