<template>
  <router-view />
  <Transition name="pwa-update">
    <div v-if="pwaUpdateReady" class="pwa-update" role="status" aria-live="polite">
      <span class="pwa-update__text">发现新版本</span>
      <q-btn label="刷新" unelevated color="primary" no-caps @click="applyPwaUpdate" />
    </div>
  </Transition>
</template>
<script setup>
import { systemState } from 'src/store/systemState';
import { onBeforeUnmount, onMounted, watch } from 'vue';
import { useAppStatusLoading } from 'src/composables/use-app-status-loading';
import { applyPwaUpdate, checkPwaUpdate, pwaUpdateReady } from 'src/composables/use-pwa-update';

const { startLoading } = useAppStatusLoading();

watch(
  () => systemState.systemInfo?.is_setup,
  (val) => {
    if (val) {
      startLoading();
    }
  }
);

// PWA 切回前台时浏览器不会自动查新版本，这里主动触发一次 service worker 更新检查
const onVisibilityChange = () => {
  if (document.visibilityState === 'visible') {
    checkPwaUpdate();
  }
};

onMounted(() => {
  document.addEventListener('visibilitychange', onVisibilityChange);
  checkPwaUpdate();
});

onBeforeUnmount(() => {
  document.removeEventListener('visibilitychange', onVisibilityChange);
});
</script>
<style scoped lang="scss">
.pwa-update {
  position: fixed;
  left: 50%;
  bottom: calc(var(--csf-space-4) + env(safe-area-inset-bottom));
  z-index: 5000;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--csf-space-3);
  width: calc(100% - 2 * var(--csf-space-4));
  max-width: 360px;
  padding: var(--csf-space-3) var(--csf-space-4);
  border: 1px solid var(--csf-border);
  border-radius: var(--csf-radius-lg);
  background: var(--csf-surface-strong);
  box-shadow: var(--csf-shadow-panel);
  transform: translate(-50%, 0);
}

.pwa-update__text {
  font-size: 14px;
  font-weight: 600;
  color: var(--csf-text);
}

.pwa-update-enter-active,
.pwa-update-leave-active {
  transition: opacity 0.18s ease, transform 0.18s ease;
}

.pwa-update-enter-from,
.pwa-update-leave-to {
  opacity: 0;
  transform: translate(-50%, 12px);
}
</style>
