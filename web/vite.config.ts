import { defineConfig } from 'vite';

// The browser may run only our own scripts and talk only to our own server.
const policy = "default-src 'self'; style-src 'self' https://fonts.googleapis.com; font-src https://fonts.gstatic.com; img-src 'self' data:; object-src 'none'; base-uri 'none'; form-action 'self'";

export default defineConfig({
  server: { proxy: { '/api': 'http://localhost:3000' } },
  plugins: [{
    name: 'content-security-policy', apply: 'build',
    transformIndexHtml: () => [{ tag: 'meta', attrs: { 'http-equiv': 'Content-Security-Policy', content: policy }, injectTo: 'head-prepend' }],
  }],
});
