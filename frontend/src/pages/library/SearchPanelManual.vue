<template>
  <div class="sub-search-panel">
    <div class="sub-search-panel__heading">字幕搜索</div>
    <q-inner-loading :showing="loading">
      <q-spinner size="42px" color="primary" />
    </q-inner-loading>

    <div v-if="error" class="sub-search-panel__empty text-negative">{{ error }}</div>
    <div v-else-if="!loading && sites.length === 0" class="sub-search-panel__empty text-muted">{{ emptyText }}</div>

    <div v-else class="sub-search-panel__sites">
      <div v-for="site in sites" :key="site.url" class="sub-search-panel__card">
        <div class="sub-search-panel__site-name" :title="site.domain">{{ site.shortName }}</div>
        <div class="sub-search-panel__keywords">
          <a
            v-for="keyword in keyWords"
            :key="keyword"
            class="sub-search-panel__keyword csf-chip"
            :href="getSearchUrl(site.url, keyword)"
            :title="`在 ${site.domain} 搜索「${keyword}」`"
            target="_blank"
            rel="noopener noreferrer"
          >
            <span>{{ keyword }}</span>
            <q-icon name="open_in_new" size="14px" />
          </a>
        </div>
      </div>
    </div>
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

const sites = computed(() =>
  (searchInfo.value?.search_url ?? []).map((url) => {
    const domain = getDomain(url);
    // 去掉 TLD 后缀（subhd.me → subhd），左列不预留宽空间
    const shortName = domain.includes('.') ? domain.split('.').slice(0, -1).join('.') : domain;
    return { url, domain, shortName };
  })
);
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

/* 与弹幕搜索同款卡片行：左域名（不预留宽列）+ 右关键词胶囊换行 */
.sub-search-panel__sites {
  display: grid;
  gap: var(--csf-space-3);
}

.sub-search-panel__card {
  display: flex;
  align-items: center;
  gap: var(--csf-space-4);
  padding: var(--csf-space-3) var(--csf-space-4);
  border: 1px solid var(--csf-border-subtle);
  border-radius: var(--csf-radius-md);
  background: var(--csf-surface);
  min-width: 0;
  transition: border-color 0.2s ease;
}

.sub-search-panel__card:hover {
  border-color: var(--csf-primary-ring);
}

.sub-search-panel__site-name {
  flex: 0 0 auto;
  font-size: 15px;
  font-weight: 700;
  color: var(--csf-text);
}

.sub-search-panel__keywords {
  flex: 1 1 auto;
  display: flex;
  flex-wrap: wrap;
  gap: var(--csf-space-2);
  min-width: 0;
}

/* 胶囊视觉复用全局 .csf-chip；这里只留截断相关 */
.sub-search-panel__keyword {
  max-width: 100%;
}

.sub-search-panel__keyword span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (max-width: 599px) {
  .sub-search-panel__card {
    flex-direction: column;
    align-items: stretch;
    gap: var(--csf-space-2);
  }
}
</style>
