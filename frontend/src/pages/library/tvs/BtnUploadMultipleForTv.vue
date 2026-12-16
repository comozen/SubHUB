<template>
  <q-btn
    class="csf-btn-soft"
    color="primary"
    flat
    icon="upload"
    v-bind="$attrs"
    :label="dense ? '' : '上传整季字幕'"
    :loading="opening"
    @click="handleUploadClick"
    title="选择多个字幕上传"
  />

  <q-input
    v-show="false"
    type="file"
    ref="qFile"
    v-model="inputFiles"
    @update:model-value="handleFileChange"
    multiple
    accept=".srt,.ass,.ssa,.sbv,.webvtt"
  />

  <q-dialog v-model="show" transition-show="slide-up" transition-hide="slide-down" @before-show="handleBeforeShow">
    <q-card
      class="upload-dialog relative-position"
      @dragover="handleDragenter"
      @drop="handleDrop"
      @dragleave="handleDragleave"
    >
      <div class="drag-mask row items-center justify-center text-white text-h5" v-if="isDragover">
        放置字幕文件到此处
      </div>
      <q-card-section class="csf-overlay__header">
        <div class="csf-overlay__heading">
          <div class="csf-overlay__title">批量上传</div>
          <div class="csf-overlay__hint">为每个字幕文件选择对应集数</div>
        </div>
        <q-btn icon="close" flat round dense class="csf-icon-btn--md" v-close-popup title="关闭" />
      </q-card-section>

      <q-separator />

      <q-card-section class="upload-dialog__body">
        <div
          v-if="uploadFiles.length === 0"
          class="upload-area column justify-center items-center q-gutter-sm"
          style="min-height: 320px"
        >
          <div>拖拽文件上传</div>
          <div>或者</div>
          <q-btn class="csf-btn-soft" color="primary" label="选择文件" dense flat @click="() => qFile.$el.click()" />
        </div>
        <template v-else>
          <q-list separator>
            <q-item v-for="item in uploadFiles" :key="item.name">
              <q-item-section>{{ item.name }}</q-item-section>
              <q-item-section side class="upload-dialog__select-cell">
                <q-select
                  :disable="submitting"
                  v-model="mapForm[item.name]"
                  :options="items"
                  dense
                  standout
                  class="upload-dialog__select"
                  label="选择对应的集数"
                >
                  <template v-slot:selected>
                    <span v-if="mapForm[item.name]"> 第{{ mapForm[item.name].episode }}集 </span>
                  </template>
                  <template v-slot:option="scope">
                    <q-item v-bind="scope.itemProps" clickable v-ripple>
                      <q-item-section>第{{ scope.opt.episode }}集</q-item-section>
                    </q-item>
                  </template>
                </q-select>
              </q-item-section>

              <q-item-section side>
                <q-btn
                  color="negative"
                  flat
                  icon="delete_outline"
                  dense
                  round
                  class="csf-icon-btn--md"
                  title="删除"
                  @click="handleRemoveFile(item)"
                />
              </q-item-section>
            </q-item>
          </q-list>
        </template>
      </q-card-section>

      <q-separator />

      <q-card-actions class="csf-dialog-actions row items-center">
        <q-btn
          v-if="uploadFiles.length > 0"
          class="csf-btn-soft"
          icon="add"
          label="添加字幕文件"
          color="primary"
          flat
          @click="() => qFile.$el.click()"
        />
        <q-space />
        <q-btn class="csf-btn-ghost" v-close-popup flat color="primary" label="关闭" />
        <q-btn class="csf-btn-soft" type="submit" color="primary" :loading="submitting" @click="upload" label="上传">
          <template v-slot:loading>
            <q-spinner />
          </template>
        </q-btn>
      </q-card-actions>
    </q-card>
  </q-dialog>

  <q-dialog v-model="resultShow" transition-show="slide-up" transition-hide="slide-down">
    <q-card class="upload-result">
      <q-card-section class="csf-overlay__header">
        <div class="csf-overlay__heading">
          <div class="csf-overlay__title">上传结果</div>
          <div class="csf-overlay__hint">成功 {{ result.success.length }} 个，失败 {{ result.fail.length }} 个</div>
        </div>
        <q-btn icon="close" flat round dense class="csf-icon-btn--md" v-close-popup title="关闭" />
      </q-card-section>

      <q-separator />

      <q-card-section class="upload-result__body">
        <q-list separator>
          <q-item v-for="item in result.success" :key="'ok-' + item.name">
            <q-item-section avatar>
              <q-icon name="check_circle" color="positive" />
            </q-item-section>
            <q-item-section>
              <q-item-label>{{ item.name }}</q-item-label>
              <q-item-label caption v-if="item.episode">第{{ item.episode }}集</q-item-label>
            </q-item-section>
          </q-item>
          <q-item v-for="item in result.fail" :key="'fail-' + item.name">
            <q-item-section avatar>
              <q-icon name="error" color="negative" />
            </q-item-section>
            <q-item-section>
              <q-item-label>{{ item.name }}</q-item-label>
              <q-item-label caption class="text-negative">{{ item.message }}</q-item-label>
            </q-item-section>
          </q-item>
        </q-list>
      </q-card-section>

      <q-separator />

      <q-card-actions class="csf-dialog-actions row justify-end">
        <q-btn class="csf-btn-soft" color="primary" flat label="我知道了" v-close-popup />
      </q-card-actions>
    </q-card>
  </q-dialog>
