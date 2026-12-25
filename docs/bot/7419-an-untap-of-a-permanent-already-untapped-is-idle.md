# An untap of a permanent already untapped is idle (#7419, S75)

`Config.IdleUntapPicks` (on, `untap_permanents.go`) is the same rule for
any permanent. An own row whose whole text untaps one target permanent
("{T}: Untap another target permanent.", Kiora's Follower; "{3}, {T}:
Untap target creature.") is priced below passing when every pick is
already untapped. Such a pick gains only if it is tapped for the row's own
cost, and then it gives back at most that cost. A tapped pick keeps its
price. Rows that also do something else ("and remove it from combat", a
pump) are left alone, and `untap_lands.go` runs first for land-only
rows. judged39 saw Kiora's Follower untap an untapped Chasm Skulker over
cracking a Clue (`judged-fb7e8856-1889-s2`). `heuristic-untapuntapped`
seats today's heuristic without the rule.
