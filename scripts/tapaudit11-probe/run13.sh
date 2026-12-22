#!/bin/bash
# tapaudit13: tapaudit11's decks, new lineups and seeds.
cd /home/user/cmd_and_ctrl
BIN=${BIN:-$S/boteval-probe}; TAG=${TAG:-base}; mkdir -p $S/$TAG/snaps; : > $S/$TAG/tables.txt
K=($(grep -o '"ta11k-[^"]*"' server/internal/botarena/zz_ta11_decks.go | sort -u | tr -d '"' | sort))
C=($(grep -o '"ta11c-[^"]*"' server/internal/botarena/zz_ta11_decks.go | sort -u | tr -d '"' | sort))
jobs=()
for t in $(seq 0 11); do
  d="${K[$t]},${K[$(((t+1)%12))]},${K[$(((t+4)%12))]},${K[$(((t+6)%12))]}"
  echo "k $t $d" >> $S/$TAG/tables.txt
  jobs+=("timeout 2400 env TAPAUDIT_SNAPS=$S/$TAG/snaps TAPAUDIT_OUT=$S/$TAG/k$t.jsonl $BIN arena --seats heuristic,heuristic,heuristic,heuristic --decks $d --games ${KG:-10} --seed $((70000+100*t)) --rotate --lockstep --block-grace 0 --dump $S/cards.json > $S/$TAG/k$t.md 2>&1")
done
for t in $(seq 0 19); do
  d="${C[$t]},${C[$(((t+3)%20))]}"
  echo "c $t $d" >> $S/$TAG/tables.txt
  jobs+=("timeout 2400 env TAPAUDIT_FORMAT=standard TAPAUDIT_SNAPS=$S/$TAG/snaps TAPAUDIT_OUT=$S/$TAG/c$t.jsonl $BIN arena --seats heuristic,heuristic --decks $d --games ${CG:-12} --seed $((71000+100*t)) --rotate --lockstep --block-grace 0 --dump $S/cards.json > $S/$TAG/c$t.md 2>&1")
done
printf '%s\n' "${jobs[@]}" | xargs -P ${P:-4} -I{} bash -c '{}'
echo ALLDONE
