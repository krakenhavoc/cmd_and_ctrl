# Draws under an opponent's Sheoldred (#6920, S75)

With `PriceDrawPunishers` each card a draw move or a payoff row draws for
the bot costs the life an opponent's `opponent_draw` row with
`drawer_loses_life` makes it lose (`draw_punisher.go`).
`judged-104cc90b-2027-s2` is A-13005-sw R10 replayed: at 5 life under
Sheoldred, the bot no longer casts Pull from Tomorrow for X=5 (+4.20 on
develop) or Divination. Replayed against the pin the deal now goes to the
current side (current3 at turn 11; baseline1 won at turn 12 before).

Head to head on table A, `heuristic` against `heuristic-nodrawpunishers`,
seeds 13000–13047, both seatings: 49 / 47 (51.0%, 41.2–60.8), Elo +7
(−62 to +76); same policy won both seatings in 2 deals for the change
and 1 against.

**"You may draw" prompts (#6920, #6790).** A confirm or trigger prompt
whose yes draws now says so (`accept_draws`), and `may_draw.go` charges it
the same punisher life and library clock. `may_draw_test.go` pins Rhystic
Study's offer and Solemn Simulacrum's death draw at 2 life under Sheoldred
(declined; `heuristic-nodrawpunishers` draws), at 30 life (taken), with no
punisher (taken), at an empty library (declined) and at 1 life under
Nekusar (declined). Head to head on table A against
`heuristic-nodrawpunishers`, seeds 13000–13023, both seatings: 24 / 24
(50.0%, 36.4–63.6), every deal split. Strength suite: 831 of 1010, no new
misses.
