/**
 * Yumi Public Page — SVG World Map Visualization
 * Simplified continent outlines with agent location dots.
 */
window.YumiMap = (function () {
  'use strict';

  // Simplified SVG path data for continent outlines (1000x500 viewBox)
  var continentPaths = {
    NA: 'M110,60 L240,55 L280,30 L340,35 L360,50 L370,80 L350,110 L330,130 L310,150 L280,160 L250,170 L220,165 L180,170 L150,175 L120,180 L90,170 L70,155 L50,130 L60,100 L80,75 Z',
    SA: 'M200,280 L240,270 L270,280 L290,300 L300,320 L290,350 L270,370 L250,385 L230,390 L210,385 L190,370 L180,350 L170,330 L175,305 L185,290 Z',
    EU: 'M380,70 L420,60 L460,55 L490,60 L510,70 L530,65 L540,80 L550,95 L540,110 L520,115 L510,130 L490,135 L470,140 L450,145 L430,150 L410,145 L390,135 L380,120 L375,100 L365,80 Z',
    AF: 'M390,170 L430,160 L460,165 L490,170 L510,180 L520,200 L525,220 L520,250 L510,270 L490,290 L470,300 L450,310 L430,315 L410,305 L395,285 L385,265 L380,240 L378,215 L382,190 Z',
    AS: 'M550,45 L650,30 L720,25 L780,30 L830,40 L870,35 L900,50 L910,70 L920,90 L910,110 L890,130 L900,150 L880,170 L860,185 L830,200 L840,220 L820,240 L800,260 L780,275 L750,285 L740,270 L720,280 L690,290 L660,300 L640,310 L620,320 L600,310 L580,290 L560,270 L540,250 L530,220 L540,200 L550,170 L535,150 L530,130 L535,100 L530,70 Z',
    OC: 'M700,360 L730,350 L760,355 L790,360 L810,370 L820,390 L800,405 L770,415 L740,420 L710,415 L690,400 L685,380 Z',
  };

  // Country → approximate x,y coordinates (on 1000x500 viewBox)
  var countryPositions = {
    CN: { x: 760, y: 240 },
    US: { x: 220, y: 165 },
    JP: { x: 835, y: 210 },
    KR: { x: 810, y: 215 },
    DE: { x: 480, y: 135 },
    GB: { x: 445, y: 120 },
    FR: { x: 465, y: 155 },
    CA: { x: 200, y: 100 },
    AU: { x: 765, y: 385 },
    IN: { x: 695, y: 270 },
    BR: { x: 290, y: 350 },
    SG: { x: 760, y: 305 },
    NL: { x: 470, y: 130 },
    HK: { x: 785, y: 255 },
    IT: { x: 490, y: 160 },
    ES: { x: 450, y: 170 },
    RU: { x: 650, y: 100 },
    KR2: { x: 808, y: 218 },
    TH: { x: 755, y: 290 },
    VN: { x: 770, y: 280 },
    ID: { x: 780, y: 320 },
    PH: { x: 810, y: 280 },
    MY: { x: 755, y: 315 },
    NZ: { x: 850, y: 430 },
    AR: { x: 275, y: 400 },
    MX: { x: 180, y: 200 },
    ZA: { x: 430, y: 390 },
    EG: { x: 480, y: 240 },
    NG: { x: 440, y: 280 },
    KE: { x: 490, y: 310 },
  };

  // Continent→country mapping to highlight landmasses with agents
  var continentCountryMap = {
    NA: ['US', 'CA', 'MX'],
    SA: ['BR', 'AR'],
    EU: ['DE', 'GB', 'FR', 'NL', 'IT', 'ES', 'RU'],
    AF: ['ZA', 'EG', 'NG', 'KE'],
    AS: ['CN', 'JP', 'KR', 'IN', 'SG', 'HK', 'TH', 'VN', 'ID', 'PH', 'MY', 'KR2'],
    OC: ['AU', 'NZ'],
  };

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
    'russia': 'RU', 'ru': 'RU',
    'thailand': 'TH', 'th': 'TH',
    'vietnam': 'VN', 'vn': 'VN',
    'indonesia': 'ID', 'id': 'ID',
    'philippines': 'PH', 'ph': 'PH',
    'malaysia': 'MY', 'my': 'MY',
    'new zealand': 'NZ', 'nz': 'NZ',
    'argentina': 'AR', 'ar': 'AR',
    'mexico': 'MX', 'mx': 'MX',
    'south africa': 'ZA', 'za': 'ZA',
    'egypt': 'EG', 'eg': 'EG',
    'nigeria': 'NG', 'ng': 'NG',
    'kenya': 'KE', 'ke': 'KE',
  };

  function getCountryCode(countryName) {
    if (!countryName) return '';
    return countryCodes[countryName.trim().toLowerCase()] || '';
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

  function esc(str) {
    var div = document.createElement('div');
    div.appendChild(document.createTextNode(String(str || '')));
    return div.innerHTML;
  }

  /**
   * Render the world map with agent dots.
   * @param {HTMLElement} container - Content area element
   * @param {Array} agents - Array of agent objects
   */
  function renderMap(container, agents) {
    // Group agents by country code
    var agentsByCountry = {};
    var countriesWithAgents = {};
    agents.forEach(function (a) {
      var code = getCountryCode(a.country);
      if (!code) code = '__unknown__';
      if (!agentsByCountry[code]) agentsByCountry[code] = [];
      agentsByCountry[code].push(a);
      if (code !== '__unknown__') countriesWithAgents[code] = true;
    });

    // Build highlighted continents
    var highlightedContinents = {};
    Object.keys(continentCountryMap).forEach(function (cont) {
      var hasAny = continentCountryMap[cont].some(function (cc) {
        return countriesWithAgents[cc];
      });
      if (hasAny) highlightedContinents[cont] = true;
    });

    // Build SVG
    var svg = '<div class="map-container">';
    svg += '<svg viewBox="0 0 1000 500" xmlns="http://www.w3.org/2000/svg">';

    // Defs for glow filter
    svg += '<defs>';
    svg += '<filter id="glow-green"><feGaussianBlur stdDeviation="3" result="blur"/><feMerge><feMergeNode in="blur"/><feMergeNode in="SourceGraphic"/></feMerge></filter>';
    svg += '<filter id="glow-red"><feGaussianBlur stdDeviation="3" result="blur"/><feMerge><feMergeNode in="blur"/><feMergeNode in="SourceGraphic"/></feMerge></filter>';
    svg += '<filter id="glow-amber"><feGaussianBlur stdDeviation="3" result="blur"/><feMerge><feMergeNode in="blur"/><feMergeNode in="SourceGraphic"/></feMerge></filter>';
    svg += '</defs>';

    // Continent paths
    var continentNames = { NA: 'North America', SA: 'South America', EU: 'Europe', AF: 'Africa', AS: 'Asia', OC: 'Oceania' };
    Object.keys(continentPaths).forEach(function (key) {
      var extraClass = highlightedContinents[key] ? ' has-agent' : '';
      svg += '<path class="land' + extraClass + '" d="' + continentPaths[key] + '"><title>' + continentNames[key] + '</title></path>';
    });

    // Grid lines (subtle)
    var gridHtml = '';
    for (var i = 0; i < 10; i++) {
      gridHtml += '<line x1="' + (i * 100) + '" y1="0" x2="' + (i * 100) + '" y2="500" stroke="rgba(255,255,255,0.02)" stroke-width="0.5"/>';
      gridHtml += '<line x1="0" y1="' + (i * 50) + '" x2="1000" y2="' + (i * 50) + '" stroke="rgba(255,255,255,0.02)" stroke-width="0.5"/>';
    }
    svg += gridHtml;

    // Agent dots
    Object.keys(agentsByCountry).forEach(function (code) {
      if (!countryPositions[code]) return;
      var pos = countryPositions[code];
      var countryAgents = agentsByCountry[code];
      var onlineCount = countryAgents.filter(function (a) { return a.status === 'online'; }).length;
      var dotClass = onlineCount > 0 ? 'online' : 'offline';
      var dotFilter = onlineCount > 0 ? 'url(#glow-green)' : 'none';

      // Offset multiple dots slightly
      var offsets = [
        { dx: 0, dy: 0 },
        { dx: 8, dy: -6 },
        { dx: -7, dy: 5 },
        { dx: 6, dy: 8 },
        { dx: -5, dy: -7 },
      ];

      countryAgents.forEach(function (agent, idx) {
        var off = offsets[idx % offsets.length];
        var x = pos.x + off.dx;
        var y = pos.y + off.dy;
        var agentClass = agent.status === 'online' ? 'online' : agent.status === 'error' ? 'error' : 'offline';
        var f = agentClass === 'online' ? 'url(#glow-green)' : agentClass === 'error' ? 'url(#glow-red)' : 'none';

        svg += '<circle class="map-dot ' + agentClass + '" cx="' + x + '" cy="' + y + '" r="5" filter="' + f + '" data-name="' + esc(agent.name) + '" data-status="' + agent.status + '" data-cpu="' + (agent.cpu_percent || 0).toFixed(1) + '" data-mem="' + (agent.memory_percent || 0).toFixed(1) + '" data-uptime="' + formatUptime(agent.uptime) + '" />';
      });
    });

    svg += '</svg>';

    // Tooltip
    svg += '<div class="map-tooltip" id="mapTooltip"><div class="tooltip-name"></div><div class="tooltip-metrics"></div></div>';

    // Legend
    svg += '<div class="map-legend">';
    svg += '<div class="map-legend-item"><div class="map-legend-dot live"></div>Online</div>';
    svg += '<div class="map-legend-item"><div class="map-legend-dot off"></div>Offline</div>';
    svg += '<div class="map-legend-item"><div class="map-legend-dot err"></div>Error</div>';
    svg += '</div>';

    svg += '</div>';

    // Below-map agent list
    svg += '<div class="agent-list-below-map">';
    agents.forEach(function (agent) {
      var statusClass = agent.status || 'offline';
      var cpu = agent.cpu_percent || 0;
      var mem = agent.memory_percent || 0;
      var disk = agent.disk_percent || 0;
      var uptime = formatUptime(agent.uptime || 0);

      svg += '<div class="agent-card status-' + statusClass + '">';
      svg += '<div class="card-header">';
      svg += '<span class="status-pill ' + statusClass + '">' + esc(statusClass) + '</span>';
      svg += '<div><div class="agent-name">' + esc(agent.name) + '</div></div>';
      svg += '</div>';
      svg += '<div class="metrics">';
      svg += '<div class="metric-row"><span class="metric-label">CPU</span><div class="metric-bar-wrap"><div class="metric-bar-track"><div class="metric-bar cpu" style="width:' + Math.min(100,Math.max(0,cpu)) + '%"></div></div></div><span class="metric-value">' + cpu.toFixed(1) + '%</span></div>';
      svg += '<div class="metric-row"><span class="metric-label">MEM</span><div class="metric-bar-wrap"><div class="metric-bar-track"><div class="metric-bar mem" style="width:' + Math.min(100,Math.max(0,mem)) + '%"></div></div></div><span class="metric-value">' + mem.toFixed(1) + '%</span></div>';
      svg += '<div class="metric-row"><span class="metric-label">DSK</span><div class="metric-bar-wrap"><div class="metric-bar-track"><div class="metric-bar disk" style="width:' + Math.min(100,Math.max(0,disk)) + '%"></div></div></div><span class="metric-value">' + disk.toFixed(1) + '%</span></div>';
      svg += '</div>';
      svg += '<div class="card-footer"><span>Up ' + uptime + '</span></div>';
      svg += '</div>';
    });
    svg += '</div>';

    container.innerHTML = svg;

    // Bind dot hover tooltips
    var tooltip = document.getElementById('mapTooltip');
    var dots = container.querySelectorAll('.map-dot');
    dots.forEach(function (dot) {
      dot.addEventListener('mouseenter', function (e) {
        if (!tooltip) return;
        var name = dot.getAttribute('data-name');
        var status = dot.getAttribute('data-status');
        var cpu = dot.getAttribute('data-cpu');
        var mem = dot.getAttribute('data-mem');
        var uptime = dot.getAttribute('data-uptime');
        tooltip.querySelector('.tooltip-name').textContent = name + ' (' + status + ')';
        tooltip.querySelector('.tooltip-metrics').textContent = 'CPU ' + cpu + '% | MEM ' + mem + '% | Up ' + uptime;
        tooltip.style.display = 'block';
        var rect = dot.getBoundingClientRect();
        var containerRect = dot.closest('.map-container').getBoundingClientRect();
        tooltip.style.left = (rect.left - containerRect.left + 14) + 'px';
        tooltip.style.top = (rect.top - containerRect.top - 30) + 'px';
      });
      dot.addEventListener('mouseleave', function () {
        if (tooltip) tooltip.style.display = 'none';
      });
    });
  }

  return {
    renderMap: renderMap,
    getCountryCode: getCountryCode,
    countryPositions: countryPositions,
  };
})();
