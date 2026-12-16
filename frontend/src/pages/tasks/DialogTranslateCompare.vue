<template>
  <q-dialog v-model="model" transition-show="slide-up" transition-hide="slide-down">
    <q-card class="compare-dialog">
      <q-card-section class="csf-overlay__header">
        <div class="csf-overlay__heading">
          <div class="csf-overlay__title" :title="data?.video_name">{{ getMediaTitle(data?.video_name) }}</div>
          <div class="csf-overlay__hint">{{ hint }}</div>
        </div>
        <q-btn
          label="重新生成 ASS"
          flat
          dense
          class="csf-btn-ghost"
          :loading="regenerating"
          :disable="loading || data === null"
          @click="regenerateAss"
        />
        <q-btn icon="close" flat round dense class="csf-icon-btn--md" v-close-popup title="关闭" />
      </q-card-section>

      <q-separator />

      <q-card-section v-if="warnings.length" class="compare-dialog__warnings">
        <div class="compare-dialog__warnings-head">检测到 {{ warnings.length }} 处质量问题</div>
        <ul class="compare-dialog__warnings-list">
          <li v-for="(w, i) in warnings.slice(0, 50)" :key="i">{{ w.message }}</li>
          <li v-if="warnings.length > 50">… 还有 {{ warnings.length - 50 }} 条</li>
        </ul>
      </q-card-section>

      <q-card-section class="compare-dialog__body">
        <div v-if="loading" class="csf-overlay__empty">{{ loadingText }}</div>
        <div v-else-if="error" class="csf-overlay__empty text-negative">{{ error }}</div>
        <div v-else-if="cues.length === 0" class="csf-overlay__empty">没有可对照的字幕</div>

        <q-virtual-scroll
          v-else
          :items="cues"
          :virtual-scroll-item-size="72"
          :virtual-scroll-slice-ratio-before="4"
          :virtual-scroll-slice-ratio-after="4"
          class="compare-dialog__list"
        >
          <template #default="{ item }">
            <q-item dense class="compare-dialog__row">
              <q-item-section side class="compare-dialog__time">{{ item.start }}</q-item-section>

              <q-item-section class="compare-dialog__source" :title="item.source">{{ item.source }}</q-item-section>

              <q-item-section class="compare-dialog__target" :title="item.target">{{ item.target }}</q-item-section>
            </q-item>
          </template>
        </q-virtual-scroll>
      </q-card-section>
    </q-card>
  </q-dialog>
</template>

<script setup>
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';
import { getMediaTitle } from 'src/utils/common';
import { langName } from 'src/utils/language';

const props = defineProps({
  modelValue: Boolean,
  recordId: Number,
});

const emit = defineEmits(['update:modelValue']);

const model = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val),
});

const POLL_INTERVAL = 3000;
const MAX_POLL = 120;

const loading = ref(false);
const regenerating = ref(false);
const loadingText = ref('正在加载…');
const error = ref('');
const data = ref(null);

const cues = computed(() => data.value?.cues ?? []);
const warnings = computed(() => data.value?.warnings ?? []);

const hint = computed(() => {
  if (data.value === null) {
    return '';
  }
  return `${langName(data.value.source_lang)} → ${langName(data.value.target_lang)} · 共 ${cues.value.length} 条`;
});

const sleep = (ms) =>
  new Promise((resolve) => {
    setTimeout(resolve, ms);
  });

// 旧记录没有源字幕缓存，后端要先把字幕轨从视频里导出来，这一步可能长达几分钟
const fetchCompare = async (id) => {
  const [res, err] = await LibraryApi.getTaskCompare(id);

  if (err !== null) {
    error.value = `加载失败：${err.message}`;
    return true;
  }
  if (res.status === 'preparing') {
    loadingText.value = '正在从视频里导出源字幕，首次查看需要等一会儿…';
    return false;
  }

  data.value = res;
  return true;
};

const regenerateAss = async () => {
  if (!props.recordId) {
    return;
  }

  regenerating.value = true;
  const [, err] = await LibraryApi.regenerateTaskAss(props.recordId);
  regenerating.value = false;

  if (err !== null) {
    SystemMessage.error(err.message);
    return;
  }

  SystemMessage.success('已重新生成 ASS');
  await fetchCompare(props.recordId);
};

// 弹层关闭、切换记录或组件卸载时递增，旧轮询看到 token 变化就退出
let pollToken = 0;

const pollCompare = async (id, attempt, token) => {
  if (token !== pollToken) {
    return;
  }
  const finished = await fetchCompare(id);
  if (finished || attempt >= MAX_POLL || token !== pollToken) {
    return;
  }
  await sleep(POLL_INTERVAL);
  await pollCompare(id, attempt + 1, token);
};

