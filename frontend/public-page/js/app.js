/**
 * Yumi Public Page — Real-time System Status
 * 3 layouts: cards (glassmorphism), list (table), globe (world map)
 * With server-side site settings customization.
 */
(function () {
  'use strict';

  var cfg = window.YUMI_CONFIG || {};
  var serverUrl = cfg.serverUrl || 'ws://localhost:8080/ws/public';
  var apiUrl = cfg.apiUrl || 'http://localhost:8080/api/public/status';
  var token = cfg.token || '';
  var fallbackInterval = cfg.fallbackInterval || 10000;

  // Server info (set by init)
  var apiBase = apiUrl.replace(/\/api\/public\/status$/, '');

  // DOM elements
  var contentArea = document.getElementById('contentArea');
  var emptyState = document.getElementById('emptyState');
  var errorState = document.getElementById('errorState');
  var errorMessage = document.getElementById('errorMessage');
  var lastUpdate = document.getElementById('lastUpdate');
  var statusDot = document.getElementById('statusDot');
  var statusLabel = document.getElementById('statusLabel');
  var statsBar = document.getElementById('statsBar');
  var filterBar = document.getElementById('filterBar');
  var filterInput = document.getElementById('filterInput');
  var statTotal = document.getElementById('statTotal');
  var statOnline = document.getElementById('statOnline');
  var statOffline = document.getElementById('statOffline');
  var brandEl = document.querySelector('.brand');
  var subtitleEl = document.querySelector('.subtitle');

  var ws = null;
  var fallbackTimer = null;
  var connected = false;
  var currentAgents = [];
  var currentFilter = 'all';
  var currentLayout = 'cards';
  var siteSettings = {}; // Loaded from server API

  // --- Layout persistence ---
  try {
    var saved = localStorage.getItem('yumi_layout');
    if (saved && /^(cards|list|globe)$/.test(saved)) currentLayout = saved;
  } catch (e) {}

  // --- Country to flag emoji ---
  var countryCodes = {
    'china': 'CN', 'cn': 'CN', 'taiwan': 'CN', 'tw': 'CN',
    'united states': 'US', 'us': 'US', 'usa': 'US',
    'japan': 'JP', 'jp': 'JP', 'south korea': 'KR', 'kr': 'KR', 'korea': 'KR',
    'germany': 'DE', 'de': 'DE', 'united kingdom': 'GB', 'uk': 'GB', 'gb': 'GB',
    'france': 'FR', 'fr': 'FR', 'canada': 'CA', 'ca': 'CA',
    'australia': 'AU', 'au': 'AU', 'india': 'IN', 'in': 'IN',
    'brazil': 'BR', 'br': 'BR', 'singapore': 'SG', 'sg': 'SG',
    'netherlands': 'NL', 'nl': 'NL', 'hong kong': 'HK', 'hk': 'HK',
    'italy': 'IT', 'it': 'IT', 'spain': 'ES', 'es': 'ES',
    'russia': 'RU', 'ru': 'RU', 'thailand': 'TH', 'th': 'TH',
    'vietnam': 'VN', 'vn': 'VN', 'indonesia': 'ID', 'id': 'ID',
    'philippines': 'PH', 'ph': 'PH', 'malaysia': 'MY', 'my': 'MY',
    'new zealand': 'NZ', 'nz': 'NZ', 'argentina': 'AR', 'ar': 'AR',
    'mexico': 'MX', 'mx': 'MX', 'south africa': 'ZA', 'za': 'ZA',
    'egypt': 'EG', 'eg': 'EG', 'nigeria': 'NG', 'ng': 'NG', 'kenya': 'KE', 'ke': 'KE',
  };

  function flagEmoji(country) {
    if (!country) return '';
    var code = countryCodes[country.trim().toLowerCase()] || '';
    if (!code) return '';
    return String.fromCodePoint(code.charCodeAt(0) + 127397, code.charCodeAt(1) + 127397);
  }

  // --- WebSocket ---
  function connect() {
    if (!token) {
      showError('No token configured.');
      return;
    }
    var url = serverUrl + '?token=' + encodeURIComponent(token);
    try { ws = new WebSocket(url); }
    catch (e) { showError('Cannot connect to ' + serverUrl); startFallback(); return; }

    ws.onopen = function () {
      connected = true;
      updateConnection('live', 'Live');
      hideError();
      stopFallback();
    };

    ws.onmessage = function (event) {
      try {
        var msg = JSON.parse(event.data);
        if (msg.type === 'status_update' && msg.payload) {
          renderStatus(msg.payload);
          updateTime();
        }
      } catch (e) {}
    };

    ws.onclose = function () {
      connected = false;
      updateConnection('error', 'Disconnected');
      startFallback();
      setTimeout(function () { if (!connected) connect(); }, 5000);
    };

    ws.onerror = function () {};
  }

  // --- HTTP Fallback ---
  function startFallback() {
    if (fallbackTimer) return;
    updateConnection('error', 'Polling...');
    fetchData();
    fallbackTimer = setInterval(fetchData, fallbackInterval);
  }

  function stopFallback() {
    if (fallbackTimer) { clearInterval(fallbackTimer); fallbackTimer = null; }
  }

  function fetchData() {
    if (!apiUrl) return;
    var headers = {};
    if (token) headers['X-API-Token'] = token;
    fetch(apiUrl, { headers: headers })
      .then(function (res) {
        if (!res.ok) throw new Error('HTTP ' + res.status);
        return res.json();
      })
      .then(function (data) {
        if (data.status) { renderStatus(data.status); updateTime(); hideError(); }
      })
      .catch(function () {});
  }

  // --- Site Settings ---
  function loadSiteSettings(cb) {
    var settingsUrl = apiBase + '/api/public/site-settings';
    var headers = {};
    if (token) headers['X-API-Token'] = token;

    fetch(settingsUrl, { headers: headers })
      .then(function (res) {
        if (!res.ok) throw new Error('Failed');
        return res.json();
      })
      .then(function (data) {
        siteSettings = data.settings || {};
      })
      .catch(function () {
        siteSettings = {};
      })
      .finally(function () {
        applySiteSettings();
        if (cb) cb();
      });
  }

  function applySiteSettings() {
    var s = siteSettings;

    // Page title
    if (s.page_title) {
      document.title = s.page_title;
      if (subtitleEl) subtitleEl.textContent = s.page_title;
    }

    // Brand name
    if (s.brand_name && brandEl) {
      brandEl.textContent = s.brand_name;
    }

    // Favicon
    if (s.favicon_url) {
      var link = document.querySelector('link[rel="icon"]') || document.createElement('link');
      link.rel = 'icon';
      link.href = s.favicon_url;
      if (!document.querySelector('link[rel="icon"]')) {
        document.head.appendChild(link);
      }
    }

    // Custom CSS
    if (s.custom_css) {
      var styleEl = document.getElementById('yumi-custom-css') || document.createElement('style');
      styleEl.id = 'yumi-custom-css';
      styleEl.textContent = s.custom_css;
      if (!document.getElementById('yumi-custom-css')) {
        document.head.appendChild(styleEl);
      }
    }

    // Custom HTML head
    if (s.custom_html_head) {
      var div = document.createElement('div');
      div.innerHTML = s.custom_html_head;
      Array.from(div.children).forEach(function (el) {
        document.head.appendChild(el);
      });
    }

    // Custom HTML footer
    if (s.custom_html_footer) {
      var footerDiv = document.createElement('div');
      footerDiv.className = 'custom-footer-content';
      footerDiv.innerHTML = s.custom_html_footer;
      var footer = document.querySelector('.footer');
      if (footer) {
        footer.parentNode.insertBefore(footerDiv, footer);
      }
    }

    // Footer text
    if (s.footer_text) {
      var footerEl = document.querySelector('.footer strong');
      if (footerEl) footerEl.textContent = s.footer_text;
    }

    // Announcement
    if (s.announcement_enabled === 'true' && s.announcement_text) {
      var banner = document.createElement('div');
      banner.className = 'announcement-banner';
      banner.innerHTML = '<div class="announcement-content">' +
        '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>' +
        '<span>' + esc(s.announcement_text) + '</span>' +
        '<button class="announcement-close" onclick="this.parentElement.parentElement.remove()">&times;</button>' +
        '</div>';
      var container = document.querySelector('.container');
      if (container) container.insertBefore(banner, container.firstChild);
    }

    // Visibility toggles (only if explicitly set to false)
    if (s.show_stats_bar === 'false') { var el = document.getElementById('statsBar'); if (el) el.dataset.forceHide = 'true'; }
    if (s.show_filter_bar === 'false') { var el = document.getElementById('filterBar'); if (el) el.dataset.forceHide = 'true'; }
    if (s.show_footer === 'false') { var el = document.querySelector('.footer'); if (el) el.dataset.forceHide = 'true'; }
    if (s.show_groups === 'false') { document.body.dataset.hideGroups = 'true'; }
  }

  // --- Layout switching ---
  function setLayout(layout) {
    if (layout === currentLayout) return;
    var area = contentArea;
    if (area) area.classList.add('layout-switching');
    currentLayout = layout;
    try { localStorage.setItem('yumi_layout', layout); } catch (e) {}

    document.body.className = (document.body.className || '').replace(/\blayout-\S+/g, '');
    document.body.classList.add('layout-' + layout);
    if (document.body.dataset.hideGroups === 'true') document.body.dataset.hideGroups = '';

    var btns = document.querySelectorAll('.layout-btn');
    btns.forEach(function (b) {
      b.classList.toggle('active', b.getAttribute('data-layout') === layout);
    });

    setTimeout(function () {
      if (area) area.classList.remove('layout-switching');
      if (currentAgents.length > 0) renderStatus({ agents: currentAgents });
    }, 200);

    window.scrollTo({ top: 0, behavior: 'smooth' });
  }

  // --- Skeleton ---
  function renderSkeletons() {
    var html = '<div class="grid">';
    for (var i = 0; i < 4; i++) {
      html += '<div class="skeleton-card">';
      html += '<span class="corner-tl"></span><span class="corner-tr"></span><span class="corner-bl"></span><span class="corner-br"></span>';
      html += '<div class="skeleton-pulse" style="width:45%"></div>';
      html += '<div class="skeleton-pulse short"></div>';
      html += '<div class="skeleton-pulse medium"></div>';
      html += '<div class="skeleton-pulse long"></div>';
      html += '<div class="skeleton-pulse short"></div>';
      html += '</div>';
    }
    html += '</div>';
    contentArea.innerHTML = html;
  }

  // --- Rendering ---
  function renderStatus(status) {
    var agents = status.agents || [];
    currentAgents = agents;

    if (agents.length === 0) {
      if (contentArea) contentArea.innerHTML = '';
      if (emptyState) emptyState.style.display = '';
      if (statsBar) statsBar.style.display = 'none';
      if (filterBar) filterBar.style.display = 'none';
      return;
    }

    if (emptyState) emptyState.style.display = 'none';

    // Visibility from settings
    if (statsBar) {
      statsBar.style.display = statsBar.dataset.forceHide === 'true' ? 'none' : '';
    }
    if (filterBar) {
      filterBar.style.display = filterBar.dataset.forceHide === 'true' ? 'none' : '';
    }

    // Stats
    var online = agents.filter(function (a) { return a.status === 'online'; }).length;
    if (statTotal) statTotal.textContent = agents.length;
    if (statOnline) statOnline.textContent = online;
    if (statOffline) statOffline.textContent = agents.length - online;

    // Filter
    var filtered = agents;
    var searchTerm = (filterInput && filterInput.value || '').toLowerCase();
    if (searchTerm) {
      filtered = filtered.filter(function (a) {
        return (a.name || '').toLowerCase().indexOf(searchTerm) > -1 ||
               (a.hostname || '').toLowerCase().indexOf(searchTerm) > -1 ||
               (a.tags || '').toLowerCase().indexOf(searchTerm) > -1 ||
               (a.country || '').toLowerCase().indexOf(searchTerm) > -1 ||
               (a.region || '').toLowerCase().indexOf(searchTerm) > -1;
      });
    }
    if (currentFilter !== 'all') {
      filtered = filtered.filter(function (a) { return a.status === currentFilter; });
    }

    // Globe layout: render map
    if (currentLayout === 'globe') {
      if (window.YumiMap && window.YumiMap.renderMap) {
        window.YumiMap.renderMap(contentArea, filtered);
      }
      return;
    }

    // Group agents (for cards & list)
    var showGroups = document.body.dataset.hideGroups !== 'true';
    var groups = {};
    var ungrouped = [];
    if (showGroups) {
      filtered.forEach(function (a) {
        var g = a.group_name || '';
        if (g) {
          if (!groups[g]) groups[g] = [];
          groups[g].push(a);
        } else {
          ungrouped.push(a);
        }
      });
    } else {
      ungrouped = filtered;
    }

    var html = '';
    var groupKeys = Object.keys(groups).sort();

    if (currentLayout === 'list') {
      // List header row
      var headerHtml = '<div class="list-header"><span></span><span>Name</span><span>Status</span><span>Resources</span><span>Network</span><span>Uptime</span><span>Last Seen</span></div>';

      groupKeys.forEach(function (g) {
        html += '<div class="group-section">';
        html += '<div class="group-header"><span class="group-name">' + esc(g) + '</span><span class="group-count">' + groups[g].length + ' nodes</span></div>';
        html += '<div class="grid">' + headerHtml;
        groups[g].forEach(function (a) { html += renderCardList(a); });
        html += '</div></div>';
      });

      if (ungrouped.length > 0) {
        html += '<div class="grid">' + headerHtml;
        ungrouped.forEach(function (a) { html += renderCardList(a); });
        html += '</div>';
      }
    } else {
      // Cards layout
      groupKeys.forEach(function (g) {
        html += '<div class="group-section">';
        html += '<div class="group-header"><span class="group-name">' + esc(g) + '</span><span class="group-count">' + groups[g].length + ' nodes</span></div>';
        html += '<div class="grid">';
        groups[g].forEach(function (a) { html += renderCard(a); });
        html += '</div></div>';
      });

      if (ungrouped.length > 0) {
        html += '<div class="grid">';
        ungrouped.forEach(function (a) { html += renderCard(a); });
        html += '</div>';
      }
    }

    if (contentArea) contentArea.innerHTML = html;

    // Staggered entrance
    var cards = contentArea.querySelectorAll('.agent-card');
    cards.forEach(function (card, i) {
      card.style.animationDelay = (i < 10 ? i * 0.04 : 0.4) + 's';
    });

    if (currentLayout === 'cards') bindCardClicks();
  }

  // --- Card (Layout 1: Cards) ---
  function renderCard(agent) {
    var statusClass = agent.status || 'offline';
    var cpu = agent.cpu_percent || 0;
    var mem = agent.memory_percent || 0;
    var disk = agent.disk_percent || 0;
    var rx = formatBytes(agent.network_rx || 0);
    var tx = formatBytes(agent.network_tx || 0);
    var uptime = formatUptime(agent.uptime || 0);
    var lastSeen = agent.last_seen ? timeAgo(agent.last_seen) : 'Never';
    var os = agent.os || 'Unknown';
    var arch = agent.arch || '';
    var hostname = agent.hostname || agent.name || 'Unknown';
    var tags = (agent.tags || '').split(',').filter(Boolean);
    var group = agent.group_name || '';
    var country = agent.country || '';
    var region = agent.region || '';

    var tagHTML = '';
    if (country) tagHTML += '<span class="tag tag-country">' + flagEmoji(country) + ' ' + esc(country) + '</span>';
    if (region) tagHTML += '<span class="tag tag-region">' + esc(region) + '</span>';
    if (group) tagHTML += '<span class="tag tag-group">' + esc(group) + '</span>';
    tags.forEach(function (t) {
      tagHTML += '<span class="tag">' + esc(t.trim()) + '</span>';
    });

    return (
      '<div class="agent-card status-' + statusClass + '">' +
        '<span class="corner-tl"></span>' +
        '<span class="corner-tr"></span>' +
        '<span class="corner-bl"></span>' +
        '<span class="corner-br"></span>' +
        '<div class="card-accent-bar"></div>' +
        '<div class="scanner-effect"></div>' +
        '<div class="card-header">' +
          '<div>' +
            '<div class="agent-name">' + esc(agent.name) + '</div>' +
            '<div class="agent-host">' + esc(hostname) + '</div>' +
          '</div>' +
          '<span class="status-pill ' + statusClass + '">' + esc(statusClass) + '</span>' +
        '</div>' +
        (tagHTML ? '<div class="tag-row">' + tagHTML + '</div>' : '') +
        '<div class="metrics">' +
          metricBar('CPU', cpu, 'cpu', '%') +
          metricBar('MEM', mem, 'mem', '%') +
          metricBar('DSK', disk, 'disk', '%') +
        '</div>' +
        '<div class="data-grid">' +
          dataCell('Load', cpu.toFixed(1) + '%', 'data-load ' + (cpu >= 90 ? 'text-red' : cpu >= 75 ? 'text-amber' : 'text-cyan')) +
          dataCell('Net &darr;', rx + '/s', 'data-rx text-primary') +
          dataCell('Net &uarr;', tx + '/s', 'data-tx text-green') +
          dataCell('Uptime', uptime, 'data-uptime') +
        '</div>' +
        '<div class="card-footer">' +
          '<span>' + lastSeen + '</span>' +
          '<span>' + esc(hostname) + '</span>' +
        '</div>' +
        '<div class="card-expand-hint">Click for details</div>' +
        '<div class="agent-detail" style="display:none">' +
          '<div class="detail-grid">' +
            detailItem('Hostname', esc(hostname)) +
            (country ? detailItem('Country', flagEmoji(country) + ' ' + esc(country)) : '') +
            (region ? detailItem('Region', esc(region)) : '') +
            detailItem('OS', esc(os) + ' ' + esc(arch)) +
            detailItem('CPU', cpu.toFixed(1) + '%') +
            detailItem('Memory', mem.toFixed(1) + '%') +
            detailItem('Disk', disk.toFixed(1) + '%') +
            detailItem('Network RX', rx + '/s') +
            detailItem('Network TX', tx + '/s') +
            detailItem('Uptime', uptime) +
            detailItem('Last Seen', lastSeen) +
            detailItem('Status', '<span class="detail-value text-' + (statusClass === 'online' ? 'green' : statusClass === 'error' ? 'red' : 'muted') + '">' + esc(statusClass) + '</span>') +
          '</div>' +
        '</div>' +
      '</div>'
    );
  }

  // --- Row (Layout 2: List) ---
  function renderCardList(agent) {
    var statusClass = agent.status || 'offline';
    var cpu = agent.cpu_percent || 0;
    var mem = agent.memory_percent || 0;
    var disk = agent.disk_percent || 0;
    var rx = formatBytes(agent.network_rx || 0);
    var tx = formatBytes(agent.network_tx || 0);
    var uptime = formatUptime(agent.uptime || 0);
    var lastSeen = agent.last_seen ? timeAgo(agent.last_seen) : 'Never';
    var hostname = agent.hostname || agent.name || 'Unknown';

    return (
      '<div class="agent-card status-' + statusClass + '">' +
        '<span class="corner-tl" style="display:none"></span>' +
        '<span class="corner-tr" style="display:none"></span>' +
        '<span class="corner-bl"></span>' +
        '<span class="corner-br"></span>' +
        '<div class="card-accent-bar" style="display:none"></div>' +
        '<div class="scanner-effect"></div>' +
        '<div class="card-header">' +
          '<div class="agent-name">' + esc(agent.name) + '</div>' +
          '<div class="agent-host">' + esc(hostname) + '</div>' +
        '</div>' +
        '<span class="status-pill ' + statusClass + '">' + esc(statusClass) + '</span>' +
        '<div class="metrics">' +
          metricBar('CPU', cpu, 'cpu', '%') +
          metricBar('MEM', mem, 'mem', '%') +
          metricBar('DSK', disk, 'disk', '%') +
        '</div>' +
        '<div class="card-footer">' +
          '<span>Net &darr;' + rx + '/s &uarr;' + tx + '/s</span>' +
          '<span>Up ' + uptime + '</span>' +
          '<span>' + lastSeen + '</span>' +
        '</div>' +
        '<div class="card-expand-hint" style="display:none"></div>' +
        '<div class="agent-detail" style="display:none"></div>' +
      '</div>'
    );
  }

  function metricBar(label, value, cssClass, unit) {
    var pct = Math.min(100, Math.max(0, value));
    var valueClass = '';
    if (pct >= 90) valueClass = ' critical';
    else if (pct >= 75) valueClass = ' warning';
    return (
      '<div class="metric-row">' +
        '<span class="metric-label">' + label + '</span>' +
        '<div class="metric-bar-wrap">' +
          '<div class="metric-ticks">' +
            '<span style="left:25%"></span>' +
            '<span style="left:50%"></span>' +
            '<span style="left:75%"></span>' +
          '</div>' +
          '<div class="metric-bar-track">' +
            '<div class="metric-bar ' + cssClass + '" style="width:' + pct + '%"></div>' +
          '</div>' +
        '</div>' +
        '<span class="metric-value' + valueClass + '">' + value.toFixed(1) + unit + '</span>' +
      '</div>'
    );
  }

  function dataCell(label, value, extraClass) {
    extraClass = extraClass || '';
    // First token is the cell modifier class, rest are value classes
    var parts = extraClass.split(' ');
    var cellClass = parts[0] ? 'data-cell ' + parts[0] : 'data-cell';
    var valueClass = parts.slice(1).join(' ');
    return '<div class="' + cellClass + '"><span class="data-cell-label">' + label + '</span><span class="data-cell-value ' + valueClass + '">' + value + '</span></div>';
  }

  function detailItem(label, value) {
    return '<div class="detail-item"><span class="detail-label">' + label + '</span>' + value + '</div>';
  }

  function bindCardClicks() {
    var cards = document.querySelectorAll('.agent-card');
    cards.forEach(function (card) {
      card.addEventListener('click', function () {
        var detail = card.querySelector('.agent-detail');
        if (!detail) return;
        var isOpen = detail.style.display === 'block';
        document.querySelectorAll('.agent-detail').forEach(function (d) { d.style.display = 'none'; });
        if (!isOpen) detail.style.display = 'block';
      });
    });
  }

  // --- Helpers ---
  function updateConnection(cls, text) {
    if (statusDot) statusDot.className = 'pulse-dot ' + cls;
    if (statusLabel) statusLabel.textContent = text;
  }

  function updateTime() {
    if (lastUpdate) lastUpdate.textContent = 'Updated ' + new Date().toLocaleTimeString();
  }

  function showError(msg) {
    if (errorState) { errorState.style.display = ''; if (errorMessage) errorMessage.textContent = msg; }
    if (contentArea) contentArea.innerHTML = '';
    if (statsBar) statsBar.style.display = 'none';
    if (filterBar) filterBar.style.display = 'none';
  }

  function hideError() {
    if (errorState) errorState.style.display = 'none';
  }

  function esc(str) {
    var div = document.createElement('div');
    div.appendChild(document.createTextNode(str == null ? '' : String(str)));
    return div.innerHTML;
  }

  function formatBytes(bytes) {
    if (!bytes || bytes <= 0) return '0 B';
    var k = 1024;
    var sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    var i = Math.floor(Math.log(Math.abs(bytes)) / Math.log(k));
    if (i < 0) i = 0;
    if (i >= sizes.length) i = sizes.length - 1;
    return parseFloat((Math.abs(bytes) / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
  }

  function formatUptime(seconds) {
    if (!seconds || seconds < 0) return '0s';
    if (seconds < 60) return seconds + 's';
    if (seconds < 3600) return Math.floor(seconds / 60) + 'm';
    if (seconds < 86400) return Math.floor(seconds / 3600) + 'h ' + Math.floor((seconds % 3600) / 60) + 'm';
    return Math.floor(seconds / 86400) + 'd ' + Math.floor((seconds % 86400) / 3600) + 'h';
  }

  function timeAgo(dateStr) {
    var then = new Date(dateStr).getTime();
    if (isNaN(then)) return 'Unknown';
    var now = Date.now();
    var diff = Math.floor((now - then) / 1000);
    if (diff < 10) return 'just now';
    if (diff < 60) return diff + 's ago';
    if (diff < 3600) return Math.floor(diff / 60) + 'm ago';
    if (diff < 86400) return Math.floor(diff / 3600) + 'h ago';
    return Math.floor(diff / 86400) + 'd ago';
  }

  // --- UTC Clock ---
  var clockEl = document.getElementById('utcClock');

  function updateClock() {
    if (!clockEl) return;
    var now = new Date();
    var h = String(now.getUTCHours()).padStart(2, '0');
    var m = String(now.getUTCMinutes()).padStart(2, '0');
    var s = String(now.getUTCSeconds()).padStart(2, '0');
    clockEl.textContent = h + ':' + m + ':' + s;
  }

  // Update clock every second
  updateClock();
  setInterval(updateClock, 1000);

  // --- Filter Events ---
  if (filterInput) {
    filterInput.addEventListener('input', function () {
      renderStatus({ agents: currentAgents });
    });
  }

  var filterBtns = document.querySelectorAll('.filter-btn');
  filterBtns.forEach(function (btn) {
    btn.addEventListener('click', function () {
      filterBtns.forEach(function (b) { b.classList.remove('active'); });
      btn.classList.add('active');
      currentFilter = btn.getAttribute('data-status');
      renderStatus({ agents: currentAgents });
    });
  });

  // --- Layout Events ---
  var layoutBtns = document.querySelectorAll('.layout-btn');
  layoutBtns.forEach(function (btn) {
    btn.addEventListener('click', function () {
      var layout = btn.getAttribute('data-layout');
      if (layout) setLayout(layout);
    });
  });

  // --- Init ---
  if (cfg.showFooter === false) {
    var footer = document.querySelector('.footer');
    if (footer) footer.style.display = 'none';
  }

  // Apply saved layout
  setLayout(currentLayout);
  renderSkeletons();

  // Load site settings first, then connect
  loadSiteSettings(function () {
    connect();
  });
})();
