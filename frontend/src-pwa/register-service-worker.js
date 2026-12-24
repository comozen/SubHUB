import { register } from 'register-service-worker'
import { markPwaUpdateReady, setPwaRegistration } from '../src/composables/use-pwa-update'

// The ready(), registered(), cached(), updatefound() and updated()
// events passes a ServiceWorkerRegistration instance in their arguments.
// ServiceWorkerRegistration: https://developer.mozilla.org/en-US/docs/Web/API/ServiceWorkerRegistration

// SERVICE_WORKER_FILE 由 Quasar 在 pwa 模式写成编译期常量；非 pwa 模式在 quasar.conf.js 里显式定义为空串。
// 不能写 typeof process 判断：浏览器里没有 process，那样 pwa 生产包也会被判成 undefined，SW 永远不会注册。
const swFile = process.env.SERVICE_WORKER_FILE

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
