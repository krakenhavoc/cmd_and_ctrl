package effects

import (
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap12_keyword_division_helpers.go — the resolution half of
// "Distribute the sacrificed creature's keyword abilities among any number
// of other target creatures until end of turn" (Some Disassembly Required,
// S82 GAP12; game/keyword_division.go announces the division).

// GiveDividedKeywordsUntilEOT gives each still-legal target the keyword
// abilities the activation divided to it, until end of turn: its keyword
// tokens and its keyword parts, as one layer-6 effect per target. A target
// that became illegal gets nothing and its share is not moved (CR 608.2b).
// It returns how many keyword abilities were divided.
func GiveDividedKeywordsUntilEOT(ctx *Context, label string) (int, error) {
	div := ctx.Item.KeywordDivision
	if len(div) == 0 {
		return 0, nil
	}
	legal := make(map[uuid.UUID]bool)
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			legal[t.ID] = true
		}
	}
	var order []uuid.UUID
	tokens := map[uuid.UUID][]string{}
	parts := map[uuid.UUID][]string{}
	for _, d := range div {
		if !legal[d.Target] {
			continue
		}
		if _, seen := tokens[d.Target]; !seen {
			if _, seen = parts[d.Target]; !seen {
				order = append(order, d.Target)
			}
		}
		if d.Token != "" {
			tokens[d.Target] = append(tokens[d.Target], d.Token)
		}
		if d.Part != "" {
			parts[d.Target] = append(parts[d.Target], d.Part)
		}
	}
	for _, id := range order {
		var mods []game.Mod
		if kws := tokens[id]; len(kws) > 0 {
			mods = append(mods, game.AddKeywordsMod(kws...))
		}
		if keys := parts[id]; len(keys) > 0 {
			mods = append(mods, game.GrantAbilitiesMod(keys...))
		}
		if len(mods) == 0 {
			continue
		}
		if err := CheckGrantMods(mods); err != nil {
			return 0, err
		}
		if err := (ScopedEffectFor{Target: id, Mods: mods, Duration: DurationUntilEndOfTurn(ctx), Label: label}).Apply(ctx); err != nil {
			return 0, err
		}
	}
	return len(div), nil
}

// ItIsDecember reports whether the server's calendar says December (S82
// gap7's calendar: the server clock, in UTC).
func ItIsDecember(ctx *Context) bool {
	return ctx.Game.CalendarNowForEffect().Month() == time.December
}
