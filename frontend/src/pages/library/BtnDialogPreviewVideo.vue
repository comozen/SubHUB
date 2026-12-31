<template>
  <q-btn
    v-if="trigger"
    color="primary"
    icon="smart_display"
    flat
    dense
    class="csf-icon-btn"
    v-bind="$attrs"
    @click="handleBtnClick"
    title="预览"
  />

  <q-dialog
    v-model="visible"
    transition-show="slide-up"
    transition-hide="slide-down"
    @before-show="handleBeforeShow"
    @hide="stopPlayback"
  >
    <q-card class="preview-dialog csf-sheet">
      <q-card-section class="preview-dialog__header">
        <div class="preview-dialog__title" :title="fileName">{{ displayTitle }}</div>

        <div v-if="subtitleUrls.length || moviSubTracks.length" class="preview-dialog__sub">
          <div class="preview-dialog__sub-picker-wrap">
            <button type="button" class="preview-dialog__sub-picker" title="切换字幕">
              <q-icon name="subtitles" size="18px" />
              <span class="preview-dialog__sub-picker-label">字幕</span>
              <span class="preview-dialog__sub-picker-name">{{ selectedSubName }}</span>
              <q-icon name="arrow_drop_down" size="20px" />
            </button>

            <q-menu v-model="subMenuVisible" anchor="bottom left" self="top left" :offset="[0, 4]">
              <q-list dense class="preview-dialog__sub-options">
                <q-item
                  v-for="option in subtitleOptions"
                  :key="option.value || '__off__'"
                  v-close-popup
                  clickable
                  :active="option.value === currentSelection"
                  @click="applySubtitleSelection(option.value)"
                >
                  <q-item-section class="preview-dialog__sub-option-label" :title="option.label">
                    {{ option.label }}
                  </q-item-section>
                  <q-item-section v-if="option.value === currentSelection" side>
                    <q-icon name="check" size="18px" />
                  </q-item-section>
                </q-item>
              </q-list>
            </q-menu>
          </div>

          <div v-if="!isDanmaku" class="preview-dialog__sub-size" role="group" aria-label="字幕字号">
            <button
              type="button"
              class="preview-dialog__sub-step"
              title="缩小字幕"
              :disabled="isMinFontSize"
              @click="stepSubFontSize(-1)"
            >
              <q-icon name="remove" size="18px" />
            </button>
            <span class="preview-dialog__sub-size-value">{{ subFontSize }}px</span>
            <button
              type="button"
              class="preview-dialog__sub-step"
              title="放大字幕"
              :disabled="isMaxFontSize"
              @click="stepSubFontSize(1)"
            >
              <q-icon name="add" size="18px" />
            </button>
          </div>

          <span v-if="subLoadError" class="text-negative">{{ subLoadError }}</span>
        </div>

        <q-btn icon="close" flat round dense class="csf-icon-btn--md" v-close-popup title="关闭" />
      </q-card-section>

      <q-separator />

      <q-card-section class="preview-dialog__body">
        <div v-if="playError" class="preview-dialog__error">
          <q-icon name="error_outline" size="3rem" color="negative" />
          <div class="text-body1">这个文件播放失败了</div>
          <div class="text-muted">{{ playError }}</div>
        </div>

        <div v-else class="preview-dialog__stage">
          <MoviPlayer
            ref="moviRef"
            class="preview-dialog__player"
            :src="playUrl"
            controls
            autoplay
            controlslist="nocc nopip"
            @ready="handleMoviReady"
            @timeupdate="handleTimeUpdate"
            @error="handleMoviError"
            @errordisplay="handleMoviErrorDisplay"
          />

          <div v-if="!playerReady" class="preview-dialog__placeholder">
            <q-spinner size="42px" color="primary" />
            <span>正在加载播放器…</span>
          </div>

          <DanmakuOverlay
            v-if="isDanmaku && danmakuParsed"
            :parsed="danmakuParsed"
            :get-time="readCurrentTime"
            :host="moviEl"
          />
        </div>
      </q-card-section>
    </q-card>
  </q-dialog>
</template>