</template>

<script setup>
import { reactive, ref } from 'vue';
import { getSubtitleUploadList } from 'pages/library/use-library';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';
import eventBus from 'vue3-eventbus';
import { getEpisode } from 'src/utils/subtitle';

const props = defineProps({
  items: Array,
  dense: {
    type: Boolean,
    default: false,
  },
  // 打开上传面板前拉取最新剧集明细（剧集卡片不预拉明细）
  beforeOpen: Function,
});

const inputFiles = ref(null);
const qFile = ref(null);
const show = ref(false);
const opening = ref(false);
const submitting = ref(false);
const mapForm = reactive({});
const isDragover = ref(false);
const uploadFiles = ref([]);
const resultShow = ref(false);
const result = reactive({ success: [], fail: [] });

const handleUploadClick = async () => {
  if (opening.value) {
    return;
  }
  opening.value = true;
  try {
    await props.beforeOpen?.();
  } finally {
    opening.value = false;
  }
  show.value = true;
};

const upload = async () => {
  submitting.value = true;
  const success = [];
  const fail = [];
  // eslint-disable-next-line no-restricted-syntax
  for (const file of uploadFiles.value) {
    const item = mapForm[file.name];
    if (!item) {
      fail.push({ name: file.name, message: '未选择对应的集数' });
      // eslint-disable-next-line no-continue
      continue;
    }
    const formData = new FormData();
    formData.append('video_f_path', item.video_f_path);
    formData.append('file', file);
    // eslint-disable-next-line no-await-in-loop
    const [, err] = await LibraryApi.uploadSubtitle(formData);
    if (err) {
      fail.push({
        name: file.name,
        episode: item.episode,
        message: err?.response?.data?.message || err.message || '上传失败',
      });
      // eslint-disable-next-line no-continue
      continue;
    }
    success.push({ name: file.name, episode: item.episode });
    // eslint-disable-next-line no-await-in-loop
    await getSubtitleUploadList();
    // sleep 1s
    // eslint-disable-next-line no-await-in-loop,no-promise-executor-return
    await new Promise((resolve) => setTimeout(resolve, 1000));
    eventBus.emit('subtitle-uploaded');
  }

  submitting.value = false;
  show.value = false;

  if (fail.length === 0) {
    SystemMessage.success('字幕上传成功。如果设置开启了“自动校正时间轴”，处理需要一些时间，请耐心等待', {
      timeout: 3000,
    });
    return;
  }

  result.success = success;
  result.fail = fail;
  resultShow.value = true;
};

