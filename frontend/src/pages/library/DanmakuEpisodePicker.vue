<template>
  <q-dialog
    v-model="model"
    :position="isMobile ? undefined : 'left'"
    :transition-show="isMobile ? 'slide-up' : undefined"
    :transition-hide="isMobile ? 'slide-down' : undefined"
    class="csf-drawer-root"
  >
    <q-card class="csf-drawer csf-sheet">
      <q-card-section class="csf-overlay__header">
        <div class="csf-overlay__heading">
          <div class="csf-overlay__title">{{ title }}</div>
          <div class="csf-overlay__hint">共 {{ episodes.length }} 集 · {{ siteName }}</div>
        </div>
        <q-btn icon="close" flat round dense class="csf-icon-btn--md" v-close-popup title="关闭" />
      </q-card-section>

      <q-separator />

      <q-card-section class="csf-drawer__body">
        <div class="danmaku-picker__bar">
          <span class="danmaku-picker__count">已选 {{ selected.length }} 集</span>
          <q-btn
            icon="download"
            label="下载已选的弹幕"
            color="primary"
            flat
            no-caps
            class="csf-btn-soft"
            :disable="selected.length === 0 || submitting"
            :loading="submitting"
            @click="submit"
          />
        </div>

        <q-list separator class="csf-drawer-list">
          <q-item v-for="item in episodes" :key="item.video_f_path" class="csf-drawer-row">
            <q-item-section class="csf-drawer-row__main">
              <div class="csf-drawer-row__title">
                第 {{ pad2(item.episode) }} 集
                <span v-if="item.has_danmaku" class="csf-drawer-group__pill csf-drawer-group__pill--danmaku">
                  外挂弹幕
                </span>
              </div>
            </q-item-section>
            <q-item-section side>
              <q-checkbox v-model="selected" :val="item.video_f_path" dense />
            </q-item-section>
          </q-item>
        </q-list>
      </q-card-section>
    </q-card>
  </q-dialog>
</template>

<script setup>
import { computed, ref, watch } from 'vue';
import { useQuasar } from 'quasar';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';

const props = defineProps({
  modelValue: Boolean,
  title: { type: String, default: '选择剧集' },
  siteName: { type: String, default: '' },
  providerId: String,
  candidateId: String,
  episodes: { type: Array, default: () => [] },
});
const emit = defineEmits(['update:modelValue', 'done']);

const $q = useQuasar();
// 移动端把左侧抽屉换成底部上滑浮层，与其他浮层同一套
const isMobile = computed(() => $q.screen.lt.sm);

const model = computed({
  get: () => props.modelValue,
  set: (v) => emit('update:modelValue', v),
});

const selected = ref([]);
const submitting = ref(false);

watch(model, (v) => {
  if (v) selected.value = [];
});

const pad2 = (n) => String(n ?? 0).padStart(2, '0');

const submit = async () => {
  if (selected.value.length === 0) return;
  submitting.value = true;
  const [data, err] = await LibraryApi.downloadDanmaku({
    provider_id: props.providerId,
    candidate_id: props.candidateId,
    video_f_paths: selected.value,
  });
  submitting.value = false;
  if (err) {
    SystemMessage.error(`下载失败：${err.message}`);
    return;
  }
  const n = data?.task_ids?.length ?? 0;
  SystemMessage.success(`已加入下载队列（${n} 个任务）`);
  emit('done', n);
  model.value = false;
};
</script>

<style scoped lang="scss">
.danmaku-picker__bar {
  /* 吸顶：列表滚动时下载栏固定不随内容滚；--csf-surface 半透明会透底，用不透明底 */
  position: sticky;
  top: 0;
  z-index: 2;
  background: #fff;
  box-shadow: var(--csf-shadow-xs);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--csf-space-3);
  /* 水平内边距与下方剧集行(.csf-drawer-row)一致，使已选计数与集标题左对齐 */
  padding: var(--csf-space-2) var(--csf-space-5);
}

.danmaku-picker__count {
  font-size: 12px;
  color: var(--csf-text-muted);
}

/* 窄屏行内边距收紧到 16px，吸顶栏跟着改，保持「已选计数」与集标题左对齐 */
@media (max-width: 599px) {
  .danmaku-picker__bar {
    padding: var(--csf-space-2) var(--csf-space-4);
  }
}
</style>
