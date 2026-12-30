<template>
  <q-dialog
    v-model="model"
    :position="isMobile ? undefined : 'left'"
    :transition-show="isMobile ? 'slide-up' : undefined"
    :transition-hide="isMobile ? 'slide-down' : undefined"
    class="csf-drawer-root"
  >
    <q-card class="csf-drawer csf-sheet">
      <q-card-section class="csf-overlay__header">
        <q-btn
          v-if="backable"
          icon="arrow_back"
          flat
          round
          dense
          class="csf-icon-btn--md"
          title="返回剧集列表"
          @click="emit('back')"
        />
        <div class="csf-overlay__heading">
          <div class="csf-overlay__title">字幕列表</div>
          <div class="csf-overlay__hint">{{ hint }}</div>
        </div>
        <q-btn icon="close" flat round dense class="csf-icon-btn--md" v-close-popup title="关闭" />
      </q-card-section>

      <q-separator />

      <q-card-section class="csf-drawer__body">
        <div v-if="groups.length === 0" class="csf-overlay__empty">这个视频没有字幕</div>

        <q-list v-else separator class="csf-drawer-list">
          <template v-for="group in groups" :key="group.key">
            <q-item-label header class="csf-drawer-group">
              <span class="csf-drawer-group__pill" :class="`csf-drawer-group__pill--${group.key}`">
                {{ group.label }}
              </span>
            </q-item-label>

            <q-item
              v-for="item in group.items"
              :key="item.key"
              clickable
              v-ripple
              class="csf-drawer-row"
              :title="item.title ?? '点击预览字幕内容'"
              @click="openItem(item)"
            >
              <q-item-section side class="csf-drawer-row__index">{{ item.label }}</q-item-section>

              <q-item-section class="csf-drawer-row__main" :title="item.title ?? item.name">
                <span class="csf-drawer-row__title">{{ item.name }}</span>
                <span v-if="item.subtitle" class="csf-drawer-row__subtitle">{{ item.subtitle }}</span>
              </q-item-section>

              <q-item-section v-if="item.embedded" side class="csf-drawer-row__ops">
                <span v-if="item.readonly" class="csf-chip">只读</span>
                <q-btn
                  v-else
                  class="csf-btn-soft"
                  color="primary"
                  icon="auto_awesome"
                  label="翻译"
                  flat
                  dense
                  title="用 AI 翻译这条字幕，存成同目录下的外挂字幕"
                  :loading="translatingKey === item.key"
                  :disable="translatingKey !== ''"
                  @click.stop="confirmTranslate(item)"
                />
              </q-item-section>

              <q-item-section v-else side class="csf-drawer-row__ops">
                <div class="csf-drawer-row__actions">
                  <q-btn
                    v-if="group.key !== 'danmaku'"
                    :icon="fixState(item).icon"
                    :color="fixState(item).color"
                    :disable="fixState(item).status === 'pending'"
                    flat
                    dense
                    round
                    class="csf-icon-btn"
                    :title="fixState(item).title"
                    @click.stop="fixTimeline(item)"
                  />
                  <q-btn
                    icon="download"
                    color="primary"
                    flat
                    dense
                    round
                    class="csf-icon-btn"
                    title="下载文件"
                    :loading="downloadingKey === item.key"
                    @click.stop="downloadFile(item)"
                  />
                  <q-btn
                    icon="delete_outline"
                    color="negative"
                    flat
                    dense
                    round
                    class="csf-icon-btn"
                    title="删除这个字幕文件"
                    @click.stop="confirmDelete(item)"
                  />
                </div>
              </q-item-section>
            </q-item>
          </template>
        </q-list>
      </q-card-section>
    </q-card>
  </q-dialog>

  <q-dialog v-model="showTranslateDialog" persistent>
    <q-card class="translate-format-dialog">
      <q-card-section class="translate-format-dialog__header">
        <div class="translate-format-dialog__title">AI 翻译</div>
        <q-btn icon="close" flat round dense class="csf-icon-btn" title="关闭" v-close-popup />
      </q-card-section>

      <q-card-section class="translate-format-dialog__body">
        <div class="translate-format-dialog__hint">把这条内封字幕翻译成中文，存成视频同目录下的外挂字幕。</div>

        <div class="translate-format">
          <button
            v-for="option in formatOptions"
            :key="option.value"
            type="button"
            class="translate-format__card"
            :class="{ 'translate-format__card--active': translateFormat === option.value }"
            @click="translateFormat = option.value"
          >
            <span
              class="translate-format__radio"
              :class="{ 'translate-format__radio--active': translateFormat === option.value }"
            ></span>
            <span class="translate-format__text">
              <span class="translate-format__label">{{ option.label }}</span>
              <span class="translate-format__desc">{{ option.desc }}</span>
            </span>
          </button>
        </div>
      </q-card-section>

      <q-card-actions align="right" class="translate-format-dialog__actions">
        <q-btn label="取消" flat class="csf-btn-ghost" v-close-popup />
        <q-btn label="确定" class="csf-btn-soft" @click="startTranslate" />
      </q-card-actions>
    </q-card>
  </q-dialog>
