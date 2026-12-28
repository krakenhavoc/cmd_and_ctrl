# #9506: a two-colour 60-card arena deck, and the keep's colours (bot268)

`arena-standard-boros` (`server/internal/botarena/standarddeck_boros.go`)
and `Config.OpeningBottomKeepsColours` (`opening_bottom.go`). The setting
is 1v1 Standard (60 cards, 20 life, no free mulligan). Base:
`feat/bot-r11-bot267-1` (`22bfa2227`, #9488), which adds
`MULLAUDIT_TABLES=standard`. Card data comes from the `work/s82-cards`
dump.

## The deck

The shipped Standard decks are mono-coloured on basics, so no keep could
be short of a colour. The arena deck is Boros, an evaluation deck like the
wide decks (pickers don't offer it, `decks.Lookup` doesn't see it): 24
lands, of which six are duals (two each of Sacred Foundry, Inspiring
Vantage and Wind-Scarred Crag), with nine Mountains and nine Plains.
Spells run about two white to one red: single-pip one- and two-drops in
both colours, double-pip Dauntless Veteran, Sunspine Lynx, Serra Angel and
Twinflame Tyrant, and two Lightning Helix. Every card is Standard-legal in
the dump and graded full (`TestStandardArenaDecksMeetTheStandardBar`,
`TestStandardArenaDecksLoadFromDump`). `MULLAUDIT_TABLES=standard` now
seats its mirror and both crosses, and `standard-boros` seats those
three tables alone.

## The audit

`TestMulliganAudit`, `MULLAUDIT_TABLES=standard-boros MULLAUDIT_GAMES=16
MULLAUDIT_SEED=2680000`: 48 base games (16 per table), 64 Boros seats,
83 Boros windows, plus 57 counterfactual replays.

| check | n | result |
|---|---:|---|
| Boros keeps | 64 | 8 kept lands of one colour only. 7 of the 8 held a spell those lands cast by three mana |
| keep with no spell its lands cast by three | 1 | seed 2680005 seat 1, after a six-land seven. The six-card hand was two Mountains and only white spells. It kept rather than go to five ("not digging past six"). That is a judgement call, so it isn't filed |
| mulligans | 19 | all for one or no land, or six lands |
| London bottom picks | 17 | **2 wrong**, below. The rest kept the colours the spells need |

The two wrong picks had one cause. A keep that already holds the lands it
wants (`enough`) skipped the per-spell shortfall discount, so every land
it could bottom kept the same price, and the first one offered went:

| seed, seat | seven seen | bottomed | right |
|---|---|---|---|
| 2681013, 1 | Plains, three Mountains, Inspiring Vantage, Dauntless Veteran ({1}{W}{W}), Knight of Grace | the only Plains | a Mountain |
| 2680008, 1 | Lightning Helix, Inspiring Vantage, two Plains, Mountain, Emberheart Challenger, Sunspine Lynx ({2}{R}{R}) | Inspiring Vantage | a Plains |

`Config.OpeningBottomKeepsColours` still discounts each kept spell by the
coloured pips its kept lands leave unmade (`keptColourShort`). Both picks
are pinned in `opening_bottom_colours_test.go`, with the switch off
reproducing the old pick.

## Measurement

| run | seeds | games | result |
|---|---|---|---|
| audit replayed on the branch (`MULLAUDIT_NOCF=1`) | 2680000–2682015 | 48 | 2 of 22 bottom picks changed, the two above. No other pick moved |
| head to head, heuristic vs `heuristic-without:OpeningBottomKeepsColours`, 1v1, 20 life, lockstep, each deal in both seatings: Boros mirror, and Boros against each mono deck with each side on each deck | 2686000–2686159 | 1600 decided | **800 / 1600, 50.0% (47.6–52.4)**. Deals won both ways 0 / 0, 800 split. 9 of 800 deals played differently; the same chair won all 9 |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` (curated Commander tables) | 1000–1003 | 24 | 14 / 24, 58.3% (38.8–75.5), Elo +58, pairs 3 / 1 / 8, **on and off alike** |
| strength suite | | 2964 | 2775 on, 2775 off, 0 new misses |

The switch fires in about 3% of Boros seats, so the games can't tell it
from noise. It is kept because it removes a clearly wrong decision with
no regression.
