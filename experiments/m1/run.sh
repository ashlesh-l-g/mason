#!/usr/bin/env bash
# Throwaway script for the M1 experiment. It is not part of Mason.
#   check  test the reference solutions and confirm the unsolved projects fail (no model)
#   smoke  one trivial request to each model, unrelated to the tasks
#   killtest  confirm that the watchdog kills everything it started
#   run    the experiment, at most 60 minutes
#   clean  delete everything stored outside the repository
set -uo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
W=$HOME/.cache/mason-m1
OUT=$HERE/results
UNIT=mason-m1.scope
PORT=18080
CAP=5500000000
CTX=8192
THREADS=4
GEN_LIMIT=165    # seconds for generation
TEST_LIMIT=15    # seconds for tests; 3 minutes per run in total
declare -A MODEL=(
  [qwen3.5-4b]=Qwen_Qwen3.5-4B-Q4_K_M.gguf
  [qwen2.5-coder-7b]=Qwen2.5-Coder-7B-Instruct-Q4_K_M.gguf
)
ORDER=(qwen3.5-4b qwen2.5-coder-7b)
SERVER=

say() { echo "$(date +%T) $*"; }
tasks() { ls "$HERE/tasks"; }
on_ac() { cat /sys/class/power_supply/*/online 2>/dev/null | grep -qx 1; }
peak() { awk -v a="$1" -v b="$2" '$1>=a && $1<=b && $2>m {m=$2} END {printf "%d", m/1000000}' "$W/samples"; }

# ---- tests, in a sandbox with no network and no access to the home folder
cooldown() { # wait up to 30 seconds for the CPU to fall to 70 C
  local i
  for i in $(seq 30); do [ "$(tail -1 "$W/samples" | awk '{print $3}')" -le 70 ] && return; sleep 1; done
}
run_tests() { # task, source file to test -> prints a result word
  local t=$HERE/tasks/$1 dir=$W/work log=$W/test.log rc
  rm -rf "$dir"; cp -r "$t/project" "$dir"; mkdir -p "$W/gocache"
  cp "$2" "$dir/$(cat "$t/target")"; cp "$t"/hidden/* "$dir/"
  timeout -k 2 $TEST_LIMIT bwrap --unshare-all --die-with-parent --new-session --clearenv \
    --ro-bind /usr /usr --symlink usr/bin /bin --symlink usr/lib /lib --symlink usr/lib64 /lib64 \
    --proc /proc --dev /dev --tmpfs /tmp --bind "$dir" /work --bind "$W/gocache" /gocache --chdir /work \
    --setenv PATH /usr/local/go/bin:/usr/bin --setenv HOME /tmp --setenv GOCACHE /gocache \
    --setenv GOPROXY off --setenv GOTOOLCHAIN local --setenv CGO_ENABLED 0 \
    go test -count=1 . > "$log" 2>&1
  rc=$?
  if [ $rc = 0 ]; then echo pass
  elif [ $rc = 124 ] || [ $rc = 137 ]; then echo fail:test-timeout
  elif grep -qE 'build failed|setup failed' "$log"; then echo fail:does-not-compile
  else echo fail:tests; fi
}

# ---- model
start_model() {
  "$W/llama.cpp/build/bin/llama-server" -m "$W/models/${MODEL[$1]}" --host 127.0.0.1 --port $PORT \
    -c $CTX -np 1 -t $THREADS --load-mode none --cache-ram 0 --ctx-checkpoints 0 --offline > "$W/server-$1.log" 2>&1 &
  SERVER=$!
  for _ in $(seq 120); do
    curl -sf "http://127.0.0.1:$PORT/health" >/dev/null && return 0
    kill -0 $SERVER 2>/dev/null || break
    sleep 1
  done
  say "model $1 did not start"; return 1
}
stop_model() { [ -n "$SERVER" ] && { kill "$SERVER"; wait "$SERVER"; } 2>/dev/null; SERVER=; }

ask() { # prompt file, output json
  jq -n --rawfile p "$1" '{messages:[
      {role:"system",content:"You are a careful Go programmer. Follow the task exactly."},
      {role:"user",content:$p}],
      temperature:0, seed:1, max_tokens:1500, cache_prompt:false, chat_template_kwargs:{enable_thinking:false}}' |
    curl -sf --max-time $GEN_LIMIT -H 'Content-Type: application/json' -d @- \
      "http://127.0.0.1:$PORT/v1/chat/completions" > "$2"
}

prompt() { # task, condition
  local t=$HERE/tasks/$1 f; f=$(cat "$t/target")
  echo "# Task"; echo; cat "$t/task.md"; echo
  if [ "$2" = docs ]; then echo "# Documentation"; echo; cat "$t/docs.md"; echo; fi
  echo "# Current contents of $f"; echo; echo '```go'; cat "$t/project/$f"; echo '```'; echo
  echo "Reply with the complete new contents of $f in one Go code block, and nothing else."
}

extract() { # response json -> the longest fenced block
  jq -r '.choices[0].message.content // ""' "$1" | awk '
    /^```/ { if (on) { if (length(b)>length(best)) best=b; on=0 } else { on=1; b="" } next }
    on { b=b $0 "\n" }
    END { if (on && length(b)>length(best)) best=b; printf "%s", best }'
}

phase() { # model, condition: generate everything, unload the model, then test
  local m=$1 c=$2 t base a b r
  declare -A g0 g1 rc
  mkdir -p "$OUT/raw"
  say "loading $m"
  start_model "$m" || { stop_model; return 1; }
  for t in $(tasks); do
    base=$OUT/raw/$m.$c.$t; prompt "$t" "$c" > "$W/prompt"
    cooldown; g0[$t]=$(date +%s); ask "$W/prompt" "$base.json"; rc[$t]=$?; g1[$t]=$(date +%s)
    say "$m $c $t generated in $((${g1[$t]}-${g0[$t]}))s (curl exit ${rc[$t]})"
  done
  stop_model; sleep 1
  for t in $(tasks); do
    base=$OUT/raw/$m.$c.$t; a=$(date +%s)
    if [ "${rc[$t]}" = 28 ]; then r=fail:generation-timeout
    elif [ "${rc[$t]}" != 0 ]; then r=fail:model-error
    else
      extract "$base.json" > "$base.go.txt"
      if [ -s "$base.go.txt" ]; then r=$(run_tests "$t" "$base.go.txt"); cp "$W/test.log" "$base.test.txt"
      else r=fail:no-code; fi
    fi
    sleep 1; b=$(date +%s)
    printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$m" "$c" "$t" "$r" "$((${g1[$t]}-${g0[$t]}))" \
      "$([ -s "$base.json" ] && jq -r '[.timings.prompt_n,.timings.predicted_n,(.timings.prompt_per_second*10|round/10),(.timings.predicted_per_second*10|round/10)]|@tsv' "$base.json" 2>/dev/null || printf -- '-\t-\t-\t-')" \
      "$(peak "${g0[$t]}" "${g1[$t]}")" "$(peak "$a" "$b")" >> "$OUT/results.tsv"
    say "$m $c $t -> $r"
  done
}

best() { # most passes with documentation, then least generation time
  awk -F'\t' '$2=="docs" {p[$1]+=($4=="pass"); s[$1]+=$5}
    END {for (m in s) print p[m], s[m], m}' "$OUT/results.tsv" | sort -k1,1nr -k2,2n | awk 'NR==1{print $3}'
}

inner_run() {
  for m in "${ORDER[@]}"; do phase "$m" docs; done
  local b; b=$(best); [ -n "$b" ] && { say "better model: $b"; phase "$b" nodocs; }
}
inner_smoke() {
  echo 'Explain in about 250 words how a bicycle stays upright.' > "$W/prompt"
  for m in "${ORDER[@]}"; do
    local a; a=$(date +%s)
    start_model "$m" || { tail -5 "$W/server-$m.log"; stop_model; continue; }
    say "$m loaded in $(($(date +%s)-a))s"
    cooldown; ask "$W/prompt" "$W/smoke.json"; echo "exit $?"
    jq -c '.timings|{prompt_per_second,predicted_per_second,predicted_n}' "$W/smoke.json"
    sleep 1; say "$m peak $(peak "$a" "$(date +%s)") MB"; stop_model
  done
}
inner_check() {
  local bad=0 r a b
  for t in $(tasks); do
    local f=$HERE/tasks/$t; a=$(date +%s%N); r=$(run_tests "$t" "$f/solution/$(cat "$f/target")")
    [ "$r" = pass ] || { bad=1; cat "$W/test.log"; }
    b=$(date +%s%N); printf '%-12s solution: %-6s ' "$t" "$r"
    r=$(run_tests "$t" "$f/project/$(cat "$f/target")"); [ "$r" = pass ] && bad=1
    echo "unsolved: $r  (solution took $(((b-a)/1000000)) ms)"
  done
  return $bad
}

# ---- watchdog: runs outside the capped group and kills all of it at once
guarded() { # inner mode, time limit in seconds
  local pid cg end hot=0 why= temp nvme avail swap0 swap disk bat used
  mkdir -p "$W"; : > "$W/samples"
  if systemctl --user is-active -q $UNIT; then echo "already running"; return 1; fi
  local pkg ssd h; for h in /sys/class/hwmon/hwmon*; do
    case $(cat "$h/name") in coretemp) pkg=$h/temp1_input;; nvme) ssd=$h/temp1_input;; esac; done
  [ -r "${pkg:-}" ] || { echo "no CPU temperature sensor; refusing to run"; return 1; }
  swap0=$(awk '/SwapTotal/{t=$2}/SwapFree/{f=$2}END{print t-f}' /proc/meminfo)
  systemd-run --user --scope -q --collect --unit=$UNIT -p MemoryMax=$CAP -p MemorySwapMax=0 -p TasksMax=512 \
    nice -n 10 bash "$HERE/run.sh" "$1" & pid=$!
  trap 'systemctl --user kill -s KILL $UNIT 2>/dev/null; exit 130' INT TERM HUP
  end=$((SECONDS+$2)); cg=
  while kill -0 $pid 2>/dev/null; do
    [ -n "$cg" ] || cg=$(systemctl --user show -p ControlGroup --value $UNIT 2>/dev/null)
    temp=$(($(cat "$pkg")/1000)); nvme=$(($(cat "${ssd:-/dev/null}" 2>/dev/null || echo 0)/1000))
    read -r avail swap < <(awk '/MemAvailable/{a=$2}/SwapTotal/{t=$2}/SwapFree/{f=$2}END{print a,t-f}' /proc/meminfo)
    disk=$(df --output=avail "$HOME" | tail -1); bat=$(cat /sys/class/power_supply/BAT*/capacity 2>/dev/null | head -1)
    used=$(awk '$1=="anon"||$1=="shmem"||$1=="kernel"{s+=$2}END{print s+0}' "/sys/fs/cgroup${cg:-/none}/memory.stat" 2>/dev/null)
    echo "$(date +%s) ${used:-0} $temp $nvme $avail" >> "$W/samples"
    if [ $temp -ge 92 ]; then hot=$((hot+1)); else hot=0; fi
    if [ $temp -ge 96 ]; then why="CPU at $temp C"
    elif [ $hot -ge 4 ]; then why="CPU at 92 C or more for 4 checks"
    elif [ $nvme -ge 75 ]; then why="SSD at $nvme C"
    elif [ "$avail" -lt 1000000 ]; then why="less than 1 GB of system memory available"
    elif [ $((swap-swap0)) -gt 500000 ]; then why="system started swapping"
    elif [ "$disk" -lt 10000000 ]; then why="less than 10 GB of disk space left"
    elif ! on_ac && [ "${bat:-100}" -lt 35 ]; then why="battery below 35%"
    elif [ $SECONDS -ge $end ]; then why="time limit reached"; fi
    if [ -n "$why" ]; then
      systemctl --user kill -s KILL $UNIT; say "STOPPED: $why"
      echo "$why" > "$W/stopped"; wait $pid 2>/dev/null; return 2
    fi
    sleep 1
  done
  wait $pid
}
summary() { awk '{if($2>m)m=$2; if($3>t)t=$3; if($4>n)n=$4; if(!a||$5<a)a=$5}
  END {printf "peak memory in group %d MB, max CPU %d C, max SSD %d C, lowest available system memory %d MB\n", m/1e6,t,n,a/1000}' "$W/samples"; }

# Hold power-saver mode only while this script runs; the previous mode returns by itself.
case ${1:-} in check|smoke|run)
  if [ -z "${M1_COOL:-}" ]; then
    command -v powerprofilesctl >/dev/null || { echo "powerprofilesctl is missing; refusing to run hot"; exit 1; }
    M1_COOL=1 exec powerprofilesctl launch -p power-saver "$HERE/run.sh" "$1"
  fi ;;
