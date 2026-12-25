# A Howling Mine draws for the bot too, and a counterspell is no spare removal (#7717, S75)

Two switches, both on in `DefaultConfig()` and off in `BaselineConfig()`.

**`judged-ef3c7b62-447-s2`: now passes.** On turn 3 the bot, with three
removal instants and two counterspells in hand, exiled Howling Mine with
Anguished Unmaking. It takes both switches to stop it.

- `Config.PriceSharedDrawEngines` (`shared_draw_engines.go`) takes the
  cards the bot would draw off the removal price of a permanent whose row
  declares `draw_step_draws` (#7974). Howling Mine goes from 1.629 to 0.543,
  against a bar of 0.80. Alone, the bot exiles Everflowing Chalice instead,
  which is priced at exactly 0.80.
- `Config.KeepAnswersSkipsCounters` (`keep_answers_counters.go`) leaves a
  card that can only target the stack out of the count that lowers the bar.
  The bar in this window goes to 1.33. Alone, the bot still exiles Howling
  Mine.

`TestRemovalIsNotSpentOnAMineThatDrawsForTheBot` holds the window and both
half-fixes. `TestRemovalStillGoesAtAOneSidedDrawEngine` is the same window
with the Mine drawing for its controller alone, which the bot still exiles.

That frozen view predates `draw_step_draws`, so its Howling Mine has the
declaration stamped on, as a live view now carries it. Nothing else in it
changed.

Strength suite: 2645 of 2856 on develop `1440797d87`. The window above leaves
the known misses and no other is added; the pin passes 871. With the
declaration stamped on all 126 rows of the 102 other views that hold one of six
of these cards, the result is the same.

The games are `boteval strength --no-suite --parallel 4 --seeds 8`, lockstep,
rotation, turn budget 60, Wilson 95% intervals, on three tables holding
group-hug (Howling Mine, Rites of Flourishing, Kami of the Crescent Moon,
Dictate of Kruphix):
`group-hug,atraxa-superfriends,azorius-counters,dimir-ninjas`,
`group-hug,mkc-deep-clue-sea,golgari-reanimator,mardu-vampires` (a second
Howling Mine) and
`group-hug,dsc-endless-punishment,selesnya-tokens,jund-landfall` (Spiteful
Visions).

| run | seeds | games | result |
|---|---|---:|---|
| default against today's bot, `heuristic-without:PriceSharedDrawEngines+KeepAnswersSkipsCounters` | 771800–771807 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 1 / 1 / 22 split; 0 stalls |
| default against `heuristic-without:PriceSharedDrawEngines` | 771700–771707 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 1 / 1 / 22 split; 0 stalls |
| default against `heuristic-without:KeepAnswersSkipsCounters` | 771700–771707 | 48 | 23 / 48, 47.9% (34.5–61.7), Elo −14; pairs 0 / 1 / 23 split; 0 stalls |

All three are within chance. 48 games detect only a large change, so this is no
evidence of a gain, and a small loss is not ruled out. How often either
switch changed a move was not counted. They are kept for the position.

The games were played before this branch moved to `draw_step_draws`, on a
declaration of its own that said the same of these cards. The two single-switch
runs are a day older than the first, and came before a fix that keeps a
negative removal price as it was.

**`judged-1d760a67-979-s1`: stays a known miss.** With 7 lands the bot
releases Generous Gift at Kaito, Bane of Nightmares, a noncreature pick that
`HoldInstantRemoval` doesn't hold, and `KeepBestPick` moves it to the card's
best pick, Orochi Soul-Reaver (+4.94). The judge casts a two-mana rock and
keeps Gift.

One narrow rule was tried behind an experimental switch and dropped: in the
bot's own turn, hold instant removal at a noncreature pick when the same card
could take a creature priced higher. It is narrower than #6767's hold for
the best pick, which lost games.

- The window still misses. With Gift held the bot casts Horn of Greed
  (+0.90), then Swiftfoot Boots (+0.50) is next. Arcane Signet and Fellwar
  Stone are both −0.20, below a pass, so no removal rule can reach them:
  the price of a mana rock at 7 lands would have to change too.
- Strength suite at the time (2490 of 2756): no position gained or lost by it. Two other known
  misses changed their move and still miss (`judged-9fd6b6f6-1521-s1` and
  `judged-b172030a-1662-s1` now pass priority).
- Head to head on the same tables, seeds 771700–771707, the rule against the default:
  23 / 48, 47.9% (34.5–61.7), Elo −14; pairs 0 / 1 / 23 split; 0 stalls.

A rule that fixes no position and shows no gain isn't worth the risk of
holding more.
