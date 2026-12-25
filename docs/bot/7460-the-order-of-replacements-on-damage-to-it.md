# The order of replacements on damage to it (#7460, S75)

When two or more replacement or prevention effects would modify one
event, the affected player, or the controller of the affected
permanent, picks the order (CR 616.1). For damage that is the player
or permanent dealt it, so a damage prompt reaches the bot only for
damage to itself or its own permanents. Until #7460 the bot took the
listed order. Two Gisela, Blade of Goldnight, an opponent's doubling the
damage to the bot and the bot's own preventing half of it, doubled 5 to
10 and then prevented 5: it took 5. Halving first prevents 3 and then
doubles 2, so it would have taken 4.

With `Config.OrderDamageReplacements` (`replacement_order.go`), when
every option's label reads as a damage modifier, the bot takes the order
that leaves the least damage. The modifiers it reads are double or triple
that damage, prevent half (rounded up or down), deal half, prevent N and
prevent all. The prompt does not say how much damage it is, so each
order is summed over the amounts 1 to 10. A tie keeps the listed order. A
prompt with any other option (an exile instead, a counter moved) keeps
the listed order, as before. `heuristic-replacementlisted` seats the
switch off.
