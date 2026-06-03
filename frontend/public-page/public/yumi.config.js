// Static deploy bootstrap config for the public page.
// All values here are public-safe; the API token must NOT be hard-coded.
//
// Token sources, in priority order (see src/lib/utils.ts: getConfig):
//   1. URL query: ?token=XXXX   (recommended for public links)
//   2. window.YUMI_CONFIG.token (set below if you build a private deploy)
//   3. VITE_YUMI_PUBLIC_TOKEN at build time
//
// backendUrl points the static frontend at the Yumi API host. Without it the
// page would call /api/public/* on the static origin, which has no backend.
window.YUMI_CONFIG = window.YUMI_CONFIG || {
  token: '',
  backendUrl: 'https://api.pawn.eu.org',
  apiBase: '',
  wsBase: '',
};
