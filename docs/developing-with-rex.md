# Developing termui with Rex

This is the Rex equivalent of the tmux workflow in
[CONTRIBUTING.md](../CONTRIBUTING.md#running-full-screen-examples-from-a-script-or-an-agent);
use whichever multiplexer you have.

termui examples are full-screen TUIs, so build/test them in a Rex session:
run an example in a tab, read the rendered screen back with `capture`,
drive it with `send-key`, then verify it exited.

## One-time setup

```sh
cd /path/to/termui
created=$(rex new termui-dev -c "$PWD" --json)
sid=$(printf '%s' "$created" | jq -er '.session_id')   # reuse this $sid below
```

Existing session? Find it by label instead of creating a new one:
`rex ls --json`

## Daily loop

```sh
# 1. Run an example in its own named tab (examples exit on q or Ctrl-C)
rex run -s "$sid" --label demo -- go run _examples/demo.go
#    -> save .block_ids[0] from the JSON output as $block

# 2. Read what the TUI actually rendered
rex capture -s "$sid" -b "$block" --trim            # plain text screen
rex capture -s "$sid" -b "$block" --format=html     # colors/styles preserved

# 3. Drive it: keys only
rex send-key -s "$sid" -b "$block" q                # quit
rex send-key -s "$sid" -b "$block" ctrl+c           # interrupt

# 4. Verify exit: the pane closes on program exit; "not found" = exited cleanly.
#    While it runs, this proves a live TUI is up:
rex block call -b "$block" modes | jq '.screen'     # -> "alternate"
```

## Tips

- Name every pane with `--label`; run tests in their own tab:
  `rex run -s "$sid" --label tests --keep-open --focus=false --wait -- go test ./...`
- `go run` recompiles each time; prebuild for instant startup:
  `go build -o /tmp/termui-demo _examples/demo.go` and run the binary.
- Captures reflect live TUI state — capture twice a few seconds apart to
  confirm an animation/refresh is ticking.
- A TUI runs on the alternate screen: captures have no scrollback, so
  capture while it's live; timing matters for animated widgets.

## Limits

- `send-key` is keyboard-only. termui's mouse events work when a human
  clicks in the pane, but synthetic mouse input isn't available via CLI.
- Always pass `-s "$sid"` when driving the session from outside it
  (e.g. from an agent terminal); omit it only from inside a Rex pane.
