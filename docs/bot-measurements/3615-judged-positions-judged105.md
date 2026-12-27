# Judged positions, judged105 (#3615, S75)

24 all-heuristic four-seat Commander games on develop `ad95f922e` (roll-up
128). They were judged on **endgames and lethal**: the positions where a
kill was on the table, and those where a bot was one turn from dying. Did
it take the kill, keep home the blockers it needed, and race correctly?
Table *t* (1–3) played 8 games at seeds 10550000 + 100·*t* + *g*, *g* = 0–7
(`--rotate --lockstep --block-grace 0 --decision-log --decision-log-mode all
--oracle-text`, turn budget 40, `GOMAXPROCS=1`). No earlier round used
1055xxxx. Decks came from the `work/s82-cards` dump, with its
`reversible_card` printings flattened to their front face, its art-series
rows dropped and its doubled `X // X` names cut. There were 0 stalls and 0
draws. One game's decision log (10550303) hit its size cap late in the game.

| table | decks |
|---|---|
| T1 | mono-red-aggro, boros-voltron, gruul-counters, selesnya-tokens |
| T2 | mono-green-stompy, mardu-vampires, dimir-ninjas, mono-black-aristocrats |
| T3 | blc-animated-army, jund-landfall, mono-white-weenie, izzet-spellslinger |

## The scans

- **Kills on the table.** At each own-turn declare attackers window, a
  script matched the bot's possible attackers against each opponent's
  untapped creatures (flying and reach read, each blocker taking the
  biggest attacker it can, a trampler's excess counted) and flagged every
  opponent whose life the unblocked damage reached. That gave 31 windows.
  In 16 of them the game ended that turn. The other 15:
  - 9 went all-in for the kill at a different seat, which died. In
    10550107 round 6 the flagged seat was phased out under its own
    Teferi's Protection, so the other seat was the only kill;
  - 4 kills were stopped by the defender: Teferi's Protection twice, a
    mass bounce of the attackers (10550305 round 7), and six chump
    blockers in front of Primordial Hydra's 19 trample at a seat on 17;
  - **1 was the bot's own Teferi's Protection, cast in its own lethal
    attack.** That miss is **#8672**, below.
  - 1 was a two-turn race at a seat on 7 (10550305 round 14), 6 through
    now and 2 more next turn, with a crack-back of 8 at
    its 18. I agree with it.
- **Deaths.** For each of the 48 eliminations the log names, I read the
  dead seat's blocks and its last attack. The blocks were right: where
  blocking all of its untapped creatures still left lethal through, the
  seat died either way (10550305 round 8 chumped three for exactly 21 at
  21). Several deaths came from fliers that nothing at home could block.
  - **Blockers sent away.** Four seats had attacked on their previous
    turn with creatures that would have saved them. In three the
    killing swing wasn't on the board when they attacked: Ghalta was
    drawn and cast (10550202 round 11), or 18 life went to burn and other
    seats in between (10550105, 10550301). The fourth, 10550207 round 7, is
    arguable. Mono-green-stompy on 15 sent Goreclaw and Bristling Hydra
    at a seat on 33 (`needed at home −0.10`). It died to 23 power from a
    vampire board that showed 11 power when it attacked, and Edgar
    Markov's cast and counters made up the rest. I filed nothing.
- **Burn and drains at a seat on 4 or less.** 6 windows. 5 took the kill
  at once. 1 held Lightning Bolt from the upkeep to the main phase and
  took it there.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| seat 0, Teferi's Protection | own shield in its own kill | 10550302, T3, round 7 | #8672 (fixed) |

- **#8672:** the bot (mono-white-weenie, on 22) attacked a seat on 13 with
  Adeline (11/4), Archangel of Thune, Usher of the Fallen, an Ape and
  seven 1/1 Humans, all-in for the kill. That seat had one untapped 4/4,
  Bristly Bill. It cast Chaos Warp at Adeline, and the bot answered with
  Teferi's Protection (`shield: saves my permanents from the stack
  (+10.24)`). That phased out every attacker, and the seat lived. Without
  Adeline the attack was 15 power past one 4/4. Adeline's own trigger was
  still on the stack, making a 1/1 Human attacking that seat, so 13
  got through: exactly lethal. A phased-out permanent is treated as though
  it doesn't exist (CR 702.26b), so a phased-out attacker is removed from
  combat (CR 506.4).

  `Config.PhaseShieldKeepsKill` (`phase_shield_attack.go`) prices a
  shield that declares `SurvivePhasesOut` at nothing in the declare
  attackers and declare blockers steps of the bot's own turn, while the
  attackers the stack doesn't threaten still kill a player they attack.
  Before blocks, they are matched against that player's untapped creatures
  with `crackUnblocked`'s matching, now `unblockedAt` at any defender. The
  tokens a per-opponent attack trigger of the bot's still on the stack
  makes are counted as 1/1s (`stackAttackTokens`). Where the stack's
  threats break the kill, the shield is priced as before: the kill is lost
  either way, and the shield still saves the permanents.

## Measured

Branch `feat/bot-r11-judged105-1`, #8672. For the head to head, two seats
had the switch on and two had it off (`heuristic-without:PhaseShieldKeepsKill`).
Each deal was played in both seatings, with the round's settings and no
decision log. Every table holds Teferi's Protection twice (boros-voltron and
mono-white-weenie).

| measurement | result |
|---|---|
| `TestPhasingShieldKeepsTheKill8672` | eight 2/2s and Adeline at a seat on 13 with one 4/4, Chaos Warp at Adeline: the shield is kept. With the switch off it is cast. With seven 2/2s (12 through) the Warp breaks the kill, and the shield is cast |
| `TestPhasingShieldKeepsTheKillAfterBlocks8672` | after blocks, seven unblocked 2/2s at 13: kept |
| `TestPhasingShieldCountsTheStackedAttackToken8672` | seven 2/2s and Adeline's trigger on the stack: kept |
| T3 again with the fix, decision log on (8 games) | in 10550302 the bot keeps its attack in round 7, and seat 3 dies that turn. The game ends in round 8, not 11, and mono-white-weenie still wins. The other 7 games end on the same turn with the same winner. Of the 4 Teferi's Protection casts in the round's 24 games, this was the only one in the bot's own combat; the other 3 answered lethal combat damage or a wipe on an opponent's turn and are unchanged |
| head to head, table A (boros-voltron, mono-white-weenie, mono-red-aggro, selesnya-tokens) at 10560000–015, table B (mono-white-weenie, boros-voltron, mono-green-stompy, izzet-spellslinger) at 10560100–115, table C (boros-voltron, mono-white-weenie, simic-ramp, mono-black-aristocrats) at 10560200–215 | 48 / 96, 50.0% (Wilson 40.2–59.8%). Pairs 0 / 0 / 48 split: every deal was won by the same chair in both seatings, so the switch turned no game. 0 stalls |
| `boteval strength --seeds 4 --seed 10220000` against the pin `7f9090ce8b6f` | identical to develop `ad95f922e` game for game (24 of 24): 17 / 24, 70.8% (50.8–85.1%), Elo +154, pairs 6 / 1 / 5. The suite has 2760 of 2956 on both (pin 909), judged 2356 of 2552. 0 new misses |

`go test` passes for `aiseat/...` (suite included), `botarena`, `cmd/boteval`
and `docsguard`. `go vet` is clean, and golangci-lint reports 0 issues on
`aiseat/heuristic`. Local Go 1.27.5.
