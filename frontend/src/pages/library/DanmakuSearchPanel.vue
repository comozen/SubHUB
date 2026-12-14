<template>
  <div class="danmaku-search">
    <div class="danmaku-search__header">
      <div class="danmaku-search__title">弹幕搜索</div>
      <q-btn
        icon="search"
        label="搜索"
        color="primary"
        flat
        dense
        no-caps
        size="sm"
        :loading="searching"
        :disable="searching || !!downloading"
        @click="search"
      />
    </div>

    <div v-if="error" class="danmaku-search__msg danmaku-search__msg--error">{{ error }}</div>

    <div v-if="sites.length > 0" class="danmaku-search__sites">
      <div v-for="s in sites" :key="s.provider_id" class="danmaku-search__site">
        <div class="danmaku-search__site-name">{{ s.name }}</div>
        <template v-if="s.candidate">
          <div class="danmaku-search__site-title" :title="s.candidate.Title">{{ s.candidate.Title }}</div>
          <div class="danmaku-search__site-meta">
            <span v-if="s.candidate.Year > 0">{{ s.candidate.Year }}</span>
            <span v-if="s.candidate.TypeName"> · {{ s.candidate.TypeName }}</span>
          </div>
          <q-btn
            icon="download"
            label="下载"
            color="primary"
            flat
            dense
            no-caps
            size="sm"
            class="danmaku-search__site-dl"
            :loading="downloading === s.provider_id"
            :disable="!!downloading"
            @click="onSiteDownload(s)"
          />
        </template>
        <div v-else class="danmaku-search__site-none">{{ s.error ? '搜索失败' : '无匹配' }}</div>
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
  padding-top: var(--csf-space-3);
  border-top: 1px solid var(--csf-border);
}

.danmaku-search__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--csf-space-3);
}

.danmaku-search__title {
  font-size: 14px;
  font-weight: 600;
  color: var(--csf-text-secondary);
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

/* 按站分列：宽屏横排，窄屏自动换行 */
.danmaku-search__sites {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
  gap: var(--csf-space-3);
  margin-top: var(--csf-space-3);
}

.danmaku-search__site {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.danmaku-search__site-name {
  font-size: 13px;
  font-weight: 700;
  color: var(--csf-text);
}

.danmaku-search__site-title {
  font-size: 13px;
  color: var(--csf-text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.danmaku-search__site-meta {
  font-size: 12px;
  color: var(--csf-text-muted);
}

.danmaku-search__site-none {
  font-size: 12px;
  color: var(--csf-text-subtle);
}

.danmaku-search__site-dl {
  align-self: flex-start;
  margin-top: 2px;
}

.danmaku-search__result {
  display: flex;
  align-items: center;
  gap: var(--csf-space-2);
  padding: var(--csf-space-2) 0;
  font-size: 13px;
}

@media (max-width: 599px) {
  .danmaku-search__sites {
    grid-template-columns: repeat(auto-fit, minmax(100px, 1fr));
  }
}
</style>
