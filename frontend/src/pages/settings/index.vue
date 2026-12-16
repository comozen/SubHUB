<template>
  <q-page class="page-shell settings-page">
    <div class="section-stack">
      <section v-if="isSettingsLoaded" class="settings-shell">
        <q-tabs v-model="tab" dense no-caps align="left" class="settings-tabs app-surface">
          <q-tab v-for="item in tabs" :key="item.name" :name="item.name" :label="item.label" :icon="item.icon" />
        </q-tabs>

        <q-card flat class="settings-shell__card app-surface app-surface--no-blur">
          <q-form @submit="handleSubmit" class="settings-shell__form">
            <q-tab-panels v-model="tab" animated class="settings-panels">
              <q-tab-panel v-for="group in tabGroups" :key="group.name" :name="group.name">
                <div class="settings-section-stack">
                  <section v-for="section in group.sections" :key="section.title" class="settings-section">
                    <div class="settings-section__header">
                      <h2 class="settings-section__title">
                        <q-icon v-if="section.icon" :name="section.icon" class="settings-section__icon" />
                        <span>{{ section.title }}</span>
                      </h2>
                      <p class="settings-section__subtitle">{{ section.subtitle }}</p>
                    </div>
                    <div class="settings-section__body">
                      <component :is="section.component" />
                    </div>
                  </section>
                </div>
              </q-tab-panel>
            </q-tab-panels>

            <form-submit-area />
          </q-form>
        </q-card>
      </section>
    </div>
  </q-page>
</template>

<script setup>
import { computed, ref } from 'vue';
import BasicSettings from 'pages/settings/SettingsPanelBasic';
import MediaServerSettings from 'pages/settings/SettingsPanelMediaServer';
import SubtitleTimelineSettings from 'pages/settings/SettingsPanelSubtitleTimeline';
import SubtitleNameSettings from 'pages/settings/SettingsPanelSubtitleName';
import SubtitleEncodeSettings from 'pages/settings/SettingsPanelSubtitleEncode';
import SubtitleSiteSettings from 'pages/settings/SettingsPanelSubtitleSite';
import ProxySettings from 'pages/settings/SettingsPanelProxy';
import TmdbSettings from 'pages/settings/SettingsPanelTmdb';
import ApiKeySettings from 'pages/settings/SettingsPanelApiKey';
import DanmakuSettings from 'pages/settings/SettingsPanelDanmaku';
import AiSettings from 'pages/settings/SettingsPanelAI';
import { formModel, submitAll, useSettings } from 'pages/settings/use-settings';
import FormSubmitArea from 'pages/settings/FormSubmitArea';

const tab = ref('library');

// 提交时统一校验全部面板，没通过就跳到出错字段所在的 tab，页面上才看得到对应字段
const handleSubmit = async () => {
  const invalidTab = await submitAll();
  if (invalidTab) {
    tab.value = invalidTab;
  }
};

const isSettingsLoaded = computed(() => Object.keys(formModel).length);

// Tab 与分区统一描述，避免重复模板
const tabs = [
  { name: 'library', label: '媒体库', icon: 'folder' },
  { name: 'subtitle', label: '字幕处理', icon: 'subtitles' },
  { name: 'integration', label: '连接与集成', icon: 'hub' },
  { name: 'ai', label: 'AI 能力', icon: 'auto_awesome' },
];

const tabGroups = [
  {
    name: 'library',
    sections: [
      {
        title: '媒体库路径',
        subtitle: '管理电影、剧集目录，以及参与扫描的视频扩展名。',
        icon: 'folder_open',
        component: BasicSettings,
      },
      {
        title: '媒体服务器',
        subtitle: '配置 Emby 或 Jellyfin 连接，字幕变更后自动通知媒体服务器重扫。',
        icon: 'tv',
        component: MediaServerSettings,
      },
    ],
  },
  {
    name: 'subtitle',
    sections: [
      {
        title: '校准时间轴',
        subtitle: '手动上传字幕后自动校正时间轴，以及允许的偏移范围。',
        icon: 'schedule',
        component: SubtitleTimelineSettings,
      },
      {
        title: '编码与简繁转换',
        subtitle: '上传字幕时自动转换编码，并可附加简繁互转处理。',
        icon: 'text_fields',
        component: SubtitleEncodeSettings,
      },
      {
        title: '字幕命名',
        subtitle: '字幕保存时的命名格式，修改后需要重启容器。',
        icon: 'label',
        component: SubtitleNameSettings,
      },
    ],
  },
  {
    name: 'integration',
    sections: [
      {
        title: '网络代理',
        subtitle: '访问外网服务时使用的 HTTP 代理与账号认证。',
        icon: 'vpn_lock',
        component: ProxySettings,
      },
      {
        title: 'TMDB',
        subtitle: '用于补全影片信息的 TMDB API 密钥与备用地址。',
        icon: 'movie',
        component: TmdbSettings,
      },
      {
        title: '字幕搜索站点',
        subtitle: '配置外部字幕搜索入口，关键词用 %s 占位。',
        icon: 'search',
        component: SubtitleSiteSettings,
      },
      {
        title: '弹幕搜索',
        subtitle: '向已开启的弹幕站点并发搜索并下载弹幕，保存为 ASS 文件。',
        icon: 'format_list_bulleted',
        component: DanmakuSettings,
      },
      {
        title: '开发者接口',
        subtitle: '面向开发者的开放接口，通过 API key 鉴权。',
        icon: 'key',
        component: ApiKeySettings,
      },
    ],
  },
  {
    name: 'ai',
    sections: [
      {
        title: 'AI 能力',
        subtitle: '模型服务商、接口密钥与各项 AI 用途开关。',
        icon: 'auto_awesome',
        component: AiSettings,
      },
    ],
  },
];

