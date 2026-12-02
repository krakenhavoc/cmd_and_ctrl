package effects

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// flashback_exile_x.go — #6122: a flashback cost whose non-mana part
// fixes X. Summons of Saruman ({X}{U}{R}):
//
//	"Flashback—{3}{U}{R}, Exile X cards from your graveyard."
//
// The flashback cost is an alternative cost that includes X (CR 107.3a:
// "If a spell … has a mana cost, alternative cost, additional cost, and/or
// activation cost with an {X}, [-X], or X in it … the controller …
// chooses and announces the value of X"), so CR 107.3b does not lock X at
// 0: the caster announces X with the cast (CR 601.2b) and names exactly X
// cards in their graveyard on `alt_cost_ids`, which are exiled as the cost
// is paid (CR 601.2h). The spell reads that X with ctx.X() everywhere its
// text says X. X = 0 exiles nothing.

// FlashbackExileX is "Flashback—<mana>, Exile X cards from your
// graveyard" (#6122, CR 702.34a): Flashback's cast from the graveyard and
// its exile on leaving the stack, with a graveyard exile of X cards beside
// the mana, X being the spell's X. The card file lists ZoneGraveyard in
// CastableZones, as for Flashback, and declares XMatters.
//
//	AlternativeCosts: []game.AlternativeCost{FlashbackExileX("{3}{U}{R}")},
func FlashbackExileX(mana string) game.AlternativeCost {
	ac := Flashback(mana)
	ac.Label = "Flashback—" + mana + ", Exile X cards from your graveyard"
	spec := CardsInYourGraveyard(0, "X cards from your graveyard")
	spec.CountFromX = true
	ac.ExileFromGraveyard = spec
	ac.PayLabel = "X cards from your graveyard"
	return ac
}

// checkAltCostExileX is the boot-time rule for an alternative cost whose
// graveyard exile counts X (#6122), or since #5458 (S82) whose sacrifice
// does: the spell must read X (XMatters), and nothing else in the offer may claim the same announced X — no {X} in
// its mana, no counter removal of X — since one X cannot pay two printed
// costs. Every other card component counts a printed number.
func checkAltCostExileX(spec Spec, ac game.AlternativeCost) {
	for _, s := range []*game.TargetSpec{ac.ExileFromHand, ac.ReturnToHand} {
		if s != nil && s.CountFromX {
			panic(fmt.Sprintf("effects.Register: %q alternative cost %q counts a component other than a graveyard exile, a sacrifice or a discard by X — only FlashbackExileX, FlashbackSacrificeX and FlashbackDiscardX do", spec.Name, ac.Key))
		}
	}
	if !ac.CardCountFromX() {
		return
	}
	switch {
	case !spec.XMatters:
		panic(fmt.Sprintf("effects.Register: %q alternative cost %q exiles or sacrifices X but the card does not read X (XMatters)", spec.Name, ac.Key))
	case strings.Contains(ac.ManaCost, "{X}"):
		panic(fmt.Sprintf("effects.Register: %q alternative cost %q exiles X cards AND has {X} in its mana — one announced X cannot pay both", spec.Name, ac.Key))
	case ac.CountersDefineX():
		panic(fmt.Sprintf("effects.Register: %q alternative cost %q exiles X cards AND removes X counters — one announced X cannot pay both", spec.Name, ac.Key))
	case ac.DiscardFromHand != nil:
		// #5458 (S82): the discard form is a plain clause, one count.
		if len(ac.DiscardFromHand.EachOf) > 0 || ac.DiscardSharesColorWithSpell {
			panic(fmt.Sprintf("effects.Register: %q alternative cost %q discards X with a set or colour rule — no printed card has one", spec.Name, ac.Key))
		}
	case ac.Sacrifice != nil:
		// #5458 (S82): the sacrifice form is a plain clause, one count.
		if len(ac.Sacrifice.EachOf) > 0 || ac.Sacrifice.ManaValueEqualsX || ac.ReducedBySacrificedManaValue {
			panic(fmt.Sprintf("effects.Register: %q alternative cost %q sacrifices X with a set, mana-value or emerge rule — no printed card has one", spec.Name, ac.Key))
		}
	case ac.GraveyardTopOnly || len(ac.ExileFromGraveyard.EachOf) > 0 || ac.ExileFromGraveyard.ManaValueEqualsX:
		panic(fmt.Sprintf("effects.Register: %q alternative cost %q exiles X cards with a top-only, set or mana-value rule — no printed card has one", spec.Name, ac.Key))
	}
}

