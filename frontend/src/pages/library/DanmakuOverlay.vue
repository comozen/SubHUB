<template>
  <div ref="rootRef" :style="rootStyle"></div>
</template>

<script setup>
import { onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { windowEndIndex, windowStartIndex } from 'src/utils/time-window';

const props = defineProps({
  // parseDanmakuAss 的返回值 { playResX, playResY, style, events }
  parsed: { type: Object, required: true },
  // 返回当前播放秒
  getTime: { type: Function, required: true },
  // movi-player 自定义元素；overlay 挂进它的 shadowRoot，全屏时才可见
  host: { type: Object, default: null },
});

const MAX_ACTIVE = 200;
const DEFAULT_STYLE = { fontSize: 60, alpha: 1, css: '#ffffff' };

// 内联样式：overlay 会挂进 movi 的 shadowRoot，document 的 scoped CSS 进不去
const rootStyle = {
  position: 'absolute',
  inset: '0',
  overflow: 'hidden',
  pointerEvents: 'none',
  zIndex: 3,
};
const ITEM_BASE_CSS =
  'position:absolute;left:0;top:0;white-space:nowrap;font-weight:600;' +
  'text-shadow:0 0 2px rgba(0,0,0,.6);will-change:transform;';

const rootRef = ref(null);
let raf = 0;
let ro = null;
let scaleX = 1;
let scaleY = 1;
let events = [];
let starts = [];
let maxDuration = 0;
let lastTime = -1;
let stamp = 0;
// 正在显示的弹幕节点：事件下标 -> { el, stamp }，节点复用，避免每帧重建 DOM
const activeNodes = new Map();

const rebuildIndex = () => {
  events = props.parsed?.events ?? [];
  starts = events.map((ev) => ev.start);
  maxDuration = events.reduce((max, ev) => Math.max(max, ev.end - ev.start), 0);
};

const currentFontSize = () => {
  const style = props.parsed?.style ?? DEFAULT_STYLE;
  return `${style.fontSize * scaleY}px`;
};

const createNode = (ev) => {
  const style = props.parsed?.style ?? DEFAULT_STYLE;
  const el = document.createElement('span');
  el.textContent = ev.text;
  el.style.cssText = ITEM_BASE_CSS;
  el.style.color = style.css;
  el.style.opacity = String(style.alpha);
  el.style.fontSize = currentFontSize();
  rootRef.value.appendChild(el);
  return { el, stamp: 0 };
};

const clearNodes = () => {
  activeNodes.forEach((node) => node.el.remove());
  activeNodes.clear();
};

const measure = () => {
  const el = rootRef.value;
  if (!el) return;
  scaleX = el.clientWidth / (props.parsed?.playResX || 1920);
  scaleY = el.clientHeight / (props.parsed?.playResY || 1080);
  const fontSize = currentFontSize();
  activeNodes.forEach((node) => {
    node.el.style.fontSize = fontSize;
  });
};

const frame = () => {
  raf = requestAnimationFrame(frame);
  const t = props.getTime();
  // 暂停时时间不变，本帧没有任何节点需要更新
  if (t === lastTime) return;
  lastTime = t;

  // 只有 start 落在 [t - maxDuration, t] 的事件才可能正在显示
  const from = windowStartIndex(starts, t - maxDuration);
  const to = windowEndIndex(starts, t);
  stamp += 1;

  let count = 0;
  for (let i = from; i < to && count < MAX_ACTIVE; i += 1) {
    const ev = events[i];
    if (t < ev.end) {
      count += 1;

      let node = activeNodes.get(i);
      if (!node) {
        node = createNode(ev);
        activeNodes.set(i, node);
      }
      node.stamp = stamp;

      let x = ev.x1;
      let y = ev.y1;
      if (ev.scroll) {
        const p = (t - ev.start) / (ev.end - ev.start);
        x = ev.x1 + (ev.x2 - ev.x1) * p;
        y = ev.y1 + (ev.y2 - ev.y1) * p;
      }
      node.el.style.transform = `translate(${x * scaleX}px, ${y * scaleY}px)`;
    }
  }

  // 本帧没被标记的节点已经播完或滑出窗口
  if (activeNodes.size > count) {
    activeNodes.forEach((node, key) => {
      if (node.stamp !== stamp) {
        node.el.remove();
        activeNodes.delete(key);
      }
    });
  }
};

// 挂进 movi 自定义元素的 shadowRoot：全屏元素是该元素本体，overlay 在其内才全屏可见
const reparent = () => {
  const target = props.host?.shadowRoot;
  const el = rootRef.value;
  if (target && el && el.parentNode !== target) {
    target.appendChild(el);
  }
  measure();
};

onMounted(() => {
  rebuildIndex();
  reparent();
  ro = new ResizeObserver(measure);
  if (rootRef.value) ro.observe(rootRef.value);
  raf = requestAnimationFrame(frame);
});

watch(() => props.host, reparent);

watch(
  () => props.parsed,
  () => {
    rebuildIndex();
    clearNodes();
    lastTime = -1;
    measure();
  }
);

onBeforeUnmount(() => {
  cancelAnimationFrame(raf);
  ro?.disconnect();
  clearNodes();
  rootRef.value?.remove();
});
</script>
