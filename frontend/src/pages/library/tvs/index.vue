<template>
  <q-page class="page-shell tv-index">
    <div v-if="filteredTvs.length" class="tv-index__grid">
      <q-intersection v-for="item in filteredTvs" :key="item.root_dir_path" class="tv-index__grid-item" once>
        <list-item-t-v :data="item" />
      </q-intersection>
    </div>

    <library-empty-state
      v-else-if="tvs.length"
      kind="tv"
      mode="search"
      :keyword="pageSearchState.tvs ?? ''"
      @clear="clearSearch"
    />

    <library-empty-state v-else-if="libraryListLoading === false" kind="tv" />
  </q-page>
</template>

<script setup>
import { useLibrary, libraryListLoading } from 'pages/library/use-library';
import { computed } from 'vue';
import ListItemTV from 'pages/library/tvs/ListItemTV';
import LibraryEmptyState from 'pages/library/LibraryEmptyState';
import { pageSearchState } from 'src/store/pageSearchState';

const { tvs } = useLibrary();

// 搜索用的小写名在列表拉取时已经算好，这里只做过滤
const filteredTvs = computed(() => {
  const keyword = (pageSearchState.tvs ?? '').toLowerCase();
  if (keyword === '') {
    return tvs.value;
  }
  return tvs.value.filter((item) => item.searchKey.includes(keyword));
});

// 搜索无匹配时一键清空，顶栏搜索框会跟着同步
const clearSearch = () => {
  pageSearchState.tvs = '';
};
</script>

<style lang="scss">
.tv-index__grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 14px;
  align-items: start;
}

.tv-index__grid-item {
  min-width: 0;
  height: 100%;
}

@media (max-width: 599px) {
  .tv-index__grid {
    grid-template-columns: repeat(auto-fill, minmax(168px, 1fr));
    gap: 10px;
  }
}
</style>
