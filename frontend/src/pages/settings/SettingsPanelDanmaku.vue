<template>
  <div class="csf-field-group">
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">启用弹幕搜索</div>
        <div class="csf-field-row__hint">开启后在搜索面板向已勾选站点并发搜索弹幕，按站返回最佳匹配。</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="danmaku.enabled" />
      </div>

      <div v-if="danmaku.enabled" class="csf-field-row__extra">
        <div class="csf-field-sub">
          <div class="danmaku-settings__subhead">
            <div class="csf-field-row__title">弹幕来源</div>
            <div class="csf-field-row__hint">勾选的站点参与搜索与下载；同一站下载排队、不同站并行。</div>
          </div>

          <div v-for="src in danmaku.sources" :key="src.name" class="danmaku-settings__row">
            <div class="csf-field-row__label">
              <div class="csf-field-row__title">{{ src.name }}</div>
            </div>
            <div class="csf-field-row__control csf-field-row__control--inline">
              <q-toggle v-model="src.enable" />
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { formModel } from 'pages/settings/use-settings';
import { toRefs } from '@vueuse/core';

if (!formModel.danmaku_settings) {
  formModel.danmaku_settings = {
    enabled: false,
    sources: [
      { name: '腾讯', enable: true },
      { name: '哔哩哔哩', enable: false },
      { name: '优酷', enable: false },
      { name: '爱奇艺', enable: false },
      { name: '芒果TV', enable: false },
    ],
    ass: { font: '黑体', font_size: 60, line_count: 15, speed: 8, text_opacity: 1.0 },
    min_score: 0.9,
  };
}

const { danmaku_settings: danmaku } = toRefs(formModel);
</script>

<style scoped lang="scss">
.danmaku-settings__subhead {
  display: grid;
  gap: var(--csf-space-1);
}

/* 来源子项：标签 | 开关，开关贴右，与父行开关对齐 */
.danmaku-settings__row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: var(--csf-field-gap);
  min-width: 0;
}

.danmaku-settings__row .csf-field-row__control {
  width: auto;
  max-width: none;
  justify-self: end;
  justify-content: flex-end;
}
</style>
