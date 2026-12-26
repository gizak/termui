#!/usr/bin/env bash
# Smoke-test every example: run it in a tmux pane, check that it rendered the
# expected text, quit it with "q", and check that it exited cleanly.
#
# Usage: scripts/smoke.sh [example ...]     default: every _examples/*.go
#
# Needs tmux and a Go toolchain. Not supported on Windows (no tmux).
# CI runs this same script; see the "smoke" job in .github/workflows/ci.yml.
set -u

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

if ! command -v tmux >/dev/null; then
  echo "smoke: tmux is required (https://github.com/tmux/tmux)" >&2
  exit 2
fi

examples=("$@")
[ ${#examples[@]} -gt 0 ] || examples=(_examples/*.go)

# Text each example is expected to render. Anything not listed only has to
# produce a non-blank screen.
expected() {
  case "$1" in
    barchart)         echo "Bar Chart" ;;
    demo)             echo "PRESS q TO QUIT DEMO" ;;
    gauge)            echo "Big Gauge" ;;
    grid)             echo "Demonstration" ;;
    hello_world)      echo "Hello World!" ;;
    list)             echo "List" ;;
    paragraph)        echo "Multiline" ;;
    piechart)         echo "Pie Chart" ;;
    plot)             echo "braille-mode Line Chart" ;;
    sparkline)        echo "Sparkline 0" ;;
    stacked_barchart) echo "Student's Marks" ;;
  esac
}

tmp=$(mktemp -d "${TMPDIR:-/tmp}/termui-smoke.XXXXXX")

# A dedicated tmux server (its own socket label) so this never touches the
# developer's own sessions. Dead panes are kept so each example's exit
# status can be read back after it quits.
label="termui-smoke-$$"
T() { tmux -L "$label" "$@"; }
T start-server \; set-option -g exit-empty off \; set-option -g remain-on-exit on
trap 'T kill-server 2>/dev/null; rm -rf "$tmp"' EXIT

# Last lines of what an example wrote to its pane, with escape sequences
# stripped, so a panic trace reads cleanly in the failure message.
show_log() {
  esc=$(printf '\033')
  sed "s/${esc}\[[0-9;?]*[a-zA-Z]//g" "$tmp/$1.out" 2>/dev/null \
    | grep -v -e '^[[:space:]]*$' -e TERMUI_SMOKE_BIN | tail -n 15 | sed 's/^/    /'
}

fail=0
for src in "${examples[@]}"; do
  name=$(basename "$src" .go)
  bin="$tmp/$name"
  want=$(expected "$name")

  if ! go build -o "$bin" "$src"; then
    echo "FAIL $name: does not build"
    fail=1
    continue
  fi

  # Fixed 120x40 pane so examples that size themselves from the terminal get a
  # deterministic layout. The pane starts as a shell whose output is tapped from
  # the first byte (so a crash on startup leaves a log); exec then makes the
  # binary the pane process, so pane_dead_status is its exit status.
  T new-session -d -s "$name" -x 120 -y 40 -c "$root" -e "TERMUI_SMOKE_BIN=$bin" sh
  T pipe-pane -t "$name" "cat >> '$tmp/$name.out'"
  T send-keys -t "$name" 'exec "$TERMUI_SMOKE_BIN"' Enter

  # Wait up to 10s for the example to switch to the alternate screen, which
  # every example does on Init. A dead pane means it crashed on startup.
  alt=0 dead=0
  for _ in $(seq 40); do
    sleep 0.25
    dead=$(T display-message -p -t "$name" '#{pane_dead}' 2>/dev/null) || dead=1
    [ "$dead" = "1" ] && break
    alt=$(T display-message -p -t "$name" '#{alternate_on}' 2>/dev/null) || alt=0
    [ "$alt" = "1" ] && break
  done
  screen=$(T capture-pane -p -t "$name" 2>/dev/null | sed '/^[[:space:]]*$/d')

  ok=1
  if [ "$dead" = "1" ]; then
    status=$(T display-message -p -t "$name" '#{pane_dead_status}' 2>/dev/null) || status="?"
    echo "FAIL $name: exited with status $status before rendering:"
    show_log "$name"
    ok=0
  else
    if [ "$alt" != "1" ]; then
      echo "FAIL $name: did not switch to the alternate screen within 10s"
      ok=0
    elif [ -n "$want" ] && ! grep -qF -- "$want" <<<"$screen"; then
      echo "FAIL $name: expected to render \"$want\", got:"
      echo "$screen" | sed 's/^/    /'
      ok=0
    fi

    # Every example exits on q (or Ctrl-C).
    T send-keys -t "$name" q

    # Wait up to 5s for the process to exit, then read its status.
    dead=0
    for _ in $(seq 20); do
      sleep 0.25
      dead=$(T display-message -p -t "$name" '#{pane_dead}' 2>/dev/null) || dead=1
      [ "$dead" = "1" ] && break
    done
    if [ "$dead" != "1" ]; then
      echo "FAIL $name: still running 5s after q"
      ok=0
    else
      status=$(T display-message -p -t "$name" '#{pane_dead_status}' 2>/dev/null) || status="?"
      if [ "$status" != "0" ]; then
        echo "FAIL $name: exited with status $status:"
        show_log "$name"
        ok=0
      fi
    fi
  fi

  T kill-session -t "$name" 2>/dev/null
  if [ "$ok" = 1 ]; then echo "ok   $name"; else fail=1; fi
done

exit $fail
