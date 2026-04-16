/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        bg: '#0d0d14',
        surface: '#161622',
        'surface-2': '#1e1e2e',
        border: '#2a2a3d',
        'border-2': '#3a3a5c',
        hot: '#ef4444',
        warm: '#f59e0b',
        cold: '#6b7280',
      },
      fontFamily: {
        sans: ['Inter', 'system-ui', 'sans-serif'],
        mono: ['JetBrains Mono', 'monospace'],
      },
    },
  },
  plugins: [],
}