<script setup>
import { computed, defineAsyncComponent, onBeforeUnmount, ref, watch } from 'vue';
import { LocalStorage } from 'quasar';
import { getUrl } from 'pages/library/use-library';
import { decodeSubtitle, parseSubtitle, subTimeToSeconds, isDanmakuSub } from 'src/utils/subtitle';
import { parseDanmakuAss } from 'src/utils/danmaku';
import { fileNameFromUrl, getMediaTitle } from 'src/utils/common';
import { windowEndIndex, windowStartIndex } from 'src/utils/time-window';
import DanmakuOverlay from 'pages/library/DanmakuOverlay.vue';

// movi-player 默认构建把 FFmpeg WASM 内嵌在 JS 里（约 12MB），所以只在打开预览时才加载
const MoviPlayer = defineAsyncComponent(() => import('movi-player/vue').then((m) => m.MoviPlayer));

const props = defineProps({
  path: String,
  videoUrl: String,
  onBtnClick: Function,
  // 由外部直接 open() 时隐藏自带的预览按钮
  trigger: {
    type: Boolean,
    default: true,
  },
  subtitleUrlList: {
    type: Array,
    default: () => [],
  },
  embeddedSubs: {
    type: Array,
    default: () => [],
  },
});

const SUB_FONT_SIZES = [20, 24, 28, 32, 38, 44];

const visible = ref(false);
const subMenuVisible = ref(false);
const moviRef = ref(null);
const moviEl = ref(null);
const selectedSub = ref('');
const moviSubTracks = ref([]);
const selectedMoviTrackId = ref(null);
const playError = ref('');
const playUrl = ref('');
const playerReady = ref(false);
const subLoadError = ref('');
// 字幕按开始时间排序并建索引，timeupdate 只扫当前窗口，不再全量 filter
let cues = [];
let cueStarts = [];
let cueMaxDuration = 0;

const setCues = (list) => {
  cues = [...list].sort((a, b) => a.start - b.start);
  cueStarts = cues.map((cue) => cue.start);
  cueMaxDuration = cues.reduce((max, cue) => Math.max(max, cue.end - cue.start), 0);
};

const activeTexts = ref([]);
// 弹幕走独立滚动渲染层（保留 \move/\pos），对白字幕走文本 overlay
const isDanmaku = ref(false);
const danmakuParsed = ref(null);
const readCurrentTime = () => moviEl.value?.currentTime ?? 0;
const subFontSize = ref(Number(LocalStorage.getItem('previewSubFontSize')) || 28);
// 外部打开时指定要选中的内嵌轨（id 是容器流索引，label/language 用于兜底匹配）
const pendingTrackHint = ref(null);

// 对白字幕层和弹幕层一样挂进播放器的 shadowRoot：全屏元素是播放器本体，
// 留在 stage 里全屏时不会渲染；shadowRoot 内 scoped CSS 进不去，所以样式全部内联。
// 节点由脚本创建、不写进模板：模板节点一旦被移出 stage，Vue 再插入它的兄弟节点会抛 insertBefore
const subtitleRootEl = document.createElement('div');
subtitleRootEl.style.cssText = 'position:absolute;inset:0;z-index:3;pointer-events:none;display:none;';
const subtitleBoxEl = document.createElement('div');
subtitleBoxEl.style.cssText =
  'position:absolute;left:0;right:0;bottom:64px;padding:0 var(--csf-space-5);' +
  'color:var(--csf-on-media);line-height:1.3;text-align:center;' +
  'text-shadow:var(--csf-on-media-shadow) 1px 0 1px,var(--csf-on-media-shadow) 0 1px 1px,' +
  'var(--csf-on-media-shadow) -1px 0 1px,var(--csf-on-media-shadow) 0 -1px 1px;';
subtitleBoxEl.style.fontSize = `${subFontSize.value}px`;
subtitleRootEl.appendChild(subtitleBoxEl);

watch(moviEl, (el) => {
  const target = el?.shadowRoot;
  if (!target) {
    subtitleRootEl.remove();
    return;
  }
  if (subtitleRootEl.parentNode !== target) {
    target.appendChild(subtitleRootEl);
  }
});

watch(subFontSize, (size) => {
  subtitleBoxEl.style.fontSize = `${size}px`;
});

