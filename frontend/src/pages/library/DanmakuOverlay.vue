<template>
  <div ref="rootRef" class="danmaku-overlay">
    <span v-for="item in visible" :key="item.key" class="danmaku-overlay__item" :style="item.style">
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
});

const MAX_ACTIVE = 200;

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

onMounted(() => {
  rebuildIndex();
  measure();
  ro = new ResizeObserver(measure);
  if (rootRef.value) ro.observe(rootRef.value);
  raf = requestAnimationFrame(frame);
});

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
});
</script>

<style scoped lang="scss">
.danmaku-overlay {
  position: absolute;
  inset: 0;
  overflow: hidden;
  pointer-events: none;
  z-index: 3;
}

.danmaku-overlay__item {
  position: absolute;
  left: 0;
  top: 0;
  white-space: nowrap;
  font-weight: 600;
  text-shadow: 0 0 2px rgba(0, 0, 0, 0.6);
  will-change: transform;
}
</style>
