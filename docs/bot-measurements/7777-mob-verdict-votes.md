# #7777: Mob Verdict priced by its votes

`Config.PriceVoteSweeps` (`vote_sweep.go`). Off =
`heuristic-without:PriceVoteSweeps`. Develop `8e287ec66` (roll-up 63). Card
data comes from the `work/s82-cards` dump, with its 35 `reversible_card`
printings flattened.

## What changed

Mob Verdict declared no purpose and sat at the flat cast price of a spell that
declares nothing: about 3 casts in 150 windows (#7777). bot51 declared it as a
`Partial` opponents-only 2-damage sweep and the cast rate did not move (5 / 92
against 4 / 82), because `Partial` prices half of one strike on every opponent.

The card now declares `Sweep.ByVote` beside `OpponentsOnly` and `Partial`, so a
reader that does not know the field still prices that upper bound. With the
switch on, the heuristic prices the votes it expects. The caster's vote goes to
any opponent alike, and each opponent votes for another opponent alike, as the
card's ballot hints have them. With one opponent left, that opponent can only
vote for the caster, who draws. For each opponent, each further strike (up to
three) is the sweep price of one more 2 damage on their creatures, times the
chance of that many votes. The player damage is priced at `DamageToOpponent`,
capped at their life, plus `LethalBonus` times the chance the votes kill. The
price does not depend on which opponent the bot's own ballot names, so it does
not overlap #7774's vote change (`feat/bot-r11-bot51-1`).

## Head to head

Two `heuristic` chairs (`on`) against two
`heuristic-without:PriceVoteSweeps` chairs (`off`), 16 deals per seating,
lockstep, rotation, `--block-grace 0`, turn budget 60, `GOMAXPROCS=1`. The
second seating swaps the chairs on the same seeds. Decks stay with their
chairs, so on tables 2 and 3 one policy holds both Mob Verdict decks in each
seating.

| table (decks by chair) | seeds | seating A: on wins | seating B: on wins | Mob Verdict cast / windows, on | off |
|---|---|---:|---:|---:|---:|
| mkc-deadly-disguise, mkc-blame-game, m3c-creative-energy, lcc-blood-rites | 7777600–615 | 6 / 16 | 11 / 16 | 4 / 19 | 3 / 48 |
| mkc-blame-game, otc-most-wanted, mkc-deadly-disguise, dsc-jump-scare | 7777700–715 | 10 / 16 | 5 / 16 | 6 / 16 | 3 / 71 |
| mkc-deadly-disguise, otc-grand-larceny, mkc-blame-game, dsc-endless-punishment | 7777800–815 | 6 / 16 | 9 / 16 | 4 / 23 | 2 / 55 |
| **all** | | 22 / 48 | 25 / 48 | **14 / 58 (24%)** | **8 / 174 (4.6%)** |

Both seatings: **on 47 / 96, 49.0% (Wilson 95% 39.2–58.8)**. Deal pairs: on won
both seatings 1, off won both 2, split 45. 0 stalls, 0 draws. On tables 2 and 3
the holder of both Mob Verdict decks won 16 / 32 as `on` and 18 / 32 as `off`.
The game result is noise.

After the rebase onto roll-up 64 (`e243a22fb`, which adds #7774's
`VotePlayersByThreat`), table 2 was played again in both seatings: on 15 / 32,
46.9% (30.9–63.6), pairs 0 / 1 / 15 split; Mob Verdict cast in 6 / 19 windows
for `on` and 3 / 71 for `off`. The price still takes the opponents' votes as
spread alike, where the bots now send them to the leader; it does not lean on
either.

## The windows

On table 2 both seatings were replayed with `--decision-log-mode all`. The
policies differ only in this price, so a deal plays the same up to the first
Mob Verdict window they price differently.

- Seed 7777711, turn 9: one opponent was at 1 life with three x/2s, and the
  other opponent's vote had to go to them. `off` priced the cast at 3.74 and
  cast Gadrak, the Crown-Scourge (7.26). `on` priced it at 40.50 for the kill
  and cast it.
- Seed 7777704, turn 7: the bot was at 7 life with no creatures, and the
  opponents had eleven creatures, six of them 1/1s. `off` priced the cast at
  -1.00 and passed priority in both main phases. In the `on` seating the
  same seat had already cast it on turn 4 (priced 2.22, over Trail of
  Mystery at 1.20, which `off` cast there), into two opponents' 1/1s and
  2/2s.
- All six of `on`'s casts in that log went into at least two opposing x/2s,
  or made the kill. None hit its own creatures, which the card spares.

The switch is kept because it removes clearly wrong holds and raises the cast
rate from 4.6% to 24% of the windows where the card is offered, with no
regression in games or in the suite.

## Against the pin

`boteval strength --tables precon --seeds 4` (48 games, seeds 1000–1003):

| | games | suite |
|---|---|---|
| develop `8e287ec66` | 31 / 48, 64.6% (50.4–76.6), Elo +104, pairs 9 / 2 / 13 split, 0 stalls | 2752 positions, 2362 pass, judged 1976 / 2366 |
| this branch | identical, table by table and deck by deck | identical, 0 new misses |

The precon tables deal Mob Verdict in the MKC table's mkc-blame-game and
mkc-deadly-disguise; in these 48 games the change moved no result. No
strength-suite position holds a Mob Verdict window, and none was added: every
frozen view predates `by_vote`.
