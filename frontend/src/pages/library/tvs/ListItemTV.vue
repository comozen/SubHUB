<template>
  <q-card flat class="tv-card">
    <div class="tv-card__cover">
      <div v-if="!posterUrl" class="tv-card__cover-placeholder"></div>
      <q-img v-else :src="getUrl(posterUrl)" class="tv-card__image" no-spinner fit="cover" />

      <div v-if="capsules.length > 0" class="tv-card__capsules">
        <span
          v-for="capsule in capsules"
          :key="capsule.key"
          class="csf-drawer-group__pill"
          :class="`csf-drawer-group__pill--${capsule.key}`"
        >
          {{ capsule.label }}
          <q-icon v-if="capsule.missing" name="error" class="tv-card__capsule-missing-icon" />
        </span>
      </div>
    </div>

    <div class="tv-card__body">
      <div class="tv-card__title text-ellipsis-line-2" :title="data.name">{{ data.name }}</div>

      <!-- 移动端行卡海报太窄放不下遮罩胶囊，改到标题下方内联展示 -->
      <div v-if="capsules.length > 0" class="tv-card__capsules-inline">
        <span
          v-for="capsule in capsules"
          :key="capsule.key"
          class="csf-drawer-group__pill"
          :class="`csf-drawer-group__pill--${capsule.key}`"
        >
          {{ capsule.label }}
          <q-icon v-if="capsule.missing" name="error" class="tv-card__capsule-missing-icon" />
        </span>
      </div>

      <div class="tv-card__footer">
        <div class="tv-card__meta">
          <div class="tv-card__detail-trigger" title="点击查看剧集与字幕">
            <dialog-t-v-detail :data="detailInfo" :before-open="getDetailInfo" @changed="getDetailInfo">
              <div class="tv-card__count has-subtitle">
                <q-icon name="video_library" size="16px" />
                <span class="tv-card__count-text">剧集列表</span>
              </div>
            </dialog-t-v-detail>
          </div>

          <div class="tv-card__meta-actions">
            <btn-upload-multiple-for-tv
              v-if="isMobile"
              :items="detailInfo?.one_video_info ?? []"
              :before-open="getDetailInfo"
              dense
              class="csf-icon-btn csf-icon-btn--soft"
              @click.stop
            />

            <btn-dialog-search-subtitle
              class="csf-icon-btn--soft"
              :path="firstEpisodePath"
              :episodes="detailInfo?.one_video_info ?? []"
              :before-open="getDetailInfo"
            />
          </div>
        </div>

        <div v-if="!isMobile" class="tv-card__upload" @click.stop>
          <btn-upload-multiple-for-tv :items="detailInfo?.one_video_info ?? []" :before-open="getDetailInfo" />
        </div>
      </div>
    </div>
  </q-card>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useQuasar } from 'quasar';
import DialogTVDetail from 'pages/library/tvs/DialogTVDetail';
import BtnUploadMultipleForTv from 'pages/library/tvs/BtnUploadMultipleForTv';
import BtnDialogSearchSubtitle from 'pages/library/BtnDialogSearchSubtitle';
import LibraryApi from 'src/api/LibraryApi';
import { cardCacheWarming, getUrl, libraryListVersion, subtitleUploadList } from 'pages/library/use-library';
import { subtitleCapsules } from 'src/utils/subtitle';

const props = defineProps({
  data: Object,
});

const $q = useQuasar();
// 移动端切换横向行卡：上传按钮从整行按钮降级为动作行里的图标
const isMobile = computed(() => $q.screen.lt.sm);

const posterInfo = ref(null);
const detailInfo = ref(null);

// 卡片滑出视口或页面切走后，还没回来的请求直接取消，不继续占连接
const posterController = new AbortController();
const detailController = new AbortController();

const getPosterInfo = async () => {
  const [res] = await LibraryApi.getTvPoster(
    {
      name: props.data.name,
      main_root_dir_f_path: props.data.main_root_dir_f_path,
      root_dir_path: props.data.root_dir_path,
    },
    { signal: posterController.signal }
  );
  if (posterController.signal.aborted) {
    return;
  }
  posterInfo.value = res;
};

const getDetailInfo = async () => {
  const [res] = await LibraryApi.getTvDetail(
    {
      name: props.data.name,
      main_root_dir_f_path: props.data.main_root_dir_f_path,
      root_dir_path: props.data.root_dir_path,
    },
    { signal: detailController.signal }
  );
  if (detailController.signal.aborted) {
    return;
  }
  detailInfo.value = res;
};

