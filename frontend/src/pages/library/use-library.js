import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';
import config from 'src/config';
import { ensureSettings } from 'pages/settings/use-settings';

export const getUrl = (basePath) => config.BACKEND_URL + basePath.replace(/\\/g, '/');

// 列表拉取时一次性算好搜索用的小写名，搜索时不再逐键重算
export const movies = ref([]);
export const tvs = ref([]);

// 主列表每次重新拉取后递增，预拉明细的卡片据此失效重拉（如更新媒体库完成后）
export const libraryListVersion = ref(0);

// 卡片缓存（海报 + 字幕标记）还在后台预热：此时列表不下发卡片数据，卡片等重拉列表，不做逐卡回退
export const cardCacheWarming = ref(false);

// 首屏列表还没回来时为 true，页面据此不显示「媒体库为空」
export const libraryListLoading = ref(true);

export const libraryRefreshStatus = ref(null);
export const subtitleUploadList = ref([]);
export const timelineFixTasks = ref([]);

export const refreshCacheLoading = computed(() => libraryRefreshStatus.value === 'running');

const sleep = (ms) =>
  new Promise((resolve) => {
    setTimeout(resolve, ms);
  });

export const getLibraryRefreshStatus = async () => {
  const [res, err] = await LibraryApi.getRefreshStatus();
  if (err !== null) {
    return false;
  }
  libraryRefreshStatus.value = res.status;
  return true;
};

let listController = null;

// 预热未完成时按退避重拉列表，预热完成后卡片直接用列表数据
const WARM_UP_RETRY_MS = [2000, 4000, 8000];
let warmUpTimer = null;
let warmUpAttempt = 0;
// 有页面挂载时才算数，页面切走后不再为预热反复拉列表
let warmUpOwners = 0;
// 定时器只认这个入口，赋值在 getLibraryList 之后，避免两者互相提前引用
let reloadList = null;

const scheduleWarmUpRefresh = () => {
  clearTimeout(warmUpTimer);
  if (warmUpOwners === 0 || cardCacheWarming.value === false) {
    warmUpAttempt = 0;
    return;
  }
  const delay = WARM_UP_RETRY_MS[Math.min(warmUpAttempt, WARM_UP_RETRY_MS.length - 1)];
  warmUpAttempt += 1;
  warmUpTimer = setTimeout(() => {
    reloadList();
  }, delay);
};

export const getLibraryList = async () => {
  // 重新拉列表时取消上一次还没回来的请求：旧结果不会覆盖新结果，也不白占连接
  if (listController !== null) {
    listController.abort();
  }
  listController = new AbortController();
  const controller = listController;
  libraryListLoading.value = true;

  const [res, err] = await LibraryApi.getList({ signal: controller.signal });
  if (controller.signal.aborted) {
    // 被更新的请求接管，loading 状态由它收尾
    return;
  }
  libraryListLoading.value = false;

  if (err !== null) {
    SystemMessage.error(err.message);
  } else {
    movies.value = res.movie_infos_v2.map((movie) => ({
      ...movie,
      searchKey: movie.name.toLowerCase(),
    }));
    tvs.value = res.season_infos_v2.map((tv) => ({
      ...tv,
      searchKey: tv.name.toLowerCase(),
    }));
    cardCacheWarming.value = res.card_cache_warming === true;
    libraryListVersion.value += 1;
  }

  scheduleWarmUpRefresh();
};

reloadList = getLibraryList;

const pollRefreshStatusOnce = async () => {
  await sleep(1000);
  return getLibraryRefreshStatus();
};

// 路由切走或重新发起刷新时递增，旧轮询看到 token 变化就退出
let refreshStatusPollToken = 0;

export const stopLibraryStatusPolling = () => {
  refreshStatusPollToken += 1;
};

export const checkLibraryRefreshStatus = async () => {
  refreshStatusPollToken += 1;
  const token = refreshStatusPollToken;
  libraryRefreshStatus.value = null;

  // 接口失败（比如掉登录）就不再轮询，重新登录后页面会重新拉列表
  if ((await getLibraryRefreshStatus()) === false || token !== refreshStatusPollToken) {
    return;
  }

  while (libraryRefreshStatus.value === 'running') {
    // eslint-disable-next-line no-await-in-loop
    if ((await pollRefreshStatusOnce()) === false) {
      return;
    }
    if (token !== refreshStatusPollToken) {
      return;
    }
  }

  await getLibraryList();
};

export const refreshLibrary = async () => {
  const [, err] = await LibraryApi.refreshLibrary();
  if (err !== null) {
    SystemMessage.error(err.message);
  } else {
    await checkLibraryRefreshStatus();
    SystemMessage.success('媒体库已更新');
  }
};

