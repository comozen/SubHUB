<template>
  <div class="csf-field-group">
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">上传字幕时自动校正时间轴</div>
        <div class="csf-field-row__hint">手动上传字幕后自动校准时间轴，AI 翻译的字幕不受影响。</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.fix_time_line" />
      </div>

      <div v-if="form.fix_time_line" class="csf-field-row__extra">
        <div class="csf-field-sub">
          <div class="timeline-settings__row">
            <div class="csf-field-row__label">
              <div class="csf-field-row__title">时间轴最大偏移</div>
            </div>
            <div class="csf-field-row__control">
              <q-input
                v-model.number="formModel.timeline_fixer_settings.max_offset_time"
                type="number"
                standout
                dense
                suffix="秒"
                :rules="timelineMaxOffsetRules"
              />
            </div>
          </div>

          <div class="timeline-settings__row">
            <div class="csf-field-row__label">
              <div class="csf-field-row__title">时间轴最小偏移</div>
            </div>
            <div class="csf-field-row__control">
              <q-input
                v-model.number="formModel.timeline_fixer_settings.min_offset"
                type="number"
                standout
                dense
                suffix="秒"
                step="0.1"
                :rules="timelineMinOffsetRules"
              />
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

const timelineMaxOffsetRules = [
  (val) => Number.isFinite(val) || '请输入数字',
  (val) => val >= 1 || '不能小于 1',
  (val) => val <= 700 || '不能大于 700',
];

const timelineMinOffsetRules = [
  (val) => Number.isFinite(val) || '请输入数字',
  (val) => val > 0 || '必须大于 0',
  (val) => val <= 1 || '不能大于 1',
];

const { advanced_settings: form } = toRefs(formModel);
</script>

<style scoped lang="scss">
/* 时间轴偏移：父级开关的子项，标签列沿用外层行的定宽 */
.timeline-settings__row {
  display: grid;
  grid-template-columns: var(--csf-field-label-width) minmax(0, 1fr);
  align-items: center;
  gap: var(--csf-field-gap);
  min-width: 0;
}

@media (max-width: 768px) {
  .timeline-settings__row {
    grid-template-columns: minmax(0, 1fr);
    gap: var(--csf-space-3);
  }
}
</style>
