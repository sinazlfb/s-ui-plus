# S-UI Plus Frontend

**The compact Tailwind UI frontend for S-UI Plus, a fork of [S-UI](https://github.com/alireza0/s-ui).**

[![License](https://img.shields.io/badge/license-GPL%20V3-blue.svg?longCache=true)](https://www.gnu.org/licenses/gpl-3.0.en.html)

This frontend is maintained directly inside the [S-UI Plus](https://github.com/sinazlfb/s-ui-plus) repository (in `frontend/`) and is no longer a git submodule. It is based on the upstream [s-ui-frontend](https://github.com/alireza0/s-ui-frontend) and includes the custom S-UI Plus pages and components:

- **Nodes page** and node modal: manage remote S-UI nodes, TLS verification, status and sync.
- **Node backup / restore UI** in the Backup modal.
- **Compact Tailwind redesign** of pages and modals (the sidebar, cards, toggles, chips and form sections).
- **Subscription page support** (language/theme preferences, QR codes).
- Rule enable/disable controls and updated rule/DNS/protocol forms (TLS options, DNS optimistic cache, Hysteria2 BBR/hop interval, Tailscale options, JSON editor).
- Persian digits and Persian date picker integration.

The production build is copied into `web/html/` by the root `build.sh` script and embedded in the Go binary.

## Project setup

```bash
npm ci
```

### Development with hot reload

```bash
npm run dev
```

### Tests and type checks

```bash
npm run test       # vitest
npm run lint       # eslint
npx vue-tsc --noEmit
```

### Production build

```bash
npm run build      # vue-tsc --noEmit && vite build -> dist/
```

From the repository root, `./build.sh` runs the frontend build, copies `dist/` to `web/html/`, and builds the Go backend.

### Customize configuration

See the [Vite configuration reference](https://vitejs.dev/config/).

## License

GPLv3. Based on S-UI and s-ui-frontend by alireza0; S-UI Plus modifications are part of the same fork.
