<template>
  <q-btn
    color="primary"
    icon="manage_search"
    size="sm"
    flat
    dense
    class="csf-icon-btn"
    v-bind="$attrs"
    @click="visible = true"
    title="搜索"
  />

  <q-dialog v-model="visible">
    <q-card class="sub-search">
      <q-card-section class="sub-search__header">
        <div class="sub-search__heading">
          <div class="sub-search__title">搜索</div>
          <div class="sub-search__subtitle">字幕关键字在新标签页搜索；弹幕向已开启站点匹配并下载</div>
        </div>
        <q-btn icon="close" flat round dense class="csf-icon-btn--md" v-close-popup title="关闭" />
      </q-card-section>

      <q-separator />

      <q-card-section class="sub-search__body">
        <search-panel-manual :is-movie="isMovie" :path="path" />
        <danmaku-search-panel :is-movie="isMovie" :path="path" :episodes="episodes" @pick="openPicker" />
      </q-card-section>
    </q-card>
  </q-dialog>

  <danmaku-episode-picker
    v-model="pickerVisible"
    :title="pickerTitle"
    :site-name="pickerSiteName"
    :provider-id="pickerProviderId"
    :candidate-id="pickerCandidateId"
    :episodes="episodes"
  />
</template>

<script setup>
import { ref } from 'vue';
import SearchPanelManual from 'pages/library/SearchPanelManual.vue';
import DanmakuSearchPanel from 'pages/library/DanmakuSearchPanel.vue';
import DanmakuEpisodePicker from 'pages/library/DanmakuEpisodePicker.vue';

defineProps({
  path: String,
  isMovie: {
    type: Boolean,
    default: false,
  },
  episodes: {
    type: Array,
    default: () => [],
  },
});

const visible = ref(false);

const pickerVisible = ref(false);
const pickerTitle = ref('选择剧集');
const pickerSiteName = ref('');
const pickerProviderId = ref('');
const pickerCandidateId = ref('');

const openPicker = ({ providerId, candidate, siteName }) => {
  pickerProviderId.value = providerId;
  pickerCandidateId.value = candidate.ID;
  pickerSiteName.value = siteName;
  pickerTitle.value = candidate.Title;
  pickerVisible.value = true;
};
</script>

<style scoped lang="scss">
/* Quasar 给非全屏弹层加了 max-width: 560px（.q-dialog__inner--minimized > div），
   选择器带上 .q-dialog__inner 才压得过它 */
.q-dialog__inner .sub-search {
  width: min(92vw, 720px);
  max-width: min(92vw, 720px);
}

.sub-search__header {
  display: flex;
  align-items: flex-start;
  gap: var(--csf-space-3);
  padding: var(--csf-space-4) var(--csf-space-5);
}

.sub-search__heading {
  flex: 1 1 auto;
  min-width: 0;
}

.sub-search__title {
  font-size: 16px;
  font-weight: 700;
  line-height: 1.4;
  color: var(--csf-text);
}

.sub-search__subtitle {
  margin-top: var(--csf-space-1);
  font-size: 12px;
  line-height: 1.5;
  color: var(--csf-text-muted);
}

.sub-search__body {
  padding: var(--csf-space-4) var(--csf-space-5) var(--csf-space-5);
}
</style>