onBeforeUnmount(() => {
  pollToken += 1;
});

watch(
  () => [props.modelValue, props.recordId],
  async ([visible, id]) => {
    pollToken += 1;
    const token = pollToken;
    if (visible !== true || !id) {
      return;
    }

    loading.value = true;
    loadingText.value = '正在加载…';
    error.value = '';
    data.value = null;

    await pollCompare(id, 0, token);

    if (token !== pollToken) {
      return;
    }

    loading.value = false;

    if (data.value === null && error.value === '') {
      error.value = '源字幕导出超时，请稍后重试';
    }
  },
  { immediate: true }
);
</script>

<style scoped lang="scss">
/* 头部和空状态复用 app.scss 的浮层共享规范，这里只放居中弹窗尺寸和对照表行样式 */

/* Quasar 给非全屏弹层加了 max-width: 560px（.q-dialog__inner--minimized > div），
   选择器带上 .q-dialog__inner 才压得过它 */
.q-dialog__inner .compare-dialog {
  display: flex;
  flex-direction: column;
  width: min(96vw, 1000px);
  max-width: min(96vw, 1000px);
  max-height: 92vh;
}

/* 头部固定，只有对照列表滚动；body 用固定高度（不随卡片撑高）、列表 height:100%，确保虚拟滚动稳定 */
.compare-dialog__body {
  flex: 0 1 auto;
  min-height: 0;
  height: min(70vh, 640px);
  padding: 0;
}

/* 质量问题条带在条目上方，独立于 body，限高可滚，不参与列表高度 */
.compare-dialog__warnings {
  flex: 0 0 auto;
  max-height: 30vh;
  overflow-y: auto;
  padding: var(--csf-space-2) var(--csf-space-5);
  border-bottom: 1px solid var(--csf-border-subtle, rgba(0, 0, 0, 0.08));
  background: var(--csf-warning-bg, rgba(255, 193, 7, 0.08));
}

.compare-dialog__warnings-head {
  font-size: 12px;
  font-weight: 600;
  color: var(--csf-warning, #b26a00);
  margin-bottom: var(--csf-space-1);
}

.compare-dialog__warnings-list {
  margin: 0;
  padding-left: 1.1em;
  font-size: 12px;
  line-height: 1.5;
  color: var(--csf-text-secondary);
}

.compare-dialog__list {
  height: 100%;
}

/* 固定行高：与 q-virtual-scroll item-size(72) 一致，消除变高行测量抖动 */
.compare-dialog__row {
  height: 72px;
  box-sizing: border-box;
  align-items: center;
  padding: 0 var(--csf-space-5);
  border-bottom: 1px solid var(--csf-border-subtle, rgba(0, 0, 0, 0.08));
  overflow: hidden;
}

.compare-dialog__time {
  width: 96px;
  font-size: 12px;
  color: var(--csf-text-subtle);
  white-space: nowrap;
}

/* 超出按行截断（省略号），完整内容看 :title 悬浮 */
.compare-dialog__source,
.compare-dialog__target {
  font-size: 13px;
  line-height: 1.5;
  word-break: break-word;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
}

.compare-dialog__source {
  color: var(--csf-text-secondary);
}

.compare-dialog__target {
  color: var(--csf-text);
}

/* 手机：底部浮层形态，满宽贴底；三列并排会把每列压到几个字，改成时间 / 原文 / 译文各占一行 */
@media (max-width: 599px) {
  .q-dialog__inner > .compare-dialog {
    position: fixed;
    inset: auto 0 0;
    width: 100vw;
    max-width: 100vw;
    /* 顶部留出约 56px 页面，长内容在浮层内滚动 */
    max-height: calc(100dvh - 56px);
    border-bottom: 0;
    border-radius: var(--csf-radius-lg) var(--csf-radius-lg) 0 0;
  }

  /* 虚拟滚动需要确定的容器高度；卡片再有 max-height 兜底 */
  .compare-dialog__body {
    flex: 1 1 auto;
    height: calc(100vh - 200px);
    height: calc(100dvh - 200px);
    min-height: 0;
    padding-bottom: env(safe-area-inset-bottom);
  }

  .compare-dialog__row {
    flex-wrap: wrap;
    align-items: flex-start;
    height: 72px;
    padding: var(--csf-space-1) var(--csf-space-4);
  }

  .compare-dialog__time {
    flex: 0 0 100%;
    width: 100%;
    padding-right: 0;
  }

  /* 三层堆叠各截 1 行，塞进固定 72px */
  .compare-dialog__source,
  .compare-dialog__target {
    flex: 0 0 100%;
    max-width: 100%;
    margin-left: 0;
    -webkit-line-clamp: 1;
  }
}
</style>
