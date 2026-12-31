# #10363: the crack-back counts an opponent's attack tokens

`heuristic/crack_attack_tokens.go`, behind `Config.CrackBackTeamGrowth` (on in `DefaultConfig`) until the pricing-file holder adds its own `CrackBackAttackTokens` switch. The measurements below used that switch, built locally and not committed.

## The miss

Found by look47's combat audit: 32 all-heuristic four-seat games on develop `de54fd58e` (curated tables 1–3 and wide table 2, seeds 474701100–07, 474701200–07, 474701300–07, 474701400–07, `--rotate --lockstep --block-grace 0 --oracle-text --pressure`).

Seed 474701200, round 7, seq 1006–1007: wubrg-dragons was on 2 life with Tiamat and Dragonlord Atarka. mono-white-weenie had Adeline, Resplendent Cathar untapped as a 1/4. The bot sent both dragons ("attrition … crack-back 1 < my 2"). On mono-white's next turn Adeline's Humans made her 5 power, one Human hit the bot too, and it died at −4.

The race (`raceCrack`, `raceCrackOthers`), attrition's own check and keep-home's crack-back (`crackTheirs`) did not read Adeline's "whenever you attack" tokens or the power they give her. The bot's own attack has read both since #6723.

## The change

- The race and attrition add the tokens aimed at the bot as 1/1s, and grow each `PowerCountsCreatures` attacker by every token the rows make (one per live opponent of the seat).
- Keep-home adds the tokens only, so the attack reserve (`attack_reserve.go`) now counts Adeline's Human too. `TestTheAttackReserveYieldsWhileNoCrackBackKills` pinned the reserve's boundary in the same judged window at 9 power, so Shredder attacked at 14 life. With the Human it is 10 power, and half again is 15: the test now has Shredder attack at 16 and 17 and stay home at 15.
- Keep-home adds no growth. With the growth as well, `judged-d2b2ab61-871-s1` became a new miss: Shredder was kept home from a 22-life seat it halves, because the read counted Adeline's 4 in a 13-point table swing at 17 life.

In the issue's window the attrition race is no longer taken. Atarka still attacks ("undefended … needed at home −1.71"), and Tiamat stays home. The game's winner doesn't change: mono-green-stompy wins it on both builds.

## Measurement

| check | result |
|---|---|
| head to head, `heuristic` against `heuristic-without:CrackBackAttackTokens`: curated table 2 and wide table 1 (the two tables with Adeline in a deck), seeds 47470000–15, 64 games | **33 / 64, 51.6% (39.6–63.4%), Elo +11 (−73 to +95)**; pairs 1 / 0 / 31 |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f` | **15 / 24, Elo +89 (−51 to +229)** on both develop `de54fd58e` and the branch; all 24 games have the same winner and length |
| strength suite | **2894 / 3080 on both** (judged 2464 / 2650), 0 new misses |

It's neutral in games, because few decks carry such a row. It's kept because it removes a clearly wrong decision: a seat on 2 life swinging out its last blocker against a crack-back it read as 1.
