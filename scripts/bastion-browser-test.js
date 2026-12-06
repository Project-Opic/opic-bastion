#!/usr/bin/env node
/* 堡垒机用户工作台浏览器级自测（browser-use 通道）。
 * 用系统 Chrome + @playwright/cli 自带的 playwright，真实打开 /bastion/、
 * 用 admin/admin 登录、抓 console/pageerror 与 /api/bastion 网络响应。
 * 用法：unset NODE_OPTIONS && node scripts/bastion-browser-test.js [base]
 */
const PW = '/Users/ccoe/.workbuddy/binaries/node/versions/24.14.0/lib/node_modules/@playwright/cli/node_modules/playwright';
const { chromium } = require(PW);

const BASE = process.argv[2] || 'https://techbase.opic-ai.ccoe.tech';

(async () => {
  const out = {
    base: BASE,
    consoleErrors: [],
    pageErrors: [],
    api: [],
    loginForm: null,
    before: null,
    after: null,
    fatal: null,
  };
  let browser;
  try {
    browser = await chromium.launch({
      channel: 'chrome',
      headless: true,
      args: ['--no-sandbox', '--disable-dev-shm-usage', '--disable-gpu', '--ignore-certificate-errors'],
      timeout: 30000,
    });
    const ctx = await browser.newContext({ ignoreHTTPSErrors: true, viewport: { width: 1440, height: 900 } });
    const page = await ctx.newPage();
    page.on('console', (m) => {
      if (m.type() === 'error') out.consoleErrors.push(m.text().slice(0, 400));
    });
    page.on('pageerror', (e) => out.pageErrors.push(String(e.message).slice(0, 400)));
    page.on('response', async (r) => {
      if (!r.url().includes('/api/bastion')) return;
      const row = { url: r.url().replace(BASE, ''), status: r.status() };
      if (r.url().includes('paging') || r.url().includes('dashboard')) {
        try { row.body = (await r.text()).slice(0, 220); } catch (_) { /* ignore */ }
      }
      out.api.push(row);
    });

    await page.goto(BASE + '/bastion/', { waitUntil: 'domcontentloaded', timeout: 30000 });
    await page.waitForTimeout(3500);
    out.before = await page.evaluate(() => ({
      url: location.href,
      text: document.body.innerText.slice(0, 500),
    }));

    out.loginForm = await page.evaluate(() => [
      ...[...document.querySelectorAll('input')].map((i) => ({
        tag: 'input', type: i.type, name: i.name, placeholder: i.placeholder, id: i.id,
      })),
      ...[...document.querySelectorAll('button')].map((b) => ({
        tag: 'button', type: b.type, text: (b.innerText || '').slice(0, 40),
      })),
    ]);

    const pwd = page.locator('input[type="password"]');
    if (await pwd.count() > 0) {
      const texts = page.locator('input:not([type="password"])');
      if (await texts.count() > 0) await texts.first().fill('admin');
      await pwd.first().fill('admin');
      const submit = page.locator('button[type="submit"]');
      if (await submit.count() > 0) await submit.first().click();
      else await page.keyboard.press('Enter');
      await page.waitForTimeout(5000);
      out.after = await page.evaluate(() => ({
        url: location.href,
        text: document.body.innerText.slice(0, 1500),
        hasUnexpectedError: document.body.innerText.includes('Unexpected Application Error'),
        hasMapError: document.body.innerText.includes("reading 'map'"),
      }));
    } else {
      out.after = { note: '未发现密码输入框（可能已登录或页面未渲染）', ...out.before };
    }
  } catch (e) {
    out.fatal = String(e && e.stack ? e.stack : e).slice(0, 900);
  } finally {
    if (browser) { try { await browser.close(); } catch (_) { /* ignore */ } }
  }
  // 门禁判据：登录成功进入 dashboard、无 React Router 渲染异常、无 TypeError、
  // 且 DashboardPage 真实请求的会话分页返回 PageData。
  const paging = out.api.find((r) => r.url.includes('/admin/sessions/paging')) || null;
  const typeErrors = [...out.consoleErrors, ...out.pageErrors].filter((x) => /TypeError|Unexpected Application Error/.test(x));
  out.verdict = {
    loggedIn: !!out.after && out.after.url.includes('/dashboard'),
    noRenderError: !!out.after && !out.after.hasUnexpectedError,
    noTypeError: typeErrors.length === 0,
    sessionPaging: paging,
    ok: !!out.after && out.after.url.includes('/dashboard') &&
        !out.after.hasUnexpectedError && typeErrors.length === 0 &&
        !!paging && paging.status === 200 && !!paging.body && paging.body.includes('"items"'),
  };
  console.log(JSON.stringify(out, null, 2));
  process.exitCode = out.verdict.ok ? 0 : 1;
})();
