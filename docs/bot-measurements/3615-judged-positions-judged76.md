# Judged positions, judged76 (#3615, S75)

judged75's method on develop `7a1829317` (roll-up 88). 24 all-heuristic
four-seat games on 3 new lineups of four precons, each from four different
Commander sets. No lineup was used by judged70–75. Table *t* (1–3) played
8 games at seeds 7676000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep
--block-grace 0 --decision-log --decision-log-mode all`, turn budget 40,
`GOMAXPROCS=1`). Decks come from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened to their front face and its
art-series rows dropped. There were 0 stalls and 0 draws. Two games (seeds
7676105 and 7676302) hit the decision log's 256 MiB cap, so their last
windows were not in the pool.

| table | decks |
|---|---|
| T1 | otc-desert-bloom, dsc-miracle-worker, m3c-creative-energy, blc-squirreled-away |
| T2 | mkc-revenant-recon, lcc-ahoy-mateys, otc-quick-draw, dsc-endless-punishment |
| T3 | blc-family-matters, m3c-tricky-terrain, lcc-blood-rites, mkc-deep-clue-sea |

**The sample.** judged46's weights and quota, drawn with
`random.Random(7676022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). A window qualifies
with two or more distinct non-mana moves. The weights are ×4 for a seat
that lost, ×3 for rounds 4–10 and ×1.5 for three or more non-mana moves,
with at most one window per game and kind. Mulligans and trigger orders are
left out.

**The judging.** There were three blind passes, one per table. Each sheet
held the board, the seat's hand, the graveyards, commander damage, the
stack, the last 30 log lines, the moves without mana taps, and the Oracle
text of every card in view. It did not show the bot's pick. Each
disagreement was then reviewed against the rest of the game's log.

- **Result:** 13 clear windows, 30 arguable and 5 trivial. **2 misses: 4.2%
  of all windows (Wilson 1.2–14.0). The bot agreed on 11 of 13 clear
  windows (84.6%, 57.8–95.7).**
