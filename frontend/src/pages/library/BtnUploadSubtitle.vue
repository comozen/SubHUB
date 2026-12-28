<template>
  <q-btn
    :class="dense ? '' : 'csf-btn-soft'"
    color="primary"
    flat
    dense
    icon="upload"
    v-bind="$attrs"
    :loading="uploading"
    :label="dense ? '' : '上传字幕'"
    :title="uploading ? '上传中' : '上传字幕'"
    @click="handleUploadClick"
  >
    <template v-slot:loading>
      <q-spinner :class="dense ? '' : 'on-left'" />
      <template v-if="!dense">上传中</template>
    </template>
  </q-btn>

  <q-input v-show="false" type="file" ref="qFile" v-model="uploadFile" accept=".srt,.ass,.ssa" />
</template>

<script setup>
import { ref, watch } from 'vue';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';

const props = defineProps({
  path: String,
  dense: {
    type: Boolean,
    default: false,
  },
});

const emit = defineEmits(['uploaded']);

const uploadFile = ref(null);
const qFile = ref(null);
const uploading = ref(false);

const handleUploadClick = () => {
  qFile.value.$el.click();
};

const upload = async () => {
  const file = uploadFile.value[0];
  if (!/\.(srt|ass|ssa)$/i.test(file.name)) {
    SystemMessage.error('仅支持 .srt / .ass / .ssa 字幕文件');
    return;
  }
  const formData = new FormData();
  formData.append('video_f_path', props.path);
  formData.append('file', file);
  uploading.value = true;
  try {
    const [, err] = await LibraryApi.uploadSubtitle(formData);
    if (err) {
      SystemMessage.error(err?.response?.data?.message || err.message || '字幕上传失败');
      return;
    }
    SystemMessage.success('字幕上传成功', {
      timeout: 3000,
    });
    emit('uploaded');
  } finally {
    uploading.value = false;
  }
};

watch(uploadFile, () => {
  upload();
});
</script>
