#!/usr/bin/env node
/* 完整用户路径验收：登录工作台 -> /bastion/access 资产树 -> 双击资产 -> Web 终端
 * -> 输入 hostname/whoami -> 校验远端输出。
 * 用法：unset NODE_OPTIONS && node scripts/bastion-access-ssh.js [base] [assetName] [out]
 */
const PW = '/Users/ccoe/.workbuddy/binaries/node/versions/24.14.0/lib/node_modules/@playwright/cli/node_modules/playwright';
const { chromium } = require(PW);
const fs = require('fs');
const path = require('path');

const ROOT = path.resolve(__dirname, '..');
const BASE = process.argv[2] || 'https://techbase.opic-ai.ccoe.tech';
const ASSET = process.argv[3] || '10.26.8.51 SSH 验收';
const OUT = process.argv[4] || 'porting-bastion/access-ssh.json';

(async () => {
  const out = { base: BASE, asset: ASSET, steps: [], consoleErrors: [], pageErrors: [], api: [], result: null, fatal: null };
  let browser;
  const step = (name, extra) => out.steps.push({ name, ...(extra || {}) });
  try {
    browser = await chromium.launch({ channel: 'chrome', headless: true,
      args: ['--no-sandbox', '--disable-dev-shm-usage', '--disable-gpu', '--ignore-certificate-errors'] });
    const ctx = await browser.newContext({ ignoreHTTPSErrors: true, viewport: { width: 1440, height: 900 } });
    const page = await ctx.newPage();
    // xterm 可能启用 canvas/webgl 渲染，DOM 文本层取不到字；用真实 WS 帧作为验收证据。
    const wsFrames = [];
    page.on('websocket', ws => {
      ws.on('framereceived', e => { try { wsFrames.push(String(e.payload)); } catch (_) {} });
    });
    page.on('console', m => { if (m.type() === 'error') out.consoleErrors.push(m.text().slice(0, 300)); });
    page.on('pageerror', e => out.pageErrors.push(String(e.message).slice(0, 300)));
    page.on('response', async r => {
      if (!r.url().includes('/api/bastion')) return;
      const row = { url: r.url().replace(BASE, ''), status: r.status(), method: r.request().method() };
      if (r.request().url().includes('portal/sessions') || r.request().url().includes('assets/tree')) {
        try { row.body = (await r.text()).slice(0, 300); } catch (_) { /* ignore */ }
      }
      out.api.push(row);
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
    step('login', { url: page.url() });

    await page.goto(BASE + '/bastion/access', { waitUntil: 'domcontentloaded' });
    await page.waitForTimeout(4000);
    out.accessText = await page.evaluate(() => document.body.innerText.slice(0, 600));
    step('access-page', { hasRenderError: /Unexpected Application Error/.test(out.accessText || ''), text: (out.accessText || '').slice(0, 200) });

    // antd Tree 根节点默认折叠，先展开 Default 分组
    const switcher = page.locator('.ant-tree-switcher').first();
    if (await switcher.count() > 0) {
      await switcher.click({ timeout: 5000 }).catch(() => {});
      await page.waitForTimeout(1500);
    }
    out.treeText = await page.evaluate(() => document.body.innerText.slice(0, 600));
    step('expand-tree', { text: (out.treeText || '').slice(0, 200) });

    // 资产树节点（antd Tree 的 title 节点），双击打开连接
    const node = page.locator('.ant-tree-title').filter({ hasText: ASSET }).first();
    if (await node.count() === 0) {
      // 退化：任意包含资产名的可点击元素
      const fallback = page.getByText(ASSET, { exact: false });
      if (await fallback.count() > 0) await fallback.first().dblclick({ timeout: 8000 }).catch(() => {});
    } else {
      await node.dblclick({ timeout: 8000 });
    }
    step('double-click-asset', { found: await node.count() > 0 });
    await page.waitForTimeout(6000);

    const term = page.locator('.xterm').first();
    out.terminalMounted = await term.count() > 0;
    if (out.terminalMounted) {
      // xterm 的真实键盘入口是隐藏 textarea；点容器不一定能聚焦。
      const helper = page.locator('.xterm-helper-textarea').first();
      if (await helper.count() > 0) await helper.focus().catch(() => {});
      else await term.click({ timeout: 5000 }).catch(() => {});
      await page.keyboard.type('hostname\n', { delay: 60 });
      await page.waitForTimeout(2000);
      await page.keyboard.type('whoami\n', { delay: 60 });
      await page.waitForTimeout(2000);
    }
    out.wsFrames = wsFrames.slice(0, 12).map(x => x.slice(0, 300));
    out.terminalText = await page.evaluate(() =>
      [...document.querySelectorAll('.xterm, .xterm-rows')].map(e => e.innerText || '').join('\n').slice(0, 1200));
    out.bodyText = await page.evaluate(() => document.body.innerText.slice(0, 800));
    await page.screenshot({ path: path.join(ROOT, 'porting-bastion/access-ssh.png'), fullPage: false });
    step('terminal', { terminalText: (out.terminalText || '').slice(0, 300) });
  } catch (e) {
    out.fatal = String(e && e.stack ? e.stack : e).slice(0, 900);
  } finally {
    if (browser) { try { await browser.close(); } catch (_) { /* ignore */ } }
  }
  const text = (out.terminalText || '') + '\n' + (out.bodyText || '') + '\n' + out.wsFrames.join('\n');
  const sessions = out.api.filter(a => a.url.includes('portal/sessions') && a.method === 'POST');
  out.result = {
    accessPageNoWhiteScreen: !/Unexpected Application Error/.test(out.accessText || ''),
    assetTreeLoaded: out.api.some(a => a.url.includes('assets/tree') && a.status === 200 && (a.body || '').startsWith('[')),
    sessionCreated: sessions.some(a => a.status === 201),
    terminalOpened: !!out.terminalMounted,
    wsFramesReceived: out.wsFrames.length > 0,
    // 远端 shell 提示符使用短主机名；完整 FQDN 由 ssh-e2e.js 的 hostname 命令验证。
    remoteHostname: /nv-m2-k8s-0ae0-10/.test(text),
    remoteUser: /root/.test(text),
    noRenderError: !/Unexpected Application Error/.test(text),
    noTypeError: ![...out.pageErrors, ...out.consoleErrors].some(x => /TypeError|Cannot read properties/.test(x)),
  };
  out.result.ok = Object.values(out.result).every(Boolean);
  fs.writeFileSync(path.join(ROOT, OUT), JSON.stringify(out, null, 2));
  console.log(JSON.stringify({ result: out.result, steps: out.steps, sessions, apiBad: out.api.filter(a => a.status >= 400), pageErrors: out.pageErrors.slice(0, 4), fatal: out.fatal }, null, 2));
  process.exitCode = out.result.ok ? 0 : 1;
})();
