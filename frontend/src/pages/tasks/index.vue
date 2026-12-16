<template>
  <q-page class="page-shell task-list">
    <div v-if="loading === false && tasks.length === 0" class="task-list__empty">
      还没有任务。翻译内封字幕、校准外挂字幕时间轴后都会出现在这里。
    </div>

    <q-list v-else separator class="task-list__items app-surface">
      <q-item v-for="task in filteredTasks" :key="task.id" class="task-list__item">
        <q-item-section avatar class="task-list__poster-wrap">
          <q-img
            v-if="task.poster_url"
            :src="getUrl(task.poster_url)"
            class="task-list__poster"
            no-spinner
            fit="cover"
          />
          <div v-else class="task-list__poster task-list__poster--empty">
            <q-icon name="movie" size="18px" />
          </div>
        </q-item-section>

        <q-item-section>
          <div class="task-list__title-row">
            <span class="task-list__kind" :class="`task-list__kind--${task.kind}`">{{ kindLabel(task.kind) }}</span>
            <span class="task-list__name" :title="task.video_name">{{ task.video_name }}</span>
          </div>

          <div class="task-list__meta">
            <template v-if="isTranslate(task)">
              <span>{{ langName(task.source_lang) }} → {{ langName(task.target_lang) }}</span>
              <span>{{ task.cue_count }} 条</span>
              <span>{{ task.model }}</span>
            </template>
            <span v-else-if="task.sub_name" :title="task.sub_f_path">{{ task.sub_name }}</span>
            <span v-if="task.kind === 'danmaku' && task.source_site">{{ task.source_site }}</span>
            <span>{{ formatTime(task.created_at) }}</span>
          </div>

          <div v-if="task.status === 'failed' && task.error_message" class="task-list__error">
            {{ task.error_message }}
          </div>
        </q-item-section>

        <q-item-section side class="task-list__side">
          <div class="task-list__side-row">
            <div v-if="task.status === 'running' || task.status === 'pending'" class="task-list__progress">
              <q-linear-progress
                v-if="isTranslate(task)"
                :value="progressOf(task)"
                size="6px"
                rounded
                color="primary"
              />
              <span v-for="(line, index) in progressLines(task)" :key="index" class="task-list__progress-text">{{
                line
              }}</span>
            </div>

            <div v-else-if="task.status === 'failed'" class="task-list__status task-list__status--failed">
              <q-icon name="error_outline" size="16px" />
              <span>失败</span>
            </div>

            <div v-else-if="task.status === 'cancelled'" class="task-list__status">
              <q-icon name="stop_circle" size="16px" />
              <span>已终止</span>
            </div>

            <div v-else-if="isTranslate(task)" class="task-list__status">
              <q-btn
                class="csf-btn-soft"
                icon="compare"
                label="双语对照"
                flat
                dense
                color="primary"
                @click="openCompare(task.id)"
              />
            </div>

            <div v-else class="task-list__status task-list__status--done">
              <q-icon name="check_circle" size="16px" />
              <span>{{ task.result_message || '已完成' }}</span>
            </div>

            <q-btn
              v-if="isRunning(task)"
              icon="stop_circle"
              flat
              dense
              round
              class="csf-icon-btn--md"
              color="warning"
              title="终止任务"
              @click="confirmCancel(task)"
            />

            <q-btn
              v-else
              icon="delete_outline"
              flat
              dense
              round
              class="csf-icon-btn--md"
              color="negative"
              title="删除这条记录"
              @click="confirmDelete(task)"
            />
          </div>
        </q-item-section>
      </q-item>
    </q-list>

    <div v-if="hasMore" class="task-list__more">
      <q-btn class="csf-btn-ghost" flat label="加载更早的任务" :loading="loadingMore" @click="loadMore" />
    </div>

    <q-btn
      class="task-list__refresh"
      icon="refresh"
      color="primary"
      round
      :loading="loading"
      title="刷新"
      aria-label="刷新任务列表"
      @click="load"
    >
      <template #loading>
        <q-spinner />
      </template>
    </q-btn>

    <dialog-translate-compare v-model="showCompare" :record-id="compareId" />
  </q-page>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { useQuasar } from 'quasar';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';
import { langName } from 'src/utils/language';
import { getUrl } from 'pages/library/use-library';
import { pageSearchState } from 'src/store/pageSearchState';
import DialogTranslateCompare from 'pages/tasks/DialogTranslateCompare';

const $q = useQuasar();

const POLL_INTERVAL = 3000;
// 首屏和“加载更多”的页大小；轮询时按已加载窗口取数，避免冲掉更早的分页
const PAGE_SIZE = 30;

const tasks = ref([]);
const loading = ref(false);
const loadingMore = ref(false);
const hasMore = ref(false);

const showCompare = ref(false);
const compareId = ref(0);

let pollTimer = null;

