# Hockey Automation Helm Chart

Helm chart to deploy [Hockey Automation](../../README.md) on Kubernetes.

> [!NOTE]
> The chart runs a single replica (`replicas: 1`, `Recreate` strategy) so game events never trigger duplicate webhook calls.

> [!WARNING]
> This chart was previously named `nhl-automation`. Versions up to `1.1.1` only exist under the old name. See [Migrating from the `nhl-automation` chart](#migrating-from-the-nhl-automation-chart).

## Install

Replace `<version>` with a release newer than `1.1.1`.

### 1. With a custom `values.yaml`

Create a `my-values.yaml` file:

```yaml
image:
  tag: "<version>"
  # Optional: pin to a specific digest
  digest: "sha256:<digest>"

config:
  teamAbbrName: "MTL"
  checkIntervalSeconds: 10

secrets:
  gameStartWebhookUrl: "http://homeassistant.local:8123/api/webhook/aaaa"
  goalWebhookUrl: "http://homeassistant.local:8123/api/webhook/bbbb"
  shoutrrrNotificationUrl: "discord://token@id"
```

Install the chart from Codeberg:

```sh
helm install hockey-automation oci://codeberg.org/seaweedbrain/charts/hockey-automation \
  --version <version> \
  -n hockey --create-namespace \
  -f my-values.yaml
```

*(Or replace `oci://... --version ...` with `./charts/hockey-automation` to install from a local clone.)*

### 2. With an existing Kubernetes Secret (GitOps / ExternalSecrets)

If you manage secrets outside Helm, create a `Secret` containing these keys:

- `GAME_START_WEBHOOK_URL`
- `GOAL_WEBHOOK_URL`
- `SHOUTRRR_NOTIFICATION_URL`

Then reference it via `secrets.existingSecret`:

```sh
helm install hockey-automation oci://codeberg.org/seaweedbrain/charts/hockey-automation \
  --version <version> \
  -n hockey --create-namespace \
  --set config.teamAbbrName="MTL" \
  --set secrets.existingSecret="my-hockey-secrets"
```

## Upgrade & Uninstall

```sh
# Upgrade
helm upgrade hockey-automation oci://codeberg.org/seaweedbrain/charts/hockey-automation \
  --version <version> \
  -n hockey \
  -f my-values.yaml

# Uninstall
helm uninstall hockey-automation -n hockey
```

## Migrating from the `nhl-automation` chart

Helm can't rename a release or move it to another namespace, so uninstall the old release and install the new one. The app stores no data, but no webhooks fire between the two steps, so avoid doing this during a game.

1. Save your current values, then remove any `image.repository`, `image.tag` and `image.digest` that point to the old image. This file contains your webhook URLs if you don't use `existingSecret`.

   ```sh
   helm get values nhl-automation -n nhl -o yaml > my-values.yaml
   ```

2. If you use `secrets.existingSecret`, create that Secret in the `hockey` namespace. Secrets can't be read across namespaces.

3. Uninstall the old release **before** installing the new one, otherwise both run and fire duplicate webhooks:

   ```sh
   helm uninstall nhl-automation -n nhl
   helm install hockey-automation oci://codeberg.org/seaweedbrain/charts/hockey-automation \
     --version <version> \
     -n hockey --create-namespace \
     -f my-values.yaml
   ```

The `hockey` namespace is only a convention. To stay in `nhl`, use `-n nhl` in the install command and skip step 2.

If you select on the `app.kubernetes.io/name` label or the container name (NetworkPolicies, dashboards, log queries), update them from `nhl-automation` to `hockey-automation`.

## Values

| Key | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `image.repository` | string | `"codeberg.org/seaweedbrain/hockey-automation"` | Container image repository. |
| `image.pullPolicy` | string | `"IfNotPresent"` | Image pull policy. |
| `image.tag` | string | `""` | Overrides the image tag (defaults to `Chart.appVersion`). |
| `image.digest` | string | `""` | Optional SHA256 digest (e.g. `"sha256:..."`) appended to the image tag. |
| `imagePullSecrets` | list | `[]` | Registry pull secrets for private mirrors. |
| `nameOverride` | string | `""` | Override the chart name. |
| `fullnameOverride` | string | `""` | Override the full resource name prefix. |
| `config.teamAbbrName` | string | `"MTL"` | 3-letter NHL team abbreviation (`MTL`, `TOR`, `BOS`, `EDM`, etc.). |
| `config.checkIntervalSeconds` | int | `10` | Polling interval in seconds during a live game (**5–10s minimum recommended**). |
| `secrets.existingSecret` | string | `""` | Name of a pre-created `Secret` to use instead of creating one. |
| `secrets.gameStartWebhookUrl` | string | `""` | Webhook URL called on game start (required if `existingSecret` is empty). |
| `secrets.goalWebhookUrl` | string | `""` | Webhook URL called when your team scores (required if `existingSecret` is empty). |
| `secrets.shoutrrrNotificationUrl` | string | `""` | [Shoutrrr](https://shoutrrr.nickfedor.com) URL for error alerts (required if `existingSecret` is empty). |
| `podAnnotations` | object | `{}` | Extra annotations added to the Pod. |
| `podSecurityContext` | object | non-root (`65532`), `RuntimeDefault` seccomp | Pod-level security context. |
| `securityContext` | object | read-only rootfs, drop `ALL`, `RuntimeDefault` seccomp | Container-level security context. |
| `resources` | object | `10m`/`16Mi` req, `100m`/`64Mi` lim | CPU/memory requests and limits. |
| `nodeSelector` | object | `{}` | Node labels for pod assignment. |
| `tolerations` | list | `[]` | Tolerations for pod assignment. |
| `affinity` | object | `{}` | Affinity rules for pod assignment. |
