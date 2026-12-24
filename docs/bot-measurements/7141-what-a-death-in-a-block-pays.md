# What a death in a block pays, and a survivor before a chump (#7141, S75)

Seventeen known misses named #7141. Three rules, one switch each, pass
seven of them and one that named #3615.

- **`Config.BlockLossPaysBack`** (`block_dies_rows.go`): a blocker the bot
  loses costs less the creature tokens its dies row declares, the
  permanent it comes back as, or a card for a clause that works from the
  graveyard. `judged-3b87c178-1365-s2` and `judged-02de36a7-1645-s1`
  (Wurmcoil Engine), `judged-62ad45d8-1003-s0` (Enduring Curiosity),
  `judged-65bef702-1104-s3` (Brawn).
- **`Config.BlockKillPaysBack`** (same file): an attacker's own death drain
  is charged to the kill, and the cards its dies row draws add to its
  tokens. `judged-204aadcf-2078-s3` (Flaming Tyrannosaurus).
- **`Config.BlockSurvivorOverChump`** (`block_survivor.go`): a chump gives
  way to a block the same creature lives through.
  `judged-1e56464e-1816-s0`, `judged-0ca9eb6f-2096-s0`.
- `judged-9cefac22-1270-s3` (Clavileño) needed only its granted dies row
  declared; the existing `BlockPricesDeathTokens` reads it.

New declarations: `graveyard_team_with` (the five Incarnations),
`damage_each_opponent_power` (Flaming Tyrannosaurus, Heartfire Hero),
`returns_source: noncreature` (the Enduring cycle, whose row is now marked
`dies`), and Clavileño's card and token. Four frozen views were stamped with
the declaration they would carry today and nothing else: `62ad45d8`,
`65bef702`, `9cefac22`, `204aadcf`.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| against `heuristic-without:BlockSurvivorOverChump` | curated | 7141200–7141207 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; every pair split |
| against `heuristic-without:BlockLossPaysBack` | curated 2 and 3, wide with azorius-counters and mardu-vampires, m3c precons (Brawn) | 7141300–7141307 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; every pair split |
| against `heuristic-without:BlockKillPaysBack` | the same wide table, lcc precons, curated 3 | 7141400–7141407 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; every pair split |
| `boteval strength --seeds 4` against the pin, base `2dbb523405` then this branch | curated | 7141000–7141003 | 24 | 15 / 24 on both, 62.5% (42.7–78.8), Elo +89; all 24 games the same winner on the same turn |

The games are noise: they can't tell the three rules from their absence.
The suite goes from 2170 to 2178 of 2635 (pin 787) with no new miss. To
check the declarations beyond the four stamped views, all 130 views that
hold one of the cards were stamped in a scratch copy: 2178, and no new miss
there either. The rules are kept because each removes a clearly wrong
decision with no regression.

**Merged with #7636.** `Config.BlockOwnDeathTokens` landed on `develop` while
this was measured and prices the same tokens at `TokenLossShare`, so this
branch's own token price was dropped and `BlockLossPaysBack` keeps the other
two cases. `judged-3b87c178-1365-s2` needs the full price and is a known miss
again (#7850). `judged-02de36a7-1645-s1` passes on #7636's rule.
