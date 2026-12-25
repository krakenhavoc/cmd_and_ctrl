# Burn at a duel opponent's face waits for reach (#7186, S75)

In 120 Standard 1v1 games (the two curated Standard decks, 20 life) the
bot sent Burst Lightning at the opponent's face 48 times, 39 of them at
18–20 life and 45 on turns 1–3: over casting its own Fanatical
Firebrand with its one Mountain, over killing a Llanowar Elves, and over
the opposing one-drop the hold above kept back (the face was within
`HeldPickMargin` of it). An undeclared face pick is priced
`DamageToPlayer` (1.20) however far the opponent is from dead. With
`Config.DuelFaceBurnReach` (on, `duel_burn.go`), when one opponent is
left, a cast of a spell that could hit a creature (`target_mode` "any")
whose every pick is that opponent's face keeps none of its picks' price
while the opponent stays out of reach: above `DangerLife`, and above the
combat power of the bot's creatures once the burn's declared damage is
dealt. So the card waits for a creature or for reach, and the mana goes
to what the bot develops. A player-only spell (Boltwave), a trigger's or
an activation's pick, an X spell, and every table with two or more
opponents left are priced as before. `BaselineConfig()` turns it off;
`heuristic-earlyfaceburn` seats today's heuristic without it. The
measurement is in
[the measurement](../bot-measurements/7186-burn-at-a-duel-opponents-face.md).
