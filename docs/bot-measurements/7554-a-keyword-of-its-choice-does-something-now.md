# A keyword of its choice does something now (#7554)

Shifting Ceratops' "{G}: This creature gains your choice of reach, trample,
or haste until end of turn" kept the flat +0.50, and its question took the
first option, reach. `Config.PriceKeywordChoices` (`keyword_choice.go`,
described in [bot.md](../bot.md)) prices the row and the answer by what each
keyword does now.

A four-seat Veloci-Ramp-Tor mirror from seed 7573200, played with the
switch off and stopped after ten minutes, logged 369 decisions
that offered the row or its question. Asked again with the switch on, 12
change: 8 activations in the bot's postcombat main or an opponent's end step
become passes, and 4 passes in its own precombat main become an activation,
each with a summoning-sick Ceratops. The other 357 are the same.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head, `strength --no-suite --baseline heuristic-keywordchoiceflat`, three tables that each hold Veloci-Ramp-Tor, both seatings, lockstep | 755400–755407 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; every pair split |

The suite is unchanged: 2080 of 2528 with the switch, as before, and no new
miss. No suite position holds one of these choices. The games cannot tell the
change from noise.
