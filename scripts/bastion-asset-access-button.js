#!/usr/bin/env node
/* C020 浏览器回归：工作台 -> /bastion/asset -> 点资产行「接入」按钮 -> 新标签页
 * 必须是 /bastion/access?asset=... 并真的连上 SSH 终端（不能跳主站 /login）。
 *
 * 这条路径此前从未被自测覆盖（既有的 access-ssh.js 走的是 /bastion/access
 * 资产树双击），因此「接入」按钮拼出裸 /access 被主站 SPA 吞掉的问题漏检。
 *
 * 用法：unset NODE_OPTIONS && node scripts/bastion-asset-access-button.js \
 *          [base] [assetName] [outJson] [outPng]
 */
const PW = '/Users/ccoe/.workbuddy/binaries/node/versions/24.14.0/lib/node_modules/@playwright/cli/node_modules/playwright';
const { chromium } = require(PW);
const fs = require('fs');
const path = require('path');

const ROOT = path.resolve(__dirname, '..');
const BASE = process.argv[2] || 'https://techbase.opic-ai.ccoe.tech';
const ASSET = process.argv[3] || '10.26.8.51 SSH 验收';
const OUT = process.argv[4] || 'porting-bastion/asset-access-button.json';
const PNG = process.argv[5] || 'porting-bastion/asset-access-button.png';