watch([activeTexts, isDanmaku], ([texts, danmaku]) => {
  subtitleRootEl.style.display = danmaku || texts.length === 0 ? 'none' : 'block';
  subtitleBoxEl.replaceChildren(
    ...texts.map((text) => {
      const line = document.createElement('p');
      line.style.cssText = 'margin:4px 0 0;white-space:pre-wrap;word-break:break-word;';
      line.textContent = text;
      return line;
    })
  );
});

onBeforeUnmount(() => {
  subtitleRootEl.remove();
});

let lastKnownTime = 0;
let fullscreenRestoreUntil = 0;

const fileName = computed(() => fileNameFromUrl(props.path));
// 标题只显示正片名，完整文件名放 tooltip；否则长文件名的片子会把头部控件挤走
const displayTitle = computed(() => getMediaTitle(props.path));
// 剧集接口的 sub_url_list 可能是 null，统一按空数组兜底
const subtitleUrls = computed(() => props.subtitleUrlList ?? []);

const isMinFontSize = computed(() => subFontSize.value <= SUB_FONT_SIZES[0]);
const isMaxFontSize = computed(() => subFontSize.value >= SUB_FONT_SIZES[SUB_FONT_SIZES.length - 1]);

// 内封轨优先用 SubHUB 自己解析的显示名（按流索引对应），读不到再用播放器读到的容器元数据
const embeddedSubLabels = computed(() => {
  const map = new Map();
  (props.embeddedSubs ?? []).forEach((sub) => {
    const label = sub.display_name || sub.language_name;
    if (label) {
      map.set(sub.index, label);
    }
  });
  return map;
});

const moviTrackLabel = (track) => embeddedSubLabels.value.get(track.id) || track.label || track.language || track.codec;

// 选择器的取值：'' 关闭 / 外挂字幕 URL / `movi:<内嵌轨 id>`
const currentSelection = computed(() =>
  selectedMoviTrackId.value === null ? selectedSub.value : `movi:${selectedMoviTrackId.value}`
);

const subtitleOptions = computed(() => [
  { label: '关闭字幕', value: '' },
  ...subtitleUrls.value.map((url) => ({ label: fileNameFromUrl(url), value: url })),
  ...moviSubTracks.value.map((track) => ({ label: `内嵌 · ${moviTrackLabel(track)}`, value: `movi:${track.id}` })),
]);

const selectedSubName = computed(() => {
  if (selectedMoviTrackId.value !== null) {
    const track = moviSubTracks.value.find((t) => t.id === selectedMoviTrackId.value);
    return track ? `内嵌 · ${moviTrackLabel(track)}` : '内嵌字幕';
  }
  if (selectedSub.value === '') {
    return '已关闭';
  }
  return fileNameFromUrl(selectedSub.value);
});

const applyActiveTexts = (time) => {
  const texts = [];
  const from = windowStartIndex(cueStarts, time - cueMaxDuration);
  const to = windowEndIndex(cueStarts, time);

  for (let i = from; i < to; i += 1) {
    const cue = cues[i];
    if (time < cue.end && cue.text !== '') {
      texts.push(cue.text);
    }
  }

  activeTexts.value = texts;
};

const updateActiveTexts = () => {
  applyActiveTexts(moviEl.value?.currentTime ?? 0);
};

// timeupdate 的 detail 就是当前播放时间，直接用它，不依赖元素引用是否已经就绪
const handleTimeUpdate = (detail) => {
  const time = typeof detail === 'number' ? detail : moviEl.value?.currentTime ?? 0;

  // movi-player 退出全屏时会把播放管线重置回 0，发现进度倒退就 seek 回退出前的位置
  if (performance.now() < fullscreenRestoreUntil && lastKnownTime > 1 && time < lastKnownTime - 1) {
    fullscreenRestoreUntil = 0;
    try {
      moviEl.value.currentTime = lastKnownTime;
      return;
    } catch {
      // 管线还没就绪时 setter 可能被忽略，这次不恢复，等下次播放
    }
  }

  lastKnownTime = time;
  applyActiveTexts(time);
};

