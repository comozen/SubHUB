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

          <div class="danmaku-settings__sources">
            <div v-for="src in danmaku.sources" :key="src.name" class="danmaku-settings__source">
              <div class="csf-field-row__title">{{ src.name }}</div>
              <q-toggle v-model="src.enable" dense />
            </div>
          </div>
        </div>

        <div class="csf-field-sub danmaku-settings__ass">
          <div class="danmaku-settings__subhead">
            <div class="csf-field-row__title">弹幕样式</div>
            <div class="csf-field-row__hint">字体固定黑体；以下为 ASS 渲染参数。</div>
          </div>

          <div class="danmaku-settings__row">
            <div class="csf-field-row__label">
              <div class="csf-field-row__title">字号</div>
              <div class="csf-field-row__hint">默认 60，最小 25。</div>
            </div>
            <div class="csf-field-row__control">
              <q-input v-model.number="danmaku.ass.font_size" type="number" standout dense :rules="fontSizeRules" />
            </div>
          </div>

          <div class="danmaku-settings__row">
            <div class="csf-field-row__label">
              <div class="csf-field-row__title">透明度</div>
              <div class="csf-field-row__hint">0.0~1.0，默认 1 不透明。</div>
            </div>
            <div class="csf-field-row__control">
              <q-input
                v-model.number="danmaku.ass.text_opacity"
                type="number"
                step="0.1"
                standout
                dense
                :rules="opacityRules"
              />
            </div>
          </div>

          <div class="danmaku-settings__row">
            <div class="csf-field-row__label">
              <div class="csf-field-row__title">行数</div>
              <div class="csf-field-row__hint">默认 5；0 为全屏，半屏约 9。</div>
            </div>
            <div class="csf-field-row__control">
              <q-input v-model.number="danmaku.ass.line_count" type="number" standout dense :rules="lineCountRules" />
            </div>
          </div>

          <div class="danmaku-settings__row">
            <div class="csf-field-row__label">
              <div class="csf-field-row__title">移动速度</div>
              <div class="csf-field-row__hint">滚动全程秒数，默认 8。</div>
            </div>
            <div class="csf-field-row__control">
              <q-input v-model.number="danmaku.ass.speed" type="number" standout dense :rules="speedRules" />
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
    ass: { font_size: 60, line_count: 5, speed: 8, text_opacity: 1.0 },
    min_score: 0.9,
  };
}

const { danmaku_settings: danmaku } = toRefs(formModel);

const fontSizeRules = [(v) => (Number.isFinite(v) && v >= 25) || '最小 25'];
const opacityRules = [(v) => (Number.isFinite(v) && v > 0 && v <= 1) || '0.0~1.0'];
const lineCountRules = [(v) => (Number.isFinite(v) && v >= 0) || '不能为负'];
const speedRules = [(v) => (Number.isFinite(v) && v >= 1) || '最小 1 秒'];
</script>

<style scoped lang="scss">
.danmaku-settings__subhead {
  display: grid;
  gap: var(--csf-space-1);
}

.danmaku-settings__ass {
  margin-top: var(--csf-space-3);
}

/* 来源：一行 5 个紧凑卡片，窄屏降列数 */
.danmaku-settings__sources {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: var(--csf-space-2);
}

.danmaku-settings__source {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--csf-space-2);
  min-width: 0;
  padding: var(--csf-space-2) var(--csf-space-3);
  border: 1px solid var(--csf-border);
  border-radius: var(--csf-radius-sm);
  background: var(--csf-surface);
}

.danmaku-settings__source .csf-field-row__title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (max-width: 1023px) {
  .danmaku-settings__sources {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 599px) {
  .danmaku-settings__sources {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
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

.danmaku-settings__ass .danmaku-settings__row .csf-field-row__control {
  width: 140px;
}
</style>
