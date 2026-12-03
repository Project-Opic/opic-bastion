import '@xterm/xterm/css/xterm.css'
import { FitAddon } from '@xterm/addon-fit'
import { Terminal } from '@xterm/xterm'
import { useCallback, useEffect, useRef, useState } from 'react'

/**
 * 真终端共享逻辑（对齐参照站 xterm.js 实现）。
 *
 * 关键纪律（照抄参照站踩过的坑）：
 * - 输出攒到下一帧一次性 write：PTY 一条命令能拆几十个 WS 消息，逐条写会一帧重画几十次。
 * - 攒够 64KiB 立刻写：标签页切到后台时 rAF 不触发，不能让缓冲无限涨。
 * - 字体就绪后再建终端并 fit：字宽量错会让整屏列错位，df -h / kubectl -o wide 全乱。
 * - 只用默认 DOM 渲染器，不挂 WebGL：远端桌面/虚拟机上 WebGL 可能建得起来却一个像素都不画。
 * - 行列数只在真的变化时上报，且节流 250ms：空发 resize 会让对端 pty 反复 SIGWINCH 重画。
 * - 不做本地回显、不翻译按键：原字节交给对端 pty，全屏程序（vi/top）才不会异常。
 */
const FONT_FAMILY = 'Consolas, "JetBrains Mono", "DejaVu Sans Mono", monospace'
const FONT_SIZE = 14
const OUTPUT_FLUSH_LIMIT = 65536
const RESIZE_THROTTLE_MS = 250

export interface XtermTerminal {
  hostRef: React.RefObject<HTMLDivElement | null>
  connected: boolean
  /** 当前终端行列数（未初始化时用兜底值，便于连接时带给后端建 pty）。 */
  dimensions: () => { cols: number; rows: number }
  /** 连接（会先确保终端已初始化），URL 由调用方构造。 */
  connect: (url: string) => void
  /** 断开。silent=true 时不往终端写「连接已关闭」提示（换目标/组件卸载时用）。 */
  disconnect: (silent?: boolean) => void
  /** 清空终端内容（换目标时调用）。 */
  reset: () => void
  /** 往终端写一条带颜色的平台提示（自带 CRLF）。 */
  writeNotice: (message: string, color?: string) => void
  /** 立即按容器尺寸重算并上报（刚连上、弹窗重新可见时调用）。 */
  syncSizeNow: () => void
}

