# A lord's death shrinks the blocker beside it (#8167, S75)

`Config.BlockLordShrink` (`block_lord_shrink.go`, one call at the end of
`blockLosses` in `block_spend.go`; off = `heuristic-without:BlockLordShrink`).
On in `DefaultConfig`, off in `BaselineConfig`. It is the blocking side
of #8073's `DamageLordShrink`.

**What changes.** `blockLosses` lets the attacker's damage kill the
costliest set of blockers whose lethal damage fits in its power, each
blocker's lethal damage read off its toughness now. Combat damage is
dealt all at once (CR 510.2), and a creature with damage marked at least
its toughness is destroyed at the next state-based check (CR 704.5g). So
an attacker that kills an anthem lord among the blockers also kills any
other blocker whose damage falls short only by the lord's bonus. With
the switch on, the losses also try each lord among the blockers killed
first: its lethal damage, then the costliest set of the others the rest
of the damage kills, each one's lethal damage less the toughness that
lord gives it (`lordToughnessFrom`, #8073's reader of the declared
anthems). Whichever set costs the bot more is the loss. A deathtouch
attacker is left alone, because any damage already kills.

**The window** (bot109, seed 10900106, table 1 `lcc-ahoy-mateys,
lcc-veloci-ramp-tor, lcc-blood-rites, lcc-explorers-of-the-deep`, round
11, seat 3). The Indomitable (6/6, trample) attacks. Seat 3 blocks with
Master of the Pearl Trident (2/2, "Other Merfolk you control get +1/+1")
and then Svyelun of Sea and Sky (4/5 with Master's bonus).
- Develop chose `Block The Indomitable with Master of the Pearl Trident`
  (`double block to kill, with Svyelun of Sea and Sky (+3.26)`): 2 + 5 is
  7, more than 6, so one of the two would live. The attacker put 2 on
  Master and 4 on Svyelun, and both died.
- The branch chooses `Block The Indomitable with Scion of Calamity`
  (5/5), which kills it with Svyelun beside it and loses one of the two.

| run | games | branch wins | share (95% CI) | Elo | pairs same / split | suite |
|---|---:|---:|---|---:|---|---|
| head to head vs `heuristic-without:BlockLordShrink`, two seats each, the blc and lcc precon tables (Merfolk and Squirrel lords), seeds 10917000–015, both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1` | 64 | 32 | 50.0% (38.1–61.9%) | +0 | 0 / 32 | — |
| `boteval strength --seeds 4` vs the pin, develop `11d2682b6` | 24 | 14 | 58.3% (38.8–75.5%) | +58 | 6 (4/2) / 6 | 2618 / 2835 |
| the same, branch | 24 | 14 | 58.3% (38.8–75.5%) | +58 | 6 (4/2) / 6 | 2618 / 2835 |

The head to head is an exact mirror: every deal had the same winner, in
the same turn, in both seatings. Against the pin (curated tables, the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened),
the branch plays the same 24 games as develop, game for game, with the
same suite score and no new miss. The switch fires rarely. Replaying all
817 block windows of bot109's 48 decision-logged audit games (seeds
10900000–007 + 100·t) on the branch, 2 change, both in the window above.
The change is kept because it removes a clearly wrong decision and
changes nothing else measured.

`TestADoubleBlockWithALordCountsThePartnerItShrinks`
(`aiseat/heuristic`) holds a cut-down board of the window: with the
switch on the bot keeps both home from a 6/6 at 30 life, and with it off
it double-blocks. `TestADoubleBlockWithALordTheAttackerCannotKillBothIsKept`
is the guard: a 5/4 can't reach both, and the block is the same either
way.
