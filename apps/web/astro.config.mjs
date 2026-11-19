// @ts-check
import { defineConfig } from 'astro/config';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
  site: 'https://saika-ranman.com',
  trailingSlash: 'always',
  vite: {
    plugins: [tailwindcss()],
  },
});
