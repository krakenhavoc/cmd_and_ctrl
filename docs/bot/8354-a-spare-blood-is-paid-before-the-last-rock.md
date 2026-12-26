# A spare Blood is paid before the last rock (#8354, S75)

A sacrifice cost charged each utility token its whole board value, however many
copies the bot had. In data99's game (seed 9999100, round 14, `otc-most-wanted`),
Laurine, the Diversion's "{2}, Sacrifice an artifact or creature: Goad target
creature" was offered Thought Vessel or any of eleven Blood tokens. Each Blood cost
1.60, as though it were the only one. The Vessel, a spare rock (#5085), cost 0.50.
So the goad was paid with the seat's last nonland mana source and its "no maximum
hand size", and the seat died the next round with eleven Bloods uncracked.

**The rule.** With `Config.PriceSpareUtilityTokens` on (`spare_utility_token.go`),
a utility token of the bot's is spare when, after the payment, the bot still
controls at least `Config.SpareUtilityTokenKeep` (3) other tokens with its name.
A spare one costs 0.30 as a sacrifice.

- The kept copies do everything this one does in the turns ahead. A turn's mana
  cracks one or two Bloods ({1} and a discard each) or Clues ({2} each).
- So the payment gives up one more crack several turns out. That is less than a
  spare rock's 0.50, since a rock makes mana every turn. It is more than a Food
  under a gain lock (0.15, `gain_lock.go`), which does nothing at all.

A utility token here is a noncreature token with no mana ability and at least one
activated row, where every row is activated: Blood, Clue, Food, Map, Gold. A
Treasure makes mana, so `spareManaCost` and `OneShotManaAsToken` price it. A
spare creature token is `spare_token.go`'s (#4991).

`BaselineConfig()` turns the switch off, and
`heuristic-without:PriceSpareUtilityTokens` seats today's heuristic without it.
[Measurement](../bot-measurements/8354-a-spare-blood-is-paid-before-the-last-rock.md).
