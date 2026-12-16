import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';
import config from 'src/config';
import { LocalStorage } from 'quasar';
import { useSettings } from 'pages/settings/use-settings';

export const getUrl = (basePath) => config.BACKEND_URL + basePath.split(/\/|\\/).join('/');

export const coverRule = ref(LocalStorage.getItem('coverRule') ?? 'poster.jpg');

export const originMovies = ref([]);
export const originTvs = ref([]);

// 主列表每次重新拉取后递增，预拉明细的卡片据此失效重拉（如更新媒体库完成后）
export const libraryListVersion = ref(0);

const movies = computed(() =>
  originMovies.value.map((movie) => ({
    ...movie,
  }))
);

const tvs = computed(() =>
  originTvs.value.map((tv) => ({
    ...tv,
  }))
);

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

export const getLibraryList = async () => {
  const [res, err] = await LibraryApi.getList();
  if (err !== null) {
    SystemMessage.error(err.message);
  } else {
    originMovies.value = res.movie_infos_v2;
    originTvs.value = res.season_infos_v2;
    libraryListVersion.value += 1;
  }
};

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

export const useLibrary = () => {
  useSettings();

  const getSubtitleUploadListTimer = setInterval(() => {
    getSubtitleUploadList();
    getTimelineFixTasks();
  }, 5000);

  onMounted(() => {
    getLibraryList();
    getLibraryRefreshStatus();
    getSubtitleUploadList();
    getTimelineFixTasks();
    checkLibraryRefreshStatus();
  });

  onBeforeUnmount(() => {
    clearInterval(getSubtitleUploadListTimer);
    stopLibraryStatusPolling();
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
