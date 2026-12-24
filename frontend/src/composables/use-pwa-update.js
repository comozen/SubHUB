import { ref } from 'vue';

export const pwaUpdateReady = ref(false);

let swRegistration = null;

function readBuildId(doc) {
  return doc.querySelector('meta[name="subhub-build"]')?.getAttribute('content') || '';
}

export function setPwaRegistration(registration) {
  swRegistration = registration;
}

export function markPwaUpdateReady(registration) {
  if (registration) {
    swRegistration = registration;
  }
  pwaUpdateReady.value = true;
}

async function fetchServerBuildId() {
  const url = new URL('index.html', document.baseURI);
  // 带参数绕过 service worker 的预缓存路由，确保拿到服务器当前版本
  url.searchParams.set('t', String(Date.now()));
  const response = await fetch(url.toString(), { cache: 'no-store' });
  if (!response.ok) {
    return '';
  }
  const doc = new DOMParser().parseFromString(await response.text(), 'text/html');
  return readBuildId(doc);
}

function waitForActivation(worker) {
  return new Promise((resolve) => {
    const isDone = () => worker.state === 'activated' || worker.state === 'redundant';
    if (isDone()) {
      resolve();
      return;
    }
    const timer = setTimeout(resolve, 5000);
    worker.addEventListener('statechange', () => {
      if (isDone()) {
        clearTimeout(timer);
        resolve();
      }
    });
  });
}

export async function checkPwaUpdate() {
  if (pwaUpdateReady.value) {
    return;
  }

  let serverBuildId;
  try {
    serverBuildId = await fetchServerBuildId();
  } catch (e) {
    return;
  }
  if (!serverBuildId || serverBuildId === readBuildId(document)) {
    return;
  }

  const registration =
    swRegistration || (navigator.serviceWorker ? await navigator.serviceWorker.getRegistration() : null);
  if (registration) {
    swRegistration = registration;
    await registration.update().catch(() => {});
    const pending = registration.installing || registration.waiting;
    if (pending) {
      // 等新 SW 接管后再提示刷新，否则 reload 仍会被旧 SW 发回旧 index.html
      await waitForActivation(pending);
    }
  }
  markPwaUpdateReady();
}

export function applyPwaUpdate() {
  window.location.reload();
}
