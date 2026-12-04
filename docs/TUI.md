# Terminal UI (`mcservers tui`)

`mcservers tui` is the built-in full-screen terminal dashboard inside the unified `mcservers` Go CLI. Use it to start, stop, restart, back up, follow live logs, and open an RCON console for every server in your workspace without memorizing commands.

## Launch

```sh
mcservers tui
```

Pass `--dir PATH` before `tui` to target a workspace other than `~/minecraft-servers`.

A live table shows every configured server with its state, health, mc-router route, memory, MC version, players, and uptime, refreshing every 5 seconds. The selection's detail pane adds RCON port, latest backup, and online players.

## Keys

| Key                     | Action                                                             |
| ----------------------- | ------------------------------------------------------------------ |
| `↑`/`↓`, `k`/`j`, click | select server                                                      |
| `enter`                 | start a stopped server · follow logs of a running one              |
| `s`                     | start selected server                                              |
| `x` / `r`               | stop / restart selected server (confirms; warns if players online) |
| `b`                     | back up selected server                                            |
| `l`                     | follow container logs (`esc` to go back)                           |
| `c`                     | open an RCON console (`enter` sends, `↑↓` history)                 |
| `p`                     | refresh online player count (auto-polled every 30s)                |
| `S` / `X`               | start all stopped / stop all running (confirm, ~RAM)               |
| `/`                     | filter servers by name (shows a `n/total` counter)                 |
| `o`                     | inspect the output of the last action                              |
| `?`                     | full keyboard reference                                            |
| `q`                     | quit (asks first while actions are running)                        |

## Behavior

- The table adapts to the terminal width (columns hide progressively).
- Running actions show a live spinner with elapsed time in the status line; the detail pane's left border echoes the server state color.
- Destructive actions ask for confirmation, and start-all (`S`) warns with the approximate total RAM of the servers it would start.
- Built around **mc-router**: there are no per-server game ports. The `ADDR` column shows each server's route (`<server>.<routeDomain>`) — that is the address players connect to. RCON stays on loopback; the built-in console reaches it via `docker exec`.

## Headless use

For scripts or CI:

```sh
mcservers tui --dump table # plain-text table of every server
mcservers tui --dump json  # same data as JSON
```

## Development

The Bubble Tea UI library lives in `apps/tui` and is embedded directly in `cmd/mcservers`. Architecture and layering rules: [apps/tui/README.md](../apps/tui/README.md).

```sh
go test ./...
go build ./cmd/mcservers
```
