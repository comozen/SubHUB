<template>
  <q-page class="page-shell task-list">
    <div v-if="showEmpty" class="task-list__empty">
      {{ isSearching ? '没有匹配的任务。' : '还没有任务。翻译内封字幕、校准外挂字幕时间轴后都会出现在这里。' }}
    </div>

    <q-list v-else separator class="task-list__items app-surface app-surface--no-blur">
      <q-item v-for="task in filteredTasks" :key="task.id" class="task-list__item">
        <q-item-section avatar class="task-list__poster-wrap">
          <q-img
            v-if="task.poster_url"
            :src="getUrl(task.poster_thumb_url || task.poster_url)"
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

            <div v-else-if="task.status === 'skipped'" class="task-list__status task-list__status--skipped">
              <q-icon name="info_outline" size="16px" />
              <span>{{ task.result_message || '未落盘' }}</span>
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
              v-if="isRunning(task) && task.kind !== 'danmaku'"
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
              v-else-if="!isRunning(task)"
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
      <!-- 加载行放在列表卡片内部：有更多时整行可点，全部加载完给一行收尾文案 -->
      <q-item v-if="canLoadMore" clickable class="task-list__more" @click="loadMore">
        <q-item-section class="task-list__more-section">
          <q-spinner v-if="loadingMoreNow" size="16px" />
          <q-icon v-else name="expand_more" size="18px" />
          <span>加载更多任务</span>
        </q-item-section>
      </q-item>

      <q-item v-else class="task-list__more task-list__more--end">
        <q-item-section class="task-list__more-section">已显示全部 {{ filteredTasks.length }} 个任务</q-item-section>
      </q-item>
    </q-list>

    <q-btn
      class="task-list__cleanup"
      icon="cleaning_services"
      color="primary"
      round
      :loading="cleaning"
      title="清理失效任务"
      aria-label="清理失效任务"
      @click="confirmCleanup"
    >
      <template #loading>
        <q-spinner />
      </template>
    </q-btn>

    <dialog-translate-compare v-model="showCompare" :record-id="compareId" />
  </q-page>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useQuasar } from 'quasar';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';
import { langName } from 'src/utils/language';
import { getUrl } from 'pages/library/use-library';
import { pageSearchState } from 'src/store/pageSearchState';
import DialogTranslateCompare from 'pages/tasks/DialogTranslateCompare';

const $q = useQuasar();

const POLL_INTERVAL = 3000;
// 首屏和“加载更多”的页大小；轮询只取这一页并按 id 合并
const PAGE_SIZE = 30;

const tasks = ref([]);
const loading = ref(false);
const loadingMore = ref(false);
const cleaning = ref(false);
const hasMore = ref(false);

// 搜索结果单独存一份：后端按 keyword 过滤，不受已加载的分页窗口限制，能命中更早的任务
const searchTasks = ref([]);
const searchLoading = ref(false);
const searchHasMore = ref(false);
let searchController = null;

const showCompare = ref(false);
const compareId = ref(0);

let pollTimer = null;
let pollActive = false;
let pollInFlight = false;
let pageHidden = false;
// 赋值在 runPoll 之后，避免和 runPoll 互相提前引用
let scheduleNextPoll = null;

const keyword = computed(() => pageSearchState.tasks ?? '');
const isSearching = computed(() => keyword.value !== '');

const filteredTasks = computed(() => (isSearching.value ? searchTasks.value : tasks.value));
const canLoadMore = computed(() => (isSearching.value ? searchHasMore.value : hasMore.value));
const loadingMoreNow = computed(() => (isSearching.value ? searchLoading.value : loadingMore.value));