// FlashbackExileXMatching is FlashbackExileX narrowed to the cards a
// clause names (#5458, S82): Flash of Insight's "Flashback—{1}{U}, Exile X
// blue cards from your graveyard." `label` is the clause as printed
// ("X blue cards from your graveyard"). The spell itself is on the stack
// as the cost is paid (CR 601.2a), so it can never pay its own cost.
//
//	AlternativeCosts: []game.AlternativeCost{FlashbackExileXMatching("{1}{U}", "X blue cards from your graveyard", OfColor("U"))},
func FlashbackExileXMatching(mana, label string, preds ...CardPredicate) game.AlternativeCost {
	ac := Flashback(mana)
	ac.Label = "Flashback—" + mana + ", Exile " + label
	spec := CardsInYourGraveyard(0, label, preds...)
	spec.CountFromX = true
	ac.ExileFromGraveyard = spec
	ac.PayLabel = label
	return ac
}

// FlashbackSacrificeX is "Flashback—<mana>, Sacrifice X <permanents>"
// (#5458, S82, CR 702.34a, CR 107.3a): Firecat Blitz's "Flashback—{R}{R},
// Sacrifice X Mountains." The flashback cost is an alternative cost that
// includes X, so the caster announces X with the cast (CR 601.2b) and
// names exactly X permanents they control matching the clause on
// `alt_cost_ids`; they are sacrificed as the cost is paid (CR 601.2h).
// The spell reads that X with ctx.X(). X = 0 sacrifices nothing. The card
// file lists ZoneGraveyard in CastableZones and declares XMatters.
//
//	AlternativeCosts: []game.AlternativeCost{FlashbackSacrificeX("{R}{R}", "X Mountains", HasSubtype("Mountain"))},
func FlashbackSacrificeX(mana, label string, preds ...CardPredicate) game.AlternativeCost {
	ac := Flashback(mana)
	ac.Label = "Flashback—" + mana + ", Sacrifice " + label
	spec := SacrificeSpec(label, preds...)
	spec.CountFromX = true
	ac.Sacrifice = spec
	ac.PayLabel = label
	return ac
}

// FlashbackDiscardX is "Flashback—<mana>, Discard X cards" (#5458, S82,
// CR 702.34a, CR 107.3a): Conflagrate's "Flashback—{R}{R}, Discard X
// cards." The flashback cost is an alternative cost that includes X, so
// the caster announces X with the cast (CR 601.2b) and names exactly X
// cards in their hand on `alt_cost_ids`; they are discarded as the cost is
// paid (CR 601.2h), through the discard helper's cost path, so madness and
// "whenever you discard" see them. The spell reads that X with ctx.X().
// X = 0 discards nothing. The card file lists ZoneGraveyard in
// CastableZones and declares XMatters.
//
//	AlternativeCosts: []game.AlternativeCost{FlashbackDiscardX("{R}{R}")},
func FlashbackDiscardX(mana string) game.AlternativeCost {
	ac := Flashback(mana)
	ac.Label = "Flashback—" + mana + ", Discard X cards"
	spec := CardInYourHand("X cards").WithCount(0, 0)
	spec.CountFromX = true
	ac.DiscardFromHand = spec
	ac.PayLabel = "X cards"
	return ac
}
