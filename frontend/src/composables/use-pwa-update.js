import { ref } from 'vue';

export const pwaUpdateReady = ref(false);

let swRegistration = null;

export function setPwaRegistration(registration) {
  swRegistration = registration;
}

export function markPwaUpdateReady(registration) {
  if (registration) {
    swRegistration = registration;
  }
  pwaUpdateReady.value = true;
}

export function checkPwaUpdate() {
  if (!swRegistration) {
    return;
  }
  swRegistration.update().catch(() => {});
}

export function applyPwaUpdate() {
  window.location.reload();
}