</template>

<script setup>
import { computed, ref, watch } from 'vue';
import { useQuasar } from 'quasar';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';
import { saveAs } from 'src/utils/file-download';
import { doFixSubtitleTimeline, getTimelineFixStatus, getUrl } from 'pages/library/use-library';
import { groupSubtitles, embeddedSubMainName, embeddedSubTitle, embeddedSubSubtitle } from 'src/utils/subtitle';

const props = defineProps({
  modelValue: Boolean,
  videoPath: String,
  videoName: String,
  subUrlList: {
    type: Array,
    default: () => [],
  },
  subFPathList: {
    type: Array,
    default: () => [],
  },
  embeddedSubs: {
    type: Array,
    default: () => [],
  },
  backable: Boolean,
});

const emit = defineEmits(['update:modelValue', 'preview', 'preview-embedded', 'changed', 'back']);

const $q = useQuasar();
// 移动端把左侧抽屉换成底部上滑浮层，与其他浮层同一套
const isMobile = computed(() => $q.screen.lt.sm);

const model = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val),
});

const groups = computed(() => {
  const externalGroups = groupSubtitles(props.subUrlList).map((group) => ({
    ...group,
    label: `${group.label} · ${group.items.length}`,
    items: group.items.map((item) => ({
      ...item,
      key: item.url,
      label: `${item.index + 1}.`,
      fpath: props.subFPathList[item.index] ?? '',
    })),
  }));

  if (props.embeddedSubs.length === 0) {
    return externalGroups;
  }

  return [
    ...externalGroups,
    {
      key: 'embedded',
      label: `内封字幕 · ${props.embeddedSubs.length}`,
      items: props.embeddedSubs.map((sub) => ({
        key: `embedded-${sub.index}`,
        label: `${sub.index}.`,
        name: embeddedSubMainName(sub),
        subtitle: embeddedSubSubtitle(sub),
        title: sub.read_only
          ? `${embeddedSubTitle(sub)}，只读位图字幕，点击预览内容`
          : `${embeddedSubTitle(sub)}，点击预览内容`,
        embedded: true,
        readonly: Boolean(sub.read_only),
        sub,
      })),
    },
  ];
});

// 位图轨也可以点开视频预览，只是不能翻译
const openItem = (item) => {
  if (item.embedded) {
    emit('preview-embedded', item.sub);
  } else {
    emit('preview', item.url);
  }
};

const hint = computed(() => {
  const parts = [];
  if (props.videoName) {
    parts.push(props.videoName);
  }
  if (props.embeddedSubs.length > 0) {
    parts.push(`内封 ${props.embeddedSubs.length} 条`);
  }
  if (props.subUrlList.length > 0) {
    parts.push(`外挂 ${props.subUrlList.length} 条`);
  }
  return parts.join(' · ');
});

const fixState = (item) => {
  const status = getTimelineFixStatus({ videoPath: props.videoPath, subPath: item.fpath });
  switch (status) {
    case 'pending':
      return { status, icon: 'schedule', color: 'warning', title: '时间轴校准排队中' };
    case 'done':
      return { status, icon: 'check_circle', color: 'positive', title: '时间轴校准完成，点击可重新校准' };
    case 'failed':
      return { status, icon: 'error', color: 'negative', title: '时间轴校准失败，点击可重试' };
    default:
      return { status, icon: 'av_timer', color: 'primary', title: '校时间轴' };
  }
};

const fixTimeline = (item) => {
  $q.dialog({
    title: '校准时间轴',
    message: `确定校准「${item.name}」的时间轴吗？会以视频音轨为基准重新对齐，并覆盖这条字幕。`,
    ok: { flat: true, class: 'csf-btn-soft' },
    cancel: { flat: true, class: 'csf-btn-ghost' },
    persistent: true,
  }).onOk(() => {
    doFixSubtitleTimeline({ videoPath: props.videoPath, subPath: item.fpath });
  });
};

// 直接链下载会被浏览器的 MIME 推断改名（.srt/.ass 在服务端被识别成 text/plain，落盘成 .txt），
// 改成拉取成 Blob 用文件名强制保存
const downloadingKey = ref('');