// 明细不预拉，点开任一入口时才请求，保证看到的是最新缓存
// 剧集级搜索入口默认落到首集；其他集在剧集详情里逐集搜
const firstEpisodePath = computed(() => detailInfo.value?.one_video_info?.[0]?.video_f_path ?? '');

// 列表接口已经下发海报地址（空串表示确认没有海报），字段缺失才回退到单卡接口；
// 卡片封面是小图，优先用缩略图
const posterUrl = computed(() => {
  if (props.data.poster_thumb_url !== undefined) {
    return props.data.poster_thumb_url;
  }
  if (props.data.poster_url !== undefined) {
    return props.data.poster_url;
  }
  return posterInfo.value?.thumb_url || posterInfo.value?.url || '';
});

// 明细拉回来后以明细为准（删除或上传后立即反映），否则用列表下发的跨集字幕标记
const cardFlags = computed(() => detailInfo.value?.sub_flags ?? props.data.sub_flags ?? {});
const capsules = computed(() => subtitleCapsules(cardFlags.value));

const hasEpisodeInUploadList = (list) =>
  list.some((job) => detailInfo.value?.one_video_info?.some((item) => item.video_f_path === job.video_f_path));

// 主列表重新拉取（如更新媒体库完成）后旧的明细作废；有列表标记时不用再逐卡请求
watch(libraryListVersion, () => {
  detailInfo.value = null;
  if (cardCacheWarming.value) {
    return;
  }
  // 预热结束后的最后一次重拉里仍然缺字段的卡片，在这里补回退请求
  if (props.data.poster_url === undefined) {
    getPosterInfo();
  }
  if (props.data.sub_flags === undefined) {
    getDetailInfo();
  }
});

watch(subtitleUploadList, (val, oldVal) => {
  const prev = oldVal ?? [];
  if (hasEpisodeInUploadList(val) !== hasEpisodeInUploadList(prev)) {
    getDetailInfo();
  }
});

onMounted(() => {
  // 预热中就等列表重拉，不做逐卡回退；预热已完成却仍缺字段，才回退单卡接口
  if (cardCacheWarming.value) {
    return;
  }
  if (props.data.poster_url === undefined) {
    getPosterInfo();
  }
  if (props.data.sub_flags === undefined) {
    getDetailInfo();
  }
});

onBeforeUnmount(() => {
  posterController.abort();
  detailController.abort();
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

/* 封面容器：与电影卡片一致，胶囊叠在封面左下角 */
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

/* 封面左下角的字幕状态胶囊，垂直堆叠 */
.tv-card__capsules {
  position: absolute;
  left: 16px;
  bottom: 16px;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 6px;
  pointer-events: none;
}

/* 行卡形态的胶囊位（移动端专属，桌面隐藏） */
.tv-card__capsules-inline {
  display: none;
}

/* 部分集缺失该类型字幕时的提示图标，颜色跟随胶囊文字 */
.tv-card__capsule-missing-icon {
  margin-left: 3px;
  font-size: 12px;
  color: currentColor;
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
  /* 移动端改为横向行卡：海报缩略图在左，信息列在右，一屏能看到更多条目 */
  .tv-card {
    flex-direction: row;
  }

  .tv-card__cover {
    flex: 0 0 auto;
    width: 88px;
    padding: 10px 0 10px 10px;
  }

  .tv-card__cover-placeholder,
  .tv-card__image {
    height: 108px;
  }

  /* 缩略图太窄放不下遮罩胶囊，改到标题下方内联展示 */
  .tv-card__capsules {
    display: none;
  }

  .tv-card__capsules-inline {
    display: inline-flex;
    flex-wrap: wrap;
    gap: 4px;
  }

  .tv-card__capsule-missing-icon {
    font-size: 11px;
  }

  .tv-card__body {
    gap: 6px;
    padding: 10px 12px 10px 10px;
    min-width: 0;
  }

  .tv-card__title {
    min-height: 0;
    font-size: 14px;
  }

  /* 状态胶囊和动作图标同排；极窄屏允许换行，不互相压 */
  .tv-card__meta {
    flex-wrap: wrap;
    row-gap: 6px;
  }

  /* 动作图标换到左侧，状态胶囊靠右；软底圆钮样式走全局 csf-icon-btn--soft */
  .tv-card__meta-actions {
    flex-wrap: wrap;
    gap: 8px;
    order: -1;
    margin-left: 0;
    margin-right: auto;
  }
}
</style>
