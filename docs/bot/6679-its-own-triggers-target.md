# Its own trigger's target (#6679, S75)

A target the bot picks for one of its own triggers used to fall through
to `targetsValue`, which prices every opposing permanent as removed, so
Niv-Mizzet, Parun's 1 damage went at a 6/6 Sun Titan with a 1/1
deathtouch Snake on offer, and Sword of Fire and Ice's 2 damage at a
12/12 Ghalta over Soul Warden. `Config.PriceTriggerTargets`
(`trigger_targets.go`) finds the source's triggered row that declares
target entries (the only one, or the one the prompt's `shared_target_key`
names) and prices the pick through `pricedTargetsValue`, as a cast's or
an activation's pick is: damage at a creature is removal only if it
kills, damage at a player is that seat's strength change. A row that
declares no entries keeps the old price. `heuristic-notriggertargets`
turns it off in the arena; `BaselineConfig` leaves it off.
