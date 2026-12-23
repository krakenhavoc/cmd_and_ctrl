# A one-shot permanent's cast (#6666, S75)

`Config.PriceOneShotCasts` is described in [bot.md](../bot.md) (under mana
sources). Found by #3615's round 7 never-cast sweep: Lotus Petal cast in
2 of 17 seat-games, Lion's Eye Diamond 0 of 12. `TestOneShotCastIsNotChargedItsCard`
fails with the switch off. No strength table holds Lotus Petal or Lion's
Eye Diamond, so the games measure only that nothing else moves: head to
head against `heuristic-nooneshotcasts` on the dsc table (three decks
with Wayfarer's Bauble, already cast in almost every seat-game), seeds
32000–32015, 32 games, 16 / 16, every deal pair split. The suite is
unchanged, 748 of 914 (develop `633c0de8c` the same).
