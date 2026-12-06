#!/usr/bin/env node
/* SSH 协议网关端到端验收（真实浏览器 + 真实 WebSocket）。
 * 登录后用官方前端的同一消息协议连接 /api/bastion/access/terminal，
 * 执行 hostname/whoami 并检查远端输出；再打开 /bastion/terminal?sessionId=
 * 验证参照前端页面本身能连上目标机。
 * 用法：unset NODE_OPTIONS && node scripts/bastion-ssh-e2e.js [base] [assetId] [out]
 */
const PW = '/Users/ccoe/.workbuddy/binaries/node/versions/24.14.0/lib/node_modules/@playwright/cli/node_modules/playwright';
const { chromium } = require(PW);
const fs = require('fs');
const path = require('path');

const ROOT = path.resolve(__dirname, '..');
const BASE = process.argv[2] || 'https://techbase.opic-ai.ccoe.tech';
let ASSET_ID = process.argv[3] || '';
const OUT = process.argv[4] || 'porting-bastion/ssh-e2e.json';

(async () => {
  const out = { base: BASE, assetId: ASSET_ID, session: null, ws: null, page: null, fatal: null };
  let browser;
  try {
    browser = await chromium.launch({
      channel: 'chrome', headless: true,
      args: ['--no-sandbox', '--disable-dev-shm-usage', '--disable-gpu', '--ignore-certificate-errors'],
      timeout: 30000,
    });
    const ctx = await browser.newContext({ ignoreHTTPSErrors: true, viewport: { width: 1280, height: 800 } });
    const page = await ctx.newPage();
    page.on('pageerror', e => out.pageErrors = [...(out.pageErrors || []), String(e.message).slice(0, 300)]);
    page.on('console', m => { if (m.type() === 'error') out.consoleErrors = [...(out.consoleErrors || []), m.text().slice(0, 300)]; });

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

    // 未显式传 assetId 时自动发现一个可用的 SSH 资产，避免脚本依赖人工记忆的 ID
    if (!ASSET_ID) {
      ASSET_ID = await page.evaluate(async () => {
        const urls = [
          '/api/bastion/portal/assets?type=asset',
          '/api/bastion/admin/assets/paging?pageIndex=1&pageSize=20',
        ];
        for (const u of urls) {
          try {
            const r = await fetch(u);
            if (!r.ok) continue;
            const d = await r.json();
            const list = Array.isArray(d) ? d : (d.items || []);
            const hit = list.find(x => String(x.protocol || '').toLowerCase() === 'ssh' && x.enabled !== false)
              || list.find(x => String(x.protocol || '').toLowerCase() === 'ssh')
              || list[0];
            if (hit && hit.id) return String(hit.id);
          } catch (_) { /* try next */ }
        }
        return '';
      });
      out.assetId = ASSET_ID;
    }
    if (!ASSET_ID) throw new Error('未发现可用资产：请显式传入 assetId，或先创建一条 SSH 资产');

    // ① 官方前端同款会话创建 + 原生 WebSocket 协议验收（浏览器自动带会话 Cookie）
    out.session = await page.evaluate(async (assetId) => {
      const r = await fetch('/api/bastion/portal/sessions', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ assetId }),
      });
      return { status: r.status, body: await r.json() };
    }, ASSET_ID);
    if (out.session.status !== 201) throw new Error('create session failed: ' + JSON.stringify(out.session));
    const sid = out.session.body.id;

    out.ws = await page.evaluate((sessionId) => new Promise((resolve) => {
      const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
      const url = `${proto}//${location.host}/api/bastion/access/terminal?sessionId=${encodeURIComponent(sessionId)}&cols=100&rows=30`;
      const ws = new WebSocket(url);
      const messages = [];
      const result = { url, open: false, messages, error: null, closeCode: null };
      const timer = setTimeout(() => { try { ws.close(); } catch (_) {} resolve(result); }, 9000);
      ws.onopen = () => {
        result.open = true;
        ws.send('1hostname\n');
        setTimeout(() => ws.send('1whoami\n'), 900);
        setTimeout(() => ws.send('1echo OPIC_SSH_E2E_OK\n'), 1800);
      };
      ws.onmessage = (e) => {
        const data = String(e.data);
        messages.push(data.slice(0, 400));
        if (data.includes('OPIC_SSH_E2E_OK')) {
          clearTimeout(timer);
          setTimeout(() => { try { ws.close(); } catch (_) {} resolve(result); }, 200);
        }
      };
      ws.onerror = () => { result.error = 'websocket error'; };
      ws.onclose = (e) => { result.closeCode = e.code; clearTimeout(timer); resolve(result); };
    }), sid);

    // ② 参照前端 TerminalPage 自身（/bastion/terminal?sessionId=...）真实出图
    await page.goto(BASE + '/bastion/terminal?sessionId=' + encodeURIComponent(sid),
      { waitUntil: 'domcontentloaded', timeout: 30000 });
    await page.waitForTimeout(5000);
    out.page = await page.evaluate(() => ({
      url: location.href,
      title: document.title,
      terminalText: (document.querySelector('.xterm-rows')?.innerText || '').slice(0, 600),
      bodyText: document.body.innerText.slice(0, 300),
      hasRenderError: /Unexpected Application Error/.test(document.body.innerText),
    }));
    await page.screenshot({ path: path.join(ROOT, 'porting-bastion/ssh-terminal.png'), fullPage: false });
  } catch (e) {
    out.fatal = String(e && e.stack ? e.stack : e).slice(0, 1200);
  } finally {
    if (browser) { try { await browser.close(); } catch (_) { /* ignore */ } }
  }
  const all = (out.ws?.messages || []).join('\n');
  const pageText = (out.page?.terminalText || '') + '\n' + (out.page?.bodyText || '');
  out.verdict = {
    sessionCreated: out.session?.status === 201,
    websocketOpened: !!out.ws?.open,
    remoteHostnameSeen: /nv-m2-k8s|10\.26\.8\.51/.test(all),
    remoteCommandEchoSeen: all.includes('OPIC_SSH_E2E_OK'),
    terminalPageRendered: !!out.page && !out.page.hasRenderError,
    terminalPageShowsRemote: /nv-m2-k8s|OPIC_SSH_E2E_OK|root@/.test(pageText),
  };
  out.verdict.ok = Object.values(out.verdict).every(Boolean);
  fs.writeFileSync(path.join(ROOT, OUT), JSON.stringify(out, null, 2));
  console.log(JSON.stringify({ verdict: out.verdict, session: out.session, ws: { open: out.ws?.open, error: out.ws?.error, closeCode: out.ws?.closeCode, messages: (out.ws?.messages || []).slice(0, 8) }, page: out.page, fatal: out.fatal }, null, 2));
  process.exitCode = out.verdict.ok ? 0 : 1;
})();
