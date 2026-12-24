/*
 * This file runs in a Node context (it's NOT transpiled by Babel), so use only
 * the ES6 features that are supported by your Node version. https://node.green/
 */

// Configuration for your app
// https://v2.quasar.dev/quasar-cli/quasar-conf-js

/* eslint-env node */
const ESLintPlugin = require('eslint-webpack-plugin');
const { configure } = require('quasar/wrappers');
const envparser = require('./env.js');

const buildId = Date.now().toString(36);

const frontendDevHost = process.env.CSF_FRONTEND_HOST || '127.0.0.1';
const frontendDevPort = Number.parseInt(process.env.CSF_FRONTEND_DEV_PORT || '10001', 10);
const backendProxyTarget =
  process.env.CSF_BACKEND_BASE_URL
  || `http://127.0.0.1:${process.env.CSF_BACKEND_PORT || '19035'}`;

module.exports = configure((ctx) => ({
  // https://v2.quasar.dev/quasar-cli/supporting-ts
  supportTS: false,

  // https://v2.quasar.dev/quasar-cli/prefetch-feature
  // preFetch: true,

  // app boot file (/src/boot)
  // --> boot files are part of "main.js"
  // https://v2.quasar.dev/quasar-cli/boot-files
  boot: [],

  // https://v2.quasar.dev/quasar-cli/quasar-conf-js#Property%3A-css
  css: ['app.scss'],

  // movi-player（预览播放器，FFmpeg WASM 内嵌在 JS 里）不能进 vendor chunk，
  // 否则它会跟着首屏一起加载；排除后它留在打开预览时才请求的异步 chunk 里
  vendor: {
    remove: ['node_modules[\\\\/]movi-player'],
  },

  // https://github.com/quasarframework/quasar/tree/dev/extras
  extras: [
    // 'ionicons-v4',
    // 'mdi-v5',
    // 'fontawesome-v5',
    // 'eva-icons',
    // 'themify',
    // 'line-awesome',
    // 'roboto-font-latin-ext', // this or either 'roboto-font', NEVER both!

    'roboto-font', // optional, you are not bound to it
    'material-icons', // optional, you are not bound to it
  ],

  // 构建标识写进 index.html，用于运行时判断线上版本是否已更新
  htmlVariables: {
    buildId,
  },

  // Full list of options: https://v2.quasar.dev/quasar-cli/quasar-conf-js#Property%3A-build
  build: {
    env: {
      ...(envparser() || {}),
      // 非 pwa 模式也要在编译期替换掉 process.env.SERVICE_WORKER_FILE，
      // 否则打包产物里会残留对浏览器不存在的 process 的访问
      ...(ctx.modeName === 'pwa' ? {} : { SERVICE_WORKER_FILE: '' }),
    },
    vueRouterMode: 'hash', // available values: 'hash', 'history'

    // transpile: false,

    // Add dependencies for transpiling with Babel (Array of string/regex)
    // (from node_modules, which are by default not transpiled).
    // Applies only if "transpile" is set to true.
    // transpileDependencies: [],

    // rtl: true, // https://v2.quasar.dev/options/rtl-support
    // preloadChunks: true,
    // showProgress: false,
    // gzip: true,
    // analyze: true,

    // Options below are automatically set depending on the env, set them if you want to override
    // extractCSS: false,

    // https://v2.quasar.dev/quasar-cli/handling-webpack
    // "chain" is a webpack-chain object https://github.com/neutrinojs/webpack-chain
    chainWebpack(chain) {
      chain.plugin('eslint-webpack-plugin').use(ESLintPlugin, [{ extensions: ['js', 'vue'] }]);

      // Quasar 的 rootDefines 没有这个 flag，Vue 的 esm-bundler 构建会在控制台报「未显式定义」警告
      chain.plugin('define').tap((args) => {
        args[0] = { ...args[0], __VUE_PROD_HYDRATION_MISMATCH_DETAILS__: 'false' };
        return args;
      });
    },
  },

  // Full list of options: https://v2.quasar.dev/quasar-cli/quasar-conf-js#Property%3A-devServer
  devServer: {
    https: false,
    host: frontendDevHost,
    port: frontendDevPort,
    open: false, // opens browser window automatically
    proxy: {
      '/api': {
        target: backendProxyTarget,
        changeOrigin: true,
        ws: true,
        pathRewrite: {
          '^/api': '',
        },
      },
    },
  },

  // https://v2.quasar.dev/quasar-cli/quasar-conf-js#Property%3A-framework
  framework: {
    config: {},

    // iconSet: 'material-icons', // Quasar icon set
    lang: 'zh-CN', // Quasar language pack

    // For special cases outside of where the auto-import stategy can have an impact
    // (like functional components as one of the examples),
    // you can manually specify Quasar components/directives to be available everywhere:
    //
    // components: [],
    // directives: [],

    // Quasar plugins
    plugins: ['Dialog', 'Notify', 'AppFullscreen', 'Loading'],
  },

  // animations: 'all', // --- includes all animations
  // https://v2.quasar.dev/options/animations
  animations: [],

  // https://v2.quasar.dev/quasar-cli/developing-ssr/configuring-ssr
  ssr: {
    pwa: false,

    // manualStoreHydration: true,
    // manualPostHydrationTrigger: true,

    prodPort: 3000, // The default port that the production server should use
    // (gets superseded if process.env.PORT is specified at runtime)

    maxAge: 1000 * 60 * 60 * 24 * 30,
    // Tell browser when a file from the server should expire from cache (in ms)

    chainWebpackWebserver(chain) {
      chain.plugin('eslint-webpack-plugin').use(ESLintPlugin, [{ extensions: ['js'] }]);
    },

    middlewares: [
      ctx.prod ? 'compression' : '',
      'render', // keep this as last one
    ],
  },

  // https://v2.quasar.dev/quasar-cli/developing-pwa/configuring-pwa
  pwa: {
    workboxPluginMode: 'GenerateSW', // 'GenerateSW' or 'InjectManifest'
    workboxOptions: {
      // 部署后客户端下次打开即生效；同时清掉旧版本预缓存，
      // 避免旧 index.html 配上已被清理的 chunk 哈希导致白屏
      skipWaiting: true,
      clientsClaim: true,
      cleanupOutdatedCaches: true,
      // 运行时内联进 service-worker.js，避免再生产一个哈希命名的 workbox-*.js
      // （后端需要为根目录每个产物单独挂路由，单文件省一条）
      inlineWorkboxRuntime: true,
      // movi-player（内嵌 FFmpeg WASM）异步 chunk 约 11MB，workbox 默认 2MB 上限会让构建报错；
      // 预缓存它的代价只有它自身内容变更时重新下载一次，换来首次打开预览免等待
      maximumFileSizeToCacheInBytes: 16 * 1024 * 1024,
    }, // GenerateSW options

    // for the custom service worker ONLY (/src-pwa/custom-service-worker.[js|ts])
    // if using workbox in InjectManifest mode
    chainWebpackCustomSW(chain) {
      chain.plugin('eslint-webpack-plugin').use(ESLintPlugin, [{ extensions: ['js'] }]);
    },

    manifest: {
      name: `SubHUB`,
      short_name: `SubHUB`,
      description: `SubHUB`,
      display: 'standalone',
      // 预览视频横屏观看是高频场景，不锁竖屏
      orientation: 'any',
      background_color: '#f4f7fb',
      theme_color: '#1677ff',
      icons: [
        {
          src: 'icons/android-chrome-192x192.png',
          sizes: '192x192',
          type: 'image/png',
        },
        {
          src: 'icons/android-chrome-512x512.png',
          sizes: '512x512',
          type: 'image/png',
        },
        {
          src: 'icons/android-chrome-maskable-512x512.png',
          sizes: '512x512',
          type: 'image/png',
          purpose: 'maskable',
        },
      ],
    },
  },

  // Full list of options: https://v2.quasar.dev/quasar-cli/developing-cordova-apps/configuring-cordova
  cordova: {
    // noIosLegacyBuildFlag: true, // uncomment only if you know what you are doing
  },

  // Full list of options: https://v2.quasar.dev/quasar-cli/developing-capacitor-apps/configuring-capacitor
  capacitor: {
    hideSplashscreen: true,
  },

  // Full list of options: https://v2.quasar.dev/quasar-cli/developing-electron-apps/configuring-electron
  electron: {
    bundler: 'packager', // 'packager' or 'builder'

    packager: {
      // https://github.com/electron-userland/electron-packager/blob/master/docs/api.md#options
      // OS X / Mac App Store
      // appBundleId: '',
      // appCategoryType: '',
      // osxSign: '',
      // protocol: 'myapp://path',
      // Windows only
      // win32metadata: { ... }
    },

    builder: {
      // https://www.electron.build/configuration/configuration

      appId: 'us-500',
    },

    // "chain" is a webpack-chain object https://github.com/neutrinojs/webpack-chain
    chainWebpackMain(chain) {
      chain.plugin('eslint-webpack-plugin').use(ESLintPlugin, [{ extensions: ['js'] }]);
    },

    // "chain" is a webpack-chain object https://github.com/neutrinojs/webpack-chain
    chainWebpackPreload(chain) {
      chain.plugin('eslint-webpack-plugin').use(ESLintPlugin, [{ extensions: ['js'] }]);
    },
  },
}));
