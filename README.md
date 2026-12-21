# UniC for Mattermost

Run Uni language snippets in-channel via a configured UniC binary. Disabled by default; admin opt-in.

Server-only plugin (Go). No webapp bundle, no external services, no telemetry.

## Install

1. Download `com.simoesctt.unic.tar.gz` from the GitHub release (or build it: `make bundle`).
2. In Mattermost: **System Console → Plugins → Plugin Management → Upload Plugin**
   (plugin uploads must be enabled), then **Enable**.
3. Configure under **System Console → Plugins → UniC**.
4. Add the `@unic-bot` bot to any channel it should post in.

Requires Mattermost server 9.0+ (linux-amd64 / linux-arm64 bundles included).

## Commands

- `/unic run <code>` — compile and run a Uni snippet on the UniC bytecode VM
  (`unic run`), output posted in-channel. A code fence is optional.
- `/unic check <code>` — parse and type-check only (`unic check`).
- `/unic status` — whether execution is enabled and the binary is present.
- `/unic help` — usage and a sample program.

Example:

```
/unic run
fn main() -> int {
    for i in 0..5 { print(i * i); }
    return 0;
}
```

## Security — read this

Execution is **disabled by default**. An admin must enable it and set the
absolute path to the `unic` binary. Snippets run with no shell, in a fresh
temporary directory, with a minimal environment, a hard timeout (default 5s,
max 30s), a 16 KiB source cap and an 8 KiB output cap.

That is containment, **not a sandbox**: the Uni language has file I/O, so a
snippet runs with the Mattermost server user's filesystem permissions. Only
enable this on servers where every user who can run slash commands is trusted,
ideally with Mattermost itself in a container or under a dedicated
unprivileged user. If the binary is absent, commands fail with a clear error
and nothing runs.

## Original package

The original full product is [UniC](https://github.com/SimoesCTT/UniC) — the
pure-Rust, std-only compiler for the Uni language with VM, C, JS, Python, Rust,
WASM and x86-64 back ends. Ready-to-use Linux build:
[Buy on Payhip](https://payhip.com/b/OZlFm).

## Build from source

```
make test     # go vet + unit tests
make bundle   # dist/com.simoesctt.unic.tar.gz
```

## Licence

Source-Available Licence 1.0 (see LICENSE). Individual and organisational use
inside Mattermost is permitted; Linux distributions may not package or
redistribute it without prior written permission.

## Support

Issues: https://github.com/SimoesCTT/unic-mattermost-plugin/issues · amexsimoes@gmail.com
