# A shuffle or an exile prices the top card the bot knows (#9776, #9816, S75)

look19's audit for the #8362 look-ahead series asked whether the heuristic uses a known
next draw, meaning a top card that is revealed or known: Courser of Kruphix, Oracle of Mul Daya,
Mystic Forge, a scry's keep, an explore's reveal. It read every decision made
while the seat's own view showed its top card, in 28 logged four-seat games on
develop `b0e0ebc8f`: curated tables 1 and 2, wide table 1 and the `lcc`
precon table (seeds 1190000–1190005), and the `m3c` precon table (seeds
1190000–1190003), all `--lockstep --rotate --oracle-text
--decision-log-mode all`.

Two moves gave up a known top without pricing it:

- **A shuffle of the bot's own library** (#9776). In curated seed 1190002,
  turn 5, Oracle of Mul Daya showed Avenger of Zendikar. The bot cast
  Sakura-Tribe Elder and sacrificed it at once (+0.90 against a pass at 0).
  The shuffle sent Avenger away, and Tatyova's landfall drew Hour of Promise
  in its place. In seed 1190005, Solemn Simulacrum's search shuffled away
  Overrun for a twelfth land.
- **Mystic Forge's "{T}, Pay 1 life: Exile the top card of your library."**
  (#9816). It was a flat +0.73 whatever the card. In `m3c` seed 1190002 the
  bot exiled Beast Within at 22 life and Eternal Witness at 13.

## The change

`shuffle_known_top.go`, with two switches, both on in `DefaultConfig` and off
in `BaselineConfig`:

- `ShuffleReadsKnownTop`: a move that searches the bot's library and shuffles it
  is charged the known top's `drawValue` less `libraryMean`. That's the comparison
  #7410's ordered-top shuffle makes. It covers an activated row whose text
  searches "your library" and shuffles, a spell that declares
  `searches_library`, and the accept of an optional "— search for …?".
  The charge is capped at a card in hand (`Weights.Hand`, 1.20), so a fetch
  needed for mana now isn't held behind a seven-drop.
- `ExileTopReadsKnownTop`: an activation that exiles the top card of the
  bot's library with no "play", "cast" or "hand" in its text is charged the
  same, uncapped. A held Forge costs nothing, because the top card is drawn
  at the next draw step.

A top worse than the library's average is **no credit**. An earlier build
credited it. `drawValue` reads Black Market Connections (an enchantment with
no declared purpose) as a poor draw, and the credit took Forge's exile over
casting Eternal Witness in `judged-282389fa-2543-s1`. That was the suite's
only new miss, and it is gone now.

Only the seat's own view is read: the top card it is shown, and the cards
seen out of its library for the mean.

## Measured

Head to head, two chairs with the switch against two without, rotated. Each
deal is played twice with the policies' chairs swapped, so each side plays
every deck on every deal. Decks go with their contestant, so in one seating
the switch plays the table's Courser, Oracle or Forge decks and in the other
the baseline does.

| switch | tables, seeds | games | switch on wins | share (Wilson 95%) | Elo | deals won both seatings |
|---|---|---:|---:|---|---:|---|
| ShuffleReadsKnownTop | curated 1, 1193000–1193031 | 64 | 31 | 48.4% (36.6–60.4%) | −11 | on 0, off 1, 31 split |
| | curated 2, 1193100–1193131 | 64 | 32 | 50.0% (38.1–61.9%) | 0 | on 0, off 0, 32 split |
| | wide 1, 1193200–1193215 | 32 | 16 | 50.0% (33.6–66.4%) | 0 | on 0, off 0, 16 split |
| | **all** | **160** | **79** | **49.4% (41.7–57.0%)** | **−4 (−58 to +49)** | on 0, off 1 |
| ExileTopReadsKnownTop | `m3c`, 1193300–1193331 | 64 | 33 | 51.6% (39.6–63.4%) | +11 (−73 to +95) | on 2, off 1, 29 split |

0 stalls. The switch rarely decides a game: a split pair is the same deck
winning in both seatings.

Against the pin (`7f9090ce8b6f`), `boteval strength --seeds 4`: develop
`2ba6b40b5` (roll-up 141) won 15 of 24 (62.5%, 42.7–78.8%, Elo +89), and
the branch played **the same 24 games** (each one the same winner on the same turn). The
strength suite is **2796 / 2985 on both**, with 0 new misses. (On develop
`b0e0ebc8f`, before the rebase, it was 14 of 24 and 2794 / 2983 on both.)

**The decisions it changes.** On the branch, the audit's seeds replayed with
decision logs:

- Curated seed 1190002, turn 5: Sakura-Tribe Elder's sacrifice is
  −0.30 to −0.60 "(shuffles away Avenger of Zendikar on top)", and the bot
  passes. It sacrifices the Elder later only once its land is worth more than
  the charge (+1.07).
- Curated seed 1190005: a fetch at upkeep with Craterhoof Behemoth on top
  is −1.22 and waits. With Mulldrifter on top the fetch still goes when its
  land is needed (+4.94).
- `m3c` seed 1190002: Forge holds its exile with Benthic Anomaly on top
  (−8.28, from turn 6 until the bot draws it) and with Palladium Myr on top
  (−0.05). On turn 9 it still exiled Eternal Witness: the row was priced 1.71
  there, and Witness's draw over the library mean is about 1.0. Develop
  prices that row flat whatever is on top. Why the row's own price climbs
  from 0.73 to 1.71 is not this change's question.

The engine stall found on the way (curated 2, seed 1191031, a turn of
14 minutes in legal enumeration under casualty) is #9830.