const loadSubtitle = async (url) => {
  subLoadError.value = '';
  activeTexts.value = [];
  isDanmaku.value = false;
  danmakuParsed.value = null;

  if (!url) {
    setCues([]);
    return;
  }

  try {
    const res = await fetch(getUrl(url), { cache: 'no-store' });
    if (res.ok === false) {
      throw new Error(`HTTP ${res.status}`);
    }
    const name = fileNameFromUrl(url);
    const text = decodeSubtitle(await res.arrayBuffer());

    if (isDanmakuSub(name)) {
      const parsed = parseDanmakuAss(text);
      if (parsed.events.length === 0) {
        subLoadError.value = '没有解析到弹幕内容';
      } else {
        isDanmaku.value = true;
        danmakuParsed.value = parsed;
      }
      setCues([]);
      return;
    }

    setCues(
      parseSubtitle(text, name).map((cue) => ({
        start: subTimeToSeconds(cue.start),
        end: subTimeToSeconds(cue.end),
        text: cue.text,
      }))
    );

    if (cues.length === 0) {
      subLoadError.value = '没有解析到字幕内容';
    }
  } catch (e) {
    setCues([]);
    subLoadError.value = `字幕加载失败：${e.message}`;
  }

  updateActiveTexts();
};

const applySubtitleSelection = (value) => {
  const player = moviEl.value?.player;

  if (typeof value === 'string' && value.startsWith('movi:')) {
    selectedMoviTrackId.value = Number(value.slice('movi:'.length));
    selectedSub.value = '';
    loadSubtitle('');
    player?.selectSubtitleTrack?.(selectedMoviTrackId.value);
    return;
  }

  selectedMoviTrackId.value = null;
  player?.selectSubtitleTrack?.(null);
  selectedSub.value = value;
  loadSubtitle(value);
};

// 播放器自带的内嵌字幕轨只在底层 player 上能读写（元素层只暴露外挂字幕的语言接口），
// 默认关掉它，字幕统一走头部这个选择器，避免和我们的叠加层同时出字
const findPendingTrack = (tracks) => {
  const hint = pendingTrackHint.value;
  if (!hint) {
    return null;
  }
  if (typeof hint.id === 'number') {
    const byId = tracks.find((track) => track.id === hint.id);
    if (byId) {
      return byId;
    }
  }
  if (hint.label) {
    const byLabel = tracks.find((track) => track.label === hint.label);
    if (byLabel) {
      return byLabel;
    }
  }
  if (hint.language) {
    return tracks.find((track) => track.language === hint.language) ?? null;
  }
  return null;
};

const syncMoviSubtitleTracks = () => {
  const player = moviEl.value?.player;
  const tracks = player?.getSubtitleTracks?.() ?? [];
  moviSubTracks.value = tracks;

  // 外部指定了要预览的内嵌轨：轨道列表可能在 ready 之后才齐，齐了就自动选中
  if (pendingTrackHint.value) {
    const track = findPendingTrack(tracks);
    if (track) {
      pendingTrackHint.value = null;
      applySubtitleSelection(`movi:${track.id}`);
      return;
    }
  }

  if (selectedMoviTrackId.value === null && tracks.length > 0) {
    player?.selectSubtitleTrack?.(null);
  }
};

const showDialog = () => {
  if (props.onBtnClick) {
    props.onBtnClick((flag) => {
      if (flag) {
        visible.value = true;
      }
    });
  } else {
    visible.value = true;
  }
};

// 供字幕列表的内封轨直接打开：不导出，播放器里选中对应的内嵌轨
const open = (options = {}) => {
  pendingTrackHint.value = options.trackHint ?? null;
  showDialog();
};

const handleBtnClick = () => {
  pendingTrackHint.value = null;
  showDialog();
};

defineExpose({ open });

const stepSubFontSize = (step) => {
  const index = Math.max(SUB_FONT_SIZES.indexOf(subFontSize.value), 0);
  const next = SUB_FONT_SIZES[Math.min(Math.max(index + step, 0), SUB_FONT_SIZES.length - 1)];
  if (next === subFontSize.value) {
    return;
  }

  subFontSize.value = next;
  LocalStorage.set('previewSubFontSize', next);
};

// 元素只在退出全屏那一刻打标，之后的 timeupdate 才有机会把进度拉回去
const handleFullscreenChange = (event) => {
  if (event?.detail?.fullscreen === false) {
    fullscreenRestoreUntil = performance.now() + 3000;
  }
};

