<template>
  <div class="csf-field-row" :class="{ 'csf-field-row--toggle': toggle, 'csf-field-row--stacked': stacked }">
    <div class="csf-field-row__label">
      <div class="csf-field-row__title">{{ label }}</div>
      <div v-if="hint" class="csf-field-row__hint">{{ hint }}</div>
    </div>
    <div class="csf-field-row__control" :class="{ 'csf-field-row__control--inline': toggle }">
      <slot />
    </div>
  </div>
</template>

<script setup>
defineProps({
  label: {
    type: String,
    required: true,
  },
  hint: {
    type: String,
    default: '',
  },
  // 开关类字段：标签与控件同行
  toggle: {
    type: Boolean,
    default: false,
  },
  // 控件独占一行（标签在上）
  stacked: {
    type: Boolean,
    default: false,
  },
});
</script>
