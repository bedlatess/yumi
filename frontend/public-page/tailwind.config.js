/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        surface: {
          DEFAULT: 'oklch(0.13 0.018 255 / 55%)',
          elevated: 'oklch(0.16 0.020 255 / 70%)',
          hover: 'oklch(0.20 0.022 255 / 75%)',
          ring: 'oklch(0.55 0.12 240 / 30%)',
        },
        accent: {
          DEFAULT: 'oklch(0.62 0.14 230)',
          dim: 'oklch(0.48 0.10 230 / 60%)',
          glow: 'oklch(0.62 0.14 230 / 20%)',
        },
        success: {
          DEFAULT: 'oklch(0.72 0.14 152)',
          bg: 'oklch(0.72 0.14 152 / 12%)',
        },
        warning: {
          DEFAULT: 'oklch(0.78 0.12 82)',
          bg: 'oklch(0.78 0.12 82 / 12%)',
        },
        danger: {
          DEFAULT: 'oklch(0.62 0.19 22)',
          bg: 'oklch(0.62 0.19 22 / 12%)',
        },
        muted: {
          DEFAULT: 'oklch(0.55 0.02 255)',
          fg: 'oklch(0.65 0.02 255)',
        },
        border: {
          DEFAULT: 'oklch(0.30 0.025 255 / 50%)',
          subtle: 'oklch(0.22 0.020 255 / 35%)',
        },
      },
      fontFamily: {
        display: ['"Orbitron"', 'ui-monospace', 'monospace'],
        mono: ['"JetBrains Mono"', 'ui-monospace', '"Cascadia Code"', 'monospace'],
        sans: ['"Inter"', 'ui-sans-serif', 'system-ui', '-apple-system', '"PingFang SC"', '"Microsoft YaHei"', 'sans-serif'],
      },
      animation: {
        'fade-in': 'fadeIn 0.4s ease-out',
        'slide-up': 'slideUp 0.35s cubic-bezier(0.16, 1, 0.3, 1)',
        'pulse-dot': 'pulseDot 2s ease-in-out infinite',
        'gauge-fill': 'gaugeFill 0.8s cubic-bezier(0.16, 1, 0.3, 1) forwards',
        'card-enter': 'cardEnter 0.35s ease-out forwards',
        shimmer: 'shimmer 2.5s ease-in-out infinite',
      },
      keyframes: {
        fadeIn: {
          from: { opacity: '0' },
          to: { opacity: '1' },
        },
        slideUp: {
          from: { opacity: '0', transform: 'translateY(8px)' },
          to: { opacity: '1', transform: 'translateY(0)' },
        },
        pulseDot: {
          '0%, 100%': { opacity: '1', boxShadow: '0 0 4px currentColor' },
          '50%': { opacity: '0.4', boxShadow: '0 0 12px currentColor' },
        },
        gaugeFill: {
          from: { strokeDashoffset: 'var(--gauge-circumference)' },
        },
        cardEnter: {
          from: { opacity: '0', transform: 'translateY(10px)' },
          to: { opacity: '1', transform: 'translateY(0)' },
        },
        shimmer: {
          '0%': { backgroundPosition: '200% 0' },
          '100%': { backgroundPosition: '-200% 0' },
        },
      },
    },
  },
  plugins: [],
}