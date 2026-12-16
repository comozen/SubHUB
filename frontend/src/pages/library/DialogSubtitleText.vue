<template>
  <q-dialog v-model="model" transition-show="slide-up" transition-hide="slide-down">
    <q-card class="sub-text-preview">
      <q-card-section class="csf-overlay__header">
        <div class="csf-overlay__heading">
          <div class="csf-overlay__title">字幕预览</div>
          <div class="csf-overlay__hint" :title="fileName">{{ fileName }}</div>
        </div>
        <q-btn icon="close" flat round dense class="csf-icon-btn--md" v-close-popup title="关闭" />
      </q-card-section>

      <q-separator />

      <q-card-section class="sub-text-preview__body">
        <div v-if="loading" class="text-muted">正在加载…</div>
        <div v-else-if="error" class="text-negative">{{ error }}</div>
        <div v-else-if="cues.length === 0" class="text-muted">没有解析到字幕内容</div>

        <q-virtual-scroll v-else :items="cues" separator class="sub-text-preview__list">
          <template #default="{ item }">
            <q-item dense>
              <q-item-section side class="sub-text-preview__time">{{ item.start }} → {{ item.end }}</q-item-section>
              <q-item-section class="sub-text-preview__text">{{ item.text }}</q-item-section>
            </q-item>
          </template>
        </q-virtual-scroll>
      </q-card-section>
    </q-card>
  </q-dialog>
</template>

<script setup>
import { computed, ref, watch } from 'vue';
import { getUrl } from 'pages/library/use-library';
import { decodeSubtitle, parseSubtitle } from 'src/utils/subtitle';
import { fileNameFromUrl } from 'src/utils/common';

const props = defineProps({
  modelValue: Boolean,
  url: String,
  name: String,
});

const emit = defineEmits(['update:modelValue']);

const model = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val),
});

const loading = ref(false);
const error = ref('');
const cues = ref([]);

const fileName = computed(() => props.name ?? fileNameFromUrl(props.url));

watch(
  () => [props.modelValue, props.url],
  async ([visible, url]) => {
    if (visible !== true) {
      return;
    }

    loading.value = true;
    error.value = '';
    cues.value = [];

    try {
      if (url) {
        const res = await fetch(getUrl(url), { cache: 'no-store' });
        if (res.ok === false) {
          throw new Error(`HTTP ${res.status}`);
        }
        cues.value = parseSubtitle(decodeSubtitle(await res.arrayBuffer()), fileName.value);
      }
    } catch (e) {
      error.value = `字幕加载失败：${e.message}`;
    } finally {
      loading.value = false;
    }
  },
  { immediate: true }
);
</script>

<style scoped lang="scss">
.sub-text-preview {
  width: min(92vw, 720px);
  /* Quasar 给非全屏弹层加了 max-width: 560px，不带 .q-dialog__inner 的 scoped 规则压不过它 */
  max-width: min(92vw, 720px);
}

.sub-text-preview__body {
  height: min(60vh, 520px);
  padding: 0;
}

.sub-text-preview__list {
  height: 100%;
}

.sub-text-preview__time {
  width: 190px;
  font-size: 12px;
  color: var(--csf-text-subtle);
  white-space: nowrap;
}

.sub-text-preview__text {
  font-size: 13px;
  line-height: 1.6;
  color: var(--csf-text);
  white-space: pre-wrap;
  word-break: break-word;
}

/* 手机 / 触屏平板：底部浮层形态，满宽贴底 */
@media (max-width: 599px), (pointer: coarse) and (max-width: 899px) {
  .q-dialog__inner > .sub-text-preview {
    position: fixed;
    inset: auto 0 0;
    display: flex;
    flex-direction: column;
    width: 100vw;
    max-width: 100vw;
    /* 顶部留出约 56px 页面，长内容在浮层内滚动 */
    max-height: calc(100dvh - 56px);
    border-bottom: 0;
    border-radius: var(--csf-radius-lg) var(--csf-radius-lg) 0 0;
    overflow: hidden;
  }

  /* 虚拟滚动需要确定的容器高度；卡片再有 max-height 兜底 */
  .sub-text-preview__body {
    flex: 1 1 auto;
    height: calc(100vh - 200px);
    height: calc(100dvh - 200px);
    min-height: 0;
    padding-bottom: env(safe-area-inset-bottom);
  }

  /* 时间列独占一行，正文跟着占满整行，避免 190px 时间列把文字压窄 */
  .sub-text-preview__list .q-item {
    flex-wrap: wrap;
    padding: var(--csf-space-2) var(--csf-space-4);
  }

  .sub-text-preview__time {
    flex: 0 0 100%;
    width: 100%;
  }

  /* 正文的 flex 基准是 0，不显式给整行宽度就会和时间列挤在同一行、被压成竖排 */
  .sub-text-preview__text {
    flex: 1 1 100%;
  }
}
</style>
