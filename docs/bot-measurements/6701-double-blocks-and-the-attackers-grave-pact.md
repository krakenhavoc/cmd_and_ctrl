# Double blocks and the attacker's Grave Pact (#6701, S75)

Two block prices from round 9's judged blocks, both in `decideBlock`:

- `Config.BlockPairKills` (`block_pair.go`): a one-creature block that does
  not kill an unblocked attacker is also priced as the first half of the
  best pair that does (damage saved, the kill, the creatures the
  attacker's damage kills among the two), less the partner's best single
  block of another attacker. The next window's gang block finishes it.
  `heuristic-nopairblocks` turns it off.
- `Config.BlockDeathPunish` (`block_punish.go`): a block that turns the
  attacker's death on pays for the attacking player's `death_payoff`
  rows: an edict (Grave Pact, Dictate of Erebos) costs the bot its
  cheapest creature, a drain its each-opponent loss, each times one plus
  that player's `death_extra_triggers` (Teysa). The mirror of
  `AttackDeathTriggers`. `heuristic-noblockpunish` turns it off.

`judged-0ee25883-1043-s0`, `judged-9a6111c8-1255-s2` and
`judged-1869fead-2467-s2` pass; `judged-8b0e9057-535-s1` becomes a known
miss (the pair kills Teysa for Master of Etherium where the judge took a
token trade); `do-not-chump-at-forty` accepts the Ogre that starts the
two-Ogre kill. The Ophiomancer window (`judged-4fcf9a01-1707-s1`) is left.

Measured on develop `98c3df32e` plus the change, 2026-12-17 UTC, decks
from the `work/s82-cards` dump (35 `reversible_card` printings
flattened), lockstep, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--tables all --baseline heuristic-nopairblocks` | 1000–1007 | 80 | 35 / 39, 47.3% (36.3–58.5), Elo −19 (−97 to +60), 6 draws (4 at a 4-minute wall on a loaded machine) | 0 current, 2 baseline, 35 split |
| head to head, `--tables all --baseline heuristic-noblockpunish` | 1000–1007 | 80 | 39 / 39, 50.0% (39.2–60.8), Elo +0, 2 draws | none: 39 split |
| `boteval strength --seeds 24`, against the pin (before the partner's price) | 1000–1023 | 144 | 84 / 60, 58.3% (50.2–66.1), Elo +58 (+1 to +116) | 20 current, 8 pinned, 44 split |

Both head to heads are noise; the punish run is an exact mirror (no
Grave Pact block came up on these deals). On round 11's 300 blind-judged
combat windows (#6723) the two prices change 9 of 100 judged
blocks: 2 become the judge's move, 3 stop being it (two kill a commander
with a pair the judge spent elsewhere), so blocks go from 83 to 82 of
100. The changes are kept for the decisions they fix, with no
regression in the suite.
