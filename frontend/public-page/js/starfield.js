/**
 * Yumi Public Page — 3D Starfield Canvas Background
 * Commander HUD starfield with depth rotation, glow, and twinkle.
 * Only enabled in dark mode.
 *
 * Uses Fibonacci sphere distribution + Y-axis rotation for a 3D
 * parallax effect, rendered via Canvas 2D with radial glow gradients.
 */
(function () {
  'use strict';

  var STAR_COUNT = 360;
  var TARGET_FPS = 12;
  var FRAME_INTERVAL = 1000 / TARGET_FPS;
  var ROTATION_SPEED = 0.0001;

  var STAR_COLORS = [
    { r: 255, g: 255, b: 255 },
    { r: 200, g: 220, b: 255 },
    { r: 180, g: 200, b: 255 },
    { r: 255, g: 240, b: 220 },
    { r: 180, g: 255, b: 255 },
    { r: 255, g: 210, b: 180 },
    { r: 230, g: 200, b: 255 },
  ];

  var canvas, ctx, stars;
  var rafId = 0;
  var lastTime = 0;
  var running = false;
  var rotation = 0;

  function fibonacciSphere(count, radius) {
    var pts = new Array(count);
    var phi = Math.PI * (3 - Math.sqrt(5));
    for (var i = 0; i < count; i++) {
      var y = 1 - (i / (count - 1)) * 2;
      var r = Math.sqrt(1 - y * y);
      var theta = phi * i;
      pts[i] = {
        x: Math.cos(theta) * r * radius,
        y: y * radius,
        z: Math.sin(theta) * r * radius,
      };
    }
    return pts;
  }

  function createStars(w, h) {
    var radius = Math.max(w, h) * 0.7;
    var positions = fibonacciSphere(STAR_COUNT, radius);
    var arr = new Array(STAR_COUNT);
    for (var i = 0; i < STAR_COUNT; i++) {
      arr[i] = {
        px: positions[i].x,
        py: positions[i].y,
        pz: positions[i].z,
        baseRadius: Math.random() * 1.0 + 0.2,
        baseAlpha: Math.random() * 0.6 + 0.15,
        twinkleSpeed: Math.random() * 0.6 + 0.15,
        twinkleOffset: Math.random() * Math.PI * 2,
        colorIndex: Math.floor(Math.random() * STAR_COLORS.length),
      };
    }
    return arr;
  }

  function isDarkMode() {
    return !document.body.classList.contains('light');
  }

  function renderFrame(time) {
    if (time - lastTime < FRAME_INTERVAL) return;
    lastTime = time;

    var w = window.innerWidth;
    var h = window.innerHeight;
    var cx = w / 2;
    var cy = h / 2;
    var focal = Math.max(w, h) * 0.6;

    ctx.clearRect(0, 0, w, h);

    var t = time * 0.001;
    rotation += ROTATION_SPEED * FRAME_INTERVAL;

    var cosR = Math.cos(rotation);
    var sinR = Math.sin(rotation);

    var projected = [];

    for (var i = 0; i < stars.length; i++) {
      var s = stars[i];

      // Rotate around Y axis
      var rx = s.px * cosR - s.pz * sinR;
      var rz = s.px * sinR + s.pz * cosR;
      var ry = s.py;

      // Perspective projection
      var scale = focal / (focal + rz);
      var sx = cx + rx * scale;
      var sy = cy + ry * scale;

      var twinkle = Math.sin(t * s.twinkleSpeed + s.twinkleOffset);
      var alpha = s.baseAlpha + twinkle * 0.2;
      if (alpha <= 0.02) continue;

      var depthFactor = (rz + focal) / (2 * focal);
      var starRadius = s.baseRadius * scale * (0.5 + depthFactor * 0.5);
      if (starRadius < 0.15) starRadius = 0.15;

      var brightness = 0.4 + depthFactor * 0.6;

      projected.push({
        x: sx,
        y: sy,
        radius: starRadius,
        alpha: alpha * brightness,
        ci: s.colorIndex,
        depth: rz,
      });
    }

    // Far to near
    projected.sort(function (a, b) { return b.depth - a.depth; });

    for (var j = 0; j < projected.length; j++) {
      var p = projected[j];
      var col = STAR_COLORS[p.ci];
      var a = Math.min(p.alpha, 1);
      if (a <= 0) continue;

      // Radial glow
      var glowR = p.radius * 2.5;
      ctx.beginPath();
      ctx.arc(p.x, p.y, glowR, 0, Math.PI * 2);
      var gradient = ctx.createRadialGradient(p.x, p.y, 0, p.x, p.y, glowR);
      gradient.addColorStop(0, 'rgba(' + col.r + ',' + col.g + ',' + col.b + ',' + a + ')');
      gradient.addColorStop(0.3, 'rgba(' + col.r + ',' + col.g + ',' + col.b + ',' + (a * 0.4) + ')');
      gradient.addColorStop(1, 'rgba(' + col.r + ',' + col.g + ',' + col.b + ',0)');
      ctx.fillStyle = gradient;
      ctx.fill();

      // Bright core
      if (p.radius > 0.5) {
        ctx.beginPath();
        ctx.arc(p.x, p.y, p.radius * 0.6, 0, Math.PI * 2);
        ctx.fillStyle = 'rgba(' + col.r + ',' + col.g + ',' + col.b + ',' + Math.min(a * 0.8, 0.9) + ')';
        ctx.fill();
      }
    }
  }

  function tick(time) {
    rafId = requestAnimationFrame(tick);
    renderFrame(time);
  }

  function startLoop() {
    if (running) return;
    running = true;
    rafId = requestAnimationFrame(tick);
  }

  function stopLoop() {
    running = false;
    if (rafId) {
      cancelAnimationFrame(rafId);
      rafId = 0;
    }
  }

  function resize() {
    var dpr = Math.min(window.devicePixelRatio || 1, 2);
    canvas.width = window.innerWidth * dpr;
    canvas.height = window.innerHeight * dpr;
    canvas.style.width = window.innerWidth + 'px';
    canvas.style.height = window.innerHeight + 'px';
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    stars = createStars(window.innerWidth, window.innerHeight);
    rotation = 0;
  }

  function init() {
    if (!isDarkMode()) return;

    canvas = document.createElement('canvas');
    canvas.className = 'starfield-canvas';
    canvas.style.cssText = 'position:fixed;top:0;left:0;width:100%;height:100%;pointer-events:none;z-index:0;';
    document.body.appendChild(canvas);

    ctx = canvas.getContext('2d');
    if (!ctx) { canvas.remove(); return; }

    resize();
    window.addEventListener('resize', resize);
    startLoop();
  }

  // Observe theme changes
  var observer = new MutationObserver(function () {
    if (canvas) {
      if (isDarkMode()) {
        if (!running) startLoop();
      } else {
        stopLoop();
        if (canvas) { canvas.remove(); canvas = null; }
      }
    } else {
      if (isDarkMode()) init();
    }
  });
  observer.observe(document.body, { attributes: true, attributeFilter: ['class'] });

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
