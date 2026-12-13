<template>
  <q-btn
    :class="dense ? '' : 'csf-btn-soft'"
    color="primary"
    flat
    dense
    icon="upload"
    v-bind="$attrs"
    :loading="isInQueue"
    :label="dense ? '' : '上传字幕'"
    :title="isInQueue ? '字幕处理中' : '上传字幕'"
    @click="handleUploadClick"
  >
    <template v-slot:loading>
      <q-spinner :class="dense ? '' : 'on-left'" />
      <template v-if="!dense">字幕处理中</template>
    </template>
  </q-btn>

  <q-input v-show="false" type="file" ref="qFile" v-model="uploadFile" accept=".srt,.ass,.ssa,.sbv,.webvtt" />
</template>

<script setup>
import { ref, watch, watchEffect } from 'vue';
import { getSubtitleUploadList, subtitleUploadList } from 'pages/library/use-library';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';
import eventBus from 'vue3-eventbus';

const props = defineProps({
  path: String,
  dense: {
    type: Boolean,
    default: false,
  },
});

const uploadFile = ref(null);
const qFile = ref(null);
const isInQueue = ref(false);

watchEffect(() => {
  isInQueue.value = subtitleUploadList.value.some((item) => item.video_f_path === props.path);
});

const handleUploadClick = () => {
  qFile.value.$el.click();
};

const upload = async () => {
  const formData = new FormData();
  formData.append('video_f_path', props.path);
  formData.append('file', uploadFile.value[0]);
  isInQueue.value = true;
  const [, err] = await LibraryApi.uploadSubtitle(formData);
  if (err) {
    isInQueue.value = false;
    SystemMessage.error(err?.response?.data?.message || err.message || '字幕上传失败');
    return;
  }
  SystemMessage.success('字幕已加入处理队列，稍后会自动刷新结果', {
    timeout: 3000,
  });
  await getSubtitleUploadList();
  eventBus.emit('subtitle-uploaded');
};

watch(uploadFile, () => {
  upload();
});
</script>