const filteredTasks = computed(() => {
  if (pageSearchState.tasks === '') {
    return tasks.value;
  }
  const lower = pageSearchState.tasks.toLowerCase();
  return tasks.value.filter((task) => task.video_name.toLowerCase().includes(lower));
});

const isTranslate = (task) => task.kind === 'translate';

const kindLabel = (kind) => {
  if (kind === 'timeline_fix') return '校时';
  if (kind === 'danmaku') return '弹幕';
  return '翻译';
};

const progressOf = (task) => {
  if (!task.total_cues) {
    return 0;
  }
  return task.done_cues / task.total_cues;
};

// 返回多行文案，进度条下方逐行显示
const progressLines = (task) => {
  if (isTranslate(task) === false) {
    if (task.status !== 'running') {
      return ['排队中…'];
    }
    return [task.kind === 'danmaku' ? '下载中…' : '校准中…'];
  }
  // 校时和翻译共用一条串行队列，排在后面的翻译会停留在 pending
  if (task.status === 'pending') {
    return ['排队中…'];
  }
  if (task.stage === 'exporting') {
    return ['正在导出字幕轨…'];
  }
  if (task.stage === 'analyzing') {
    return ['正在分析角色与术语…'];
  }
  if (task.stage === 'writing') {
    return ['正在写入字幕文件…'];
  }
  if (task.stage === 'translating' && task.batch_size > 0) {
    const totalBatches = Math.ceil(task.total_cues / task.batch_size);
    const doneBatches = Math.ceil(task.done_cues / task.batch_size);
    // done_cues 只在整批完成后更新，已完成 N 批说明正在跑第 N+1 批
    const currentBatch = Math.min(doneBatches + 1, totalBatches);
    return [`翻译中 第 ${currentBatch}/${totalBatches} 批`, `${task.done_cues}/${task.total_cues} 条`];
  }
  return ['准备中…'];
};

const stopPolling = () => {
  if (pollTimer !== null) {
    clearInterval(pollTimer);
    pollTimer = null;
  }
};

async function load() {
  loading.value = true;
  const limit = Math.max(PAGE_SIZE, tasks.value.length);
  const [res, err] = await LibraryApi.getTasks({ limit });
  loading.value = false;

  if (err !== null) {
    SystemMessage.error(err.message);
    stopPolling();
    return;
  }

  tasks.value = res?.tasks ?? [];
  hasMore.value = res?.has_more === true;

  const hasActive = tasks.value.some((task) => task.status === 'running' || task.status === 'pending');
  if (hasActive && pollTimer === null) {
    pollTimer = setInterval(load, POLL_INTERVAL);
  } else if (hasActive === false) {
    stopPolling();
  }
}

async function loadMore() {
  const last = tasks.value[tasks.value.length - 1];
  if (!last) {
    return;
  }
  loadingMore.value = true;
  const [res, err] = await LibraryApi.getTasks({ limit: PAGE_SIZE, before_id: last.id });
  loadingMore.value = false;

  if (err !== null) {
    SystemMessage.error(err.message);
    return;
  }

  // 轮询可能刚插入了新记录，按 id 去重后再接在尾部
  const seen = new Set(tasks.value.map((task) => task.id));
  const older = (res?.tasks ?? []).filter((task) => !seen.has(task.id));
  tasks.value = tasks.value.concat(older);
  hasMore.value = res?.has_more === true;
}

const isRunning = (task) => task.status === 'running' || task.status === 'pending';

const confirmCancel = (task) => {
  const translate = isTranslate(task);
  $q.dialog({
    title: translate ? '终止翻译' : '终止校时',
    message: translate
      ? `确定终止「${task.video_name}」的翻译吗？已完成的批次会丢弃。`
      : `确定终止「${task.sub_name || task.video_name}」的时间轴校准吗？字幕文件保持不变。`,
    ok: { flat: true, class: 'csf-btn-soft' },
    cancel: { flat: true, class: 'csf-btn-ghost' },
    persistent: true,
  }).onOk(async () => {
    const [, err] = await LibraryApi.cancelTask(task.id);
    if (err !== null) {
      SystemMessage.error(err.message);
      return;
    }
    SystemMessage.success('已终止');
    load();
  });
};

const openCompare = (id) => {
  compareId.value = id;
  showCompare.value = true;
};

const confirmDelete = (task) => {
  const translate = isTranslate(task);
  $q.dialog({
    title: translate ? '删除翻译记录' : '删除校时记录',
    html: true,
    message: translate
      ? '确定删除这条翻译记录吗？<br>' +
        '<strong class="text-negative">记录</strong>和缓存的<strong class="text-negative">源字幕</strong>会一并删除，译文文件保留在原位置。'
      : '确定删除这条校时记录吗？<br>' +
        '只移除<strong class="text-negative">任务记录</strong>，字幕文件保留在原位置。',
    ok: { flat: true, class: 'csf-btn-soft' },
    cancel: { flat: true, class: 'csf-btn-ghost' },
    persistent: true,
  }).onOk(async () => {
    const [, err] = await LibraryApi.deleteTask(task.id);
    if (err !== null) {
      SystemMessage.error(err.message);
      return;
    }
    SystemMessage.success('记录已删除');
    load();
  });
};