useSettings();
</script>

<style scoped lang="scss">
.settings-shell {
  display: grid;
  gap: var(--csf-space-3);
  min-width: 0;
}

.settings-shell__card {
  box-sizing: border-box;
  width: min(100%, 1100px);
  min-width: 0;
  padding: var(--csf-space-5);
}

.settings-tabs {
  box-sizing: border-box;
  width: min(100%, 1100px);
  min-width: 0;
  padding: var(--csf-space-3) var(--csf-space-4);
  overflow: hidden;
}

.settings-tabs :deep(.q-tab__indicator),
.settings-tabs :deep(.q-tabs__indicator) {
  display: none !important;
}

.settings-tabs :deep(.q-tabs__arrow) {
  display: none !important;
}

/* 标签间距交给内层 flex 容器；放不下时换行，避免溢出触发滚动 */
.settings-tabs :deep(.q-tabs__content) {
  flex-wrap: wrap;
  gap: var(--csf-space-2);
}

.settings-tabs :deep(.q-tab) {
  min-width: 0;
  /* 高度交给上下 padding 决定，min-height 会把 8px 顶掉 */
  min-height: 0;
  padding: var(--csf-space-2) var(--csf-space-6);
  border-radius: var(--csf-radius-sm);
  color: var(--csf-text-secondary);
  transition: background-color 0.2s ease;
}

.settings-tabs :deep(.q-tab:hover) {
  color: var(--csf-text);
}

/* 悬停只变文字色：Quasar 默认会铺一层 15% 遮罩，在标签栏里读起来像多套了一层框 */
.settings-tabs :deep(.q-tab:hover > .q-focus-helper) {
  opacity: 0;
}

.settings-tabs :deep(.q-tab--active) {
  color: var(--csf-primary);
  background: var(--csf-primary-soft);
}

/* 当前 tab 悬停时背景加深一档、文字保持主色（:hover 比 --active 多一个伪类，
   不显式写回主色会被上面的通用 hover 文字色压成深色） */
.settings-tabs :deep(.q-tab--active:hover) {
  color: var(--csf-primary);
  background: var(--csf-primary-soft-strong);
}

/* 图标与文字居中：Quasar 会给图标后的文字额外加 8px padding，与图标自身的
   margin 叠加成 16px，导致整组看起来偏位；这里统一成 gap + 图标自身垂直居中。 */
.settings-tabs :deep(.q-tab__content) {
  gap: var(--csf-space-2);
}

.settings-tabs :deep(.q-tab__content--inline .q-tab__icon + .q-tab__label) {
  padding-left: 0;
}

.settings-tabs :deep(.q-tab__icon) {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: auto;
  height: auto;
  margin: 0;
  font-size: 18px;
  line-height: 1;
}

.settings-tabs :deep(.q-tab__label) {
  font-size: 14px;
  font-weight: 600;
  line-height: 1;
}

.settings-shell__form {
  display: grid;
  gap: var(--csf-space-4);
  min-width: 0;
}

/* 不能加圆角：.q-panel-parent 自带 overflow: hidden，圆角会把贴边的分区标题切掉 */
.settings-panels {
  position: relative;
  min-width: 0;
  background: transparent;
}

/* 底部留 20px：带校验规则的输入框会在下方挂一条绝对定位的提示区（高 20px），
   不占文档流但会溢出面板，面板自带 overflow: auto，于是长出滚动条 */
.settings-panels :deep(.q-tab-panel) {
  padding: 0 0 5px;
}

/* 分区：不套框，层级只靠标题与间距表达 */
.settings-section-stack {
  display: grid;
  gap: var(--csf-space-8);
  min-width: 0;
}

.settings-section {
  display: grid;
  gap: var(--csf-space-4);
  min-width: 0;
}

.settings-section__header {
  min-width: 0;
}

.settings-section__title {
  display: flex;
  align-items: center;
  gap: var(--csf-space-2);
  margin: 0;
  font-size: 16px;
  font-weight: 700;
  line-height: 1.3;
  color: var(--csf-text);
}

.settings-section__icon {
  flex: none;
  font-size: 18px;
  color: var(--csf-primary);
}

.settings-section__subtitle {
  margin: var(--csf-space-1) 0 0;
  font-size: 13px;
  line-height: 1.55;
  color: var(--csf-text-muted);
}

.settings-section__body {
  min-width: 0;
}

@media (max-width: 599px) {
  .settings-shell__card {
    padding: var(--csf-space-4);
  }

  .settings-tabs :deep(.q-tab) {
    flex: 1 1 auto;
    min-height: 0;
    padding: 8px var(--csf-space-2);
  }

  .settings-tabs :deep(.q-tab__label) {
    font-size: 13px;
  }

  .settings-tabs :deep(.q-tab__icon) {
    font-size: 16px;
  }
}
</style>
