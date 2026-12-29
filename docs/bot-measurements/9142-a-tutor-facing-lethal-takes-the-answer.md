# A tutor facing lethal takes the answer (#9142, S75)

bot255's tutor audit found that a tutor to hand never prices creature removal
by the board it answers. At 6 life, facing 9 flying power from two opponents,
Demonic Tutor took Wurmcoil Engine (11.31) over Doom Blade (2.01).

- **heuristic** `Config.TutorAnswersLethal` (`tutor_lethal_answer.go`): on in
  `DefaultConfig`, off in `BaselineConfig`. Creature removal a search puts
  into hand gets `TutorLethalAnswer` (15) on top of its price, but only when
  two things hold. First, the opponents who attack before the bot untaps kill
  it through its untapped creatures, by life all together or by one
  commander's damage (`crackBackPower`). Second, this card, castable now at
  its speed, takes the one creature that makes the difference. #7623's line
  for an ordinary board is unchanged. Off:
  `heuristic-without:TutorAnswersLethal`.

## Unit position

`TestATutorFacingLethalTakesTheAnswer` pins the issue's board. Doom Blade is
taken at 6 life. Wurmcoil is kept at 12 life (no lethal), at 3 life (either
flyer alone kills, so one removal doesn't save the bot), when a Doom Blade is
already in hand, and when the bot's 2/2 flyer blocks one of them. With one
Swamp open the 2/2 is taken, as it is with the switch off.
`TestATutorOnAnOpponentsTurnSkipsASorceryAnswer` checks speed. On seat 1's
turn an instant answer is taken, and a sorcery one isn't.

## Games

On develop `6a22a272c`, with the `work/s82-cards` dump. Lockstep, rotation,
every deal played in both seatings.

| run | tables | seeds | games | result | 95% CI | pairs (for / against / split) |
|---|---|---|---:|---|---|---|
| `strength --current heuristic --baseline heuristic-without:TutorAnswersLethal` | `all` (curated + wide) | 1000–1011 | 120 | 59 / 118 decided, 50.0% | 41.1–58.9% | 0 / 0 / 59, 1 drawn, 2 stalls |
| the same, tutor table only | mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats | 3410000–3410023 | 48 | 24 / 48, 50.0% | 36.4–63.6% | 0 / 0 / 24 |
| `strength` against the pin `7f9090ce8b6f` | curated | 1000–1007 | 48 | 31 / 48, 64.6%, Elo +104 | 50.4–76.6% | — |

The tutor-table run used a build that logged every search pick. It logged 727
priced options and the rule fired 0 times. Every game played the same with the
switch on and off. The strength suite stays at 2841 / 3028 with 0 new misses.

**What the games can't show.** In these decks the bot never resolves a tutor
while one removal spell stands between it and a lethal swing. So the switch is
kept because it removes a clearly wrong pick, and it changes nothing the games
reach. It doesn't count drains (Sheoldred), burn or lifelink, and it takes
every opponent to swing at the bot.
