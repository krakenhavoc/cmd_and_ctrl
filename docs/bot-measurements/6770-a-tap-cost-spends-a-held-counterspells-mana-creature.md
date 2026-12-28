# A tap cost spends a held counterspell's mana creature (#6770, S75)

`Config.HoldUpChargesTappedSources` (`holdup_tapped_sources.go`), on by
default, off in the baseline and in `heuristic-without:HoldUpChargesTappedSources`.

judged62's `judged-3017aefc-1425-s2` (deal 6262306, table T3 rotated, seat 2
blc-peace-offering, round 7, precombat main): every land was tapped, Llanowar
Loamspeaker and Commander's Sphere paid Counterspell's {U}{U}, and the bot
stationed Exploration Broodship by tapping the Loamspeaker (`activate` +0.30).
Counterspell was dead through the opponents' turns.

`holdUp` asks whether the turn's line leaves the held card castable by paying
the line's **mana** costs from the bot's mana. Station's cost is "tap another
untapped creature you control", which has no mana in it, so the line was read
as leaving every source untapped and the hold as kept. The same is true of crew,
waterbend and a source's own {T}. With the switch on, the line is paid from the
mana that is left once the permanents its activations tap are gone, and
`ActivationsKeepAnswer`'s stranded-hold check (`activation_answer.go`) does the
same at instant speed for a cost with no mana in it.

`TestStationKeepsTheCounterspellsManaCreature` pins the shape: one Mountain and
a mana creature untapped, Counterspell in hand, three opponents with cards. The
bot now passes with "hold up: 2 mana for Counterspell (+0.69)"; with the switch
off it stations (+0.30). With a second Mountain the station goes ahead.

The judged position itself was never captured into the suite, and a replay of
the deal on today's develop takes another course, so no frozen window exists.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-without:HoldUpChargesTappedSources` | precon (six tables) | 241000–241007 | 96 | 49 / 47, 51.0% (41.2–60.8%); pairs: current won both 1, baseline 0, split 47 |
| head to head against `heuristic-without:HoldUpChargesTappedSources` | curated (three tables) | 241100–241107 | 48 | 24 / 24, 50.0% (36.4–63.6%); every pair split |
| strength suite, switch on and off | | | 2958 positions | 2764 and 2764; no new miss |

Develop `f4e4bc1b9`, lockstep, rotation, turn budget 40, decks from the
`work/s82-cards` dump with its `reversible_card` printings flattened.

The games can't tell the change from noise: the window is rare (a mana creature
tapped for a cost, with a counterspell or shield held on exactly that mana). It
is kept because it removes a clearly wrong decision, and nothing regressed.
