/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      // Couleurs lues dans des variables CSS : chaque thème (sombre, clair,
      // cyberpunk) les redéfinit dans src/assets/styles/themes.css.
      colors: {
        neutral: Object.fromEntries(
          [50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950].map((n) => [
            n,
            `rgb(var(--n-${n}) / <alpha-value>)`
          ])
        ),
        white: 'rgb(var(--c-white) / <alpha-value>)',
        black: 'rgb(var(--c-black) / <alpha-value>)'
      }
    }
  },
  plugins: [],
  corePlugins: {
    preflight: false
  }
};
