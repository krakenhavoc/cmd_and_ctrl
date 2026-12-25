# The cast before a flash hold keeps the held card's mana (#8200, S75)

`Config.FlashHoldRestKeepsMana` (`flash_hold_rest.go`, `spendsFlashHold`; off
is `heuristic-without:FlashHoldRestKeepsMana`). Found by data90 (#3615): 24
all-heuristic four-seat precon games on develop `7a1829317` (roll-up 88),
seeds 9090000 + 100·*t* + *g* (*t* = 1–3, *g* = 0–7), `--rotate --lockstep
--block-grace 0`, turn budget 40, 40 life, `--oracle-text`, `GOMAXPROCS=1`,
decision log `all`.

## The miss

`FlashHoldCastsTheRest` (#7733) turns the flash hold's main-phase pass into
the best other sorcery-speed cast, whatever it leaves for the held card.
data60 noted this on #7733 (seed 7911006, round 12: On the Trail left 8 of
the 10 mana a held Ancient Stone Idol needed, and that seat lost). Seed
9090306, round 11 (`mkc-revenant-recon`, seat 3): at 3 life, with 10 mana
and Ancient Stone Idol (+16.12) held, the bot cast Mirko from the command
zone (+4.89), which left 3 lands. In both opponents' turns the Idol was never
on offer, and the seat died in round 12 with it in hand.

## The rule

The cast is skipped when it would leave the held card unpayable and half
the held card's price is still worth more than it. That is the share
`takeSpendsHeld` uses (`holdRemovalShare`): the card is not lost when the
mana is spent, only the chance to cast it before the bot's next turn. With
no cast left, the hold's pass stands. #7733's own case, two `{1}{R}`
creatures on three Mountains, still casts the one with no flash.

## Measurement

| run | games | result |
|---|---:|---|
| data90's 5 "cast before the flash hold" windows replayed | — | 1 changes: the Idol window, which now passes with the hold. The 4 early ones (Final-Word Phantom or Crackling Spellslinger held, 38–40 life) keep their cast |
| head to head, two `heuristic` vs two `heuristic-without:FlashHoldRestKeepsMana`, `lcc-ahoy-mateys, mkc-revenant-recon, blc-peace-offering, otc-most-wanted` (seeds 9090700–715) and `mkc-revenant-recon, mkc-deep-clue-sea, otc-desert-bloom, dsc-death-toll` (9090800–815), both seatings, develop `7a1829317` | 64 | switch on 32 / 64, 50.0% (Wilson 38.1–61.9); on / off / split 0 / 0 / 32; 30 of 32 deals had the same deck win on the same turn in both seatings |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f`, develop `2c87f1d54` (roll-up 89) and the branch | 24 each | identical game for game: 16 / 24, 66.7% (46.7–82.0), Elo +120, pairs 6 (5 / 1) / 6 split, 0 stalls |
| strength suite | — | develop 2630 / 2848; branch 2631 / 2849 (the new `judged-83d0e845-2411-s3` passes), 0 new misses |

**Verdict:** kept. It is noise in games, because the window is rare, and it
removes a clearly wrong decision.
