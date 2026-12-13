<template>
  <div class="csf-field-group">
    <div class="csf-field-row csf-field-row--stacked">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">字幕保存的命名格式</div>
      </div>
      <div class="csf-field-row__control">
        <div class="name-format-list">
          <div
            v-for="(v, k) in SUB_NAME_FORMAT_NAME_MAP"
            :key="k"
            class="name-format-row"
            :class="{ 'name-format-row--active': form.sub_name_formatter === ~~k }"
          >
            <div class="name-format-row__radio">
              <q-radio v-model="form.sub_name_formatter" :val="~~k" />
            </div>
            <div class="name-format-row__content">
              <div class="name-format-row__title">{{ v }}</div>
              <div class="name-format-row__caption">{{ subNameFormatDescMap[k] }}</div>
            </div>
          </div>
        </div>
        <q-banner dense class="csf-banner csf-banner--danger">
          修改此选项后需要重启容器。下次启动时会批量整理字幕命名，耗时可能较长。
        </q-banner>
      </div>
    </div>
  </div>
</template>

<script setup>
import {
  SUB_NAME_FORMAT_EMBY,
  SUB_NAME_FORMAT_NORMAL,
  SUB_NAME_FORMAT_NAME_MAP,
  SUB_NAME_VIDEO,
} from 'src/constants/SettingConstants';
import { formModel } from 'pages/settings/use-settings';
import { toRefs } from '@vueuse/core';

const subNameFormatDescMap = {
  [SUB_NAME_FORMAT_NORMAL]: '兼容性更好，AAA.zh.ass or AAA.zh.default.ass。',
  [SUB_NAME_FORMAT_EMBY]: 'AAA.chinese(简英,subhd).ass or AAA.chinese(简英,xunlei).default.ass。',
  [SUB_NAME_VIDEO]: '无语言描述后缀，AAA.ass or AAA.srt',
};

const { advanced_settings: form } = toRefs(formModel);
</script>

<style scoped lang="scss">
/* 命名格式：单选 + 说明 */
.name-format-list {
  display: grid;
  gap: var(--csf-space-2);
  width: 100%;
}

.name-format-row {
  display: grid;
  grid-template-columns: 28px minmax(0, 1fr);
  align-items: start;
  gap: var(--csf-space-3);
  padding: var(--csf-space-3) var(--csf-space-4);
  border: 1px solid var(--csf-border-faint);
  border-radius: var(--csf-radius-sm);
  background: var(--csf-surface);
}

.name-format-row--active {
  border-color: var(--csf-primary-soft-strong);
  background: var(--csf-primary-soft);
}

.name-format-row__radio {
  display: flex;
  align-items: center;
  justify-content: center;
}

.name-format-row__content {
  min-width: 0;
}

.name-format-row__title {
  font-size: 14px;
  font-weight: 600;
  line-height: 1.5;
  color: var(--csf-text);
}

.name-format-row__caption {
  margin-top: var(--csf-space-1);
  font-size: 12px;
  line-height: 1.5;
  color: var(--csf-text-muted);
  word-break: break-all;
}
</style>
