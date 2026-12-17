<template>
  <q-card flat class="movie-card" :style="{ '--movie-cover-height': coverHeight }">
    <div class="movie-card__cover">
      <div v-if="!posterUrl" class="movie-card__cover-placeholder"></div>
      <q-img v-else :src="getUrl(posterUrl)" class="movie-card__image" no-spinner fit="cover" />

      <div v-if="capsules.length > 0" class="movie-card__capsules">
        <span
          v-for="capsule in capsules"
          :key="capsule.key"
          class="csf-drawer-group__pill"
          :class="`csf-drawer-group__pill--${capsule.key}`"
        >
          {{ capsule.label }}
        </span>
      </div>
    </div>

    <div class="movie-card__body">
      <div class="movie-card__title text-ellipsis-line-2" :title="data.name">{{ data.name }}</div>

      <!-- 移动端行卡海报太窄放不下遮罩胶囊，改到标题下方内联展示 -->
      <div v-if="capsules.length > 0" class="movie-card__capsules-inline">
        <span
          v-for="capsule in capsules"
          :key="capsule.key"
          class="csf-drawer-group__pill"
          :class="`csf-drawer-group__pill--${capsule.key}`"
        >
          {{ capsule.label }}
        </span>
      </div>

      <div class="movie-card__meta">
        <div
          class="movie-card__status"
          :class="{ 'has-subtitle': canOpenSubList, 'is-clickable': canOpenSubList }"
          :role="canOpenSubList ? 'button' : undefined"
          :tabindex="canOpenSubList ? 0 : undefined"
          :title="canOpenSubList ? '点击查看字幕列表' : '无字幕'"
          @click="openSubList"
          @keydown.enter.prevent="openSubList"
          @keydown.space.prevent="openSubList"
        >
          <q-icon :name="canOpenSubList ? 'subtitles' : 'subtitles_off'" size="16px" />
          <span>{{ canOpenSubList ? '字幕列表' : '无字幕' }}</span>
        </div>

        <div class="movie-card__meta-actions">
          <btn-upload-subtitle
            v-if="isMobile"
            :path="data.video_f_path"
            dense
            class="csf-icon-btn csf-icon-btn--soft"
          />

          <btn-dialog-search-subtitle class="csf-icon-btn--soft" :path="props.data.video_f_path" is-movie />

          <btn-dialog-preview-video
            ref="previewRef"
            class="csf-icon-btn--soft"
            :subtitle-url-list="detialInfo?.sub_url_list"
            :video-url="detialInfo?.video_url"
            :path="data.video_f_path"
            :on-btn-click="openPreview"
          />
        </div>
      </div>

      <div v-if="!isMobile" class="movie-card__upload">
        <btn-upload-subtitle :path="data.video_f_path" />
      </div>
    </div>

    <panel-subtitle-list
      v-model="showSubList"
      :video-path="data.video_f_path"
      :video-name="data.name"
      :sub-url-list="detialInfo?.sub_url_list ?? []"
      :sub-f-path-list="detialInfo?.sub_f_path_list ?? []"
      :embedded-subs="embeddedSubs"
      @preview="openSubtitlePreview"
      @preview-embedded="openEmbeddedPreview"
      @changed="getDetailInfo"
    />

    <dialog-subtitle-text v-model="showSubtitlePreview" :url="previewSubtitleUrl" />
  </q-card>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useQuasar } from 'quasar';
import LibraryApi from 'src/api/LibraryApi';
import { cardCacheWarming, getUrl, libraryListVersion, subtitleUploadList } from 'pages/library/use-library';
import BtnUploadSubtitle from 'pages/library/BtnUploadSubtitle';
import BtnDialogPreviewVideo from 'pages/library/BtnDialogPreviewVideo';
import BtnDialogSearchSubtitle from 'pages/library/BtnDialogSearchSubtitle';
import DialogSubtitleText from 'pages/library/DialogSubtitleText';
import PanelSubtitleList from 'pages/library/PanelSubtitleList';
import { hasAnySubtitleFlag, subtitleCapsules } from 'src/utils/subtitle';

const props = defineProps({
  data: Object,
  coverHeight: {
    type: String,
    default: '200px',
  },
});

const $q = useQuasar();
// 移动端切换横向行卡：上传按钮从整行按钮降级为动作行里的图标
const isMobile = computed(() => $q.screen.lt.sm);

const posterInfo = ref(null);
const detialInfo = ref(null);

// 卡片滑出视口或页面切走后，还没回来的请求直接取消，不继续占连接
const posterController = new AbortController();
const detailController = new AbortController();

const getPosterInfo = async () => {
  const [res] = await LibraryApi.getMoviePoster(
    {
      name: props.data.name,
      main_root_dir_f_path: props.data.main_root_dir_f_path,
      video_f_path: props.data.video_f_path,
    },
    { signal: posterController.signal }
  );
  if (posterController.signal.aborted) {
    return;
  }
  posterInfo.value = res;
};

const getDetailInfo = async () => {
  const [res] = await LibraryApi.getMovieDetail(
    {
      name: props.data.name,
      main_root_dir_f_path: props.data.main_root_dir_f_path,
      video_f_path: props.data.video_f_path,
    },
    { signal: detailController.signal }
  );
  if (detailController.signal.aborted) {
    return;
  }
  detialInfo.value = res;
};

