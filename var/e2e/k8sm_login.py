#!/usr/bin/env python3
"""k8smanager 自动登录：解码点阵 SVG 验证码后调 /api/auth/login。

验证码 SVG 的字形 path 坐标位于旋转前的本地坐标系（transform 只影响渲染），
x0=10+26*i、unit=3px 确定，可直接反解 5×7 点阵并与服务端同款字形表比对。
用法：k8sm_login.py <base_url> <username> <password> [输出文件]
成功后把 token 写到输出文件（默认 /tmp/k8sm-token）。
"""
import base64
import json
import re
import sys
import ssl
import urllib.request

GLYPHS = {
    '2': "01110,10001,00001,00010,00100,01000,11111",
    '3': "11110,00001,00001,01110,00001,00001,11110",
    '4': "00010,00110,01010,10010,11111,00010,00010",
    '5': "11111,10000,11110,00001,00001,10001,01110",
    '6': "00110,01000,10000,11110,10001,10001,01110",
    '7': "11111,00001,00010,00100,01000,01000,01000",
    '8': "01110,10001,10001,01110,10001,10001,01110",
    '9': "01110,10001,10001,01111,00001,00010,01100",
    'A': "01110,10001,10001,11111,10001,10001,10001",
    'B': "11110,10001,10001,11110,10001,10001,11110",
    'C': "01110,10001,10000,10000,10000,10001,01110",
    'D': "11110,10001,10001,10001,10001,10001,11110",
    'E': "11111,10000,10000,11110,10000,10000,11111",
    'F': "11111,10000,10000,11110,10000,10000,10000",
    'G': "01110,10001,10000,10111,10001,10001,01111",
    'H': "10001,10001,10001,11111,10001,10001,10001",
    'J': "00111,00010,00010,00010,00010,10010,01100",
    'K': "10001,10010,10100,11000,10100,10010,10001",
    'M': "10001,11011,10101,10101,10001,10001,10001",
    'N': "10001,10001,11001,10101,10011,10001,10001",
    'P': "11110,10001,10001,11110,10000,10000,10000",
    'Q': "01110,10001,10001,10001,10101,10010,01101",
    'R': "11110,10001,10001,11110,10100,10010,10001",
    'S': "01111,10000,10000,01110,00001,00001,11110",
    'T': "11111,00100,00100,00100,00100,00100,00100",
    'U': "10001,10001,10001,10001,10001,10001,01110",
    'V': "10001,10001,10001,10001,10001,01010,00100",
    'W': "10001,10001,10001,10101,10101,11011,10001",
    'X': "10001,10001,01010,00100,01010,10001,10001",
    'Y': "10001,10001,01010,00100,00100,00100,00100",
    'Z': "11111,00001,00010,00100,01000,10000,11111",
}
UNIT = 3
RUN_RE = re.compile(r"M(-?\d+) (-?\d+)h(-?\d+)v\d+h")
GROUP_RE = re.compile(r'<g transform="rotate\([^)]*\)" fill="#[0-9a-f]+"><path d="([^"]+)"/></g>')


def decode_svg(svg: str) -> str:
    groups = GROUP_RE.findall(svg)
    out = []
    for i, d in enumerate(groups):
        runs = [(int(x), int(y), int(h)) for x, y, h in RUN_RE.findall(d)]
        x0 = 10 + i * 26
        y0 = min(y for _, y, _ in runs)
        grid = set()
        for x, y, h in runs:
            row = round((y - y0) / UNIT)
            start = round((x - x0) / UNIT)
            count = round(h / UNIT)
            for c in range(start, start + count):
                grid.add((row, c))
        best, best_err = '?', 99
        for ch, spec in GLYPHS.items():
            cells = {(r, c) for r, row in enumerate(spec.split(','))
                     for c, bit in enumerate(row) if bit == '1'}
            err = len(cells ^ grid)
            if err < best_err:
                best, best_err = ch, err
        if best_err > 2:
            raise SystemExit(f'字形匹配失败 glyph{i}: err={best_err} grid={sorted(grid)}')
        out.append(best)
    return ''.join(out)


CTX = ssl.create_default_context(cafile='/opt/opic-prod/certs/ca.crt')


def http_json(url, payload=None, token=None):
    req = urllib.request.Request(url)
    req.add_header('User-Agent', 'k8sm-e2e/1.0')
    if token:
        req.add_header('Authorization', 'Bearer ' + token)
    data = None
    if payload is not None:
        req.add_header('Content-Type', 'application/json')
        data = json.dumps(payload).encode()
    with urllib.request.urlopen(req, data, timeout=15, context=CTX) as resp:
        return json.loads(resp.read().decode())


def main():
    base, user, pwd = sys.argv[1], sys.argv[2], sys.argv[3]
    out = sys.argv[4] if len(sys.argv) > 4 else '/tmp/k8sm-token'
    cap = http_json(base + '/api/auth/captcha')
    cap = cap.get('data') or cap
    img = cap['image'].split(',', 1)[1]
    svg = base64.b64decode(img).decode()
    answer = decode_svg(svg)
    print('captcha decoded:', answer)
    res = http_json(base + '/api/auth/login',
                    {'username': user, 'password': pwd,
                     'captcha_id': cap['captcha_id'], 'captcha_code': answer})
    if not res.get('data'):
        raise SystemExit('登录失败: ' + json.dumps(res, ensure_ascii=False))
    token = res['data']['token']
    open(out, 'w').write(token)
    me = res['data']
    print('登录成功:', json.dumps({k: me.get(k) for k in ('username', 'real_name')},
                                  ensure_ascii=False), '→', out)


if __name__ == '__main__':
    main()
