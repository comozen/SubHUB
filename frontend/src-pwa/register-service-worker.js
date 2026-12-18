import { register } from 'register-service-worker'
import { markPwaUpdateReady, setPwaRegistration } from '../src/composables/use-pwa-update'

// The ready(), registered(), cached(), updatefound() and updated()
// events passes a ServiceWorkerRegistration instance in their arguments.
// ServiceWorkerRegistration: https://developer.mozilla.org/en-US/docs/Web/API/ServiceWorkerRegistration

// SERVICE_WORKER_FILE 只有 quasar build/dev -m pwa 才会注入；dev server 跑着时执行过一次
// quasar build -m pwa，.quasar/client-entry.js 会被重写成 PWA 版本并 import 到这里，
// 此时 SPA 模式连 process 都不存在——直接引用会让整个入口挂掉（页面白屏）。没有变量就跳过。
const swFile = typeof process !== 'undefined' ? process.env.SERVICE_WORKER_FILE : undefined

if (swFile) {
  register(swFile, {
    // The registrationOptions object will be passed as the second argument
    // to ServiceWorkerContainer.register()
    // https://developer.mozilla.org/en-US/docs/Web/API/ServiceWorkerContainer/register#Parameter

    // registrationOptions: { scope: './' },

    ready (registration) {
      setPwaRegistration(registration)
    },

    registered (registration) {
      setPwaRegistration(registration)
    },

    cached (/* registration */) {
      // console.log('Content has been cached for offline use.')
    },

    updatefound (/* registration */) {
      // console.log('New content is downloading.')
    },

    updated (registration) {
      markPwaUpdateReady(registration)
    },

    offline () {
      // console.log('No internet connection found. App is running in offline mode.')
    },

    error (/* err */) {
      // console.error('Error during service worker registration:', err)
    }
  })
}
