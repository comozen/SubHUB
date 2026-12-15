<template>
  <q-dialog v-model="model">
    <q-card class="sub-text-preview">
      <q-card-section class="row items-center no-wrap q-pb-sm">
        <div class="text-subtitle2 ellipsis" :title="fileName">{{ fileName }}</div>
        <q-space />
        <q-btn icon="close" flat round dense class="csf-icon-btn--md" v-close-popup title="关闭" />
      </q-card-section>

      <q-separator />

      <q-card-section class="sub-text-preview__body">
        <div v-if="loading" class="text-muted">正在加载…</div>
        <div v-else-if="error" class="text-negative">{{ error }}</div>
        <div v-else-if="cues.length === 0" class="text-muted">没有解析到字幕内容</div>

        <q-virtual-scroll v-else :items="cues" separator class="sub-text-preview__list">
          <template #default="{ item }">
            <q-item dense>
              <q-item-section side class="sub-text-preview__time">{{ item.start }} → {{ item.end }}</q-item-section>
              <q-item-section class="sub-text-preview__text">{{ item.text }}</q-item-section>
            </q-item>
          </template>
        </q-virtual-scroll>
      </q-card-section>
    </q-card>
  </q-dialog>
</template>

<script setup>
import { computed, ref, watch } from 'vue';
import { getUrl } from 'pages/library/use-library';
import { decodeSubtitle, parseSubtitle } from 'src/utils/subtitle';
import { fileNameFromUrl } from 'src/utils/common';

const props = defineProps({
  modelValue: Boolean,
  url: String,
  name: String,
});

const emit = defineEmits(['update:modelValue']);

const model = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val),
});

const loading = ref(false);
const error = ref('');
const cues = ref([]);

const fileName = computed(() => props.name ?? fileNameFromUrl(props.url));

watch(
  () => [props.modelValue, props.url],
  async ([visible, url]) => {
    if (visible !== true) {
      return;
    }

    loading.value = true;
    error.value = '';
    cues.value = [];

    try {
      if (url) {
        const res = await fetch(getUrl(url), { cache: 'no-store' });
        if (res.ok === false) {
          throw new Error(`HTTP ${res.status}`);
        }
        cues.value = parseSubtitle(decodeSubtitle(await res.arrayBuffer()), fileName.value);
      }
    } catch (e) {
      error.value = `字幕加载失败：${e.message}`;
    } finally {
      loading.value = false;
    }
  },
  { immediate: true }
);
</script>

<style scoped lang="scss">
.sub-text-preview {
  width: min(92vw, 720px);
}

.sub-text-preview__body {
  height: min(60vh, 520px);
  padding: 0;
}

.sub-text-preview__list {
  height: 100%;
}

.sub-text-preview__time {
  width: 190px;
  font-size: 12px;
  color: var(--csf-text-subtle);
  white-space: nowrap;
}

.sub-text-preview__text {
  font-size: 13px;
  line-height: 1.6;
  color: var(--csf-text);
  white-space: pre-wrap;
  word-break: break-word;
}
</style>
