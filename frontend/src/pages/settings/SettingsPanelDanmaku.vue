<template>
  <div class="danmaku-settings">
    <div class="csf-field-row">
      <div class="csf-field-row__title">弹幕搜索</div>
      <div class="csf-field-row__hint">开启后在字幕搜索面板即可按站点搜索弹幕（MVP 仅支持腾讯源）。</div>
    </div>

    <div class="csf-field csf-field--switch">
      <q-toggle v-model="local.enabled" label="启用弹幕搜索" @update:model-value="emitChange" />
    </div>

    <template v-if="local.enabled">
      <div class="csf-field-row__title" style="margin-top: 16px">弹幕来源</div>
      <div v-for="src in local.sources" :key="src.name" class="csf-field csf-field--switch">
        <q-toggle
          v-model="src.enable"
          :label="src.name"
          :disable="src.name !== '腾讯'"
          @update:model-value="emitChange"
        />
      </div>
    </template>
  </div>
</template>

<script setup>
import { reactive, watch } from 'vue';

const props = defineProps({ modelValue: Object });

const emit = defineEmits(['update:modelValue']);

const local = reactive({
  enabled: false,
  sources: [],
});

watch(
  () => props.modelValue,
  (val) => {
    if (val) {
      local.enabled = val.enabled ?? false;
      local.sources = (val.sources ?? []).map((s) => ({ name: s.name, enable: s.enable }));
    }
  },
  { immediate: true }
);

const emitChange = () => {
  emit('update:modelValue', {
    ...props.modelValue,
    enabled: local.enabled,
    sources: local.sources.map((s) => ({ name: s.name, enable: s.enable })),
    ass: props.modelValue?.ass || { font: '黑体', font_size: 60, line_count: 15, speed: 8, text_opacity: 1.0 },
    min_score: props.modelValue?.min_score ?? 0.9,
  });
};
</script>
