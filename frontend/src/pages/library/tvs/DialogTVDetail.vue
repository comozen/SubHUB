<template>
  <!-- 触发区本身是入口：补 role / tabindex / 键盘事件，键盘用户才能打开剧集详情 -->
  <span
    role="button"
    tabindex="0"
    @click.stop="openDetail"
    @keydown.enter.prevent.stop="openDetail"
    @keydown.space.prevent.stop="openDetail"
  >
    <slot></slot>
  </span>

  <q-dialog v-model="visible" position="left" class="csf-drawer-root">
    <q-card class="csf-drawer">
      <q-card-section class="csf-overlay__header">
        <div class="csf-overlay__heading">
          <div class="csf-overlay__title">{{ data?.name }}</div>
          <div class="csf-overlay__hint">{{ loading ? '加载中…' : `共 ${totalEpisodeCount} 集` }}</div>
        </div>
        <q-btn icon="close" flat round dense class="csf-icon-btn--md" v-close-popup title="关闭" />
      </q-card-section>

      <div v-if="loading" class="tv-detail__loading">
        <q-spinner color="primary" size="40px" />
      </div>

      <template v-else>
        <q-tabs
          v-model="tab"
          dense
          active-color="primary"
          indicator-color="primary"
          align="justify"
          narrow-indicator
          class="tv-detail__tabs"
        >
          <q-tab
            v-for="item in categoryVideos"
            :key="item.season"
            :name="item.season"
            :label="`第 ${item.season} 季`"
          />
        </q-tabs>

        <q-separator />

        <div class="tv-detail__toolbar">
          <q-space />

          <btn-upload-multiple-for-tv :items="currentTabEpisodes" />
        </div>

        <q-separator />

        <q-tab-panels v-model="tab" animated class="tv-detail__panels">
          <q-tab-panel
            v-for="{ season, episodes } in categoryVideos"
            :key="season"
            :name="season"
            class="tv-detail__panel"
          >
            <q-list separator class="csf-drawer-list">
              <q-item v-for="item in episodes" :key="item.video_f_path" class="csf-drawer-row">
                <q-item-section class="csf-drawer-row__main">
                  <div class="csf-drawer-row__title">
                    第 {{ padStart2(item.episode) }} 集
                    <span
                      v-for="capsule in subtitleCapsules(item)"
                      :key="capsule.key"
                      class="csf-drawer-group__pill"
                      :class="`csf-drawer-group__pill--${capsule.key}`"
                    >
                      {{ capsule.label }}
                    </span>
                  </div>
                </q-item-section>

                <q-item-section side class="csf-drawer-row__ops">
                  <div class="csf-drawer-row__actions tv-detail__actions">
                    <q-btn
                      flat
                      dense
                      class="csf-icon-btn tv-detail__sub-list-btn"
                      :color="hasAnySub(item) ? 'primary' : 'grey'"
                      :icon="hasAnySub(item) ? 'subtitles' : 'subtitles_off'"
                      :label="hasAnySub(item) ? '字幕列表' : '无字幕'"
                      :disable="!hasAnySub(item)"
                      :title="hasAnySub(item) ? '已有字幕（点开后可预览内容）' : '无字幕'"
                      @click.stop="openSubList(item)"
                    />

                    <btn-dialog-search-subtitle size="md" round :path="item.video_f_path" />

                    <btn-upload-subtitle :path="item.video_f_path" dense class="csf-icon-btn" />

                    <btn-dialog-preview-video
                      :subtitle-url-list="item.sub_url_list"
                      :video-url="item.video_url"
                      :path="item.video_f_path"
                      :on-btn-click="openPreview"
                    />
                  </div>
                </q-item-section>
              </q-item>
            </q-list>
          </q-tab-panel>
        </q-tab-panels>
      </template>
    </q-card>
  </q-dialog>

  <panel-subtitle-list
    v-model="showSubList"
    backable
    :video-path="subListTarget?.video_f_path ?? ''"
    :video-name="subListTarget?.name ?? ''"
    :sub-url-list="subListTarget?.sub_url_list ?? []"
    :sub-f-path-list="subListTarget?.sub_f_path_list ?? []"
    :embedded-subs="subListTarget?.embedded_subs ?? []"
    @back="showSubList = false"
    @preview="openSubtitlePreview"
    @preview-embedded="openEmbeddedPreview"
    @changed="emit('changed')"
  />

  <btn-dialog-preview-video
    v-if="subListTarget"
    ref="panelPreviewRef"
    :trigger="false"
    :subtitle-url-list="subListTarget.sub_url_list"
    :video-url="subListTarget.video_url"
    :path="subListTarget.video_f_path"
    :on-btn-click="openPreview"
  />

  <dialog-subtitle-text v-model="showSubtitlePreview" :url="previewSubtitleUrl" />
</template>

<script setup>
import { computed, ref, watch } from 'vue';
import BtnUploadSubtitle from 'pages/library/BtnUploadSubtitle';
import BtnDialogPreviewVideo from 'pages/library/BtnDialogPreviewVideo';
import BtnDialogSearchSubtitle from 'pages/library/BtnDialogSearchSubtitle';
import BtnUploadMultipleForTv from 'pages/library/tvs/BtnUploadMultipleForTv';
import { hasAnySubtitleFlag, subtitleCapsules } from 'src/utils/subtitle';
import PanelSubtitleList from 'pages/library/PanelSubtitleList';
import DialogSubtitleText from 'pages/library/DialogSubtitleText';