// 打开预览前先拉一次字幕，避免翻译或生成后列表还是旧的
const openPreview = async (show) => {
  await getDetailInfo();
  show(true);
};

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

// 明细拉回来后以明细为准（删除或上传后立即反映），否则用列表下发的字幕标记
const cardFlags = computed(() => detialInfo.value ?? props.data.sub_flags ?? {});

const embeddedSubs = computed(() => detialInfo.value?.embedded_subs ?? []);
const capsules = computed(() => subtitleCapsules(cardFlags.value));
const canOpenSubList = computed(() => hasAnySubtitleFlag(cardFlags.value) || embeddedSubs.value.length > 0);

const showSubList = ref(false);

const openSubList = async () => {
  if (!canOpenSubList.value) {
    return;
  }
  // 列表标记只够判断有没有字幕，字幕明细在打开时才拉
  await getDetailInfo();
  showSubList.value = true;
};

const showSubtitlePreview = ref(false);
const previewSubtitleUrl = ref('');

const openSubtitlePreview = (url) => {
  previewSubtitleUrl.value = url;
  showSubtitlePreview.value = true;
};

// 内封轨直接进视频预览并选中对应轨道，不再导出字幕文本
const previewRef = ref(null);
const openEmbeddedPreview = (sub) => {
  previewRef.value?.open({
    trackHint: { id: sub.index, label: sub.title, language: sub.language },
  });
};

// 主列表重新拉取（如更新媒体库完成）后旧的明细作废；有列表标记时不用再逐卡请求
watch(libraryListVersion, () => {
  detialInfo.value = null;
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
  if (
    (val.find((e) => e.video_f_path === props.data.video_f_path) &&
      !prev.find((e) => e.video_f_path === props.data.video_f_path)) ||
    (!val.find((e) => e.video_f_path === props.data.video_f_path) &&
      prev.find((e) => e.video_f_path === props.data.video_f_path))
  ) {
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
.movie-card {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: hidden;
  border-radius: var(--csf-radius-md);
  border: 1px solid var(--csf-border-subtle);
  background: var(--csf-surface);
  transition: border-color 0.2s ease;
}

.movie-card:hover {
  border-color: var(--csf-primary-ring);
}

.movie-card__cover {
  position: relative;
  padding: 8px;
}

.movie-card__cover-placeholder,
.movie-card__image {
  width: 100%;
  height: var(--movie-cover-height);
  border-radius: var(--csf-radius-sm);
  background: linear-gradient(180deg, var(--csf-bg-muted) 0%, var(--csf-bg-sunken) 100%);
}

/* 封面左下角的字幕状态胶囊，垂直堆叠 */
.movie-card__capsules {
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
.movie-card__capsules-inline {
  display: none;
}

.movie-card__body {
  display: flex;
  flex-direction: column;
  gap: 10px;
  flex: 1 1 auto;
  padding: 0 10px 12px;
}

.movie-card__title {
  min-height: 42px;
  font-size: 15px;
  font-weight: 700;
  line-height: 1.4;
  color: var(--csf-text);
}

.movie-card__meta {
  display: flex;
  align-items: center;
  gap: 8px;
}

.movie-card__status {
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
}

.movie-card__status.has-subtitle {
  background: var(--csf-success-soft);
  color: var(--csf-success-text);
}

/* 有字幕时胶囊本身就是入口：点击弹出字幕列表 */
.movie-card__status.is-clickable {
  cursor: pointer;
  transition: background-color 0.2s ease;
}

.movie-card__status.is-clickable:hover {
  background: var(--csf-success-chip-hover);
}

/* 键盘聚焦和悬停同一套描边反馈 */
.movie-card__status.is-clickable:focus-visible {
  outline: none;
  box-shadow: var(--csf-shadow-focus-ring);
}

/* 图标操作行：预览/搜索两个圆形图标按钮贴在状态徽章右侧，尺寸由 .csf-icon-btn 控制 */
.movie-card__meta-actions {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-left: auto;
}

/* 上传单独一行放最底部：浅主色底 + 撑满，和上面一排扁平图标区分开 */
.movie-card__upload {
  margin-top: auto;
}

.movie-card__upload :deep(.q-btn) {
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
  .movie-card {
    flex-direction: row;
  }

  .movie-card__cover {
    flex: 0 0 auto;
    width: 88px;
    padding: 10px 0 10px 10px;
  }

  .movie-card__cover-placeholder,
  .movie-card__image {
    height: 108px;
  }

  /* 缩略图太窄放不下遮罩胶囊，改到标题下方内联展示 */
  .movie-card__capsules {
    display: none;
  }

  .movie-card__capsules-inline {
    display: inline-flex;
    flex-wrap: wrap;
    gap: 4px;
  }

  .movie-card__body {
    gap: 6px;
    padding: 10px 12px 10px 10px;
    min-width: 0;
  }

  .movie-card__title {
    min-height: 0;
    font-size: 14px;
  }

  /* 状态胶囊和三个动作图标同排；极窄屏允许换行，不互相压 */
  .movie-card__meta {
    flex-wrap: wrap;
    row-gap: 6px;
    margin-top: auto;
  }

  /* 动作图标换到左侧，状态胶囊靠右；软底圆钮样式走全局 csf-icon-btn--soft */
  .movie-card__meta-actions {
    flex-wrap: wrap;
    gap: 8px;
    order: -1;
    margin-left: 0;
    margin-right: auto;
  }
}
</style>