const showEmpty = computed(() => {
  if (isSearching.value) {
    return searchLoading.value === false && searchTasks.value.length === 0;
  }
  return loading.value === false && tasks.value.length === 0;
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
  pollActive = false;
  if (pollTimer !== null) {
    clearTimeout(pollTimer);
    pollTimer = null;
  }
};

const hasActiveIn = (list) => list.some((task) => task.status === 'running' || task.status === 'pending');

// 轮询只回活跃任务的这几个字段，其余字段不动已加载的记录
const LIGHT_FIELDS = ['status', 'stage', 'total_cues', 'done_cues', 'batch_size', 'error_message', 'result_message'];

// 上一轮还在跑的任务 id，用来发现「刚结束」的任务
const homeActive = { ids: new Set() };
const searchActive = { ids: new Set() };

// 就地更新：没变的记录保持同一个对象引用，整窗不会重渲染
const patchTasks = (list, patches) => {
  if (patches.length === 0) {
    return list;
  }

  const byId = new Map(patches.map((task) => [task.id, task]));
  let changed = false;
  const next = list.map((task) => {
    const patch = byId.get(task.id);
    if (patch === undefined) {
      return task;
    }

    let dirty = false;
    const updated = { ...task };
    LIGHT_FIELDS.forEach((field) => {
      if (patch[field] !== undefined && patch[field] !== task[field]) {
        updated[field] = patch[field];
        dirty = true;
      }
    });
    if (dirty === false) {
      return task;
    }
    changed = true;
    return updated;
  });

  return changed ? next : list;
};

const fetchActiveTasks = async (keywordValue) => {
  const params = { limit: PAGE_SIZE, light: 1 };
  if (keywordValue !== '') {
    params.keyword = keywordValue;
  }
  const [res, err] = await LibraryApi.getTasks(params);
  if (err !== null) {
    return null;
  }
  return res?.tasks ?? [];
};

// 一轮轮询：只取活跃任务就地更新；出现窗口里没有的新任务、或有任务刚结束时，整窗刷新一次拿完整字段
async function pollWindow(listRef, activeState, keywordValue, refresh) {
  const patches = await fetchActiveTasks(keywordValue);
  if (patches === null) {
    stopPolling();
    return;
  }

  const known = new Set(listRef.value.map((task) => task.id));
  const patchIds = new Set(patches.map((task) => task.id));
  const hasUnknown = patches.some((task) => known.has(task.id) === false);
  const justFinished = [...activeState.ids].some((id) => patchIds.has(id) === false && known.has(id));
  activeState.ids = patchIds;

  if (hasUnknown || justFinished) {
    await refresh();
    return;
  }

  listRef.value = patchTasks(listRef.value, patches);
}

const ensurePolling = () => {
  if (hasActiveIn(tasks.value) === false && hasActiveIn(searchTasks.value) === false) {
    stopPolling();
    return;
  }
  pollActive = true;
  scheduleNextPoll();
};

// 搜索词变化后重新查服务端；清空搜索词时只清结果，不动正常列表窗口
async function runSearch() {
  if (searchController !== null) {
    searchController.abort();
    searchController = null;
  }

  if (isSearching.value === false) {
    searchTasks.value = [];
    searchHasMore.value = false;
    searchLoading.value = false;
    return;
  }

  const controller = new AbortController();
  searchController = controller;
  searchLoading.value = true;
  const [res, err] = await LibraryApi.getTasks(
    { limit: PAGE_SIZE, keyword: keyword.value },
    { signal: controller.signal }
  );
  if (controller.signal.aborted) {
    return;
  }
  searchController = null;
  searchLoading.value = false;

  if (err !== null) {
    SystemMessage.error(err.message);
    return;
  }

  searchTasks.value = res?.tasks ?? [];
  searchHasMore.value = res?.has_more === true;
  ensurePolling();
}

async function load() {
  if (isSearching.value) {
    await runSearch();
    return;
  }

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
  ensurePolling();
}

// 上一轮没结束就不叠新一轮：接口变慢时请求不会堆叠
async function runPoll() {
  pollTimer = null;
  if (pollActive === false || pollInFlight) {
    return;
  }

  pollInFlight = true;
  try {
    if (isSearching.value) {
      await pollWindow(searchTasks, searchActive, keyword.value, runSearch);
    } else {
      await pollWindow(tasks, homeActive, '', load);
    }
  } finally {
    pollInFlight = false;
  }

  if (pollActive === false) {
    return;
  }
  // 两个窗口都没有活跃任务才停
  if (hasActiveIn(tasks.value) === false && hasActiveIn(searchTasks.value) === false) {
    stopPolling();
    return;
  }
  scheduleNextPoll();
}

// 等这一轮结束再排下一轮；页面不可见时不排
scheduleNextPoll = () => {
  if (pollActive === false || pageHidden || pollTimer !== null) {
    return;
  }
  pollTimer = setTimeout(runPoll, POLL_INTERVAL);
};

async function loadMore() {
  if (loadingMoreNow.value) {
    return;
  }

  const list = filteredTasks.value;
  const last = list[list.length - 1];
  if (!last) {
    return;
  }

  const searching = isSearching.value;
  const params = { limit: PAGE_SIZE, before_id: last.id };
  if (searching) {
    params.keyword = keyword.value;
    searchLoading.value = true;
  } else {
    loadingMore.value = true;
  }

  const [res, err] = await LibraryApi.getTasks(params);
  if (searching) {
    searchLoading.value = false;
  } else {
    loadingMore.value = false;
  }

  if (err !== null) {
    SystemMessage.error(err.message);
    return;
  }

  // 轮询可能刚插入了新记录，按 id 去重后再接在尾部
  const seen = new Set(list.map((task) => task.id));
  const older = (res?.tasks ?? []).filter((task) => !seen.has(task.id));
  if (searching) {
    searchTasks.value = searchTasks.value.concat(older);
    searchHasMore.value = res?.has_more === true;
  } else {
    tasks.value = tasks.value.concat(older);
    hasMore.value = res?.has_more === true;
  }
}

const isRunning = (task) => task.status === 'running' || task.status === 'pending';

const confirmCancel = (task) => {
  let message = `确定终止「${task.sub_name || task.video_name}」的时间轴校准吗？字幕文件保持不变。`;
  if (isTranslate(task)) {
    message = `确定终止「${task.video_name}」的翻译吗？已完成的批次会丢弃。`;
  }
  $q.dialog({
    title: `终止${kindLabel(task.kind)}`,
    message,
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

const confirmCleanup = () => {
  $q.dialog({
    title: '清理失效任务',
    message: '将一键清理对应电影目录或剧集季目录已不存在的任务记录，任务记录和缓存的源字幕会一并删除，此操作不可恢复。',
    ok: { flat: true, class: 'csf-btn-soft' },
    cancel: { flat: true, class: 'csf-btn-ghost' },
    persistent: true,
  }).onOk(async () => {
    cleaning.value = true;
    const [res, err] = await LibraryApi.cleanupTasks();
    cleaning.value = false;
    if (err !== null) {
      SystemMessage.error(err.message);
      return;
    }
    const cleaned = res?.cleaned ?? 0;
    SystemMessage.success(cleaned > 0 ? `已清理 ${cleaned} 个失效任务` : '没有需要清理的任务');
    load();
  });
};

const confirmDelete = (task) => {
  $q.dialog({
    title: '删除任务记录',
    html: true,
    message:
      '确定删除这条任务记录吗？<br>' +
      '只移除<strong class="text-negative">任务记录</strong>，字幕/弹幕文件保留在原位置。',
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

watch(keyword, () => {
  runSearch();
  if (isSearching.value === false) {
    // 搜索期间正常列表窗口没有跟着轮询，退出搜索时补一次刷新
    load();
  }
});

const handleVisibilityChange = () => {
  pageHidden = document.visibilityState !== 'visible';
  if (pageHidden) {
    // 页面不可见时暂停轮询，省掉后台标签页的请求
    if (pollTimer !== null) {
      clearTimeout(pollTimer);
      pollTimer = null;
    }
    return;
  }

  // 切回页面：别的标签页或外部 API 可能新建了任务，补一次整窗刷新并恢复轮询
  load();
};

onMounted(() => {
  pageHidden = document.visibilityState !== 'visible';
  document.addEventListener('visibilitychange', handleVisibilityChange);
  load();
});

onBeforeUnmount(() => {
  stopPolling();
  document.removeEventListener('visibilitychange', handleVisibilityChange);
  if (searchController !== null) {
    searchController.abort();
    searchController = null;
  }
});
</script>

<style scoped lang="scss">
/* 清理失效任务改为右下角悬浮圆钮 */
.task-list {
  /* 底部留出圆钮的占位，最后一条任务不被遮住 */
  padding-bottom: calc(var(--csf-page-padding) + 56px);
}

.task-list__cleanup {
  position: fixed;
  right: var(--csf-space-5);
  bottom: var(--csf-space-5);
  z-index: 5;
  width: 48px;
  height: 48px;
  box-shadow: var(--csf-shadow-sm);
}

.task-list__cleanup :deep(.q-icon) {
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

/* 加载更多是列表底部的一行，和任务卡片同一个面，整行可点 */
.task-list__more {
  padding: 0 var(--csf-space-4);
  color: var(--csf-text-muted);
}

.task-list__more-section {
  display: flex;
  flex-direction: row;
  align-items: center;
  justify-content: center;
  gap: var(--csf-space-2);
  min-height: 44px;
  font-size: 13px;
}

.task-list__more--end {
  color: var(--csf-text-subtle);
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

.task-list__status--skipped {
  color: var(--csf-warning-text);
}

/* 窄屏：操作区从右侧 230px 改成整行下移 */
@media (max-width: 599px) {
  .task-list__cleanup {
    right: var(--csf-space-4);
    bottom: calc(var(--csf-space-4) + env(safe-area-inset-bottom));
  }

  /* 任务类型标签（翻译/弹幕/校时）单独一行放在标题上方 */
  .task-list__title-row {
    flex-direction: column;
    align-items: flex-start;
    gap: 4px;
  }

  .task-list__item {
    flex-wrap: wrap;
    /* 海报与右侧文字顶对齐，不随多行文本垂直居中 */
    align-items: flex-start;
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