const props = defineProps({
  data: Object,
  // 打开弹窗前拉取最新明细，保证看到的是更新媒体库后的数据
  beforeOpen: Function,
});

const emit = defineEmits(['changed']);

const visible = ref(false);
const loading = ref(false);

const openDetail = async () => {
  if (loading.value) {
    return;
  }
  visible.value = true;
  loading.value = true;
  try {
    await props.beforeOpen?.();
  } finally {
    loading.value = false;
  }
};

const hasAnySub = (item) => hasAnySubtitleFlag(item);
const tab = ref(null);

const showSubList = ref(false);
const subListTargetPath = ref('');

// 删除字幕后父组件会重建 one_video_info，按路径重新查找才能跟着刷新
const subListTarget = computed(
  () => props.data?.one_video_info?.find((e) => e.video_f_path === subListTargetPath.value) ?? null
);

// 打开预览前让父组件重拉剧集数据，字幕变更后列表能跟上
const openPreview = (show) => {
  emit('changed');
  show(true);
};

const openSubList = (item) => {
  subListTargetPath.value = item.video_f_path;
  showSubList.value = true;
};

const showSubtitlePreview = ref(false);
const previewSubtitleUrl = ref('');

const openSubtitlePreview = (url) => {
  previewSubtitleUrl.value = url;
  showSubtitlePreview.value = true;
};

// 内封轨直接进视频预览并选中对应轨道，不再导出字幕文本
const panelPreviewRef = ref(null);
const openEmbeddedPreview = (sub) => {
  panelPreviewRef.value?.open({
    trackHint: { id: sub.index, label: sub.title, language: sub.language },
  });
};

const categoryVideos = computed(() => {
  const result = [];
  props.data?.one_video_info?.forEach((item) => {
    const index = result.findIndex((entry) => entry.season === item.season);
    if (index === -1) {
      result.push({
        season: item.season,
        episodes: [item],
      });
      return;
    }
    result[index].episodes.push(item);
  });
  result.sort((a, b) => a.season - b.season);
  result.forEach((entry) => {
    entry.episodes.sort((a, b) => a.episode - b.episode);
  });
  return result;
});

watch(categoryVideos, () => {
  if (categoryVideos.value.length > 0 && tab.value === null) {
    tab.value = categoryVideos.value[0].season;
  }
});

const currentTabEpisodes = computed(
  () => categoryVideos.value.find((entry) => entry.season === tab.value)?.episodes ?? []
);

const totalEpisodeCount = computed(() => props.data?.one_video_info?.length ?? 0);

const padStart2 = (num) => {
  if (num < 10) {
    return `0${num}`;
  }
  return num;
};
</script>

<style scoped lang="scss">
/* 外壳与列表行的样式在 app.scss 的「抽屉浮层共享规范」里，这里只放剧集列表特有的部分 */

.tv-detail__tabs :deep(.q-tab) {
  max-width: 150px;
}

.tv-detail__loading {
  flex: 1 1 auto;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: var(--csf-space-6);
}

.tv-detail__toolbar {
  display: flex;
  align-items: center;
  gap: var(--csf-space-2);
  padding: var(--csf-space-2) var(--csf-space-4);
}

/* 头部、季标签、批量工具栏固定，只有剧集列表滚动。
   选择器带上 .csf-drawer 是为了压过 Quasar 的 .q-panel-parent / .q-tab-panel 默认值 */
.csf-drawer .tv-detail__panels {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
  overscroll-behavior: contain;
  background: transparent;
}

.csf-drawer .tv-detail__panel {
  padding: 0;
}

/* 一集的操作比字幕行多，窄屏允许换行并靠右 */
.tv-detail__actions {
  flex-wrap: wrap;
  justify-content: flex-end;
}

/* 「字幕列表」带文字按钮：沿用 .csf-icon-btn 的高度和图标尺寸，只把圆形放宽成胶囊 */
.csf-drawer .tv-detail__sub-list-btn {
  width: auto;
  min-width: 0;
  padding: 0 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
}

/* 剧集标题后面跟着胶囊，用 flex 让两者垂直居中并排 */
.csf-drawer .tv-detail__panel .csf-drawer-row__title {
  display: flex;
  align-items: center;
  gap: 8px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  -webkit-box-orient: unset;
  -webkit-line-clamp: unset;
}

/* 抽屉宽度不足以并排放四个操作时（窄窗口/手机），操作区改为独占下一行、靠右对齐；
   699px 是单行能放下「集数 + 三个胶囊 + 四个操作」的下限，再窄标题就会被裁切 */
@media (max-width: 699px) {
  .tv-detail__panel .csf-drawer-row {
    flex-wrap: wrap;
    row-gap: var(--csf-space-1);
  }

  .tv-detail__panel .csf-drawer-row__main {
    flex: 1 1 100%;
  }

  .tv-detail__panel .csf-drawer-row__ops {
    flex: 0 0 100%;
    padding-left: 0;
  }
}
</style>
