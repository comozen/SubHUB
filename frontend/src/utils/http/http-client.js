/**
 * 数据请求公共方法
 */

import axios from 'axios';

// 同源只有 6 条 HTTP/1.1 连接，接口请求最多占 4 条，
// 剩下的留给海报缩略图和视频分段请求，避免大列表把连接池占满
const MAX_CONCURRENT_REQUESTS = 4;

class HttpClient {
  axiosInstance = null;

  running = 0;

  queue = [];

  inflight = new Map();

  constructor() {
    this.axiosInstance = axios.create({
      timeout: 60000, // 超时时间
      withCredentials: false, // 跨域传递cookie值
    });
  }

  /**
   * 注册拦截器
   */
  registerInterceptor(interceptor) {
    const { onRequestFullFilled, onRequestRejected, onResponseFullFilled, onResponseRejected } = interceptor;
    if (onRequestFullFilled || onRequestRejected) {
      this.axiosInstance.interceptors.request.use(onRequestFullFilled, onRequestRejected);
    }
    if (onResponseFullFilled || onResponseRejected) {
      this.axiosInstance.interceptors.response.use(onResponseFullFilled, onResponseRejected);
    }
  }

  /**
   * 根据目录自动注册拦截器
   * @param contextModules
   */
  registerInterceptorsFromDirectory(contextModules) {
    const handlers = contextModules.keys().reduce((cur, key) => {
      cur.push(contextModules(key).default);
      return cur;
    }, []);
    handlers.forEach((hanlder) => {
      this.registerInterceptor(hanlder);
    });
  }

  // 通用请求方法
  createRequest(url = '', data = {}, type = 'GET', config = {}) {
    const method = type.toUpperCase();
    config.headers = config.headers || {};
    const axiosConfig = Object.assign(config, {
      method,
      url,
      headers: { ...config.headers },
    });
    if (['DELETE', 'GET'].includes(method)) {
      config.params = data;
    } else {
      config.data = data;
    }

    // 只有 GET 去重：同一个查询还在飞行中时直接复用它的结果。
    // 带 signal 的请求各自独立，取消其中一个不能连带取消其他调用方
    const dedupeKey =
      method === 'GET' && config.signal === undefined ? `${method} ${url} ${JSON.stringify(data)}` : null;
    if (dedupeKey !== null && this.inflight.has(dedupeKey)) {
      return this.inflight.get(dedupeKey);
    }

    const request = this.enqueue(() => this.axiosInstance.request(axiosConfig))
      // 分别处理直接返回的数据源和{result: 1, message: '', data: {}|[]}形式的数据源
      .then((response) => [response.data, null, response])
      .catch((error) => [null, error]);

    if (dedupeKey !== null) {
      this.inflight.set(dedupeKey, request);
      // request 一定会 resolve（失败也包装成 [null, error]），结束即清掉
      request.then(() => this.inflight.delete(dedupeKey));
    }

    return request;
  }

  // 并发上限：超出的请求排队，前面的结束后再放行
  enqueue(task) {
    return new Promise((resolve, reject) => {
      this.queue.push({ task, resolve, reject });
      this.pump();
    });
  }

  pump() {
    while (this.running < MAX_CONCURRENT_REQUESTS && this.queue.length > 0) {
      const { task, resolve, reject } = this.queue.shift();
      this.running += 1;
      Promise.resolve()
        .then(task)
        .then(resolve, reject)
        .then(() => {
          this.running -= 1;
          this.pump();
        });
    }
  }
}

export default HttpClient;
