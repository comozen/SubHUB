<template>
  <q-layout view="lHh Lpr lFf" class="app-layout">
    <q-header class="app-header">
      <q-toolbar class="app-toolbar">
        <div class="app-toolbar__left">
          <q-btn
            flat
            dense
            round
            icon="menu"
            aria-label="Menu"
            class="app-toolbar__menu"
            @click="leftDrawerOpen = !leftDrawerOpen"
          />
          <div class="app-toolbar__title-group">
            <div class="app-toolbar__eyebrow">SubHUB</div>
            <div class="app-toolbar__title">{{ $route.meta.title }}</div>
          </div>
        </div>

        <div class="app-toolbar__right">
          <q-input
            v-if="searchTarget"
            v-model="searchInput"
            outlined
            dense
            clearable
            :placeholder="searchTarget.placeholder"
            :aria-label="searchTarget.placeholder"
            class="app-toolbar__search"
          >
            <template #prepend>
              <q-icon name="search" />
            </template>
          </q-input>

          <q-btn-dropdown
            flat
            no-caps
            icon="account_circle"
            class="app-toolbar__account"
            content-class="app-toolbar__account-menu"
          >
            <template #label>
              <span class="app-toolbar__username">{{ userState.username }}</span>
            </template>

            <q-list dense class="app-toolbar__account-list">
              <q-item clickable v-close-popup class="app-toolbar__account-item" @click="openAccountDialog('username')">
                <q-icon name="person" class="app-toolbar__account-item-icon" />
                <q-item-section>修改用户名</q-item-section>
              </q-item>
              <q-item clickable v-close-popup class="app-toolbar__account-item" @click="openAccountDialog('password')">
                <q-icon name="lock" class="app-toolbar__account-item-icon" />
                <q-item-section>修改密码</q-item-section>
              </q-item>
              <q-separator class="app-toolbar__account-sep" />
              <q-item
                clickable
                v-close-popup
                class="app-toolbar__account-item app-toolbar__account-item--danger"
                @click="logout"
              >
                <q-icon name="logout" class="app-toolbar__account-item-icon" />
                <q-item-section>退出登录</q-item-section>
              </q-item>
            </q-list>
          </q-btn-dropdown>
        </div>
      </q-toolbar>
    </q-header>

    <q-drawer v-model="leftDrawerOpen" class="app-drawer" :breakpoint="880" :width="304" show-if-above bordered>
      <div class="app-drawer__inner">
        <div class="app-brand">
          <div class="app-brand__logo-wrap">
            <img src="icons/logo.png" alt="" class="app-brand__logo" />
          </div>
          <div class="app-brand__copy">
            <div class="app-brand__name">SubHUB</div>
            <div class="app-brand__meta">
              <span>本地字幕服务</span>
            </div>
          </div>
        </div>

        <q-list class="app-drawer__menu">
          <menu-item v-for="route in menus" :menu-info="route" :key="`${route.name}${route.path}`" />
        </q-list>

        <div class="app-watch">
          <div class="app-watch__head">
            <span class="app-watch__dot" :class="{ 'is-on': watchEnabled }"></span>
            <span class="app-watch__label">目录监控{{ watchEnabled ? '已开启' : '已关闭' }}</span>
          </div>

          <div class="app-watch__hint">媒体目录有增删时，自动同步媒体库。</div>

          <div v-if="!watchEnabled" class="app-watch__actions">
            <btn-library-refresh flat />
            <btn-media-server-subtitle-refresh flat />
          </div>

          <q-btn
            :label="watchEnabled ? '关闭监控' : '开启监控'"
            :color="watchEnabled ? 'negative' : 'primary'"
            icon="radar"
            dense
            no-caps
            class="app-watch__btn"
            :loading="watchSubmitting"
            @click="toggleWatch"
          />
        </div>
      </div>
    </q-drawer>

    <q-page-container class="app-page-container">
      <router-view />
    </q-page-container>

    <dialog-account-settings v-model="accountDialogVisible" :mode="accountDialogMode" />
  </q-layout>
</template>

<script setup>
import routes from 'src/router/routes';
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import DialogAccountSettings from 'layouts/DialogAccountSettings';
import MenuItem from 'layouts/MenuItem';
import BtnLibraryRefresh from 'pages/library/BtnLibraryRefresh';
import BtnMediaServerSubtitleRefresh from 'pages/library/BtnMediaServerSubtitleRefresh';
import { pageSearchState } from 'src/store/pageSearchState';
import { settingsState } from 'src/store/settingsState';
import { userState } from 'src/store/userState';
import { LocalStorage } from 'quasar';
import AccessApi from 'src/api/AccessApi';
import LibraryApi from 'src/api/LibraryApi';
import SettingApi from 'src/api/SettingApi';
import { SystemMessage } from 'src/utils/message';

