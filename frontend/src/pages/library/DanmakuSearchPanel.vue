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

    <q-list v-if="candidates.length > 0" separator class="danmaku-search__list">
      <q-item v-for="c in candidates" :key="c.ID" class="danmaku-search__item">
        <q-item-section>
          <q-item-label>
            {{ c.Title }}
            <span
              v-if="c.Score > 0"
              class="danmaku-search__score"
              :class="{ 'danmaku-search__score--high': c.Score >= 0.8 }"
            >
              {{ Math.round(c.Score * 100) }}%
            </span>
          </q-item-label>
          <q-item-label caption>
            <span v-if="c.Year > 0">{{ c.Year }}</span>
            <span v-if="c.TypeName"> · {{ c.TypeName }}</span>
          </q-item-label>
        </q-item-section>
        <q-item-section side>
          <q-btn
            icon="download"
            label="下载"
            color="primary"
            flat
            dense
            no-caps
            size="sm"
            :loading="downloading === c.ID"
            :disable="!!downloading"
            @click="download(c)"
          />
        </q-item-section>
      </q-item>
    </q-list>

    <div
      v-if="!searching && !error && candidates.length === 0 && searched"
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
import { ref } from 'vue';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';

const props = defineProps({ path: String, isMovie: { type: Boolean, default: false } });

const searching = ref(false);
const downloading = ref('');
const candidates = ref([]);
const error = ref('');
const searched = ref(false);
const taskResult = ref(null);

const search = async () => {
  searching.value = true;
  error.value = '';
  candidates.value = [];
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
    candidates.value = data?.candidates ?? [];
  } catch (e) {
    searching.value = false;
    error.value = `搜索异常：${e.message}`;
  }
};

const download = async (c) => {
  downloading.value = c.ID;
  taskResult.value = null;

  const [data, err] = await LibraryApi.downloadDanmaku({
    video_f_path: props.path,
    candidate_id: c.ID,
    episode_id: c.Episodes > 0 ? c.ID : c.ID,
  });
  downloading.value = '';
  if (err) {
    SystemMessage.error(`下载失败：${err.message}`);
    return;
  }
  taskResult.value = { icon: 'check_circle', color: 'positive', msg: `下载已开始（任务 #${data.task_id}）` };
  SystemMessage.success('弹幕下载已开始');
};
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

.danmaku-search__list {
  margin-top: var(--csf-space-2);
}

.danmaku-search__item {
  padding: var(--csf-space-2) var(--csf-space-3);
}

.danmaku-search__score {
  display: inline-block;
  margin-left: var(--csf-space-2);
  padding: 0 var(--csf-space-2);
  border-radius: 999px;
  background: var(--csf-surface-sunken, rgba(0, 0, 0, 0.06));
  color: var(--csf-text-muted);
  font-size: 11px;
  font-weight: 600;
  vertical-align: middle;
}

.danmaku-search__score--high {
  background: var(--csf-primary-soft);
  color: var(--csf-primary);
}

.danmaku-search__result {
  display: flex;
  align-items: center;
  gap: var(--csf-space-2);
  padding: var(--csf-space-2) 0;
  font-size: 13px;
}
</style>
