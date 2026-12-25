# Necromancy reads every graveyard (#8238, S75)

Necromancy's "Put target creature card from a graveyard onto the
battlefield under your control" is on its enters trigger, and #7900's
`PriceEnterReanimation` prices such a trigger only for a card that
declares `enters_reanimates`, and only from the bot's own graveyard.
Necromancy declared neither, so its cast was a bare enchantment (+0.90)
whatever the graveyards held. On seed 9292500 (Planechase,
`dsc-miracle-worker`) it was offered 22 times and never cast while an
opponent's graveyard held Drana, Liberator of Malakir.

Necromancy now declares `enters_reanimates: "creature"` and
`enters_reanimates_any_graveyard`. With
`Config.EnterReanimateAnyGraveyard` (on, `enter_reanimate.go`), such a
return is priced by the best creature card in every graveyard, opponents'
included, as #7900 prices one from the bot's own. A cast at instant speed,
which loses the enchantment and the creature at cleanup
(`flash_sacrifice.go`), adds nothing for it. Off
(`heuristic-without:EnterReanimateAnyGraveyard`, and `BaselineConfig()`)
an any-graveyard card's trigger is left out, as before. Measured in
[8238-necromancy-reads-every-graveyard](../bot-measurements/8238-necromancy-reads-every-graveyard.md).
