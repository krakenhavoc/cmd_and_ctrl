package effects

import (
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d070_helpers.go — S82 OLD gap batch d070 (Dissension, #5598).

// OldD070MoveAPlusOneCounterFromTargetOntoThis is Cytoplast Root-Kin's "Move a
// +1/+1 counter from target creature you control onto this creature." It is
// Combine Guildmage's move (the counter goes on first, through the ordinary
// counter window, and comes off the first creature only if it did) with the
// ability's own source as the second creature. A source that has left the
// battlefield, or come back as a new object (CR 400.7), receives nothing.
func OldD070MoveAPlusOneCounterFromTargetOntoThis(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	from, ok := ctx.ClauseTarget(0)
	if !ok || from.Kind != game.TargetCard || !SourceIsStillThisPermanent(g, item) {
		return nil
	}
	src, ok := g.LookupCardForEffect(from.ID)
	if !ok || src.Counters[game.CounterPlusOne] <= 0 {
		return nil
	}
	then := ctx.Tail(s82OldB177TakeOne)
	then.Carry = []uuid.UUID{from.ID}
	return g.AddCounterByKeyedForEffect(item.Controller, item.SourceCardID, game.CounterPlusOne, 1, then)
}

// OldD070PutACounterOnEachOtherCreatureWithOne is Cytoplast Root-Kin's "put a
// +1/+1 counter on each other creature you control with a +1/+1 counter on
// it": the creatures are picked as the ability resolves (CR 608.2c) and each
// gets its counter as one placement (Basri's Solidarity's shape).
func OldD070PutACounterOnEachOtherCreatureWithOne(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.InstanceID != item.SourceCardID && c.Controller == item.Controller && c.IsCreature() && c.Counters[game.CounterPlusOne] > 0 {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneBattlefield {
			continue
		}
		if err := (AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}

// OldD070ManaForCost reads a mana cost as the mana it stands for (Elemental
// Resonance: "add mana equal to enchanted permanent's mana cost"). It returns
// the coloured part as a Produced string and the generic part as a count of
// {C}, so a cost of any size never builds a long string.
//
//   - a number n is n colorless mana; {C} is one colorless mana;
//   - a coloured symbol, {W}, is one mana of that colour, and so is a
//     Phyrexian one ({W/P}) and a "two-or-colour" hybrid one ({2/W}), which is
//     a white symbol;
//   - a symbol of several colours ({W/U}, {C/R}, {G/W/P}) is a pick of one of
//     them, queued as a pipe slot the controller answers (the card's reminder
//     text: "If a mana symbol has multiple colors, choose one");
//   - {X} is 0 on the battlefield, and {S}, a mana from a snow source, names
//     no type of mana to add, so it adds none.
func OldD070ManaForCost(cost string) (produced string, generic int) {
	for _, sym := range oldD070CostSymbols(cost) {
		if n, err := strconv.Atoi(sym); err == nil {
			generic += n
			continue
		}
		if strings.Contains(sym, "/") {
			var opts []string
			for _, part := range strings.Split(sym, "/") {
				switch part {
				case "W", "U", "B", "R", "G", "C":
					if !slices.Contains(opts, part) {
						opts = append(opts, part)
					}
				}
			}
			switch len(opts) {
			case 0:
			case 1:
				if opts[0] == "C" {
					generic++
				} else {
					produced += "{" + opts[0] + "}"
				}
			default:
				produced += "{" + strings.Join(opts, "|") + "}"
			}
			continue
		}
		switch sym {
		case "W", "U", "B", "R", "G":
			produced += "{" + sym + "}"
		case "C":
			generic++
		}
	}
	return produced, generic
}

// oldD070CostSymbols is the text of each {…} symbol in a mana cost.
func oldD070CostSymbols(cost string) []string {
	var out []string
	for {
		i := strings.IndexByte(cost, '{')
		if i < 0 {
			return out
		}
		j := strings.IndexByte(cost[i:], '}')
		if j < 0 {
			return out
		}
		out = append(out, cost[i+1:i+j])
		cost = cost[i+j+1:]
	}
}

// OldD070AddManaEqualToEnchantedCost is Elemental Resonance's effect: the
// Aura's controller adds mana equal to the mana cost of the permanent it
// enchants, read as the trigger resolves (a permanent that is no longer there,
// or has no mana cost, gives nothing).
func OldD070AddManaEqualToEnchantedCost(g *game.Game, item *game.StackItem) error {
	aura, ok := g.LookupCardForEffect(item.SourceCardID)
	if !ok || !OnBattlefield(g, item.SourceCardID) {
		return nil
	}
	host := g.AttachedHostOf(&aura)
	if host == nil {
		return nil
	}
	produced, generic := OldD070ManaForCost(host.ManaCost)
	ctx := NewContext(g, item)
	if generic > 0 {
		if err := (AddMana{Amount: ManaN(generic, "C")}).Apply(ctx); err != nil {
			return err
		}
	}
	if produced != "" {
		return AddMana{Produced: produced}.Apply(ctx)
	}
	return nil
}
