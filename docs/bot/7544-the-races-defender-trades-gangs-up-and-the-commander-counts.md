# The race's defender trades, gangs up, and the commander counts (#7544, #7545, S75)

`blockToSurvive` is what the race and the attrition search think the
defender does. It blocked where the blocker lives, chumped to survive and
joined a block to kill. In bot34's commander audit that sent Olivia (5/5
flying, the bot's commander) at an untapped 1/1 deathtouch reach creature,
Kaust (2/2, the commander) at a 2/2 token, and Satya (3/5 menace, the
commander) at an untapped Tarmogoyf and a 1/1 Human, each on an attrition
line that read "0 of mine for 0 of theirs". Four switches, all on:

- **`Config.RaceDefenderTrades`** (`race_trade.go`). After its other
  blocks, the model blocks a commander of the bot's still unblocked with the
  cheapest spare blocker that kills it alone and costs less than it is worth. The cost is a token's reduced body, or a card's body or
  board value, and above `BlockCardTradeLife` with three or more players left, the
  `BlockCardTradeCost` a card costs, as `decideBlock` charges it. The
  attacker's worth is its body or board value without a commander's tax,
  as in `decideBlock`, so a 3/3 is not predicted to trade for a 3/3
  commander. One creature never trades with a menace attacker.
  Any other attacker is the next switch's.
- **`Config.RaceDefenderTradesSpares`** (`race_trade_spare.go`, the owner's
  decision of 2026-12-24). The model also trades a spare blocker for an
  ordinary attacker, where `decideBlock` would: the kill, plus the life
  saved at the defender's total, less the blocker and the
  `BlockCardTradeCost`. The blocker must also be worth less than the
  attacker, which `decideBlock` does not ask: at a low total it trades a Bear
  for a Bear, and the race still does not count that. A race or an exchange
  has to hold without the trade too, so the switch refuses some and allows
  none that were refused before.
- **`Config.AttritionPricesCommander`** (`race_trade.go`). An exchange
  counts creatures, and a commander cast again (#2474) was not counted at
  all. One that loses the bot's commander to blockers worth less, together,
  than the commander and its tax is refused; dying to a blocker that lives
  is worth nothing. A commander for a commander still passes. When that
  leaves the search with no line, it looks once more with the commander
  home, so the rest of the board can still attack.
- **`Config.RaceFindsGangKill`** (`race_gang.go`). The matching of
  surviving blockers goes for damage stopped, so it put the Tarmogoyf on
  another attacker, where it also lives. Now the attackers the model leaves
  alive are tried from the one worth most down, its commander tax included:
  a blocker that lives in front of it goes there first and the cheapest
  others join to kill it (`gangJoin`). The answer is kept when the defender
  comes out ahead (`defenceValue`: kills, less losses, less the life the
  damage costs) and still lives. At most one gang is found this way, and
  two blockers that would each die to the attacker are not looked for,
  except as below.
- **`Config.RaceFirstStrikeGang`** (`race_first_strike_gang.go`, #7845,
  #3615 bot62). First strikers are the exception: each dies to the
  attacker alone, but together their first-strike damage destroys it
  before it deals any (CR 510.4), so none dies. In seed 6262400, turn 21,
  the race read "28 now" with Annoyed Altisaur (6/5, trample) unblocked;
  Knight of the White Orchid and Thalia, Heretic Cathar double-blocked it
  and killed it for nothing. Now `anchoredGang` also tries the cheapest
  first strikers able to block the attacker until together they destroy
  it first (`diesFirst`), priced on `lossValue` like the anchored gangs.
  `heuristic-without:RaceFirstStrikeGang` turns it off; `BaselineConfig()`
  leaves it off.

The defender may also decline a trade or a gang, so the race has to beat
that answer too (`plainAnswer`): its two numbers, its crack-back, its sure
damage and its free-kill check are never better for the bot than with the
switches off (`TestATradingDefenderNeverHelpsARace`).

The two-turn race may still spend the commander; only the attrition search
refuses to. `BaselineConfig()` turns all four off; `heuristic-racenotrades`,
`heuristic-attritionfreecommander` and `heuristic-racegangblind` seat
today's heuristic with one off.