export function useXtermTerminal(): XtermTerminal {
  const hostRef = useRef<HTMLDivElement | null>(null)
  const termRef = useRef<Terminal | null>(null)
  const fitRef = useRef<FitAddon | null>(null)
  const wsRef = useRef<WebSocket | null>(null)
  const resizeObserverRef = useRef<ResizeObserver | null>(null)
  const resizeTimerRef = useRef<number | null>(null)
  const flushHandleRef = useRef<number | null>(null)
  const pendingRef = useRef<Uint8Array[]>([])
  const pendingLenRef = useRef(0)
  const aliveRef = useRef(true)
  const [connected, setConnected] = useState(false)

  const flush = useCallback(() => {
    if (flushHandleRef.current !== null) {
      cancelAnimationFrame(flushHandleRef.current)
      flushHandleRef.current = null
    }
    const chunks = pendingRef.current
    if (!chunks.length) return
    const merged = new Uint8Array(pendingLenRef.current)
    let offset = 0
    for (const chunk of chunks) {
      merged.set(chunk, offset)
      offset += chunk.length
    }
    pendingRef.current = []
    pendingLenRef.current = 0
    termRef.current?.write(merged)
  }, [])

  const queueOutput = useCallback((data: Uint8Array) => {
    pendingRef.current.push(data)
    pendingLenRef.current += data.length
    if (pendingLenRef.current >= OUTPUT_FLUSH_LIMIT) {
      flush()
      return
    }
    if (flushHandleRef.current === null) {
      flushHandleRef.current = requestAnimationFrame(() => {
        flushHandleRef.current = null
        flush()
      })
    }
  }, [flush])

  const sendResize = useCallback(() => {
    const term = termRef.current
    const ws = wsRef.current
    if (!term || !ws || ws.readyState !== WebSocket.OPEN) return
    // 后端两种终端都接受 {cols,rows}；多带一个 type 字段不影响其解析。
    ws.send(JSON.stringify({ type: 'resize', cols: term.cols, rows: term.rows }))
  }, [])

  const reportResize = useCallback(() => {
    if (resizeTimerRef.current !== null || !aliveRef.current) return
    resizeTimerRef.current = window.setTimeout(() => {
      resizeTimerRef.current = null
      sendResize()
    }, RESIZE_THROTTLE_MS)
  }, [sendResize])

  /** 只有行列数真的变了才 resize；容器不可见（0×0）时放弃，避免把 pty 改成畸形窗口。 */
  const fitNow = useCallback(() => {
    const host = hostRef.current
    const term = termRef.current
    const fit = fitRef.current
    if (!host || !term || !fit || !host.clientWidth || !host.clientHeight) return false
    const dim = fit.proposeDimensions()
    if (!dim || (term.cols === dim.cols && term.rows === dim.rows)) return false
    term.resize(dim.cols, dim.rows)
    return true
  }, [])

  const syncSizeNow = useCallback(() => {
    if (resizeTimerRef.current !== null) {
      clearTimeout(resizeTimerRef.current)
      resizeTimerRef.current = null
    }
    fitNow()
    sendResize()
  }, [fitNow, sendResize])

  const writeNotice = useCallback((message: string, color = '33') => {
    flush()
    termRef.current?.write(`\r\n\x1b[${color}m${message}\x1b[0m\r\n`)
  }, [flush])

  const dimensions = useCallback(() => {
    const term = termRef.current
    return term ? { cols: term.cols, rows: term.rows } : { cols: 120, rows: 35 }
  }, [])

  const disconnect = useCallback((silent = false) => {
    const ws = wsRef.current
    wsRef.current = null
    setConnected(false)
    if (ws && ws.readyState <= WebSocket.OPEN) ws.close()
    if (!silent && aliveRef.current) writeNotice('连接已关闭。', '31')
  }, [writeNotice])

  const ensureTerminal = useCallback(async () => {
    if (termRef.current || !hostRef.current) return
    // 字体没加载完就建终端会用回退字体量字宽，列数算多后右侧被裁、列对不齐。
    try {
      await document.fonts.ready
      await Promise.all([
        document.fonts.load(`400 ${FONT_SIZE}px ${FONT_FAMILY}`),
        document.fonts.load(`700 ${FONT_SIZE}px ${FONT_FAMILY}`),
      ])
    } catch {
      // 字体 API 不可用时继续：本地等宽字体大多已系统安装。
    }
    if (!aliveRef.current || termRef.current || !hostRef.current) return
    const term = new Terminal({
      convertEol: false,
      cursorBlink: true,
      cursorStyle: 'bar',
      cursorWidth: 2,
      fontFamily: FONT_FAMILY,
      fontSize: FONT_SIZE,
      lineHeight: 1.08,
      scrollback: 5000,
      theme: {
        background: '#020617',
        cursor: '#f8fafc',
        cursorAccent: '#020617',
        foreground: '#dbeafe',
        selectionBackground: '#1d4ed8',
      },
    })
    const fit = new FitAddon()
    term.loadAddon(fit)
    term.open(hostRef.current)
    // 原样转发按键字节：回车、Ctrl-C、方向键的转义序列由对端 pty 解释；
    // 远端负责回显，前端不做本地回显。
    term.onData((data) => {
      const ws = wsRef.current
      if (ws && ws.readyState === WebSocket.OPEN) ws.send(data)
    })
    termRef.current = term
    fitRef.current = fit
    fitNow()
    resizeObserverRef.current = new ResizeObserver(() => {
      if (fitNow()) reportResize()
    })
    resizeObserverRef.current.observe(hostRef.current)
  }, [fitNow, reportResize])

  const connect = useCallback((url: string) => {
    void (async () => {
      disconnect(true)
      await ensureTerminal()
      if (!aliveRef.current || !termRef.current) return
      const ws = new WebSocket(url)
      ws.binaryType = 'arraybuffer'
      wsRef.current = ws
      setConnected(false)
      ws.onopen = () => {
        if (!aliveRef.current) return
        setConnected(true)
        // 先按容器真实尺寸 fit，再无条件同步一次：首屏折行位置才对。
        syncSizeNow()
        termRef.current?.focus()
      }
      ws.onmessage = (event) => {
        if (typeof event.data === 'string') {
          queueOutput(new TextEncoder().encode(event.data))
        } else if (event.data instanceof ArrayBuffer) {
          queueOutput(new Uint8Array(event.data))
        }
      }
      ws.onerror = () => {
        // 提示统一由 onclose 写，避免同一件事报两遍。
      }
      ws.onclose = () => {
        flush()
        if (wsRef.current === ws) {
          wsRef.current = null
          setConnected(false)
          writeNotice('连接已关闭。', '31')
        }
      }
    })()
  }, [disconnect, ensureTerminal, flush, queueOutput, syncSizeNow, writeNotice])

  const reset = useCallback(() => {
    flush()
    termRef.current?.reset()
  }, [flush])

  useEffect(() => {
    aliveRef.current = true
    return () => {
      aliveRef.current = false
      if (resizeTimerRef.current !== null) clearTimeout(resizeTimerRef.current)
      resizeObserverRef.current?.disconnect()
      const ws = wsRef.current
      wsRef.current = null
      if (ws && ws.readyState <= WebSocket.OPEN) ws.close()
      termRef.current?.dispose()
      termRef.current = null
      fitRef.current = null
    }
  }, [])

  return { hostRef, connected, dimensions, connect, disconnect, reset, writeNotice, syncSizeNow }
}