const addMapForm = (file) => {
  const episode = getEpisode(file.name);
  const item = props.items.find((i) => i.episode === episode);
  if (item) {
    mapForm[file.name] = item;
  } else {
    mapForm[file.name] = null;
  }
};

const handleNewFileAdded = (file) => {
  if (/\.srt|\.ass|\.ssa|\.sbv|\.webvtt/.test(file.name)) {
    if (!uploadFiles.value.some((f) => f.name === file.name)) {
      uploadFiles.value.push(file);
      addMapForm(file);
    }
  }
};

const handleFileChange = (val) => {
  [].forEach.call(val, (file) => {
    handleNewFileAdded(file);
  });
};

const handleDragenter = (e) => {
  e.preventDefault();
  isDragover.value = true;
};

const handleDragleave = (e) => {
  e.preventDefault();
};

const handleDrop = (e) => {
  e.preventDefault();
  const { files } = e.dataTransfer;
  [].forEach.call(files, (file) => {
    handleNewFileAdded(file);
  });
  handleFileChange(files);
  isDragover.value = false;
};

const handleRemoveFile = (file) => {
  uploadFiles.value = uploadFiles.value.filter((f) => f.name !== file.name);
  delete mapForm[file.name];
};

const handleBeforeShow = () => {
  uploadFiles.value = [];
  Object.keys(mapForm).forEach((key) => {
    delete mapForm[key];
  });
};
</script>

<style lang="scss">
/* 浮层外壳：原先写在内联样式里，移动端要覆盖成底部浮层，统一挪到类上。
   选择器带 .q-dialog__inner 才压得过 Quasar 的 max-width: 560px */
.q-dialog__inner .upload-dialog {
  display: flex;
  flex-direction: column;
  width: min(900px, 92vw);
  max-width: min(900px, 92vw);
  max-height: calc(100vh - 48px);
}

.upload-dialog__body {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
}

.upload-dialog__select {
  width: 200px;
}

.q-dialog__inner .upload-result {
  display: flex;
  flex-direction: column;
  width: min(480px, 92vw);
  max-width: min(480px, 92vw);
  max-height: calc(100vh - 48px);
}

.upload-result__body {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
}

/* 手机 / 触屏平板：与其它浮层一致的底部浮层形态 */
@media (max-width: 599px), (pointer: coarse) and (max-width: 899px) {
  .q-dialog__inner > .upload-dialog,
  .q-dialog__inner > .upload-result {
    position: fixed;
    inset: auto 0 0;
    width: 100vw;
    max-width: 100vw;
    max-height: calc(100vh - 56px);
    max-height: calc(100dvh - 56px);
    border-bottom: 0;
    border-radius: var(--csf-radius-lg) var(--csf-radius-lg) 0 0;
    overflow: hidden;
  }

  /* 每行改为两行：文件名整行，第二行选集数 + 删除 */
  .upload-dialog .q-item {
    flex-wrap: wrap;
    padding: var(--csf-space-2) var(--csf-space-4);
  }

  .upload-dialog .q-item > .q-item__section--main {
    flex: 1 1 100%;
  }

  .upload-dialog__select-cell {
    flex: 1 1 auto;
    min-width: 0;
  }

  .upload-dialog__select {
    width: 100%;
  }

  .upload-dialog .csf-dialog-actions,
  .upload-result .csf-dialog-actions {
    padding-bottom: calc(var(--csf-space-3) + env(safe-area-inset-bottom));
  }
}

.drag-mask {
  position: absolute;
  width: 100%;
  height: 100%;
  z-index: 999;
  background-color: var(--csf-overlay);
}

.upload-area {
  border: 2px dashed var(--csf-text-subtle);
  border-radius: 4px;
}
</style>