export const getSubtitleUploadList = async () => {
  const [res, err] = await LibraryApi.getSubTitleQueueList();
  if (err !== null) {
    return false;
  }
  subtitleUploadList.value = res.jobs;
  return true;
};

export const getTimelineFixTasks = async () => {
  // 校时状态只看最近一页的校时任务，不需要把任务列表全量拉下来
  const [res, err] = await LibraryApi.getTasks({ limit: 100, kind: 'timeline_fix' });
  if (err !== null) {
    return false;
  }
  timelineFixTasks.value = res?.tasks ?? [];
  return true;
};

export const getTimelineFixStatus = ({ videoPath, subPath }) => {
  // 列表按 id 倒序，命中的是这条字幕最新一次任务
  const task = timelineFixTasks.value.find((item) => item.video_f_path === videoPath && item.sub_f_path === subPath);
  if (!task) {
    return '';
  }
  if (task.status === 'pending' || task.status === 'running') {
    return 'pending';
  }
  if (task.status === 'cancelled') {
    return '';
  }
  return task.status === 'done' ? 'done' : 'failed';
};

const waitForTimelineFixResult = async ({ taskId, deadline }) => {
  if (Date.now() >= deadline) {
    return { status: 'timeout', message: '' };
  }

  await sleep(1500);
  await getTimelineFixTasks();

  const task = timelineFixTasks.value.find((item) => item.id === taskId);
  if (!task) {
    return { status: 'failed', message: '任务记录已被删除' };
  }
  if (task.status === 'pending' || task.status === 'running') {
    return waitForTimelineFixResult({ taskId, deadline });
  }
  if (task.status === 'done') {
    return { status: 'done', message: task.result_message ?? '' };
  }
  if (task.status === 'cancelled') {
    return { status: 'cancelled', message: '' };
  }
  return { status: 'failed', message: task.error_message || '任务已终止' };
};

const ACTIVE_POLL_MS = 5000;
const IDLE_POLL_MS = 30000;

// 队列和校时任务都空闲时退避到 30s，有任务在跑时回到 5s
const hasActiveQueueWork = () =>
  subtitleUploadList.value.length > 0 ||
  timelineFixTasks.value.some((task) => task.status === 'pending' || task.status === 'running');

export const useLibrary = () => {
  ensureSettings();

  let queuePollTimer = null;
  let queuePollStopped = false;
  const scheduleQueuePoll = (delay) => {
    queuePollTimer = setTimeout(async () => {
      await Promise.all([getSubtitleUploadList(), getTimelineFixTasks()]);
      if (queuePollStopped) {
        return;
      }
      scheduleQueuePoll(hasActiveQueueWork() ? ACTIVE_POLL_MS : IDLE_POLL_MS);
    }, delay);
  };

  onMounted(() => {
    warmUpOwners += 1;
    getLibraryList();
    getLibraryRefreshStatus();
    getSubtitleUploadList();
    getTimelineFixTasks();
    checkLibraryRefreshStatus();
    scheduleQueuePoll(ACTIVE_POLL_MS);
  });

  onBeforeUnmount(() => {
    queuePollStopped = true;
    clearTimeout(queuePollTimer);
    stopLibraryStatusPolling();
    // 电影页和剧集页共用同一份列表，最后一个页面卸载才停掉预热重拉
    warmUpOwners = Math.max(0, warmUpOwners - 1);
    if (warmUpOwners === 0) {
      clearTimeout(warmUpTimer);
      warmUpTimer = null;
    }
  });

  return {
    movies,
    tvs,
    refreshLibrary,
    refreshCacheLoading,
  };
};

export const doFixSubtitleTimeline = async ({ videoPath, subPath }) => {
  const [res, err] = await LibraryApi.fixSubtitleTimeline({
    video_f_path: videoPath,
    sub_f_path: subPath,
  });
  if (err !== null) {
    SystemMessage.error(err.message);
    return;
  }

  SystemMessage.info('已加入时间轴校准队列，正在等待处理结果。', {
    timeout: 3000,
  });
  await getTimelineFixTasks();

  const { status, message } = await waitForTimelineFixResult({
    taskId: res.task_id,
    deadline: Date.now() + 120000,
  });

  if (status === 'done') {
    SystemMessage.success(message || '时间轴校准完成。', {
      timeout: 3000,
    });
    await getLibraryList();
    return;
  }

  if (status === 'failed') {
    SystemMessage.error(`时间轴校准失败：${message}`);
    return;
  }

  if (status === 'cancelled') {
    SystemMessage.warn('时间轴校准已终止', {
      timeout: 3000,
    });
    return;
  }

  SystemMessage.warn('时间轴校准结果等待超时，请稍后刷新字幕列表确认。', {
    timeout: 3000,
  });
};
