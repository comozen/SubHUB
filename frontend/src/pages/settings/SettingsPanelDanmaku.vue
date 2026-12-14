<template>
  <div class="csf-field-group">
    <div class="csf-field-row">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">启用弹幕搜索</div>
        <div class="csf-field-row__hint">开启后在字幕搜索面板可按站点搜索弹幕（MVP 仅支持腾讯源）。</div>
      </div>
      <div class="csf-field-row__control">
        <q-toggle v-model="danmaku.enabled" />
      </div>
    </div>

    <template v-if="danmaku.enabled">
      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">弹幕来源</div>
          <div class="csf-field-row__hint">MVP 仅腾讯可用，其余站点后续版本支持。</div>
        </div>
      </div>
      <div v-for="src in danmaku.sources" :key="src.name" class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">{{ src.name }}</div>
        </div>
        <div class="csf-field-row__control">
          <q-toggle v-model="src.enable" :disable="src.name !== '腾讯'" />
        </div>
      </div>
    </template>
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
