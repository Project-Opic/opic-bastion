#!/usr/bin/env node
/* 逐菜单 / 逐页面功能自测（真实浏览器）。
 * 从 frontend/bastion/src/App.tsx 提取全部路由，登录后逐页打开，抓
 * pageerror / console error / HTTP>=400 的 /api/bastion 响应 / 页面渲染结果。
 * 输出 porting-bastion/menu-page-parity.json。
 * 用法：unset NODE_OPTIONS && node scripts/bastion-menu-test.js [base] [out]
 */
const PW = '/Users/ccoe/.workbuddy/binaries/node/versions/24.14.0/lib/node_modules/@playwright/cli/node_modules/playwright';
const { chromium } = require(PW);
const fs = require('fs');
const path = require('path');

const ROOT = path.resolve(__dirname, '..');
const BASE = process.argv[2] || 'https://techbase.opic-ai.ccoe.tech';
const OUT = process.argv[3] || 'porting-bastion/menu-page-parity.json';

function routes() {
  const src = fs.readFileSync(path.join(ROOT, 'frontend/bastion/src/App.tsx'), 'utf8');
  const raw = [...src.matchAll(/\{\s*path:\s*"([^"]+)"/g)].map(m => m[1]);
  const skip = new Set(['/login', '/setup', '/', '/access-denied',
    '/wechat-work/callback', '/oidc/callback', '/oidc/server/consent', '/oauth/consent']);
  return [...new Set(raw)]
    .filter(p => !skip.has(p))
    .map(p => p.replace(/:([A-Za-z0-9_]+)/g, 'probe'))
    .sort();
}

(async () => {
  const out = { base: BASE, generatedAt: new Date().toISOString(), pages: [], summary: null, fatal: null };
  let browser;
  try {
    browser = await chromium.launch({
      channel: 'chrome', headless: true,
      args: ['--no-sandbox', '--disable-dev-shm-usage', '--disable-gpu', '--ignore-certificate-errors'],
      timeout: 30000,
    });
    const ctx = await browser.newContext({ ignoreHTTPSErrors: true, viewport: { width: 1440, height: 900 } });
    const page = await ctx.newPage();
    let cur = null;
    page.on('console', m => {
      if (m.type() === 'error' && cur) cur.consoleErrors.push(m.text().slice(0, 300));
    });
    page.on('pageerror', e => {
      if (cur) cur.pageErrors.push(String(e.message).slice(0, 300));
    });
    page.on('response', async r => {
      if (!cur || !r.url().includes('/api/bastion')) return;
      if (r.status() < 400) return;
      let body = '';
      try { body = (await r.text()).slice(0, 200); } catch (_) { /* ignore */ }
      cur.badApi.push({ url: r.url().replace(BASE, ''), method: r.request().method(), status: r.status(), body });
    });

    await page.goto(BASE + '/bastion/', { waitUntil: 'domcontentloaded', timeout: 30000 });
    await page.waitForTimeout(2200);
    const pwd = page.locator('input[type="password"]');
    if (await pwd.count() > 0) {
      const texts = page.locator('input:not([type="password"])');
      if (await texts.count() > 0) await texts.first().fill('admin');
      await pwd.first().fill('admin');
      const submit = page.locator('button[type="submit"]');
      if (await submit.count() > 0) await submit.first().click(); else await page.keyboard.press('Enter');
      await page.waitForTimeout(3500);
    }
    out.loggedInAt = page.url();

    const list = routes();
    out.routeCount = list.length;
    for (const route of list) {
      cur = { route, pageErrors: [], consoleErrors: [], badApi: [], text: null, renderError: false, ok: false };
      out.pages.push(cur);
      try {
        await page.goto(BASE + '/bastion' + route, { waitUntil: 'domcontentloaded', timeout: 20000 });
        await page.waitForTimeout(1400);
        cur.text = await page.evaluate(() => document.body.innerText.slice(0, 300));
        cur.renderError = /Unexpected Application Error|Something went wrong/i.test(cur.text || '');
        cur.typeError = [...cur.pageErrors, ...cur.consoleErrors].some(x => /TypeError|Cannot read properties/.test(x));
        cur.ok = !cur.renderError && !cur.typeError && cur.pageErrors.length === 0;
      } catch (e) {
        cur.navError = String(e).slice(0, 200);
      }
    }
  } catch (e) {
    out.fatal = String(e && e.stack ? e.stack : e).slice(0, 1000);
  } finally {
    if (browser) { try { await browser.close(); } catch (_) { /* ignore */ } }
  }
  const pages = out.pages;
  const bad = pages.filter(p => !p.ok);
  const badApi = [...new Set(pages.flatMap(p => p.badApi.map(a => `${a.method} ${a.url} => ${a.status}`)))];
  out.summary = {
    total: pages.length,
    ok: pages.length - bad.length,
    failed: bad.length,
    failedRoutes: bad.map(p => p.route),
    pagesWithBadApi: pages.filter(p => p.badApi.length).map(p => ({ route: p.route, api: p.badApi })),
    distinctBadApi: badApi,
    verdict: (bad.length === 0 && !out.fatal) ? 'PASS' : 'FAIL',
  };
  fs.writeFileSync(path.join(ROOT, OUT), JSON.stringify(out, null, 2));
  console.log(JSON.stringify({ summary: out.summary, fatal: out.fatal }, null, 2));
  process.exitCode = out.summary.verdict === 'PASS' ? 0 : 1;
})();