esac

case ${1:-} in
  inner_run|inner_smoke|inner_check) trap stop_model EXIT; "$1" ;;
  inner_hang) sleep 300 & sleep 300 ;;
  killtest) guarded inner_hang 5; rc=$?; sleep 1; pgrep -fa 'run.sh inner_hang|^sleep 300' && echo "LEFTOVERS" || echo "nothing left running"; exit $rc ;;
  check) guarded inner_check 300; rc=$?; summary; exit $rc ;;
  smoke) guarded inner_smoke 300; rc=$?; summary; exit $rc ;;
  run)
    on_ac || { echo "plug in the charger first"; exit 1; }
    [ -e "$OUT/results.tsv" ] && { echo "results already exist; not overwriting them"; exit 1; }
    mkdir -p "$OUT"; rm -f "$W/stopped"
    printf 'model\tcondition\ttask\tresult\tgenerate_s\tprompt_tokens\toutput_tokens\tprompt_tok_s\toutput_tok_s\tgenerate_peak_mb\ttest_peak_mb\n' > "$OUT/results.tsv"
    guarded inner_run 3600; rc=$?; summary | tee "$OUT/hardware.txt"
    [ -e "$W/stopped" ] && echo "stopped early: $(cat "$W/stopped")" >> "$OUT/hardware.txt"
    exit $rc ;;
  clean)
    systemctl --user kill -s KILL $UNIT 2>/dev/null
    [ -d "$W" ] && { du -sh "$W"; chmod -R u+w "$W"; rm -rf "$W"; }
    [ -e "$W" ] && echo "could not remove $W" || echo "removed $W" ;;
  *) grep '^#  ' "$0"; exit 1 ;;
esac