(async () => {
  const out = {
    base: BASE, asset: ASSET, steps: [], consoleErrors: [], pageErrors: [],
    api: [], wsFrames: [], navigations: [], documentRequests: [], redirects: [],
    popupUrl: null, parentUrl: null, cpTokenBefore: null, cpTokenAfter: null,
    terminalText: null, bodyText: null, fatal: null, result: null,
  };
  let browser;
  const step = (name, extra) => out.steps.push({ name, ...(extra || {}) });

  try {
    browser = await chromium.launch({
      channel: 'chrome', headless: true,
      args: ['--no-sandbox', '--disable-dev-shm-usage', '--disable-gpu', '--ignore-certificate-errors'],
      timeout: 30000,
    });
    const ctx = await browser.newContext({ ignoreHTTPSErrors: true, viewport: { width: 1600, height: 1000 } });

    // 在 context 层监听，popup 的 WS 帧不会因为「注册晚于建连」而漏掉
    ctx.on('page', p => {
      p.on('websocket', ws => {
        ws.on('framereceived', e => { try { out.wsFrames.push(String(e.payload).slice(0, 400)); } catch (_) {} });
      });
      p.on('framenavigated', f => {
        if (f === p.mainFrame()) out.navigations.push(f.url());
      });
      p.on('console', m => { if (m.type() === 'error') out.consoleErrors.push(m.text().slice(0, 300)); });
      p.on('pageerror', e => out.pageErrors.push(String(e.message).slice(0, 300)));
    });
    ctx.on('request', r => {
      // 不用 r.frame()：popup 的首个导航请求在 frame 创建前发出，会抛异常
      try {
        if (r.isNavigationRequest() && r.resourceType() === 'document') {
          out.documentRequests.push(r.url());
        }
      } catch (_) { /* ignore */ }
    });
    ctx.on('response', r => {
      if (r.status() >= 300 && r.status() < 400) {
        out.redirects.push({ url: r.url(), status: r.status(), location: r.headers()['location'] || '' });
      }
      if (!r.url().includes('/api/bastion')) return;
      out.api.push({ url: r.url().replace(BASE, ''), status: r.status(), method: r.request().method() });
    });

    const page = await ctx.newPage();
    await page.goto(BASE + '/bastion/', { waitUntil: 'domcontentloaded', timeout: 30000 });
    await page.waitForTimeout(2500);
    const pwd = page.locator('input[type="password"]');
    if (await pwd.count() > 0) {
      const texts = page.locator('input:not([type="password"])');
      if (await texts.count() > 0) await texts.first().fill('admin');
      await pwd.first().fill('admin');
      const submit = page.locator('button[type="submit"]');
      if (await submit.count() > 0) await submit.first().click();
      else await page.keyboard.press('Enter');
      await page.waitForTimeout(4000);
    }
    out.cpTokenBefore = await page.evaluate(() => localStorage.getItem('cp_token'));
    step('login', { url: page.url(), hasCpToken: !!out.cpTokenBefore });

    await page.goto(BASE + '/bastion/asset', { waitUntil: 'domcontentloaded', timeout: 30000 });
    await page.waitForTimeout(3500);
    out.assetPageText = await page.evaluate(() => document.body.innerText.slice(0, 900));
    step('asset-page', { url: page.url(), text: (out.assetPageText || '').slice(0, 220) });

    // 资产行内的「接入」链接（antd Button href -> <a class="ant-btn">）
    const row = page.locator('tr').filter({ hasText: ASSET }).first();
    let access = row.locator('a, button').filter({ hasText: /接\s*入|Access/ }).first();
    let found = await access.count() > 0;
    if (!found) {
      access = page.locator('a, button').filter({ hasText: /接\s*入/ }).first();
      found = await access.count() > 0;
    }
    step('find-access-button', { found, rowCount: await row.count() });
    if (!found) throw new Error('资产行未找到「接入」按钮');

    const popupPromise = page.waitForEvent('popup', { timeout: 15000 });
    await access.click({ timeout: 10000 });
    const popup = await popupPromise;
    await popup.waitForLoadState('domcontentloaded', { timeout: 20000 }).catch(() => {});
    out.popupInitialUrl = popup.url();
    step('popup-opened', { url: out.popupInitialUrl });

    // 给主站 SPA 的 RequireAuth 重定向与子应用的会话建立留时间
    await popup.waitForTimeout(7000);
    out.popupUrl = popup.url();
    out.parentUrl = page.url();
    out.cpTokenAfter = await page.evaluate(() => localStorage.getItem('cp_token'));
    step('popup-settled', { url: out.popupUrl, parentUrl: out.parentUrl });

    const term = popup.locator('.xterm').first();
    out.terminalMounted = await term.count() > 0;
    if (out.terminalMounted) {
      const helper = popup.locator('.xterm-helper-textarea').first();
      if (await helper.count() > 0) await helper.focus().catch(() => {});
      else await term.click({ timeout: 5000 }).catch(() => {});
      await popup.keyboard.type('hostname\n', { delay: 60 });
      await popup.waitForTimeout(1800);
      await popup.keyboard.type('whoami\n', { delay: 60 });
      await popup.waitForTimeout(1800);
    }
    out.terminalText = await popup.evaluate(() =>
      [...document.querySelectorAll('.xterm, .xterm-rows')].map(e => e.innerText || '').join('\n').slice(0, 1200));
    out.bodyText = await popup.evaluate(() => document.body.innerText.slice(0, 800));
    await popup.screenshot({ path: path.join(ROOT, PNG), fullPage: false }).catch(() => {});
    step('terminal', { mounted: out.terminalMounted, text: (out.terminalText || '').slice(0, 240) });
  } catch (e) {
    out.fatal = String(e && e.stack ? e.stack : e).slice(0, 1000);
  } finally {
    if (browser) { try { await browser.close(); } catch (_) { /* ignore */ } }
  }

  const popupPath = (() => { try { return new URL(out.popupUrl || '').pathname; } catch (_) { return ''; } })();
  const popupSearch = (() => { try { return new URL(out.popupUrl || '').search; } catch (_) { return ''; } })();
  const text = (out.terminalText || '') + '\n' + (out.bodyText || '') + '\n' + out.wsFrames.join('\n');
  const bareAccessDocs = out.documentRequests.filter(u => {
    try { return new URL(u).pathname === '/access'; } catch (_) { return false; }
  });
  // AccessPage 处理完 ?asset= 后会 setSearchParams(replace) 把参数删掉（参照前端行为），
  // 因此「是否直达子应用」必须以主文档请求为准，而不是以最终 URL 为准。
  const bastionAccessDocs = out.documentRequests.filter(u => {
    try {
      const x = new URL(u);
      return x.pathname === '/bastion/access' && x.search.includes('asset=');
    } catch (_) { return false; }
  });
  const sessions = out.api.filter(a => a.url.includes('portal/sessions') && a.method === 'POST');

  out.assetParamConsumedByReference = popupSearch === '';
  out.result = {
    accessButtonFound: out.steps.some(s => s.name === 'find-access-button' && s.found),
    popupOpened: !!out.popupUrl,
    // 前端必须直接产出 /bastion/access?asset=，而不是靠 nginx 301 兜底
    popupIsBastionAccess: bastionAccessDocs.length > 0 && popupPath === '/bastion/access',
    noBareAccessDocument: bareAccessDocs.length === 0,
    notRedirectedToMainLogin: popupPath !== '/login',
    parentStayedOnAssetPage: (() => { try { return new URL(out.parentUrl || '').pathname === '/bastion/asset'; } catch (_) { return false; } })(),
    // 本路径用子应用自带 Cookie 会话登录，可能本来就没有 cp_token；
    // 只有「原本持有 token 却被清掉」才算回归。主站拦截器的防护另见 C020。
    cpTokenPreserved: out.cpTokenBefore === null || !!out.cpTokenAfter,
    sessionCreated: sessions.some(a => a.status === 201),
    terminalOpened: !!out.terminalMounted,
    wsFramesReceived: out.wsFrames.length > 0,
    remoteHostname: /nv-m2-k8s-0ae0-10/.test(text),
    remoteUser: /root/.test(text),
    noRenderError: !/Unexpected Application Error/.test(text + (out.bodyText || '')),
    noTypeError: ![...out.pageErrors, ...out.consoleErrors].some(x => /TypeError|Cannot read properties/.test(x)),
  };
  out.result.ok = Object.values(out.result).every(Boolean);
  out.result.bareAccessDocs = bareAccessDocs;
  fs.writeFileSync(path.join(ROOT, OUT), JSON.stringify(out, null, 2));
  console.log(JSON.stringify({
    result: out.result, popupUrl: out.popupUrl, parentUrl: out.parentUrl,
    navigations: out.navigations.slice(0, 12), redirects: out.redirects.slice(0, 8),
    sessions, apiBad: out.api.filter(a => a.status >= 400).slice(0, 10),
    pageErrors: out.pageErrors.slice(0, 5), fatal: out.fatal,
  }, null, 2));
  process.exitCode = out.result.ok ? 0 : 1;
})();
