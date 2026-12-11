// Renders text logs and web pages to PNG with headless Chrome (playwright-core).
// Usage: node capture.mjs text <file> <out.png> <title> | url <url> <out.png>
import { createRequire } from 'node:module';
import { readFileSync } from 'node:fs';
const require = createRequire(new URL('../.local/pw/package.json', import.meta.url));
const { chromium } = require('playwright-core');

const [mode, a, b, title] = process.argv.slice(2);
const browser = await chromium.launch({ channel: 'chrome', headless: true });
const page = await browser.newPage({ viewport: { width: 1280, height: 720 } });
if (mode === 'text') {
  const esc = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;');
  const body = esc(readFileSync(a, 'utf8')).split('\n').slice(-70).join('\n');
  await page.setContent(`<body style="margin:0;background:#0d1117;color:#c9d1d9;font:14px/1.45 Consolas,monospace">
    <div style="padding:10px 18px;background:#161b22;border-bottom:1px solid #30363d;font:600 16px system-ui">${esc(title || a)}</div>
    <pre style="margin:0;padding:14px 18px;white-space:pre-wrap;word-break:break-all">${body}</pre></body>`);
  await page.screenshot({ path: b, fullPage: true });
} else {
  await page.goto(a, { waitUntil: 'networkidle' });
  await page.waitForTimeout(1500);
  await page.screenshot({ path: b, fullPage: false });
}
await browser.close();
