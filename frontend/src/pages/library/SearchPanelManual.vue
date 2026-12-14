<template>
  <div class="sub-search-panel">
    <div class="sub-search-panel__heading">字幕搜索</div>
    <q-inner-loading :showing="loading">
      <q-spinner size="42px" color="primary" />
    </q-inner-loading>

    <div v-if="error" class="sub-search-panel__empty text-negative">{{ error }}</div>
    <div v-else-if="!loading && sites.length === 0" class="sub-search-panel__empty text-muted">{{ emptyText }}</div>

    <q-list v-else separator>
      <q-item v-for="site in sites" :key="site.url">
        <q-item-section class="sub-search-panel__site">
          <div class="sub-search-panel__site-name">{{ site.domain }}</div>
        </q-item-section>

        <q-item-section>
          <div class="sub-search-panel__keywords">
            <a
              v-for="keyword in keyWords"
              :key="keyword"
              class="sub-search-panel__keyword"
              :href="getSearchUrl(site.url, keyword)"
              :title="`在 ${site.domain} 搜索「${keyword}」`"
              target="_blank"
              rel="noopener noreferrer"
            >
              <span>{{ keyword }}</span>
              <q-icon name="open_in_new" size="14px" />
            </a>
          </div>
        </q-item-section>
      </q-item>
    </q-list>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';

const props = defineProps({
  path: String,
  isMovie: {
    type: Boolean,
    default: false,
  },
});

const searchInfo = ref(null);
const loading = ref(true);
const error = ref('');

const getDomain = (url) => {
  const result = /https?:\/\/([^/]+)/.exec(url);
  return result ? result[1] : url;
};

const getSearchUrl = (url, keyword) => {
  if (url.includes('%s')) {
    return url.replace('%s', encodeURIComponent(keyword));
  }
  return url + encodeURIComponent(keyword);
};

const sites = computed(() => (searchInfo.value?.search_url ?? []).map((url) => ({ url, domain: getDomain(url) })));
const keyWords = computed(() => (searchInfo.value?.key_words ?? []).filter((item) => item?.trim()));
const emptyText = computed(
  () =>
    searchInfo.value?.message || '没有可用的搜索站点，请先在「配置中心 → 连接与集成 → 字幕搜索站点」中填写搜索地址模板'
);

const getSearchInfo = async () => {
  loading.value = true;
  error.value = '';

  const [data, err] = await LibraryApi.getSearchSubtitleInfo({
    video_f_path: props.path,
    is_movie: props.isMovie,
  });

  if (err !== null) {
    error.value = `获取搜索信息失败：${err.message}`;
    SystemMessage.error(err.message);
  } else {
    searchInfo.value = data;
  }

  loading.value = false;
};

onMounted(() => {
  getSearchInfo();
});
</script>

<style scoped lang="scss">
.sub-search-panel {
  position: relative;
  min-height: 48px;
}

.sub-search-panel__heading {
  margin-bottom: var(--csf-space-3);
  font-size: 15px;
  font-weight: 700;
  color: var(--csf-text);
}

.sub-search-panel__empty {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 64px;
  padding: var(--csf-space-3);
  font-size: 13px;
  text-align: center;
}

.sub-search-panel__site {
  flex: 0 0 168px;
  width: 168px;
}

.sub-search-panel__site-name {
  font-size: 14px;
  font-weight: 700;
  line-height: 1.5;
  color: var(--csf-text);
  word-break: break-all;
}

.sub-search-panel__keywords {
  display: flex;
  flex-wrap: wrap;
  gap: var(--csf-space-2);
}

/* 关键字统一成同尺寸胶囊：浅主色底 + 主色字，悬停/聚焦同一套描边反馈 */
.sub-search-panel__keyword {
  display: inline-flex;
  align-items: center;
  gap: var(--csf-space-1);
  max-width: 100%;
  min-height: 32px;
  padding: 0 var(--csf-space-3);
  border-radius: 999px;
  background: var(--csf-primary-soft);
  color: var(--csf-primary);
  font-size: 13px;
  font-weight: 600;
  text-decoration: none;
  transition: background-color 0.2s ease, box-shadow 0.2s ease;
}

.sub-search-panel__keyword:hover {
  background: var(--csf-primary-soft-strong);
  box-shadow: var(--csf-shadow-focus-ring);
}

.sub-search-panel__keyword:focus-visible {
  outline: none;
  box-shadow: var(--csf-shadow-focus-ring);
}

.sub-search-panel__keyword span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (max-width: 599px) {
  .sub-search-panel__site {
    flex: 0 0 auto;
    width: auto;
    padding-bottom: var(--csf-space-1);
  }

  .sub-search-panel :deep(.q-item) {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>
