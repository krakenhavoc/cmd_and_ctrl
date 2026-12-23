# A tutored wipe that kills through the bot's drains (#6610, S75)

`Config.TutorSeesWipeKills` (`tutor_wipe_kill.go`; off is the arena's
`heuristic-tutorwipeblind`; see [bot.md](../bot.md)) credits a wipe named out
of a library with the seats the bot's own death drains then kill.
`judged-ea817602-1673-s2` (Syr Konrad, the Grim and eight other creatures
out, heuristic0 on 7) takes Damnation over Wurmcoil Engine and leaves
`known-misses.txt`. `tutor_wipe_kill_test.go` holds the window and its
guards: one death short, no mana for the wipe, an opponent's Konrad, an
indestructible creature and a seat its own drain keeps alive.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-tutorwipeblind` (mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats; mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters; golgari-reanimator, mono-black-aristocrats, mardu-vampires, simic-ramp), both seatings, rotated, lockstep | 6610000–6610007 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |

The suite is 2053 of 2502 against develop `30d304d08`'s 2052 (pin 750); no
other position changes. The games cannot tell it from noise: every deal
split. It is kept because it removes a clearly wrong decision with no
regression in the games or the suite.
