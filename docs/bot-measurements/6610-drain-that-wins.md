# A drain that wins the game (#6610, S75)

`Config.DrainWinsNow` (`drain_win.go`, see
[bot.md](../bot.md#death-drains-6610-6595-s75)): whenever the bot has
priority, it sacrifices to a free outlet when the deaths drain out every
opponent left, counting the creature tokens those deaths make and the
counters they add. Off is the arena's `heuristic-without:DrainWinsNow`. Two of
#6610's aristocrats windows pass and leave `known-misses.txt`:

- `judged-1fead797-1582-s2`, on the last opponent's turn at 23 life:
  Spawning Pit, Teysa Karlov, Blood Artist, Elenda and four Spirits.
- `judged-60d3ebac-2032-s3`, with the bot's own drain on the stack.

Both frozen views carry the declarations a live view of the same board
sends (additive, as the `help-opp` re-capture was): Elenda's
`source_counters` and `source_power` rows, and `death_payoff_others_only`
on Elas il-Kor's and Pitiless Plunderer's rows. Without them the first is
not a win, since nothing says what Elenda's death makes.
`TestElendaDrainWin` fails with the switch off.

`TestADrainWinTheBotStartsIsOneTheEngineFinishes` plays the count against
the real cards and the real engine at each life total from 20 to 44. The
board drains 36: at 20 to 36 the bot starts and wins on the spot, and at
37, one short, and above it sacrifices nothing. Its first run caught the
count reading only the moves on offer, which are capped: at 27 the bot
spent Elenda, saw 12 moves for its Vampires and stopped, with the
opponent on 21. The count now reads the outlet's `sacrifice_options`.
`TestNoDrainWinOneDrainShort` is the same near miss on a built board, and
`TestNoDrainWinUnderRestInPeace` the board whose deaths drain nothing: it
cost one creature until `stops_deaths` declared it.

Two tables: mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats,
gruul-counters; and mono-red-aggro, simic-ramp, mardu-vampires,
mono-black-aristocrats. Both seatings.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:DrainWinsNow` | 6611000–6611011 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; every pair split |
| against the pin | 6613000–6613003 | 16 | 10 / 6, 62.5% (38.6–81.5), Elo +89; pairs 3 / 1 / 4 split |
| the same deals with the switch off | 6613000–6613003 | 16 | 10 / 6, Elo +89; pairs 3 / 1 / 4 split |

In 12 all-heuristic games of orzhov-aristocrats, mardu-vampires,
mono-black-aristocrats and gruul-counters (seeds 6610000–6610011,
lockstep, decision log), the bot started two of these lines, one of them
through Elenda, and both won on that turn. With the switch off the same
seat won both games anyway, one of them two turns later, and the other
ten games were the same. A window that chose such a sacrifice took 1.4 ms
at the median and 2.4 ms at most, view parsing included; over all windows
the median was 3.1 µs against 2.95 µs with the switch off, and the 99th
percentile 7.6 ms against 6.0 ms, on a machine other work was sharing.

The suite is 2054 of 2502 (develop 2052, pin 750); no other position
changes. The games cannot tell the switch from noise. It is kept because
it starts a win the bot could not see, with no regression in the games or
the suite. The second window is the weaker case: its pass lets the bot's
own drain resolve, after which the old drain kill could go on.

Still open on #6610: `judged-794d8064-1857-s1` needs a declared amount
for a payoff that sees only tokens (Nadier's Nightblade) and an edict per
death (Grave Pact) in front of the attack it opens;
`judged-454512ca-1705-s3` is a sacrifice-cost spell that leaves the
opponent on 3, not a kill; `judged-1b6d3b51-2405-s2` needs Wrathful
Raptors' redirect declared and counted for blocked attackers; and
`judged-c2e81d24-1541-s0` needs the attack to send nothing at a seat that
Aurelia, the Law Above's five-attacker trigger (declared since the
position was frozen) kills before blocks.