const handleMoviReady = (el) => {
  moviEl.value = el;
  playerReady.value = true;
  // 封装只桥接了 timeupdate，拖动后要立刻刷新叠加字幕得自己听 seeked
  el?.addEventListener?.('seeked', updateActiveTexts);
  el?.addEventListener?.('fullscreenchange', handleFullscreenChange);
  // 轨道列表要等源加载完才有，ready 时可能还是空的
  el?.addEventListener?.('trackschange', syncMoviSubtitleTracks);
  el?.addEventListener?.('loadedmetadata', syncMoviSubtitleTracks);
  syncMoviSubtitleTracks();
  updateActiveTexts();
};

const handleMoviErrorDisplay = (detail) => {
  playError.value = typeof detail === 'string' ? detail : detail?.message ?? '未知错误';
};

const handleMoviError = (detail) => {
  if (playError.value === '') {
    playError.value = detail?.message ?? String(detail ?? '未知错误');
  }
};

// 关闭时立刻中止视频请求：只销毁播放器不保证马上断掉已经发出的 Range 请求，
// 残留连接会占着同域并发连接数，让其它接口请求排队
const stopPlayback = () => {
  pendingTrackHint.value = null;
  const el = moviEl.value;
  moviEl.value = null;
  if (!el) {
    return;
  }
  el.pause?.();
  el.removeAttribute?.('src');
  el.load?.();
};

const handleBeforeShow = () => {
  playError.value = props.videoUrl ? '' : '没有拿到视频直链，媒体目录可能没有挂载到静态路由';
  playUrl.value = props.videoUrl ? getUrl(props.videoUrl) : '';
  playerReady.value = false;
  lastKnownTime = 0;
  fullscreenRestoreUntil = 0;
  moviSubTracks.value = [];
  selectedMoviTrackId.value = null;
  // 默认不显示字幕，要看再自己选
  selectedSub.value = '';
  loadSubtitle('');
};
</script>

<style scoped lang="scss">
/* 弹窗宽度跟着视频走：舞台按 16:9 且高度受视口约束，外层不再写死 94vw，
   否则大屏上视频两侧会留出大片空白，看起来像被“撑开” */
.q-dialog__inner .preview-dialog {
  max-width: min(94vw, 1280px);
}

.preview-dialog__header {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: var(--csf-space-3);
  /* 头部不参与撑开弹窗：宽度跟随卡片正文（width: 0 + min-width: 100% 的常用写法） */
  width: 0;
  min-width: 100%;
  overflow: hidden;
  padding: var(--csf-space-4) var(--csf-space-5);
}

/* 标题占满剩余宽度，太长就省略，不把右侧控件和关闭按钮挤出去 */
.preview-dialog__title {
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 16px;
  font-weight: 700;
  line-height: 1.4;
  color: var(--csf-text);
}

.preview-dialog__sub {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--csf-space-2);
  /* 窄屏换行后也靠右，和关闭按钮挨在一起 */
  margin-left: auto;
  flex: 0 1 auto;
  min-width: 0;
  font-size: 13px;
  color: var(--csf-text);
}

.preview-dialog__sub-picker-wrap {
  display: inline-flex;
  min-width: 0;
}

/* 字幕名再长也只占固定宽度并省略，不能被它撑开头部 */
.preview-dialog__sub-options {
  min-width: 240px;
  max-width: min(90vw, 460px);
  max-height: 50vh;
  overflow-y: auto;
}