const router = useRouter();

const leftDrawerOpen = ref(false);
const menus = routes.find((e) => e.path === '/').children;

// 顶栏搜索框只在这几个页面出现，输入值按页面分开保存
const searchTargets = {
  'library.movie.list': { key: 'movies', placeholder: '搜索电影' },
  'library.tv.list': { key: 'tvs', placeholder: '搜索剧集' },
  tasks: { key: 'tasks', placeholder: '搜索视频名' },
};
const searchTarget = computed(() => searchTargets[router.currentRoute.value.name] ?? null);

// 列表过滤是全量计算，输入停顿 200ms 后再写进 pageSearchState，避免逐键重算
const SEARCH_DEBOUNCE_MS = 200;
const searchInput = ref('');
let searchTimer = null;

watch(searchInput, (val) => {
  clearTimeout(searchTimer);
  searchTimer = setTimeout(() => {
    const target = searchTarget.value;
    if (target) {
      pageSearchState[target.key] = val ?? '';
    }
  }, SEARCH_DEBOUNCE_MS);
});

// 切页时换成该页面已保存的关键字，丢弃上一次页面还没落地的输入
watch(
  searchTarget,
  (target) => {
    clearTimeout(searchTimer);
    searchInput.value = target ? pageSearchState[target.key] ?? '' : '';
  },
  { immediate: true }
);

// 页面侧直接改关键字（如搜索无匹配时一键清空）时同步回输入框
watch(
  () => (searchTarget.value ? pageSearchState[searchTarget.value.key] ?? '' : ''),
  (stored) => {
    if (stored !== (searchInput.value ?? '')) {
      clearTimeout(searchTimer);
      searchInput.value = stored;
    }
  }
);

onBeforeUnmount(() => {
  clearTimeout(searchTimer);
});

const watchEnabled = ref(false);
const watchSubmitting = ref(false);

const refreshWatchStatus = async () => {
  const [res] = await LibraryApi.getWatchStatus();
  if (res) {
    watchEnabled.value = res.enabled === true;
  }
};

const toggleWatch = async () => {
  watchSubmitting.value = true;
  const [res, err] = await LibraryApi.toggleWatch(!watchEnabled.value);
  watchSubmitting.value = false;

  if (err !== null) {
    SystemMessage.error(err.message);
    return;
  }
  // 网络挂载等场景无法启用：开关保持关闭并提示原因
  if (res?.enabled !== true && res?.reason) {
    watchEnabled.value = false;
    SystemMessage.error(res.reason);
    return;
  }

  watchEnabled.value = res.enabled === true;
  SystemMessage.success(watchEnabled.value ? '目录监控已开启' : '目录监控已关闭');
};

// 抽屉里的「推送字幕」按媒体服务器启用状态显隐；该状态原先只有进配置页才加载，
// 布局层预载一次，保证任意页面下按钮显隐一致
const preloadSettings = async () => {
  if (settingsState.settings !== null) {
    return;
  }
  const [res] = await SettingApi.get();
  if (res) {
    settingsState.settings = res;
  }
};

onMounted(() => {
  refreshWatchStatus();
  preloadSettings();
});

const accountDialogVisible = ref(false);
const accountDialogMode = ref('username');

const openAccountDialog = (mode) => {
  accountDialogMode.value = mode;
  accountDialogVisible.value = true;
};

const logout = () => {
  userState.username = '';
  userState.accessToken = undefined;
  LocalStorage.remove('token');
  AccessApi.logout();
  router.push('/access/login');
};
</script>

<style scoped lang="scss">
.app-layout {
  min-height: 100vh;
}

.app-header {
  background: transparent;
}

.app-toolbar {
  box-sizing: border-box;
  /* Quasar 的 .q-toolbar 自带 width: 100%，叠加左右 margin 会溢出父容器
     （q-header 为 position: fixed; left: <抽屉宽>; right: 0），
     导致工具栏右侧顶出屏幕并出现横向滚动条。改为 width: auto，让左右 margin 从可用宽度中扣除。 */
  width: auto;
  margin: var(--csf-gutter) var(--csf-gutter) 0;
  min-height: 72px;
  padding: var(--csf-space-2) var(--csf-space-3);
  border: 1px solid var(--csf-border);
  border-radius: var(--csf-radius-lg);
  background: var(--csf-surface-soft);
  box-shadow: var(--csf-shadow-panel);
  backdrop-filter: blur(18px);
}

.app-toolbar__left,
.app-toolbar__right {
  display: flex;
  align-items: center;
}

.app-toolbar__left {
  gap: var(--csf-space-2);
  min-width: 0;
}

.app-toolbar__right {
  margin-left: auto;
  gap: var(--csf-space-2);
  min-width: 0;
}

