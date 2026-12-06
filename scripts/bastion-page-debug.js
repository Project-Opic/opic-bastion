#!/usr/bin/env node
/* 单页面深度诊断：抓取该页全部 /api/bastion 响应的顶层形状与键，定位 .forEach/.map 崩溃源。
 * 用法：unset NODE_OPTIONS && node scripts/bastion-page-debug.js <route> [base]
 */
const PW = '/Users/ccoe/.workbuddy/binaries/node/versions/24.14.0/lib/node_modules/@playwright/cli/node_modules/playwright';
const { chromium } = require(PW);
const ROUTE = process.argv[2] || '/access';
const BASE = process.argv[3] || 'https://techbase.opic-ai.ccoe.tech';

(async () => {
  const out = { route: ROUTE, api: [], consoleErrors: [], pageErrors: [], text: null };
  const browser = await chromium.launch({ channel: 'chrome', headless: true,
    args: ['--no-sandbox', '--disable-dev-shm-usage', '--disable-gpu', '--ignore-certificate-errors'] });
  try {
    const ctx = await browser.newContext({ ignoreHTTPSErrors: true, viewport: { width: 1440, height: 900 } });
    const page = await ctx.newPage();
    page.on('console', m => { if (m.type() === 'error') out.consoleErrors.push(m.text().slice(0, 350)); });
    page.on('pageerror', e => out.pageErrors.push(String(e.message).slice(0, 350)));
    page.on('response', async r => {
      if (!r.url().includes('/api/bastion')) return;
      let shape = 'unknown', body = '';
      try {
        body = (await r.text()).slice(0, 160);
        const v = JSON.parse(body);
        if (Array.isArray(v)) shape = `array[${v.length}]` + (v.length && typeof v[0] === 'object' ? '<' + Object.keys(v[0] || {}).slice(0, 6).join(',') + '>' : '');
        else if (v && typeof v === 'object') shape = 'object{' + Object.keys(v).slice(0, 10).join(',') + '}';
        else shape = typeof v;
      } catch (_) { /* ignore */ }
      out.api.push({ url: r.url().replace(BASE, ''), status: r.status(), shape, body });
    });
    await page.goto(BASE + '/bastion/', { waitUntil: 'domcontentloaded' });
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
    out.api = [];
    await page.goto(BASE + '/bastion' + ROUTE, { waitUntil: 'domcontentloaded' });
    await page.waitForTimeout(4000);
    out.text = await page.evaluate(() => document.body.innerText.slice(0, 500));
  } catch (e) { out.fatal = String(e); }
  finally { await browser.close(); }
  console.log(JSON.stringify(out, null, 2));
})();