- **The review** changed one blind call. `T3-01` (seed 7676304, round 5)
  was a clear miss: Pongify at an opponent's Owlin Spiralmancer in the end
  step before the bot's turn. The judge read it as premium removal spent on
  a modest creature. But the seat also held Reality Shift and Arcane
  Denial, the one Island was idle, and a 3/4 flier became a 3/3 Ape on the
  ground. The window is arguable.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-516c6d6a-538-s3` (`T3-16`) | choice | 7676305, T3, round 4 (lcc-blood-rites) | #8192 (new, fixed on `-1`) |
| `judged-44203ade-1183-s2` (`T1-06`) | activate | 7676107, T1, round 7 (blc-squirreled-away) | #8193 (new, fixed on `-2`) |

- **#8192:** Clavileño's attack trigger makes an attacking Vampire a Demon
  that "gains 'When this creature dies, draw a card and create a tapped 4/3
  … Vampire Demon creature token with flying.'" Offered Viscera Seer, which
  can sacrifice itself, and Clavileño, the commander, the bot took the
  commander (0.499 against 0.466). #6895's `own_pick_gain.go` prices a
  helping grant by the host's body. That is right for a pump and backwards
  for a payoff the host's death cashes. judged24's known miss
  `judged-29098c95-1339-s2` is the same window on another board.
- **#8193:** at 34 life with two idle Forests, the bot ate a Food for 3 life
  (the flat +0.50) beside Insatiable Frugivore, whose "{3}{B}, Sacrifice X
  Foods" pump makes each Food +1/+0 and menace for a dozen creatures.
  #7671's `LastManaTapKept` keeps a Food only while it is the last token
  Hazel can tap. Closed #7671 has the same shape beside Gilded Goose (bot57).
  In the 24 games, 9 Foods were eaten for life, and this was the 1 beside
  such a row.

**Off the sample.** The scan covered every card offered 10 or more times
and never used. Nothing in it is a clear miss.
- **Situational:** Commander's Sphere's draw, Temple Bell, Enhanced
  Surveillance's exile, Bident of Thassa, Kaza's cost reduction,
  Reassembling Skeleton, Drowner of Hope, Ayara's draw, Captivating Crew,
  Thassa's unblockable, Mask of Griselbrand and Rain of Riches.
- **Professional Face-Breaker** (445 offers): priced as #2480's impulse.
  The offers came in combat, on opponents' turns or with no mana to play
  the card, where it is below passing.
- **Ant Queen** (17 offers): +0.74 each time, waiting for the stack, and
  then the main phase's mana went to bigger casts.

**In the suite.** judged76 adds 5 `judged` positions:
- **On `-1`:**
  - The #8192 miss `judged-516c6d6a-538-s3`, now passing. judged24's
    `judged-29098c95-1339-s2` passes too, so its known-miss file is gone.
  - Three agreements:
    - `judged-e196eafc-1383-s1` (T1-09): Tireless Tracker on four lands.
    - `judged-57453175-1362-s2` (T2-08): Mirko before any surveil.
    - `judged-9a11f1df-2081-s3` (T3-12): Ulvenwald Hydra blocks the Vampire
      Demon.
- **On `-2`:** the #8193 miss `judged-44203ade-1183-s2`, now passing.

## The fix on `-1`: #8192

`Config.DeathGrantOnCheapest` (`death_grant_pick.go`; off is
`heuristic-without:DeathGrantOnCheapest`) prices a grant of a "when this
creature dies" payoff on a pick among the bot's own creatures as a fixed
ceiling less what losing the host costs (`sacrificeLoss`, the commander's
tax included). It is halved for a host none of the bot's own sacrifice
outlets lists in its `sacrifice_options`. The halving is judged22's
`judged-b6ea36f1-977-s3`: Master of Dark Rites can sacrifice only another
creature, so the grant goes on the Vampire token it can take, as the judge
said, not on Master. The wording read is the row's "gains a dies trigger",
or a quoted "when this creature dies" grant that draws or creates.

| measurement | result |
|---|---|
| `judged-516c6d6a-538-s3` | the grant goes on Viscera Seer; with the switch off it goes on Clavileño (`suite/issue8192_test.go`) |
| `judged-29098c95-1339-s2` (judged24's known miss) | now passes; its known-miss file is deleted |
| guard `judged-b6ea36f1-977-s3` | the grant goes on the Vampire token Master of Dark Rites can sacrifice; with the switch off, on Mavren Fein. The judge accepts both |
| head to head, on vs off: blc-family-matters, m3c-tricky-terrain, lcc-blood-rites, mkc-deep-clue-sea at seeds 7676600–615; lcc-blood-rites, otc-grand-larceny, dsc-death-toll, m3c-creative-energy at 7676700–715; both seatings, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1` | on 31 / 64, 48.4% (Wilson 36.6–60.4). Deals the same policy won in both seatings: on 0, off 1. 26 of the 32 deals played the same game in both seatings, so the switch changed 6. 0 draws, 0 stalls. Noise |
| `boteval strength --seeds 4` (curated tables) against the pin | on 16 / 24 (66.7%, 46.7–82.0%), Elo +120; off 16 / 24, identical game by game. 0 stalls. Noise: 24 games |
| strength suite | 2852 positions, 2635 pass (92%), 217 known misses, 0 new misses; the pin passes 868 |

## The fix on `-2`: #8193

`Config.FoodKeptAsFuel` (`food_fuel.go`; off is
`heuristic-without:FoodKeptAsFuel`): a Food the bot would eat for life
waits, below passing, while another of its own activated or mana abilities
lists it among the Foods its sacrifice cost takes. The life comes first in
the danger zone, for a Food dying anyway, and when a life-gain payoff
prices the eating (#7080).

| measurement | result |
|---|---|
| `judged-44203ade-1183-s2` | the bot passes; with the switch off it eats the Food (`suite/issue8193_test.go`, `food_fuel_internal_test.go`). A sacrifice cost that names no Foods, or 5 life, eats it as before |
| head to head, on vs off: otc-desert-bloom, dsc-miracle-worker, m3c-creative-energy, blc-squirreled-away at seeds 7676600–615; blc-squirreled-away, mkc-deep-clue-sea, lcc-ahoy-mateys, otc-most-wanted at 7676700–715; both seatings, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1` | on 32 / 64, 50.0% (Wilson 38.1–61.9). Deals the same policy won in both seatings: on 0, off 0. 29 of the 32 deals played the same game in both seatings, so the switch changed 3. 0 draws, 0 stalls. Noise |
| `boteval strength --seeds 4` (curated tables) against the pin | on 16 / 24 (66.7%, 46.7–82.0%), Elo +120; off 16 / 24, identical game by game. 0 stalls. Noise: 24 games |
| strength suite | 2849 positions on `-2` alone, 2631 pass (92%), 218 known misses, 0 new misses; the pin passes 864 |

Each fix is kept because it removes a clearly wrong decision with no
regression in games or the suite.

**Not done this round:**
- A third fix: no other class met the bar.
- The pin's agreement on the clear windows.
