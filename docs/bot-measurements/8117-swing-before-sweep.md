# The creatures a sweep kills attack before it (#8117, S75)

This is `Config.SwingBeforeSweep` (`swing_before_sweep.go`). It adds one
`else if` beside `sweepAfterKill` in the decision chain and one call in
`decideAttack` after `copyKillAttack`. Off is
`heuristic-without:SwingBeforeSweep`. It is on in `DefaultConfig` and off
in `BaselineConfig`.

**What changes.** When all of the following hold in the bot's first main
phase, with combat still to come, the sweep waits for the second main
phase:
- the bot picks a sorcery-speed sweep;
- the sweep removes all of every creature the bot can attack with this
  turn (`sweepShare` 1);
- the ones with an opponent that no untapped creature can block them at
  have 2 or more power between them;
- the sweep's mana cost isn't reduced on this board.

The bot plays its land drop or passes to combat instead, as
`SweepAfterKill`'s `swingFirst` does. The doomed creatures are
remembered for the turn. In declare attackers, each one attacks before
any other attack plan, without an attack tax. It goes at a seat with
nothing that could block it, and on a tie at the attack focus. The sweep
is priced again in the second main phase.

A sweep that some attacker survives is cast first, because it clears
that creature's blockers. In 9900100 round 6, Anya, Merciless Angel was
indestructible under Austere Command. In 9900104 round 6, an 8/10
Aminatou survived Toxic Deluge at X=8.

**The window** is `judged-48b22780-1594-s2`, seed 9900207 round 8. The
seat is at 15 life, and Fumigate destroys all six creatures it can
attack with, 11 power in all. Seat 0 has no untapped creature that can
block the Vampire Demon or the Bird.
- Develop cast Fumigate in the first main phase.
- The branch plays the Swamp and attacks with all six (the Vampire Demon
  and the Bird at seat 0), then casts Fumigate after combat.

In a replay of bot99's 24 audit games, all three windows went the same
way: the attacks, then the same wipe in the second main phase. The other
two windows are 9900203 round 9 (Fumigate, Temple Altisaur) and 9900306
round 7 (Toxic Deluge X=6, three attackers).

| run | games | branch wins | share (95% CI) | pairs same / split | suite |
|---|---:|---:|---|---|---|
| head to head vs `heuristic-without:SwingBeforeSweep`, bot99's three wipe tables (`dsc-miracle-worker, lcc-veloci-ramp-tor, mkc-deadly-disguise, dsc-endless-punishment`; `dsc-death-toll, otc-most-wanted, m3c-eldrazi-incursion, lcc-blood-rites`; `m3c-creative-energy, otc-grand-larceny, dsc-miracle-worker, mkc-deadly-disguise`), seeds 9911100–, 9911200– and 9911300–, both seatings, rotation, lockstep, `--block-grace 0`, turn budget 40 | 82 | 43 | 52.4% (41.8–62.9%) | 0 / 37 | — |
| `boteval strength --seeds 4` vs the pin, develop `651c07579` | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | 7 (5/2) / 5 | 2604 / 2820 |
| the same, branch | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | 7 (5/2) / 5 | 2604 / 2821 |

In the head to head, every one of the 37 deals played in both seatings
was won by the same chair in both: the switch changed no game's winner.
The head-to-head runs were cut short when the box ran out of memory, so
the seatings have 16, 16, 13, 14, 15 and 8 games. Against the pin, the
branch plays every game exactly as develop does.

The suite gains the new position. Two positions whose label is the wipe
now also accept the pass to combat, each with a note:
`judged-c82c55c4-1573-s1` and `plan-sweep-f1022c92-2018-s0`. `judged-f946faf5-1108-s1` rejects the
pass outright. Its label predates the wait, and it gets a `known-misses/`
entry: Archivist of Oghma attacks an open seat while Krenko stays
tapped, so nothing changes before Day of Judgment. That leaves no
unexplained new miss, and the pin still passes 852.

The rule needs the sure damage. Without it, nine labelled wipes read the
wait as a miss, and the gain is only what a chump block would stop. The
change is kept because it removes a clearly wrong ordering and moves
nothing else that was measured.
