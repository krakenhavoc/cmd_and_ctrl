# A loyalty ability before a hold (#7060, S75)

`Config.FreeBeforeHold` (`free_before_hold.go`). Four rewrites keep mana
up in the bot's own main phase by passing: `holdUp`, the plan's held
remainder, the held flash creature or removal, and the held end-step
draw. None asked whether another move spends none of the held mana, so a
planeswalker's loyalty ability, which charges no mana and is sorcery
speed (CR 606.3), was thrown away for the turn: in #3615's judged16 round
Elspeth, Sun's Champion's +1 went unused on ten turns beside a held
Archivist of Oghma or Sphinx's Revelation, 23 abilities in 21 windows in
all. When the decision is one of those passes, the best loyalty ability
that charges no mana and is priced above `PassThreshold` is activated
first, and the next window decides the hold again. An activation with no
mana cost that sacrifices or taps a permanent (Commander's Sphere, a
Treasure) is left out, since what it spends may be the held mana.
`BaselineConfig()` turns it off; `heuristic-nofreebeforehold` seats
today's heuristic without it.

`Config.LoyaltyBeforeCast` (`loyalty_before_cast.go`, #7088) does the same
before a cast. Once #7088 priced Despark's exile at an indestructible
Purphoros as removal, the cast outranked Elspeth's +1 in
`free-before-hold-09be7838-1024-s1`. When the decision is an instant or
a sorcery that declares no sweep, the best plus loyalty ability with no mana cost above
`PassThreshold` goes first, and the next window offers the cast again. A
minus ability is left to the ranking, and so are a sweep, which would kill
a +1's tokens, and a permanent spell, which a +1 may want out first. `heuristic-loyaltyaftercast` turns it off. With `BeforeCastYieldsToOwnLoyalty` (#8186), a plus is passed over when
another loyalty ability of the same planeswalker is priced above it. The plus is that
walker's one activation of the turn: Grist's +1 Insect (+1.44) went before Convert to
Slime, and its −2 kill (+5.31) was lost. `heuristic-without:BeforeCastYieldsToOwnLoyalty` turns it off.
