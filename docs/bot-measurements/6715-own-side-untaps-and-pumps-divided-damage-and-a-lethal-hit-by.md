# Own-side untaps and pumps, divided damage and a lethal hit by life (#6715, #6763, #6771, S75)

Five more of the judged study's target misses (#3615 rounds 10–12),
each a decision the blind judge called wrong:

- **Untaps and pumps aimed at opponents (#6715).** Ms. Bumbleflower's
  "+1/+1 counter on target creature" went on an opponent's Evercoat
  Ursine and Combat Calligrapher, and Kiora, Behemoth Beckoner's −1,
  Tyvar's +1, both Tezzerets' untaps and Arbor Elf untapped opponents'
  permanents (61 of 62 Kiora picks in round 12's mixed-deck data), each
  priced as a removal target. Their creature or permanent clause is now
  declared `Beneficial`, so #6572's and #6784's prices give the pick to
  the bot's own side. The three frozen Bumbleflower positions carry the
  new wire field.
- **Summoner's Sending exiled its own graveyard creature (#6763).** Its
  trigger now declares `Exiles` for its pick, so #4559's
  `graveyardExileValue` charges the bot's own card as a loss instead of
  pricing it as recursion.
- **Polukranos' X of 1 at Sun Titan (#6763).** A divided damage prompt
  with one pick carries no distribution; its one target now takes the
  whole total, so #6626's `dividedDamageValue` prices the 1/1 it kills
  above the Titan it doesn't.
- **Ureni's 6 at 2 life went at a Lyra (#6771).** Adeline, a 9/4
  commander, was priced at #2679's commander cap because only commander
  damage counted as a lethal next hit. `Config.LethalHitByLife`
  (`removal_threat.go`) counts a commander whose combat power reaches the
  bot's life total too (CR 704.5a). Off in `BaselineConfig` and as the
  arena's `heuristic-nolifelethal`.

`TestKioraDoesNotUntapAnOpponentsCreature`,
`TestADividedPointGoesWhereItKills` and
`TestACommanderWhoseHitKillsByLifeIsNotCapped` pin them.

**Suite.** Four known misses pass: `judged-41b97135-1143-s3`,
`judged-d1e42e71-921-s3`, `judged-ad052ef7-1057-s2` and
`judged-28080870-963-s3`. `judged-d5b862da-1836-s1` no longer
pumps the opponent's flier (it takes the bot's own Kalonian Hydra; the
expert wanted flying's lethal poison), and `judged-031e12fe-1316-s2` no
longer exiles its own card (the token's counter for a mana value 4 card
is not priced). No position newly misses.

| run | tables | seeds | games | result | deals won both seatings (this / other / split) |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-nolifelethal` | curated (A–C) | 1000–1015 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7 | 1 / 0 / 47 |
| against the pin, this change | mixed M1–M8 | 1000–1007 | 128 | 70 / 58, 54.7% (46.1–63.0), Elo +33 | 13 / 7 / 44 |
| against the pin, develop `00859611a`, same deals | mixed M1–M8 | 1000–1007 | 128 | 70 / 58, 54.7% (46.1–63.0), Elo +33 | 13 / 7 / 44 |

The mixed tables are #3615 round 12's M1–M8 (each a precon, an aggro, a
combo or aristocrats and a control deck), passed to `boteval strength
--tables` as explicit lineups. Against the pin the change flipped two
games (one lost on M2, one won on M6) and left the total as develop's. The
windows are rare, so the games cannot tell; the change is kept for the
judged decisions it fixes, with no regression in games or the suite
(853 of 1014 on develop `f71009f5b` plus this change; develop passes
849).
