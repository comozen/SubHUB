<template>
  <div ref="rootRef" :style="rootStyle">
    <span v-for="item in visible" :key="item.key" :style="{ ...itemBase, ...item.style }">
      {{ item.text }}
    </span>
  </div>
</template>

<script setup>
import { onBeforeUnmount, onMounted, ref, watch } from 'vue';

const props = defineProps({
  // parseDanmakuAss 的返回值 { playResX, playResY, style, events }
  parsed: { type: Object, required: true },
  // 返回当前播放秒
  getTime: { type: Function, required: true },
  // movi-player 自定义元素；overlay 挂进它的 shadowRoot，全屏时才可见
  host: { type: Object, default: null },
});

const MAX_ACTIVE = 200;

// 内联样式：overlay 会挂进 movi 的 shadowRoot，document 的 scoped CSS 进不去
const rootStyle = {
  position: 'absolute',
  inset: '0',
  overflow: 'hidden',
  pointerEvents: 'none',
  zIndex: 3,
};
const itemBase = {
  position: 'absolute',
  left: '0',
  top: '0',
  whiteSpace: 'nowrap',
  fontWeight: 600,
  textShadow: '0 0 2px rgba(0, 0, 0, 0.6)',
  willChange: 'transform',
};

const rootRef = ref(null);
const visible = ref([]);
let raf = 0;
let ro = null;
let scaleX = 1;
let scaleY = 1;
let indexed = [];

const rebuildIndex = () => {
  indexed = (props.parsed?.events ?? []).map((e, i) => ({ ...e, key: i }));
};

const measure = () => {
  const el = rootRef.value;
  if (!el) return;
  scaleX = el.clientWidth / (props.parsed?.playResX || 1920);
  scaleY = el.clientHeight / (props.parsed?.playResY || 1080);
};

const frame = () => {
  raf = requestAnimationFrame(frame);
  const t = props.getTime();
  const style = props.parsed?.style ?? { fontSize: 60, alpha: 1, css: '#fff' };
  const active = indexed.filter((ev) => t >= ev.start && t < ev.end).slice(0, MAX_ACTIVE);
  visible.value = active.map((ev) => {
    let x = ev.x1;
    let y = ev.y1;
    if (ev.scroll) {
      const p = (t - ev.start) / (ev.end - ev.start);
      x = ev.x1 + (ev.x2 - ev.x1) * p;
      y = ev.y1 + (ev.y2 - ev.y1) * p;
    }
    return {
      key: ev.key,
      text: ev.text,
      style: {
        transform: `translate(${x * scaleX}px, ${y * scaleY}px)`,
        fontSize: `${style.fontSize * scaleY}px`,
        color: style.css,
        opacity: style.alpha,
      },
    };
  });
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
    measure();
    visible.value = [];
  }
);

onBeforeUnmount(() => {
  cancelAnimationFrame(raf);
  ro?.disconnect();
  rootRef.value?.remove();
});
</script>
