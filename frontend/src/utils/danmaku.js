import { subTimeToSeconds } from 'src/utils/subtitle';

// 解析弹幕 ASS（保留 \move/\pos 定位与 Danmaku 样式），供滚动预览渲染。
// 与 parseSubtitle 的区别：后者为对白文本预览丢弃全部 {...} 覆盖标签。
const MOVE_RE = /\\move\(\s*([-\d.]+)\s*,\s*([-\d.]+)\s*,\s*([-\d.]+)\s*,\s*([-\d.]+)\s*\)/;
const POS_RE = /\\pos\(\s*([-\d.]+)\s*,\s*([-\d.]+)\s*\)/;

const parseColour = (v) => {
  // &HAABBGGRR → { alpha(0..1 不透明度), css }
  const m = /&H([0-9A-Fa-f]{2})([0-9A-Fa-f]{6})/.exec(v || '');
  if (!m) return { alpha: 1, css: '#ffffff' };
  const alpha = 1 - parseInt(m[1], 16) / 255;
  const bgr = m[2];
  const r = bgr.slice(4, 6);
  const g = bgr.slice(2, 4);
  const b = bgr.slice(0, 2);
  return { alpha, css: `#${r}${g}${b}` };
};

const unescapeText = (s) =>
  s
    .replace(/\{[^}]*\}/g, '')
    .replace(/\\N/gi, '\n')
    .replace(/\\h/g, ' ')
    .replace(/\\{/g, '{')
    .replace(/\\}/g, '}')
    .replace(/\\\\/g, '\\');

export const parseDanmakuAss = (text) => {
  const lines = text.replace(/\r/g, '').split('\n');
  let playResX = 1920;
  let playResY = 1080;
  let style = { fontSize: 60, alpha: 1, css: '#ffffff', fontName: '黑体' };
  let format = null;
  const events = [];

  lines.forEach((line) => {
    const t = line.trim();
    if (/^PlayResX:/i.test(t)) {
      playResX = parseInt(t.slice(9), 10) || 1920;
      return;
    }
    if (/^PlayResY:/i.test(t)) {
      playResY = parseInt(t.slice(9), 10) || 1080;
      return;
    }
    if (/^Style:\s*Danmaku,/i.test(t)) {
      const f = t.split(',');
      const colour = parseColour(f[3]);
      style = {
        fontName: f[1] || '黑体',
        fontSize: parseInt(f[2], 10) || 60,
        alpha: colour.alpha,
        css: colour.css,
      };
      return;
    }
    if (/^Format:/i.test(t) && /Layer/i.test(t)) {
      format = t
        .replace(/^Format:\s*/i, '')
        .split(',')
        .map((s) => s.trim().toLowerCase());
      return;
    }
    if (!/^Dialogue:/i.test(t) || !format) return;

    const body = t.replace(/^Dialogue:\s*/i, '');
    const parts = body.split(',');
    const head = parts.slice(0, format.length - 1);
    const rawText = parts.slice(format.length - 1).join(',');
    const start = subTimeToSeconds(head[format.indexOf('start')]);
    const end = subTimeToSeconds(head[format.indexOf('end')]);
    if (!(end > start)) return;

    const mv = MOVE_RE.exec(rawText);
    const ps = POS_RE.exec(rawText);
    let ev = null;
    if (mv) {
      ev = { start, end, scroll: true, x1: +mv[1], y1: +mv[2], x2: +mv[3], y2: +mv[4] };
    } else if (ps) {
      ev = { start, end, scroll: false, x1: +ps[1], y1: +ps[2], x2: +ps[1], y2: +ps[2] };
    }
    if (!ev) return; // 无定位标签的不渲染
    ev.text = unescapeText(rawText);
    if (ev.text.trim() === '') return;
    events.push(ev);
  });

  events.sort((a, b) => a.start - b.start);
  return { playResX, playResY, style, events };
};