const formatTime = (value) => {
  if (!value) {
    return '-';
  }
  return new Date(value).toLocaleString('zh-CN', { hour12: false });
};

onMounted(load);
onBeforeUnmount(stopPolling);
</script>

<style scoped lang="scss">
/* 刷新改为右下角悬浮圆钮 */
.task-list {
  /* 底部留出圆钮的占位，最后一条任务不被遮住 */
  padding-bottom: calc(var(--csf-page-padding) + 56px);
}

.task-list__refresh {
  position: fixed;
  right: var(--csf-space-5);
  bottom: var(--csf-space-5);
  z-index: 5;
  width: 48px;
  height: 48px;
  box-shadow: var(--csf-shadow-sm);
}

.task-list__refresh :deep(.q-icon) {
  font-size: 22px;
}

.task-list__empty {
  margin-top: var(--csf-space-4);
  font-size: 13px;
  color: var(--csf-text-muted);
}

.task-list__items {
  border-radius: var(--csf-radius-md);
}

.task-list__more {
  display: flex;
  justify-content: center;
  margin-top: var(--csf-space-3);
}

.task-list__item {
  padding: var(--csf-space-3) var(--csf-space-4);
}

.task-list__poster-wrap {
  min-width: 44px;
  padding-right: var(--csf-space-3);
}

.task-list__poster {
  width: 44px;
  height: 64px;
  border-radius: var(--csf-radius-xs);
  background: var(--csf-bg-muted);
}

.task-list__poster--empty {
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--csf-text-subtle);
}

.task-list__title-row {
  display: flex;
  align-items: center;
  gap: var(--csf-space-2);
  min-width: 0;
}

.task-list__kind {
  flex: 0 0 auto;
  padding: 0 var(--csf-space-2);
  border-radius: var(--csf-radius-xs);
  font-size: 11px;
  line-height: 18px;
  font-weight: 600;
  background: var(--csf-bg-muted);
  color: var(--csf-text-muted);
}

.task-list__kind--translate {
  background: var(--csf-primary-soft);
  color: var(--csf-primary);
}

.task-list__kind--timeline_fix {
  background: var(--csf-purple-chip);
  color: var(--csf-purple-text);
}

.task-list__kind--danmaku {
  background: var(--csf-warning-chip);
  color: var(--csf-warning-text);
}

.task-list__name {
  font-size: 14px;
  font-weight: 600;
  line-height: 1.5;
  color: var(--csf-text);
  word-break: break-all;
}

.task-list__meta {
  display: flex;
  flex-wrap: wrap;
  gap: var(--csf-space-1) var(--csf-space-3);
  margin-top: var(--csf-space-1);
  font-size: 12px;
  line-height: 1.5;
  color: var(--csf-text-muted);
}

.task-list__error {
  margin-top: var(--csf-space-2);
  font-size: 12px;
  line-height: 1.5;
  color: var(--csf-negative);
  word-break: break-all;
}

.task-list__side {
  min-width: 230px;
}

.task-list__side-row {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: var(--csf-space-2);
}

.task-list__progress {
  display: grid;
  gap: var(--csf-space-1);
  width: 180px;
}

.task-list__progress-text {
  font-size: 12px;
  color: var(--csf-text-muted);
  text-align: right;
}

.task-list__status {
  display: inline-flex;
  align-items: center;
  gap: var(--csf-space-1);
  font-size: 12px;
  font-weight: 600;
}

.task-list__status--failed {
  color: var(--csf-negative);
}

.task-list__status--done {
  color: var(--csf-success-text);
}

/* 窄屏：操作区从右侧 230px 改成整行下移 */
@media (max-width: 599px) {
  .task-list__refresh {
    right: var(--csf-space-4);
    bottom: calc(var(--csf-space-4) + env(safe-area-inset-bottom));
  }

  .task-list__item {
    flex-wrap: wrap;
    padding: var(--csf-space-3);
  }

  /* 下移后和正文左对齐：海报 44px + 间距 */
  .task-list__item .task-list__side {
    flex: 0 0 100%;
    width: 100%;
    min-width: 0;
    margin-top: var(--csf-space-2);
    padding-right: 0;
    padding-left: calc(44px + var(--csf-space-3));
  }

  .task-list__side-row {
    justify-content: space-between;
  }

  .task-list__progress {
    flex: 1 1 auto;
    width: auto;
  }

  .task-list__progress-text {
    text-align: left;
  }
}
</style>
