<template>
  <div class="danmaku-search">
    <div class="danmaku-search__heading">弹幕搜索</div>

    <div v-if="searching" class="danmaku-search__msg danmaku-search__msg--empty">搜索中…</div>
    <div v-if="error" class="danmaku-search__msg danmaku-search__msg--error">{{ error }}</div>

    <div v-if="sites.length > 0" class="danmaku-search__sites">
      <div v-for="s in sites" :key="s.provider_id" class="danmaku-search__site">
        <div class="danmaku-search__site-main">
          <div class="danmaku-search__site-name">{{ s.name }}</div>
          <div v-if="s.candidate" class="danmaku-search__site-info">
            <span class="danmaku-search__site-title" :title="s.candidate.Title">
              {{ s.candidate.Title }}<span v-if="s.candidate.Year > 0"> ({{ s.candidate.Year }})</span>
            </span>
            <span
              class="danmaku-search__site-score"
              :class="{ 'danmaku-search__site-score--high': s.candidate.Score >= 0.8 }"
            >
              置信度 {{ Math.round(s.candidate.Score * 100) }}%
            </span>
          </div>
        </div>
        <div class="danmaku-search__site-side">
          <q-btn
            v-if="s.candidate"
            icon="download"
            label="下载"
            no-caps
            class="csf-chip"
            :loading="downloading === s.provider_id"
            :disable="!!downloading"
            @click="onSiteDownload(s)"
          />
          <span v-else class="danmaku-search__site-none">{{ s.error ? '搜索失败' : '无匹配' }}</span>
        </div>
      </div>
    </div>

    <div
      v-if="!searching && !error && sites.length === 0 && searched"
      class="danmaku-search__msg danmaku-search__msg--empty"
    >
      未找到匹配的弹幕候选
    </div>

    <div v-if="taskResult" class="danmaku-search__result">
      <q-icon :name="taskResult.icon" :color="taskResult.color" size="18px" />
      <span>{{ taskResult.msg }}</span>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';

const props = defineProps({
  path: String,
  isMovie: { type: Boolean, default: false },
  episodes: { type: Array, default: () => [] },
});
const emit = defineEmits(['pick']);

const searching = ref(false);
const downloading = ref('');
const sites = ref([]);
const error = ref('');
const searched = ref(false);
const taskResult = ref(null);

const search = async () => {
  searching.value = true;
  error.value = '';
  sites.value = [];
  taskResult.value = null;
  searched.value = true;
  try {
    const [data, err] = await LibraryApi.searchDanmaku({
      video_f_path: props.path,
      is_movie: props.isMovie,
    });
    searching.value = false;
    if (err) {
      error.value = `搜索失败：${err.message}`;
      return;
    }
    if (data?.error) {
      error.value = data.error;
      return;
    }
    sites.value = data?.sites ?? [];
  } catch (e) {
    searching.value = false;
    error.value = `搜索异常：${e.message}`;
  }
};

const doDownload = async (s, paths) => {
  downloading.value = s.provider_id;
  taskResult.value = null;
  const [data, err] = await LibraryApi.downloadDanmaku({
    provider_id: s.provider_id,
    candidate_id: s.candidate.ID,
    video_f_paths: paths,
  });
  downloading.value = '';
  if (err) {
    SystemMessage.error(`下载失败：${err.message}`);
    return;
  }
  const n = data?.task_ids?.length ?? 0;
  taskResult.value = { icon: 'check_circle', color: 'positive', msg: `已加入下载队列（${n} 个任务）` };
  SystemMessage.success('弹幕下载已加入队列');
};

const onSiteDownload = (s) => {
  if (!s.candidate) return;
  // 剧集：交给父组件打开剧集多选；电影/单集：直接下载
  if (!props.isMovie && props.episodes.length > 0) {
    emit('pick', { providerId: s.provider_id, candidate: s.candidate, siteName: s.name });
    return;
  }
  doDownload(s, [props.path]);
};

// 打开搜索浮层即自动搜一次，分列结果直接可见（mockup 形态）；搜索按钮用于重搜
onMounted(() => {
  search();
});
</script>

<style scoped lang="scss">
.danmaku-search {
  margin-top: var(--csf-space-4);
}

.danmaku-search__heading {
  margin-bottom: var(--csf-space-3);
  font-size: 15px;
  font-weight: 700;
  color: var(--csf-text);
}

.danmaku-search__msg {
  padding: var(--csf-space-3) 0;
  font-size: 13px;
}
.danmaku-search__msg--error {
  color: var(--q-negative);
}
.danmaku-search__msg--empty {
  color: var(--csf-text-muted);
}

/* 按站纵向卡片行：左 站名+匹配信息，右 下载/无匹配 */
.danmaku-search__sites {
  display: grid;
  gap: var(--csf-space-3);
}

.danmaku-search__site {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--csf-space-3);
  padding: var(--csf-space-3) var(--csf-space-4);
  border: 1px solid var(--csf-border-subtle);
  border-radius: var(--csf-radius-md);
  background: var(--csf-surface);
  min-width: 0;
  transition: border-color 0.2s ease;
}

.danmaku-search__site:hover {
  border-color: var(--csf-primary-ring);
}

.danmaku-search__site-main {
  display: grid;
  gap: 4px;
  min-width: 0;
}

.danmaku-search__site-name {
  font-size: 15px;
  font-weight: 700;
  color: var(--csf-text);
}

.danmaku-search__site-info {
  display: flex;
  align-items: center;
  gap: var(--csf-space-3);
  min-width: 0;
  flex-wrap: wrap;
}

.danmaku-search__site-title {
  font-size: 14px;
  color: var(--csf-text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.danmaku-search__site-score {
  flex: 0 0 auto;
  font-size: 14px;
  color: var(--csf-text-muted);
}

.danmaku-search__site-score--high {
  color: var(--csf-primary);
  font-weight: 600;
}

.danmaku-search__site-side {
  /* 列宽=下载胶囊宽(24 padding+14 icon+4 gap+26 文字)，胶囊右缘即卡片右内边距，
     与左侧 padding 一致；无匹配在列内居中，与胶囊中心同一竖线 */
  flex: 0 0 68px;
  width: 68px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.danmaku-search__site-none {
  font-size: 14px;
  color: var(--csf-text-subtle);
}

.danmaku-search__result {
  display: flex;
  align-items: center;
  gap: var(--csf-space-2);
  padding: var(--csf-space-2) 0;
  font-size: 13px;
}

@media (max-width: 599px) {
  .danmaku-search__site {
    padding: var(--csf-space-3);
  }

  /* 窄屏信息列改为纵向两行：标题一行、置信度换行到下一行，不再挤向右侧下载按钮 */
  .danmaku-search__site-info {
    flex-direction: column;
    align-items: flex-start;
    gap: 2px;
  }

  .danmaku-search__site-title {
    max-width: 100%;
  }
}
</style>