.app-toolbar__menu {
  background: var(--csf-bg);
  color: var(--csf-text);
}

.app-toolbar__title-group {
  min-width: 0;
}

.app-toolbar__eyebrow {
  font-size: 11px;
  font-weight: 700;
  line-height: 1;
  text-transform: uppercase;
  color: var(--csf-text-subtle);
}

.app-toolbar__title {
  margin-top: 6px;
  font-size: 21px;
  font-weight: 700;
  line-height: 1.1;
  color: var(--csf-text);
}

.app-toolbar__account {
  min-height: 40px;
  padding: 0 var(--csf-space-1) 0 var(--csf-space-2);
  border-radius: var(--csf-radius-sm);
  background: var(--csf-bg);
  color: var(--csf-text);
}

.app-toolbar__username {
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 600;
}

.app-toolbar__search {
  width: min(100%, 260px);
}

.app-drawer {
  background: transparent;
}

.app-drawer__inner {
  display: flex;
  flex-direction: column;
  height: calc(100% - var(--csf-gutter) * 2);
  margin: var(--csf-gutter);
  padding: var(--csf-space-4);
  border: 1px solid var(--csf-border);
  border-radius: var(--csf-radius-lg);
  background: var(--csf-surface);
  box-shadow: var(--csf-shadow-elevated);
  backdrop-filter: blur(18px);
}

.app-brand {
  display: flex;
  align-items: center;
  gap: var(--csf-space-3);
  margin-top: var(--csf-space-2);
}

.app-brand__logo-wrap {
  display: grid;
  width: 52px;
  height: 52px;
  place-items: center;
  border-radius: var(--csf-radius-sm);
  background: var(--csf-bg-elevated);
  box-shadow: var(--csf-shadow-inset);
}

.app-brand__logo {
  width: 34px;
  height: 34px;
  object-fit: contain;
}

.app-brand__copy {
  min-width: 0;
}

.app-brand__name {
  font-size: 18px;
  font-weight: 700;
  color: var(--csf-text);
}

.app-brand__meta {
  display: flex;
  align-items: center;
  gap: var(--csf-space-2);
  margin-top: var(--csf-space-1);
  font-size: 12px;
  color: var(--csf-text-subtle);
}

.app-drawer__menu {
  flex: 1 1 auto;
  min-height: 0;
  margin-top: var(--csf-space-8);
  overflow-y: auto;
}

/* 抽屉底部的目录监控开关，卡片样式沿用 subhub 分支的任务卡片 */
.app-watch {
  flex: none;
  margin-top: var(--csf-space-3);
  padding: var(--csf-space-3);
  border: 1px solid var(--csf-border);
  border-radius: var(--csf-radius-md);
  background: var(--csf-surface-soft);
}

.app-watch__head {
  display: flex;
  align-items: center;
  gap: var(--csf-space-2);
}

/* 关闭态用 toast 错误提示同款红色（Quasar negative），开启后转绿；光晕用全局规格 */
.app-watch__dot {
  flex: none;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #c10015;
  box-shadow: var(--csf-shadow-negative-ring);
}

.app-watch__dot.is-on {
  background: var(--csf-success);
  box-shadow: var(--csf-shadow-success-ring);
}

.app-watch__label {
  font-size: 13px;
  font-weight: 600;
  color: var(--csf-text-secondary);
}

.app-watch__hint {
  margin-top: var(--csf-space-2);
  font-size: 12px;
  line-height: 1.5;
  color: var(--csf-text-muted);
}

/* 监控关闭时把两个手动操作平铺在卡片内，作为次要动作；尺寸对齐 36px 基准按钮 */
.app-watch__actions {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: var(--csf-space-2);
  margin-top: var(--csf-space-2);
}

/* 抽屉内容宽度有限，两个按钮等分一行：收窄内边距与字号，图标同步缩小；
   视觉沿用 csf-chip 的软色底 + 主色字，hover 加深 */
.app-watch__actions :deep(.q-btn) {
  flex: 1 1 0;
  min-width: 0;
  min-height: 36px;
  padding: 0 var(--csf-space-1);
  border-radius: var(--csf-radius-sm);
  font-size: 13px;
  background: var(--csf-primary-soft);
  transition: background-color 0.2s ease;
}

.app-watch__actions :deep(.q-btn:hover) {
  background: var(--csf-primary-soft-strong);
}

.app-watch__actions :deep(.q-icon) {
  font-size: 16px;
}

/* 收窄图标与文字间距（Quasar 默认 on-left 为 6px） */
.app-watch__actions :deep(.q-btn .q-icon.on-left) {
  margin-right: 2px;
}

.app-watch__actions + .app-watch__btn {
  margin-top: var(--csf-space-2);
}

