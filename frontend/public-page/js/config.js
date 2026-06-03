/**
 * Yumi Public Page Configuration
 *
 * Edit these values before deployment.
 * For Cloudflare Pages / GitHub Pages / any static hosting.
 *
 * IMPORTANT: Always use a RESTRICTED token here, never a full token.
 * Restricted tokens can only read public status, preventing abuse.
 */

var yumiBackendUrl = '';

window.YUMI_CONFIG = {
  // Remote Yumi backend origin, for example: 'https://api.example.com'
  backendUrl: yumiBackendUrl,

  // Server WebSocket URL — defaults to current host or backendUrl
  serverUrl: yumiBackendUrl
    ? yumiBackendUrl.replace(/^http/i, 'ws').replace(/\/$/, '') + '/ws/public'
    : (window.location.protocol === 'https:' ? 'wss://' : 'ws://') + window.location.host + '/ws/public',

  // Restricted API token (REQUIRED)
  // Create this in Dashboard > Tokens with type "restricted"
  token: '',

  // Fallback HTTP API URL for initial data fetch
  apiUrl: yumiBackendUrl ? yumiBackendUrl.replace(/\/$/, '') + '/api/public/status' : '/api/public/status',

  // Refresh interval for HTTP fallback (ms) - used when WebSocket disconnects
  fallbackInterval: 10000,

  // Page title
  title: 'System Status',

  // Custom brand name
  brandName: 'Yumi',

  // Show footer
  showFooter: true,

  // Custom CSS variables override (optional)
  // theme: {
  //   bg: '#0a0a0f',
  //   surface: '#13131a',
  //   accent: '#6366f1',
  // }
};
