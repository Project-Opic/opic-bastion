#!/usr/bin/env node
/* 资产页「创建资产」真实浏览器复现：登录 -> /bastion/asset -> 打开新建抽屉 -> 填表 -> 保存。
 * 抓 console/pageerror、全部 /api/bastion 请求与响应体、最终页面文本。
 * 用法：unset NODE_OPTIONS && node scripts/bastion-asset-repro.js [base] [out]
 */
const PW = '/Users/ccoe/.workbuddy/binaries/node/versions/24.14.0/lib/node_modules/@playwright/cli/node_modules/playwright';
const { chromium } = require(PW);
const fs = require('fs');

const BASE = process.argv[2] || 'https://techbase.opic-ai.ccoe.tech';
const OUT = process.argv[3] || 'porting-bastion/asset-repro.json';

(async () => {
  const out = {
    base: BASE, steps: [], consoleErrors: [], pageErrors: [], api: [],
    formInputs: [], buttons: [], finalText: null, fatal: null, result: null,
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
    const page = await ctx.newPage();
    page.on('console', m => {
      if (m.type() === 'error') out.consoleErrors.push(m.text().slice(0, 500));
    });
    page.on('pageerror', e => out.pageErrors.push(String(e.message).slice(0, 500)));
    page.on('response', async r => {
      if (!r.url().includes('/api/bastion')) return;
      const row = { url: r.url().replace(BASE, ''), status: r.status(), method: r.request().method() };
      try {
        const txt = await r.text();
        row.body = txt.slice(0, 600);
        if (r.request().method() !== 'GET') {
          const req = r.request().postData();
          if (req) row.request = req.slice(0, 1200);
        }
      } catch (_) { /* ignore */ }
      out.api.push(row);
    });
    page.on('requestfailed', r => {
      if (r.url().includes('/api/bastion')) out.api.push({ url: r.url().replace(BASE, ''), status: 0, failed: r.failure() });
    });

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
    step('login', { url: page.url() });

    await page.goto(BASE + '/bastion/asset', { waitUntil: 'domcontentloaded', timeout: 30000 });
    await page.waitForTimeout(3500);
    out.buttons = await page.evaluate(() => [...document.querySelectorAll('button')]
      .map(b => (b.innerText || '').trim()).filter(Boolean).slice(0, 60));
    out.finalText = await page.evaluate(() => document.body.innerText.slice(0, 1200));
    step('asset-page', { url: page.url(), buttons: out.buttons.slice(0, 20) });

    // 找新建按钮：按文本关键词，退化到第一个主按钮
    // 中文按钮在 i18n 里带空格（「新 建」/「保 存」），正则需容忍空白。
    const addBtn = page.locator('button').filter({ hasText: /新\s*建|新增|添加|创建|New|Add|Create/ }).first();
    let clicked = false;
    if (await addBtn.count() > 0) {
      await addBtn.click({ timeout: 8000 }).catch(e => step('add-click-error', { error: String(e).slice(0, 200) }));
      clicked = true;
    }
    step('open-drawer', { clicked, patternFound: await addBtn.count() });
    await page.waitForTimeout(2500);

    out.formInputs = await page.evaluate(() => [...document.querySelectorAll('.ant-drawer input, .ant-drawer textarea, .ant-modal input')]
      .map(i => ({ type: i.type, name: i.name, id: i.id, placeholder: i.placeholder })).slice(0, 40));
    out.drawerText = await page.evaluate(() => {
      const d = document.querySelector('.ant-drawer');
      return d ? d.innerText.slice(0, 800) : null;
    });
    step('drawer', { inputs: out.formInputs.length, text: (out.drawerText || '').slice(0, 200) });

    // 按 antd Form.Item 的 name -> id 精确填写必填字段，走真实新建表单提交
    const drawer = page.locator('.ant-drawer');
    const NAME = 'UI 创建验收资产';
    const fills = [
      ['#name', NAME],
      ['#ip', '10.26.8.51'],
      ['#username', 'root'],
      ['#password', 'ui-probe-pass'],
    ];
    let filled = 0;
    for (const [sel, val] of fills) {
      const l = drawer.locator('input' + sel);
      if (await l.count() > 0) {
        await l.first().fill(val).catch(() => {});
        filled++;
      }
    }
    step('fill', { filled: filled, inputs: out.formInputs.length, fields: fills.map(f => f[0]) });

    // 保存（「保 存」按钮在 Drawer extra 区）
    const saveBtn = drawer.locator('button').filter({ hasText: /保\s*存|确\s*定|提交|Save|OK|Confirm/ }).first();
    if (await saveBtn.count() > 0) {
      await saveBtn.click({ timeout: 8000 }).catch(e => step('save-click-error', { error: String(e).slice(0, 200) }));
    } else {
      step('save-button-not-found');
    }
    await page.waitForTimeout(3500);
    out.afterText = await page.evaluate(() => document.body.innerText.slice(0, 1500));
    step('after-save', { url: page.url(), showsNewAsset: (out.afterText || '').includes(NAME) });

    // 清理 UI 自测创建的资产，避免污染生产库
    out.cleanup = await page.evaluate(async (name) => {
      const r = await fetch('/api/bastion/admin/assets');
      const all = await r.json();
      const names = [name, 'direct-from-page'];
      const removed = [];
      for (const a of (Array.isArray(all) ? all : [])) {
        if (!names.includes(a.name)) continue;
        const d = await fetch('/api/bastion/admin/assets/' + a.id, { method: 'DELETE' });
        removed.push({ name: a.name, status: d.status });
      }
      return { removed };
    }, NAME);

    // 从页面内直接再 POST 一次完整表单体，判断是 API 还是 UI 链路问题
    out.directPost = await page.evaluate(async () => {
      try {
        const r = await fetch('/api/bastion/admin/assets', {
          method: 'POST', headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ name: 'direct-from-page', protocol: 'ssh', ip: '10.26.8.51', port: 22,
            accountType: 'password', username: 'root', password: 'x', connectionMode: 'direct',
            attrs: { connectTimeout: 10, backspaceMode: 'del' }, tags: [], gatewayChain: [] }),
        });
        return { status: r.status, body: (await r.text()).slice(0, 400) };
      } catch (e) { return { error: String(e) }; }
    });
  } catch (e) {
    out.fatal = String(e && e.stack ? e.stack : e).slice(0, 1200);
  } finally {
    if (browser) { try { await browser.close(); } catch (_) { /* ignore */ } }
  }
  const bad = out.api.filter(r => r.status >= 400 && r.status < 600);
  out.result = {
    pageErrors: out.pageErrors.length,
    consoleErrors: out.consoleErrors.length,
    badApi: bad.length,
    created: out.api.some(r => r.method === 'POST' && r.url.endsWith('/admin/assets') && r.status === 201),
    drawerOpened: (out.drawerText || '').length > 0,
    formSubmitted: out.api.some(r => r.method === 'POST' && r.url.endsWith('/admin/assets')),
    listShowsAsset: out.steps.some(s => s.showsNewAsset),
    noWhiteScreen: !(out.afterText || '').includes('Unexpected Application Error'),
    cleanup: out.cleanup,
    directPost: out.directPost,
  };
  fs.writeFileSync(OUT, JSON.stringify(out, null, 2));
  console.log(JSON.stringify({ result: out.result, steps: out.steps, badApi: bad.slice(0, 12), pageErrors: out.pageErrors.slice(0, 8), consoleErrors: out.consoleErrors.slice(0, 8), finalText: (out.finalText || '').slice(0, 400), afterText: (out.afterText || '').slice(0, 400), fatal: out.fatal }, null, 2));
})();