/* 与媒体库卡片上的「上传字幕」按钮（csf-btn-soft）同尺寸 */
.app-watch__btn {
  width: 100%;
  min-height: 36px;
  padding: 0 var(--csf-space-3);
  border-radius: var(--csf-radius-sm);
  margin-top: var(--csf-space-3);
}

.app-watch__btn :deep(.q-icon) {
  font-size: 18px;
}

@media (max-width: 1023px) {
  .app-toolbar {
    /* 横向外边距与 .page-shell 的内边距一致，顶栏卡片和内容左右对齐 */
    margin: var(--csf-space-4) var(--csf-space-4) 0;
    min-height: 64px;
  }

  .app-toolbar__title {
    font-size: 18px;
  }

  .app-toolbar__right {
    gap: var(--csf-space-1);
  }
}

@media (max-width: 599px) {
  .app-toolbar {
    padding: var(--csf-space-2);
    /* 左右分组之间留同款间距：菜单——搜索——账号三段的空隙一致 */
    column-gap: var(--csf-space-2);
  }

  .app-toolbar__left {
    flex: 1 1 auto;
  }

  .app-toolbar__title-group {
    max-width: 148px;
  }

  .app-toolbar__eyebrow {
    font-size: 10px;
  }

  .app-toolbar__title {
    margin-top: var(--csf-space-1);
    font-size: 16px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .app-toolbar__account {
    padding: 0 var(--csf-space-1) 0 var(--csf-space-2);
  }

  .app-toolbar__username {
    display: none;
  }

  /* 窄屏让搜索框吃掉剩余宽度；带搜索框的页面把标题让出来 */
  .app-toolbar__search {
    flex: 1 1 auto;
    width: auto;
    min-width: 0;
  }

  .app-toolbar:has(.app-toolbar__search) .app-toolbar__title-group {
    display: none;
  }

  .app-toolbar:has(.app-toolbar__search) .app-toolbar__left {
    flex: 0 0 auto;
  }

  .app-toolbar:has(.app-toolbar__search) .app-toolbar__right {
    flex: 1 1 auto;
    min-width: 0;
  }
}
</style>

<style lang="scss">
/* 账号下拉菜单内容被 teleport 到 body，scoped 样式够不到，用 content-class 限定 */
.app-toolbar__account-menu {
  min-width: 176px;
  padding: var(--csf-space-1);
  border-radius: var(--csf-radius-md);
  background: var(--csf-surface-strong);
  box-shadow: var(--csf-shadow-md);
}

.app-toolbar__account-menu .app-toolbar__account-list {
  padding: 0;
}

.app-toolbar__account-menu .q-item {
  min-height: 38px;
  padding: 0 var(--csf-space-3);
  /* 图标是 q-item 的直接子元素，默认 stretch 会贴顶；
     文字在 section 里自带 justify-center，两者会错开约 11px */
  align-items: center;
  border-radius: var(--csf-radius-sm);
  font-size: 13px;
  font-weight: 500;
  color: var(--csf-text-secondary);
  transition: background-color 0.18s ease, color 0.18s ease;
}

/* 关掉 Quasar 默认的黑白叠加悬浮块（截图里那块灰底），改画软主色 */
.app-toolbar__account-menu .q-item .q-focus-helper {
  display: none;
}

.app-toolbar__account-menu .q-item:hover,
.app-toolbar__account-menu .q-item:focus-visible {
  background: var(--csf-primary-soft);
  color: var(--csf-primary);
  outline: none;
}

.app-toolbar__account-menu .app-toolbar__account-item-icon {
  margin-right: var(--csf-space-2);
  font-size: 16px;
  color: var(--csf-text-subtle);
  transition: color 0.18s ease;
}

.app-toolbar__account-menu .q-item:hover .app-toolbar__account-item-icon,
.app-toolbar__account-menu .q-item:focus-visible .app-toolbar__account-item-icon {
  color: var(--csf-primary);
}

.app-toolbar__account-menu .app-toolbar__account-item--danger,
.app-toolbar__account-menu .app-toolbar__account-item--danger .app-toolbar__account-item-icon {
  color: var(--csf-negative);
}

.app-toolbar__account-menu .app-toolbar__account-item--danger:hover,
.app-toolbar__account-menu .app-toolbar__account-item--danger:focus-visible {
  background: var(--csf-negative-soft);
  color: var(--csf-negative);
}

/* 悬浮主色图标规则特异性更高，danger 项要显式压回红色 */
.app-toolbar__account-menu .app-toolbar__account-item--danger:hover .app-toolbar__account-item-icon,
.app-toolbar__account-menu .app-toolbar__account-item--danger:focus-visible .app-toolbar__account-item-icon {
  color: var(--csf-negative);
}

.app-toolbar__account-menu .app-toolbar__account-sep {
  margin: var(--csf-space-1) 0;
}
</style>
