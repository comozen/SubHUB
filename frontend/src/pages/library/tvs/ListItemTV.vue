<template>
  <q-card flat class="tv-card">
    <div class="tv-card__cover">
      <div v-if="!posterInfo?.url" class="tv-card__cover-placeholder"></div>
      <q-img v-else :src="getUrl(posterInfo.url)" class="tv-card__image" no-spinner style="height: 240px" fit="cover" />
    </div>

    <div class="tv-card__body">
      <div class="tv-card__title text-ellipsis-line-2" :title="data.name">{{ data.name }}</div>

      <div class="tv-card__footer">
        <div class="tv-card__meta">
          <div class="tv-card__detail-trigger" title="点击查看剧集与字幕">
            <dialog-t-v-detail :data="detailInfo" :disabled="totalVideoCount === 0" @changed="getDetailInfo">
              <div class="tv-card__count" :class="{ 'has-subtitle': totalVideoCount > 0 }">
                <q-icon name="video_library" size="16px" />
                <span class="tv-card__count-text">{{ totalVideoCount > 0 ? '剧集列表' : '无剧集' }}</span>
              </div>
            </dialog-t-v-detail>
          </div>

          <div class="tv-card__meta-actions">
            <btn-dialog-search-subtitle
              :path="firstEpisodePath"
              :episodes="detailInfo?.one_video_info ?? []"
              :disable="!firstEpisodePath"
            />
          </div>
        </div>

        <div class="tv-card__upload" @click.stop>
          <btn-upload-multiple-for-tv :items="detailInfo?.one_video_info ?? []" />
        </div>
      </div>
    </div>
  </q-card>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue';
import DialogTVDetail from 'pages/library/tvs/DialogTVDetail';
import BtnUploadMultipleForTv from 'pages/library/tvs/BtnUploadMultipleForTv';
import BtnDialogSearchSubtitle from 'pages/library/BtnDialogSearchSubtitle';
import LibraryApi from 'src/api/LibraryApi';
import { getUrl, subtitleUploadList } from 'pages/library/use-library';

const props = defineProps({
  data: Object,
});

const posterInfo = ref(null);
const detailInfo = ref(null);

const getPosterInfo = async () => {
  const [res] = await LibraryApi.getTvPoster({
    name: props.data.name,
    main_root_dir_f_path: props.data.main_root_dir_f_path,
    root_dir_path: props.data.root_dir_path,
  });
  posterInfo.value = res;
};

const getDetailInfo = async () => {
  const [res] = await LibraryApi.getTvDetail({
    name: props.data.name,
    main_root_dir_f_path: props.data.main_root_dir_f_path,
    root_dir_path: props.data.root_dir_path,
  });
  detailInfo.value = res;
};

const totalVideoCount = computed(() => detailInfo.value?.one_video_info?.length ?? 0);

// 剧集级搜索入口默认落到首集；其他集在剧集详情里逐集搜
const firstEpisodePath = computed(() => detailInfo.value?.one_video_info?.[0]?.video_f_path ?? '');

watch(subtitleUploadList, (val, oldValue) => {
  if (
    detailInfo.value?.one_video_info.some((e) => oldValue.map((f) => f.video_f_path).includes(e.video_f_path)) &&
    !detailInfo.value?.one_video_info.some((e) => val.map((f) => f.video_f_path).includes(e.video_f_path))
  ) {
    getDetailInfo();
  }
});

onMounted(() => {
  getPosterInfo();
  getDetailInfo();
});
</script>

<style lang="scss" scoped>
.tv-card {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: hidden;
  border-radius: var(--csf-radius-md);
  border: 1px solid var(--csf-border-subtle);
  background: var(--csf-surface);
  transition: border-color 0.2s ease;
}

.tv-card:hover {
  border-color: var(--csf-primary-ring);
}

/* 封面容器：为左上角胶囊预留 padding */
.tv-card__cover {
  position: relative;
  padding: 8px;
}

.tv-card__cover-placeholder,
.tv-card__image {
  width: 100%;
  height: 240px;
  border-radius: var(--csf-radius-sm);
  background: linear-gradient(180deg, var(--csf-bg-muted) 0%, var(--csf-bg-sunken) 100%);
}

.tv-card__body {
  display: flex;
  flex-direction: column;
  gap: 10px;
  flex: 1 1 auto;
  padding: 0 10px 12px;
}

.tv-card__title {
  min-height: 42px;
  font-size: 15px;
  font-weight: 700;
  line-height: 1.4;
  color: var(--csf-text);
}

.tv-card__footer {
  display: grid;
  gap: 8px;
  margin-top: auto;
}

/* 与电影卡 meta 行同构：状态胶囊在左，搜索入口靠右 */
.tv-card__meta {
  display: flex;
  align-items: center;
  gap: 8px;
}

.tv-card__meta-actions {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-left: auto;
}

/* 状态胶囊本身就是入口：点击打开剧集详情；只占胶囊自身的宽度 */
.tv-card__detail-trigger {
  cursor: pointer;
  justify-self: start;
}

.tv-card__detail-trigger :deep(> span) {
  display: inline-flex;
}

.tv-card__detail-trigger:hover .tv-card__count.has-subtitle {
  background: var(--csf-success-chip-hover);
}

/* 键盘聚焦和悬停同一套描边反馈；可聚焦的是 DialogTVDetail 里的触发 span */
.tv-card__detail-trigger :deep(> span:focus-visible) {
  outline: none;
}

.tv-card__detail-trigger :deep(> span:focus-visible) .tv-card__count.has-subtitle {
  box-shadow: var(--csf-shadow-focus-ring);
}

.tv-card__count {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 30px;
  padding: 0 10px;
  border-radius: 999px;
  background: var(--csf-bg);
  color: var(--csf-text-subtle);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  flex: 0 0 auto;
  transition: background-color 0.2s ease;
}

.tv-card__count.has-subtitle {
  background: var(--csf-success-soft);
  color: var(--csf-success-text);
}

.tv-card__count-text {
  white-space: nowrap;
}

/* 上传单独一行放最底部并撑满；底色由按钮自身的 csf-btn-soft 提供，这里不能再叠一层 */
.tv-card__upload :deep(.q-btn) {
  width: 100%;
}

.text-ellipsis-line-2 {
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

@media (max-width: 599px) {
  .tv-card__cover-placeholder,
  .tv-card__image {
    height: 220px;
  }

  .tv-card__body {
    gap: 10px;
    padding: 0 10px 12px;
  }

  .tv-card__title {
    min-height: 40px;
    font-size: 14px;
  }
}
</style>
