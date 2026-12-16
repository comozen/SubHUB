import { reactive } from 'vue';

// 顶栏搜索框的输入值，电影/剧集/任务三页各存一份，切页保留
export const pageSearchState = reactive({
  movies: '',
  tvs: '',
  tasks: '',
});
