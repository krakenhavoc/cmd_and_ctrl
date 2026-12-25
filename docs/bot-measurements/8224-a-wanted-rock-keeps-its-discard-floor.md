# A wanted rock keeps its discard floor (#8224, S75)

`Config.DiscardKeepsWantedRocks` (`discard_rock.go`, one link in
`card_choices.go`'s `handKeepValue` chain beside #6764's `surplusRockKeep`;
off = `heuristic-without:DiscardKeepsWantedRocks`). On in `DefaultConfig`,
off in `BaselineConfig`. It is in `config_hand.go`.

**What changes.** In the bot's own discard (the cleanup to hand size, a
rummage or connive pick, the London mulligan's bottom), a mana rock in hand
was kept by its board price alone: `keptPermanentValue`, about 1.0 for a
two-mana rock. That is below every land at `DiscardLandFloor` (2.50) and
every three-mana spell. Now a noncreature permanent with a repeatable mana
ability keeps at least 0.8 × `DiscardLandFloor` (2.0) while:

- the bot has fewer than `LandsWanted` (5) mana sources;
- it can cast the rock by its next land drop (`manaShort` ≤ 1);
- its hand holds a nonland card that costs more than its sources and the
  lands in its hand make.

A rock with another row (Mind Stone's draw, Commander's Sphere's) counts
too, because the floor only raises its keep. `draw_fit.go`'s `wantedRock`
(#7331) already prices a wanted rock above an unknown card as a draw.

**The windows** (data92, seed 9292502, Planechase, `lcc-blood-rites,
otc-most-wanted, mkc-deep-clue-sea, dsc-miracle-worker`). In round 1,
Waffle Hovel's "each player who controls the most Food tokens draws two
cards" fired with no Food on the table. Every seat drew two and discarded
at its first cleanup, on one land with two lands in hand:

| seat | develop discards | the branch discards |
|---|---|---|
| heuristic3 (`dsc-miracle-worker`) | Orzhov Signet + Talisman of Hierarchy | Metamorphosis Fanatic ({4}{B}{B}) + Orzhov Signet |
| heuristic0 (`lcc-blood-rites`) | Mind Stone + Swords to Plowshares | Swords to Plowshares + Temple Altisaur ({4}{W}) |

In a replay of the seed on the branch, heuristic0 kept Mind Stone and won at
48 life. On develop the `dsc-miracle-worker` seat won. That's one game, not
a measurement.

| run | games | switch-on share (Wilson 95%) | same policy won both seatings (on / off / split) |
|---|---:|---|---|
| head to head: two `heuristic` vs two `heuristic-without:DiscardKeepsWantedRocks`, the issue's Planechase table (`mkc-deep-clue-sea, dsc-miracle-worker, lcc-blood-rites, otc-most-wanted`), seeds 9292700–715, both seatings, `--planechase --oracle-text --rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1` | 32 | 15 / 32, 46.9% (30.9–63.6%) | 0 / 1 / 15 |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f`, develop `4b7e45a1b` (roll-up 90) | 24 | 15 / 24, 62.5% (42.7–78.8%), Elo +89, pairs 5 (4/1) / 7 split | — |
| the same, the branch on roll-up 90 | 24 | 14 / 24, 58.3% (38.8–75.5%), Elo +58, pairs 4 (3/1) / 8 split | — |
| the same, the branch with `--current heuristic-without:DiscardKeepsWantedRocks` | 24 | 15 / 24, Elo +89: identical game by game to develop | — |
| strength suite | — | 2630 / 2848 on both, 0 new misses (pin 864) | — |

Decks for every run come from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened and its 2,411 art-series rows dropped.

**Verdict:** kept. Head to head it's noise, because the window needs a hand
over seven at one or two lands, which is rare outside a Planechase draw.
It removes a clearly wrong decision. One strength game differs, and the
switch is what changes it: curated table 2 (`mono-blue-artifacts,
izzet-spellslinger, orzhov-aristocrats, gruul-counters`), seed 1001,
swapped. With the switch off, the current chairs win at turn 10. With it on,
the pin wins at turn 18. I replayed it in the arena with decision logs, and
the first decision that differs is in round 4. The `izzet-spellslinger`
seat, at 4 sources, resolves Frantic Search's "discard 2". On, it keeps
Izzet Signet and discards Mystic Confluence and Thousand-Year Storm
({4}{U}{R}, two mana short). Off, it discards Mystic Confluence and the
Signet. That's an arguable pick, not a clear loss, and the game diverges
from there. The other 23 games are identical.

**Tests:** `discard_rock_test.go`. The 9292502 hand fails with the switch
off. A rock with a draw row keeps the same floor. At five sources, or with
nothing in hand past the lands' reach, the rock keeps its board price.
`opening_flood_test.go`'s off case also turns the switch off, because the
wanted rock now keeps the Talisman there by itself.