.preview-dialog__sub-option-label {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.preview-dialog__sub-picker,
.preview-dialog__sub-size {
  display: inline-flex;
  align-items: center;
  height: 36px;
  border: 1px solid var(--csf-border);
  border-radius: var(--csf-radius-sm);
  background: var(--csf-field);
}

.preview-dialog__sub-picker {
  gap: var(--csf-space-1);
  min-width: 0;
  padding: 0 var(--csf-space-2) 0 var(--csf-space-3);
  color: var(--csf-text);
  font-size: 13px;
  cursor: pointer;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.preview-dialog__sub-picker:hover,
.preview-dialog__sub-picker:focus-visible {
  border-color: var(--csf-primary);
  background: var(--csf-primary-soft);
  outline: none;
}

.preview-dialog__sub-picker-label {
  color: var(--csf-text-muted);
}

.preview-dialog__sub-picker-name {
  flex: 0 1 auto;
  min-width: 0;
  max-width: 240px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 600;
}

.preview-dialog__sub-size {
  gap: 2px;
  padding: 0 2px;
}

.preview-dialog__sub-step {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border: none;
  border-radius: var(--csf-radius-sm);
  background: transparent;
  color: var(--csf-text);
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.preview-dialog__sub-step:hover:not(:disabled),
.preview-dialog__sub-step:focus-visible {
  background: var(--csf-primary-soft);
  color: var(--csf-primary);
  outline: none;
}

.preview-dialog__sub-step:disabled {
  color: var(--csf-text-subtle);
  cursor: not-allowed;
}

.preview-dialog__sub-size-value {
  min-width: 44px;
  text-align: center;
  font-variant-numeric: tabular-nums;
}

/* 触屏和窄屏：控件放大到手指能点准的尺寸 */
@media (max-width: 599px), (pointer: coarse) {
  .preview-dialog__sub-picker,
  .preview-dialog__sub-size {
    height: 44px;
  }

  .preview-dialog__sub-step {
    width: 40px;
    height: 40px;
  }

  .preview-dialog__sub-picker-name {
    max-width: 180px;
  }
}

.preview-dialog__body {
  padding: var(--csf-space-3) var(--csf-space-5) var(--csf-space-5);
}

.preview-dialog__stage {
  position: relative;
  /* 宽度由高度推导：高度取 70vh 上限，宽度 = 高度 × 16/9，再受视口和最大宽度限制 */
  width: min(calc(70vh * 16 / 9), calc(94vw - 40px), 1200px);
  aspect-ratio: 16 / 9;
  max-height: 70vh;
  margin: 0 auto;
  overflow: hidden;
  border-radius: var(--csf-radius-sm);
  background: var(--csf-bg-sunken);
}

/* 播放器加载前占住 16:9 的位置，避免弹窗先塌成一条再撑开 */
.preview-dialog__placeholder {
  position: absolute;
  inset: 0;
  z-index: 10;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--csf-space-2);
  background: var(--csf-bg-sunken);
  color: var(--csf-text-muted);
  font-size: 13px;
}

.preview-dialog__player {
  display: block;
  width: 100%;
  height: 100%;
}

.preview-dialog__error {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--csf-space-2);
  padding: var(--csf-space-8) 0;
  text-align: center;
}

/* 手机 / 触屏平板：跟随搜索浮层的底部浮层形态（几何走全局 .csf-sheet），视频铺满卡片宽度 */
@media (max-width: 599px), (pointer: coarse) and (max-width: 899px) {
  /* 头部拆两行：标题 + 关闭在首行，字幕与字号控件独占第二行 */
  .preview-dialog__header {
    flex-wrap: wrap;
    row-gap: var(--csf-space-2);
    padding: var(--csf-space-3) var(--csf-space-4);
  }

  .preview-dialog__title {
    order: 1;
    /* 长标题按剩余宽度收缩，关闭按钮留在同一行 */
    flex: 1 1 0;
  }

  .preview-dialog__header > .q-btn {
    order: 2;
  }

  .preview-dialog__sub {
    order: 3;
    flex: 1 1 100%;
    margin-left: 0;
  }

  /* 第二行宽度富余，字幕名尽量展开，空间不够再省略 */
  .preview-dialog__sub-picker-wrap {
    flex: 1 1 0;
  }

  .preview-dialog__sub-picker {
    width: 100%;
  }

  .preview-dialog__sub-picker-label {
    flex: 0 0 auto;
    white-space: nowrap;
  }

  .preview-dialog__sub-picker-name {
    max-width: none;
  }

  .preview-dialog__body {
    padding: 0 0 env(safe-area-inset-bottom);
  }

  /* 舞台满宽（16:9）；低视口（横屏）按可用高度收窄，视频两侧自然落在播放器黑底上 */
  .preview-dialog__stage {
    width: 100%;
    max-height: calc(100dvh - 200px);
    border-radius: 0;
  }

  .preview-dialog__error {
    padding: var(--csf-space-8) var(--csf-space-4);
  }
}
</style>