const downloadFile = async (item) => {
  downloadingKey.value = item.key;
  try {
    const res = await fetch(getUrl(item.url));
    if (res.ok === false) {
      throw new Error(`HTTP ${res.status}`);
    }
    saveAs(item.name, await res.blob());
  } catch (e) {
    SystemMessage.error(`下载失败：${e.message}`);
  } finally {
    downloadingKey.value = '';
  }
};

const translatingKey = ref('');

const formatOptions = [
  { value: 'srt', label: 'SRT 格式', desc: '中文单语' },
  { value: 'ass', label: 'ASS 格式', desc: '中外双语' },
];

const showTranslateDialog = ref(false);
const translateFormat = ref('srt');
const translateItem = ref(null);

// 打开抽屉时拉一次最新字幕，翻译在后台完成后再打开就能看到
watch(model, (visible) => {
  if (visible === true) {
    emit('changed');
  }
});

const confirmTranslate = (item) => {
  translateItem.value = item;
  translateFormat.value = 'srt';
  showTranslateDialog.value = true;
};

const startTranslate = async () => {
  const item = translateItem.value;
  if (!item) {
    return;
  }

  showTranslateDialog.value = false;
  translatingKey.value = item.key;

  const [, err] = await LibraryApi.translateEmbeddedSub({
    video_f_path: props.videoPath,
    stream_index: item.sub.index,
    output_format: translateFormat.value,
  });

  translatingKey.value = '';

  if (err !== null) {
    SystemMessage.error(err.message);
    return;
  }

  SystemMessage.success('翻译已开始，可在任务页查看进度');
};

const confirmDelete = (item) => {
  $q.dialog({
    title: '删除字幕文件',
    message: `确定删除「${item.name}」吗？会直接删除本地文件，不可恢复。`,
    ok: { flat: true, class: 'csf-btn-soft' },
    cancel: { flat: true, class: 'csf-btn-ghost' },
    persistent: true,
  }).onOk(async () => {
    const [, err] = await LibraryApi.deleteSubtitle({
      video_f_path: props.videoPath,
      sub_f_path: item.fpath,
    });
    if (err !== null) {
      SystemMessage.error(err.message);
      return;
    }
    SystemMessage.success('字幕文件已删除');
    emit('changed');
  });
};
</script>

<style scoped lang="scss">
.q-dialog__inner .translate-format-dialog {
  width: min(92vw, 460px);
  max-width: min(92vw, 460px);
}

.translate-format-dialog__header {
  display: flex;
  align-items: center;
  gap: var(--csf-space-3);
  padding: var(--csf-space-4) var(--csf-space-5) var(--csf-space-2);
}

.translate-format-dialog__title {
  flex: 1 1 auto;
  font-size: 16px;
  font-weight: 700;
  line-height: 1.4;
  color: var(--csf-text);
}

.translate-format-dialog__body {
  padding: 0 var(--csf-space-5) var(--csf-space-4);
}

.translate-format-dialog__hint {
  margin-bottom: var(--csf-space-3);
  font-size: 13px;
  line-height: 1.6;
  color: var(--csf-text-muted);
}

.translate-format {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--csf-space-3);
}

.translate-format__card {
  display: flex;
  align-items: center;
  gap: var(--csf-space-3);
  padding: var(--csf-space-3) var(--csf-space-4);
  border: 1px solid var(--csf-border);
  border-radius: var(--csf-radius-md);
  background: var(--csf-surface);
  cursor: pointer;
  text-align: left;
  transition: border-color 0.2s ease, background-color 0.2s ease;
}

.translate-format__card:hover {
  border-color: var(--csf-primary-ring);
}

.translate-format__card--active {
  border-color: var(--csf-primary);
  background: var(--csf-primary-soft);
}

.translate-format__radio {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: 18px;
  height: 18px;
  border: 2px solid var(--csf-text-subtle);
  border-radius: 50%;
}

.translate-format__radio--active {
  border-color: var(--csf-primary);
}

.translate-format__radio--active::after {
  content: '';
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--csf-primary);
}

.translate-format__text {
  display: grid;
  gap: 2px;
  min-width: 0;
}

.translate-format__label {
  font-size: 15px;
  font-weight: 600;
  line-height: 1.4;
  color: var(--csf-text);
}

.translate-format__desc {
  font-size: 12px;
  line-height: 1.4;
  color: var(--csf-text-muted);
}

.translate-format-dialog__actions {
  padding: 0 var(--csf-space-5) var(--csf-space-4);
}

@media (max-width: 599px) {
  .translate-format {
    grid-template-columns: 1fr;
  }
}
</style>
