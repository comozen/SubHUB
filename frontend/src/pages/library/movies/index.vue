<template>
  <q-page class="page-shell movie-index">
    <div v-if="filteredMovies.length" class="movie-index__grid">
      <q-intersection v-for="item in filteredMovies" once :key="item.video_f_path" class="movie-index__grid-item">
        <list-item-movie :data="item" cover-height="240px" />
      </q-intersection>
    </div>

    <library-empty-state
      v-else-if="movies.length"
      kind="movie"
      mode="search"
      :keyword="pageSearchState.movies ?? ''"
      @clear="clearSearch"
    />

    <library-empty-state v-else-if="libraryListLoading === false" kind="movie" />
  </q-page>
</template>

<script setup>
import { useLibrary, libraryListLoading } from 'pages/library/use-library';
import { computed } from 'vue';
import LibraryEmptyState from 'pages/library/LibraryEmptyState';
import { pageSearchState } from 'src/store/pageSearchState';
import ListItemMovie from './ListItemMovie';

const { movies } = useLibrary();

// 搜索用的小写名在列表拉取时已经算好，这里只做过滤
const filteredMovies = computed(() => {
  const keyword = (pageSearchState.movies ?? '').toLowerCase();
  if (keyword === '') {
    return movies.value;
  }
  return movies.value.filter((item) => item.searchKey.includes(keyword));
});

// 搜索无匹配时一键清空，顶栏搜索框会跟着同步
const clearSearch = () => {
  pageSearchState.movies = '';
};
</script>

<style scoped lang="scss">
.movie-index__grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 14px;
  align-items: start;
}

.movie-index__grid-item {
  min-width: 0;
  height: 100%;
}

@media (max-width: 599px) {
  .movie-index__grid {
    grid-template-columns: repeat(auto-fill, minmax(168px, 1fr));
    gap: 10px;
  }
}
</style>
