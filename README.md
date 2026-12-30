# OpenEverest Generic Plugin Template

A template repository for building [OpenEverest](https://github.com/openeverest/openeverest) generic plugins.

**This is a working plugin out of the box.** Install it as-is to see a "Hello" page in the OpenEverest UI with a sidebar entry, a dedicated route, and a cluster detail tab. Then customize it to build your own plugin.

## Quick Start

1. **Clone or use this template:**
   ```bash
   gh repo create my-org/plugin-my-feature --template openeverest/generic-plugin-template
   # or
   git clone https://github.com/openeverest/generic-plugin-template.git plugin-my-feature
   cd plugin-my-feature
   ```

2. **Rename the plugin** — replace all occurrences of `my-plugin` with your plugin name:
   ```bash
   # Example: renaming to "sql-browser"
   find . -type f -not -path './.git/*' -exec sed -i '' 's/my-plugin/sql-browser/g' {} +
   mv charts/my-plugin charts/sql-browser
   ```

3. **Install frontend dependencies:**
   ```bash
   npm install
   ```

4. **Download Go modules** (skip if you replaced the backend with another language):
   ```bash
   cd backend && go mod tidy && cd ..
   ```

5. **Start developing!**

## What You Get

When installed, this plugin registers:

- **Sidebar entry** — "My Plugin" appears in the OpenEverest navigation.
- **Route** — a dedicated page at `/plugins/my-plugin` showing a hello message and backend connectivity status.
- **Cluster detail tab** — a "My Plugin" tab on every database cluster page showing cluster metadata.
- **Backend API** — a `/api/hello` endpoint demonstrating the full request flow (browser → host proxy → backend).

## Architecture

```
plugin-my-feature/
├── src/
│   ├── main.tsx              # Frontend entry — register(api) adds the extension points
│   ├── plugin-api.ts         # Host API captured at register time; backend fetch helper
│   ├── components/           # MUI components, themed by @openeverest/plugin-theme
│   └── hooks/                # e.g. the /v1/clusters/{cluster}/events SSE subscription
├── backend/
│   ├── main.go               # Backend — Go HTTP server (example; use any language)
│   └── go.mod
├── charts/
│   └── my-plugin/            # Helm chart (rename to your plugin name)
│       ├── Chart.yaml
│       ├── values.yaml
│       └── templates/
│           ├── _helpers.tpl
│           ├── deployment.yaml
│           ├── plugin-cr.yaml
│           └── service.yaml
├── .github/
│   └── workflows/
│       ├── ci.yml            # Lint, type-check, build on push/PR
│       └── release.yml       # Build image + Helm chart on tag push
├── Dockerfile
├── package.json
├── tsconfig.json
└── vite.config.ts
```

### Request flow

```
Browser → GET /v1/clusters/{cluster}/plugins/{name}/api/...
         ↓ (host validates session, adds OpenEverest-Delegated-Token)
Backend → processes request, optionally calls OpenEverest API
         ↓
Browser ← JSON response
```

The backend also serves the frontend bundle at `GET /main.js`, which the OpenEverest shell fetches at startup to dynamically load the plugin UI.

> **The backend is language-agnostic.** It is simply an HTTP server that responds to requests proxied by OpenEverest. This template ships a Go example, but you can replace the `backend/` directory with **any language or framework** (Python/Flask, Node.js/Express, Rust/Axum, Java/Spring, etc.). The only contract is:
>
> 1. Serve `GET /main.js` — return the frontend bundle.
> 2. Serve `GET /healthz` — return 200 OK for liveness/readiness probes.
> 3. Handle your API routes under `/api/...`.
> 4. Read the `OpenEverest-Delegated-Token` header to get a token for the signed-in user, and call the OpenEverest API with it as a bearer token (see [Calling the OpenEverest API](#calling-the-openeverest-api)).

## Plugin Spec

This template follows the [Generic Plugins Architecture Design](https://github.com/openeverest/specs/blob/main/specs/003-generic-plugins.md). Key concepts:

- **Plugin CR** — a cluster-scoped `extensions.openeverest.io/v1` resource declaring your plugin's identity, frontend, backend, and what its backend may do through the OpenEverest API (`spec.access`).
- **Frontend bundle** — an ESM module exporting a `register(api)` function that registers UI extension points.
- **Backend** — any HTTP service (language-agnostic) proxied by the OpenEverest API server; receives a delegated user token in the `OpenEverest-Delegated-Token` header.
- **Extension points** — `route`, `sidebarItem`, `clusterDetailTab`, `clusterAction`, `clusterCard`, `globalDashboardWidget`, `settingsPanel`, etc.

## Calling the OpenEverest API

The backend finds OpenEverest the way the [OpenEverest extension contract](https://github.com/openeverest/openeverest/blob/main/api/contract/ENVIRONMENT.md#extensions-finding-core) says every extension does (`backend/core.go`):

| Variable | Chart value | Holds | When unset |
|---|---|---|---|
| `OPENEVEREST_URL` | `openeverest.url` | Base URL of the OpenEverest API server, scheme included | `http://openeverest-server.<namespace>.svc:8080`, OpenEverest's default Service in its namespace |
| `OPENEVEREST_NAMESPACE` | `openeverest.namespace` | Namespace OpenEverest runs in | The plugin's own namespace (`POD_NAMESPACE`, which the chart sets from the downward API) |

OpenEverest publishes nothing for plugins to discover: whoever installs the plugin says where OpenEverest is. Plugin Hub sets both values when it installs a plugin. Installed by hand into the namespace OpenEverest runs in — `openeverest-system` on fresh installs, `everest-system` on installs migrated from v1 — the plugin needs neither value. Installed anywhere else, set `openeverest.namespace`, and `openeverest.url` too when OpenEverest's Service has another name or port, or serves TLS. When the backend knows no namespace at all, it exits with an error naming both variables. It never reads the variables Kubernetes injects for other Services: the chart turns them off (`enableServiceLinks: false`). The chart accepts other keys under `openeverest:`, which installers may add later.

For every request from a signed-in user, OpenEverest's plugin proxy sends the backend a delegated user token in the `OpenEverest-Delegated-Token` header (`userToken` in `backend/core.go`). Call the OpenEverest API at `OPENEVEREST_URL` with it, as `Authorization: Bearer <token>`, to act for that user. The proxy never forwards the user's own `Authorization` header or cookies. The token can do only what both the user's RBAC policy and the Plugin's `spec.access.delegated.permissions` allow: list there every verb and resource your backend needs (`plugin.delegatedPermissions` in `values.yaml`).

## Frontend & theming

The UI is built with [MUI](https://mui.com) and themed by [`@openeverest/plugin-theme`](https://www.npmjs.com/package/@openeverest/plugin-theme), so it follows the OpenEverest palette, typography and light/dark mode. Types come from [`@openeverest/plugin-sdk`](https://www.npmjs.com/package/@openeverest/plugin-sdk).

- **Wrap every registered component in `PluginRoot`** (`src/components/plugin-root.tsx`). It passes the host's CSP nonce and a plugin-unique Emotion cache key (`my-plugin`, rename it with the plugin; lowercase letters and `-` only).
- **React is shared, MUI is yours.** `react`, `react-dom` and `react/jsx-runtime` are external: the host import map provides them (`vite.config.ts`). MUI and Emotion are bundled at the version in `package.json`, so a host MUI upgrade never breaks the plugin.
- **Style with `sx` and theme values** (`text.secondary`, `success.main`, `theme.spacing`) rather than hard-coded colours, so dark mode works.
- **No global CSS**: no `CssBaseline`, `GlobalStyles` or stylesheets with global selectors.

The full rules are in §8.1 and §9 of the spec.

## Local Development

### Build the frontend bundle

```bash
npm install
npm run build        # outputs dist/main.js
```

### Run the backend locally

The example backend is written in Go, but you can use any language — it's just an HTTP server.

```bash
# Where OpenEverest is: outside a pod there is no POD_NAMESPACE, so set both,
# e.g. to a `kubectl port-forward -n openeverest-system svc/openeverest-server 8081:8080`.
export OPENEVEREST_URL=http://localhost:8081
export OPENEVEREST_NAMESPACE=openeverest-system

# The backend expects dist/main.js to exist (built above)
cd backend && go run .
```

### Dev server (frontend hot-reload)

```bash
npm run dev          # Vite dev server on http://localhost:3001
```

Point the OpenEverest dev environment to `http://localhost:3001/main.js` for hot-reload during development.

## Build Docker Image

The provided `Dockerfile` assumes the Go backend. If you use a different language, update the Dockerfile accordingly.

```bash
npm run build                                   # produces dist/main.js
cd backend && go mod tidy && cd ..              # ensure go.sum exists
docker build -t my-plugin:dev .
```

## Install

### Try it now

You can install this template plugin into any OpenEverest v2+ cluster to see it in action:

```bash
helm install my-plugin oci://ghcr.io/openeverest/charts/my-plugin \
  --version 0.2.0 \
  -n openeverest-system
```

Install it into the namespace OpenEverest runs in: `openeverest-system` on fresh installs, `everest-system` on installs migrated from v1. To install it elsewhere, add `--set openeverest.namespace=<namespace OpenEverest runs in>`.

Open the OpenEverest UI — "My Plugin" will appear in the sidebar.

### Prerequisites

- OpenEverest 2.0.0-rc.1 or later (the Plugin is an `extensions.openeverest.io/v1`
  resource, the backend reads `OpenEverest-Delegated-Token`, and the UI reads the
  `--openeverest-*` design tokens; earlier previews served `v1alpha1` and the
  `everest` names)
- Helm 3
- `kubectl` configured to access the cluster

### From a release (recommended)

After pushing a `vX.Y.Z` tag, the CI builds and publishes the image and Helm chart to GHCR. Install directly from the OCI registry:

```bash
helm install my-plugin oci://ghcr.io/<your-org>/charts/my-plugin \
  --version 0.1.0 \
  -n openeverest-system   # or everest-system, if OpenEverest was migrated from v1
```

### From source (local development)

Build the image and install the chart from the local checkout:

```bash
# 1. Build the frontend and Docker image
npm install && npm run build
cd backend && go mod tidy && cd ..
docker build -t my-plugin:dev .

# 2. Load the image into your cluster (kind example)
kind load docker-image my-plugin:dev --name everest

# 3. Install via Helm
helm install my-plugin charts/my-plugin/ \
  -n openeverest-system \
  --set image.repository=my-plugin \
  --set image.tag=dev \
  --set image.pullPolicy=Never
```

### Verify

After installation, confirm the plugin is running:

```bash
kubectl get plugins                              # should show my-plugin
kubectl get pods -n openeverest-system -l app.kubernetes.io/name=my-plugin
```

Then open the OpenEverest UI — you should see "My Plugin" in the sidebar.

## OpenShift / Pod Security

The chart runs under the Kubernetes `restricted` Pod Security Standard and OpenShift's default `restricted-v2` SCC with no extra grants:

- The image sets a numeric non-root user (`USER 65532:65532` in the `Dockerfile`).
- The pod sets `runAsNonRoot` and `seccompProfile: RuntimeDefault`; the container drops all capabilities, disallows privilege escalation and uses a read-only root filesystem, with an `emptyDir` at `/tmp` for scratch files. Override them with `podSecurityContext` / `securityContext` in `values.yaml`.
- The plugin gets its own ServiceAccount without a mounted token. Set `serviceAccount.automountServiceAccountToken=true` (and add RBAC) if your backend calls the Kubernetes API.

When you customize the plugin, **don't set `runAsUser`, `runAsGroup` or `fsGroup`** to fixed values: OpenShift assigns each namespace its own UID range and rejects pods that ask for IDs outside it. Keep a numeric `USER` in the image instead (a user *name* fails `runAsNonRoot`), and write only to `/tmp` or other mounted volumes. CI installs the chart into a namespace that enforces the `restricted` standard to catch regressions.

## Uninstall

```bash
helm uninstall my-plugin -n openeverest-system
```

## Configuration (`values.yaml`)

| Parameter | Description | Default |
|-----------|-------------|---------|
| `image.repository` | Container image | `ghcr.io/openeverest/generic-plugin-template` |
| `image.tag` | Image tag | chart appVersion |
| `replicaCount` | Replicas | `1` |
| `service.port` | Service port | `8080` |
| `plugin.displayName` | Display name in the UI | `My Plugin` |
| `plugin.enabled` | Enable/disable the plugin | `true` |
| `plugin.delegatedPermissions` | What the backend may do with the delegated user token (`spec.access.delegated.permissions`) | `read instances` |
| `openeverest.url` | OpenEverest API server URL (in-cluster), `OPENEVEREST_URL` | `""`: `http://openeverest-server.<namespace>.svc:8080` |
| `openeverest.namespace` | Namespace OpenEverest runs in, `OPENEVEREST_NAMESPACE` | `""`: the release's namespace |

## Releasing

The release workflow is triggered automatically when you push a semver tag:

```bash
git tag v0.1.0
git push origin v0.1.0
```

This will:
1. Build the frontend bundle
2. Build and push a multi-arch Docker image (`linux/amd64` + `linux/arm64`) to GHCR
3. Package and push the Helm chart to GHCR OCI registry
4. Create a GitHub release with the chart tarball

## References

- [Generic Plugins Spec (003)](https://github.com/openeverest/specs/blob/main/specs/003-generic-plugins.md)
- [Plugin SDK (`@openeverest/plugin-sdk`)](https://www.npmjs.com/package/@openeverest/plugin-sdk)
- [Example: MongoDB Explorer Plugin](https://github.com/openeverest/plugin-mongodb-explorer)

## License

Apache-2.0
