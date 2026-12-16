<template>
  <q-page class="page-shell tv-index">
    <div class="page-toolbar">
      <div class="page-toolbar__group page-toolbar__group--even">
        <btn-dialog-library-refresh />
        <btn-dialog-media-server-subtitle-refresh />
      </div>

      <div class="page-toolbar__spacer"></div>

      <q-input v-model="filterForm.search" outlined dense label="输入关键词搜索" class="tv-index__search">
        <template #append>
          <q-icon name="search" />
        </template>
      </q-input>
    </div>

    <div v-if="tvs.length" class="tv-index__grid">
      <q-intersection v-for="item in filteredTvs" :key="item.root_dir_path" class="tv-index__grid-item" once>
        <list-item-t-v :data="item" />
      </q-intersection>
    </div>

    <div v-else class="q-my-md text-grey">当前没有可用视频，点击“更新媒体库”可以重新扫描目录。</div>
  </q-page>
</template>

<script setup>
import { useLibrary } from 'pages/library/use-library';
import { computed, reactive } from 'vue';
import ListItemTV from 'pages/library/tvs/ListItemTV';
import BtnDialogLibraryRefresh from 'pages/library/BtnLibraryRefresh';
import BtnDialogMediaServerSubtitleRefresh from 'pages/library/BtnMediaServerSubtitleRefresh';
import { hasNonDanmakuSub } from 'src/utils/subtitle';

const filterForm = reactive({
  hasSubtitle: null,
  search: '',
});

const { tvs } = useLibrary();

const filteredTvs = computed(() => {
  let res = tvs.value;

  const getSubtitleCount = (item) => item.one_video_info.filter((e) => hasNonDanmakuSub(e.sub_f_path_list)).length;

  if (filterForm.hasSubtitle === 1) {
    res = res.filter((item) => getSubtitleCount(item) === 0);
  }
  if (filterForm.hasSubtitle === 2) {
    res = res.filter((item) => getSubtitleCount(item) > 0 && getSubtitleCount(item) < item.one_video_info.length);
  }
  if (filterForm.hasSubtitle === 3) {
    res = res.filter((item) => getSubtitleCount(item) === item.one_video_info.length);
  }

  if (filterForm.search !== '') {
    res = res.filter((item) => item.name.toLowerCase().includes(filterForm.search.toLowerCase()));
  }

  return res;
});
</script>

<style lang="scss">
.tv-index__search {
  width: min(100%, 300px);
}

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
  .tv-index__search {
    width: 100%;
  }

  .tv-index__grid {
    grid-template-columns: repeat(auto-fill, minmax(168px, 1fr));
    gap: 10px;
  }
}
</style>
