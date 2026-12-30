<div align="center">
  <img src="https://codeberg.org/seaweedbrain/hockey-automation/raw/branch/main/docs/img/hockey-automation-logo.png" alt="Hockey Automation Logo" width="200" />

  # Hockey Automation

  Trigger your smart home when puck drops and when your team scores.

  [![Docker Image](https://img.shields.io/badge/codeberg.org-seaweedbrain%2Fhockey--automation-blue?logo=docker)](https://codeberg.org/seaweedbrain/-/packages/container/hockey-automation/versions)
  [![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE.md)
</div>

---

**Hockey Automation** is a lightweight container that polls the NHL and PWHL APIs for a team you follow and fires HTTP `POST` webhooks on live game events. Built mainly with **Home Assistant (HAOS)** in mind—flash your living room lights red, trigger a goal horn, or set your game-night scene automatically.

## Features

- **Game Start Trigger** — Calls a webhook as soon as your team's game starts.
- **Goal Trigger** — Calls a webhook every time your watched team scores.
- **Sleep-Aware Polling** — Checks once an hour on off-days, sleeps until puck drop on game days, and only polls actively while the game is live.
- **Failure Alerts** — Sends error notifications via [Shoutrrr](https://shoutrrr.nickfedor.com) (Discord, Telegram, Gotify, Ntfy, Pushover, etc.) if the NHL/PWHL API or your webhook fails.
- **Multi-Arch Docker Image** — Tiny distroless image built for `linux/amd64` and `linux/arm64` (Raspberry Pi / home server friendly).

*More triggers (period start/end, game win, opponent goals, etc.) are planned for future releases.*

## Quick Start

> [!IMPORTANT]
> Pinning the image to a version and SHA256 digest is recommended (e.g. `codeberg.org/seaweedbrain/hockey-automation:<version>@sha256:<digest>`).
> Available versions and digests are listed [in the Codeberg registry](https://codeberg.org/seaweedbrain/-/packages/container/hockey-automation/versions).

> [!WARNING]
> This project was previously named **NHL Automation**. Versions up to `1.1.1` only exist under the old `nhl-automation` image and chart names, and later versions only under `hockey-automation`. See [Migrating from `nhl-automation`](#migrating-from-nhl-automation).

Releases after `1.1.1` are published to the Codeberg registry only:

| | Location |
| :--- | :--- |
| Image | `codeberg.org/seaweedbrain/hockey-automation` |
| Helm chart | `oci://codeberg.org/seaweedbrain/charts/hockey-automation` |

### Docker 

See [docker-compose.example.yml](https://codeberg.org/seaweedbrain/hockey-automation/src/branch/main/docker-compose.example.yml)

### Helm charts


See [charts/hockey-automation](https://codeberg.org/seaweedbrain/hockey-automation/src/branch/main/charts/hockey-automation)



## Migrating from `nhl-automation`

- **Docker:** replace the image with `codeberg.org/seaweedbrain/hockey-automation` (new releases are no longer published to GHCR), and update the tag. If you pin a digest, update it too. If you also rename the Compose service, run `docker compose up -d --remove-orphans` so the old container doesn't keep running and fire duplicate webhooks.
- **Helm:** follow the [chart migration steps](charts/hockey-automation/README.md#migrating-from-the-nhl-automation-chart).

## Configuration

All configuration is passed through environment variables:

| Variable | Required | Default | Description |
| :--- | :---: | :---: | :--- |
| `NHL_TEAM_ABBR_NAME` | Yes | — | 3-letter NHL team abbreviation (e.g. `MTL`, `TOR`, `BOS`, `EDM`). |
| `NHL_GAME_START_WEBHOOK_URL` | Yes | — | URL called (`HTTP POST`) when the game begins. |
| `NHL_GOAL_WEBHOOK_URL` | Yes | — | URL called (`HTTP POST`) whenever your team scores. |
| `SHOUTRRR_NOTIFICATION_URL` | Yes | — | Notification URL for error alerts. See [Nicholas Fedor's Shoutrrr docs](https://shoutrrr.nickfedor.com) for supported services and URL formats. |
| `NHL_CHECK_INTERVAL_TIME_SECOND` | No | `5` | Delay in seconds between NHL API requests during a live game. **5–10s minimum is recommended.** |

The previous names without the `NHL_` prefix (e.g. `TEAM_ABBR_NAME`) still work but are deprecated.

## Home Assistant Setup

In Home Assistant, create an automation using a **Webhook** trigger (`POST` enabled). Hockey Automation sends an empty `application/json` `POST` request to the configured URL:

```yaml
alias: "NHL - Goal Scored!"
triggers:
  - trigger: webhook
    webhook_id: nhl_goal
    allowed_methods:
      - POST
    local_only: true
actions:
  - action: light.turn_on
    target:
      entity_id: light.living_room
    data:
      color_name: red
      flash: long
```

## Disclaimer

This project uses the undocumented public NHL web API and is not affiliated with or endorsed by the NHL.

- **API Stability:** The NHL can change or break their API at any time. I am not responsible if an upstream change breaks your automations.
- **Rate Limiting & Fair Use:** I am not responsible for any API abuse, IP bans, or rate-limiting resulting from your setup. It is recommended to set `NHL_CHECK_INTERVAL_TIME_SECOND` to **at least 5 to 10 seconds** between requests. 

## License

[MIT](LICENSE.md)
