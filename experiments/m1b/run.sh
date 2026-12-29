#!/usr/bin/env bash
# Throwaway script for the M1b experiment. It is not part of Mason.
#   check  test the reference solutions and confirm the unsolved projects fail (no model)
#   smoke  one trivial request to the model, unrelated to the tasks
#   killtest  confirm that the watchdog kills everything it started
#   run    the experiment, at most 45 minutes
#   clean  delete everything stored outside the repository
set -uo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
W=$HOME/.cache/mason-m1b
OUT=$HERE/results
UNIT=mason-m1b.scope
PORT=18080
CAP=5500000000
CTX=8192
THREADS=4
GEN_LIMIT=170    # seconds for generation
TEST_LIMIT=10    # seconds for tests; 3 minutes per attempt in total
MODEL=Qwen_Qwen3.5-4B-Q4_K_M.gguf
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
  rm -rf "$dir"; mkdir -p "$dir" "$W/gocache"
  cp "$HERE"/common/*.go "$HERE/common/go.mod" "$t"/project/* "$dir/"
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
  "$W/llama.cpp/build/bin/llama-server" -m "$W/models/$MODEL" --host 127.0.0.1 --port $PORT \
    -c $CTX -np 1 -t $THREADS --load-mode none --cache-ram 0 --ctx-checkpoints 0 --offline > "$W/server.log" 2>&1 &
  SERVER=$!
  for _ in $(seq 120); do
    curl -sf "http://127.0.0.1:$PORT/health" >/dev/null && return 0
    kill -0 $SERVER 2>/dev/null || break
    sleep 1
  done
  say "the model did not start"; return 1
}
stop_model() { [ -n "$SERVER" ] && { kill "$SERVER"; wait "$SERVER"; } 2>/dev/null; SERVER=; }

ask() { # messages json, output json
  jq '{messages:([{role:"system",content:"You are a careful Go programmer. Follow the instructions exactly."}]+.),
      temperature:0, seed:1, max_tokens:1500, cache_prompt:false, chat_template_kwargs:{enable_thinking:false}}' "$1" |
    curl -sf --max-time $GEN_LIMIT -H 'Content-Type: application/json' -d @- \
      "http://127.0.0.1:$PORT/v1/chat/completions" > "$2"
}

prompt() { # task
  local t=$HERE/tasks/$1 f; f=$(cat "$t/target")
  echo "# Task"; echo; cat "$t/task.md"; echo
  echo "# Existing files"; echo
  for x in "$t/project/server.go" "$HERE/common/supplier.go" "$HERE/common/respond.go" "$HERE/common/store.outline"; do
    [ "$x" = "$HERE/common/store.outline" ] && echo "store.go (function bodies left out):" || echo "$(basename "$x"):"
    echo '```go'; cat "$x"; echo '```'; echo
  done
  echo "Write the Go file $f, in package shop. Do not repeat or change the existing files."
  echo "Reply with the complete contents of $f in one Go code block, and nothing else."
}

extract() { # response json -> the longest fenced block
  jq -r '.choices[0].message.content // ""' "$1" | awk '
    /^```/ { if (on) { if (length(b)>length(best)) best=b; on=0 } else { on=1; b="" } next }
    on { b=b $0 "\n" }
    END { if (on && length(b)>length(best)) best=b; printf "%s", best }'
}

row() { # task, attempt, stage, result, seconds, response json, start, end
  printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$1" "$2" "$3" "$4" "$5" \
    "$(jq -r '[.timings.prompt_n,.timings.predicted_n,(.timings.prompt_per_second*10|round/10),(.timings.predicted_per_second*10|round/10)]|@tsv' "$6" 2>/dev/null | grep . || printf -- '-\t-\t-\t-\n')" \
    "$(peak "$7" "$8")" >> "$OUT/results.tsv"
  say "$1 attempt $2, $3 -> $4 ($5 s to generate)"
}

attempt() { # task, attempt number, messages json; sets LAST and leaves the fixed code in $base.fixed.go.txt
  local t=$1 n=$2 rc a b r
  base=$OUT/raw/$t.$n
  cooldown; a=$(date +%s); ask "$3" "$base.json"; rc=$?; b=$(date +%s); sleep 1
  if [ $rc = 28 ]; then r=fail:generation-timeout
  elif [ $rc != 0 ]; then r=fail:model-error
  else extract "$base.json" > "$base.go.txt"; [ -s "$base.go.txt" ] && r= || r=fail:no-code; fi
  if [ -n "$r" ]; then row "$t" "$n" as-written "$r" $((b-a)) "$base.json" "$a" "$b"; LAST=$r; return; fi
  r=$(run_tests "$t" "$base.go.txt"); cp "$W/test.log" "$base.test.txt"
  row "$t" "$n" as-written "$r" $((b-a)) "$base.json" "$a" "$b"
  "$W/fiximports" < "$base.go.txt" > "$base.fixed.go.txt"
  LAST=$(run_tests "$t" "$base.fixed.go.txt"); cp "$W/test.log" "$base.fixed.test.txt"
  row "$t" "$n" imports-fixed "$LAST" $((b-a)) "$base.json" "$a" "$b"
}

inner_run() {
  local t
  mkdir -p "$OUT/raw"; say "loading the model"; start_model || return 1
  for t in $(tasks); do
    prompt "$t" > "$W/prompt"; jq -n --rawfile p "$W/prompt" '[{role:"user",content:$p}]' > "$W/messages"
    attempt "$t" 1 "$W/messages"
    if [ "$LAST" = fail:does-not-compile ]; then
      # Only compiler errors are shown, never test results.
      grep -E '^(\./|[a-z_]+\.go)' "$W/test.log" | head -20 > "$W/errors"
      jq --rawfile c "$base.fixed.go.txt" --rawfile e "$W/errors" '. + [
        {role:"assistant",content:("```go\n"+$c+"```")},
        {role:"user",content:("The code does not compile. The compiler reports:\n\n"+$e+"\nFix these errors. Keep following the task. Reply with the complete corrected file in one Go code block, and nothing else.")}]' \
        "$W/messages" > "$W/retry"
      attempt "$t" 2 "$W/retry"
    fi
  done
}
inner_smoke() {
  local a; a=$(date +%s)
  start_model || { tail -5 "$W/server.log"; return 1; }
  say "loaded in $(($(date +%s)-a))s"
  jq -n '[{role:"user",content:"Explain in about 200 words how a bicycle stays upright."}]' > "$W/messages"
  ask "$W/messages" "$W/smoke.json"; echo "exit $?"
  jq -c '.timings|{prompt_per_second,predicted_per_second,predicted_n}' "$W/smoke.json"
}
inner_check() {
  local bad=0 r t f a b
  mkdir -p "$W/gocache"
  for t in $(tasks); do
    f=$HERE/tasks/$t; a=$(date +%s%N); r=$(run_tests "$t" "$f/solution/$(cat "$f/target")"); b=$(date +%s%N)
    [ "$r" = pass ] || { bad=1; cat "$W/test.log"; }
    printf '%-10s solution: %s (%d ms)  ' "$t" "$r" $(((b-a)/1000000))
    r=$(run_tests "$t" "$f/project/$(cat "$f/target")"); [ "$r" = pass ] && bad=1
    printf 'unsolved: %s  ' "$r"
    # The import fixer must restore a solution whose imports were all replaced by an unused one.
    awk '/^import \($/{print "import \"os\""; skip=1} !skip{print} /^\)$/{skip=0}' "$f/solution/$(cat "$f/target")" | "$W/fiximports" > "$W/broken.go"
    r=$(run_tests "$t" "$W/broken.go"); [ "$r" = pass ] || { bad=1; cat "$W/test.log"; }
    echo "imports restored: $r"
  done
  return $bad
}
prepare() { mkdir -p "$W/gocache"; GOCACHE=$W/gocache GOPROXY=off GOTOOLCHAIN=local CGO_ENABLED=0 nice -n 10 go build -o "$W/fiximports" "$HERE/fiximports.go" || return 1
  # Compile the standard library once, so that it does not count against the first test.
  [ "$(TEST_LIMIT=90 run_tests 1-create "$HERE/tasks/1-create/solution/create_product.go")" = pass ]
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
  prompt) prompt "$2" ;;
  inner_hang) sleep 300 & sleep 300 ;;
  killtest) guarded inner_hang 5; rc=$?; sleep 1; pgrep -fa 'run.sh inner_hang|^sleep 300' && echo "LEFTOVERS" || echo "nothing left running"; exit $rc ;;
  check) prepare || exit 1; guarded inner_check 300; rc=$?; summary; exit $rc ;;
  smoke) guarded inner_smoke 300; rc=$?; summary; exit $rc ;;
  run)
    on_ac || { echo "plug in the charger first"; exit 1; }
    [ -e "$OUT/results.tsv" ] && { echo "results already exist; not overwriting them"; exit 1; }
    prepare || exit 1
    mkdir -p "$OUT"; rm -f "$W/stopped"
    printf 'task\tattempt\tstage\tresult\tgenerate_s\tprompt_tokens\toutput_tokens\tprompt_tok_s\toutput_tok_s\tpeak_mb\n' > "$OUT/results.tsv"
    guarded inner_run 2700; rc=$?; summary | tee "$OUT/hardware.txt"
    [ -e "$W/stopped" ] && echo "stopped early: $(cat "$W/stopped")" >> "$OUT/hardware.txt"
    exit $rc ;;
  clean)
    systemctl --user kill -s KILL $UNIT 2>/dev/null
    [ -d "$W" ] && { du -sh "$W"; chmod -R u+w "$W"; rm -rf "$W"; }
    [ -e "$W" ] && echo "could not remove $W" || echo "removed $W" ;;
  *) grep '^#  ' "$0"; exit 1 ;;
esac
