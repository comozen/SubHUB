import BaseApi from './BaseApi';

class LibraryApi extends BaseApi {
  getRefreshStatus = () => this.http('/v1/video/list/refresh-status');

  refreshLibrary = () => this.http('/v1/video/list/refresh_main_list', {}, 'POST');

  getList = (config) => this.http('/v1/video/list/video_main_list', {}, 'GET', config);

  getWatchStatus = () => this.http('/v1/library/watch/status');

  toggleWatch = (enabled) => this.http('/v1/library/watch/toggle', { enabled }, 'POST');

  getMoviePoster = (data, config) => this.http(`/v1/video/list/movie_poster`, data, 'POST', config);

  getTvPoster = (data, config) => this.http(`/v1/video/list/series_poster`, data, 'POST', config);

  getMovieDetail = (data, config) => this.http(`/v1/video/list/one_movie_subs`, data, 'POST', config);

  getTvDetail = (data, config) => this.http(`/v1/video/list/one_series_subs`, data, 'POST', config);

  // 翻译已改成后台任务，接口立即返回记录 ID
  translateEmbeddedSub = (data) => this.http(`/v1/subtitles/translate_embedded`, data, 'POST');

  getTasks = (params, config) => this.http('/v1/tasks', params ?? {}, 'GET', config);

  cleanupTasks = () => this.http('/v1/tasks/cleanup', {}, 'POST');

  deleteTask = (id) => this.http(`/v1/tasks/${id}`, {}, 'DELETE');

  cancelTask = (id) => this.http(`/v1/tasks/${id}/cancel`, {}, 'POST');

  getTaskCompare = (id) => this.http(`/v1/tasks/${id}/compare`, {}, 'POST');

  regenerateTaskAss = (id) => this.http(`/v1/tasks/${id}/regenerate-ass`, {}, 'POST');

  uploadSubtitle = (data) =>
    this.http(`/v1/subtitles/manual_upload_2_local`, data, 'POST', {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
    });

  fixSubtitleTimeline = (data) => this.http(`/v1/subtitles/fix_timeline`, data, 'POST');

  deleteSubtitle = (data) => this.http(`/v1/subtitles/delete_one`, data, 'POST');

  refreshMediaServerSubList = () => this.http(`/v1/subtitles/refresh_media_server_sub_list`, {}, 'POST');

  getSubTitleQueueList = () => this.http(`/v1/subtitles/list_manual_upload_2_local_job`);

  getSearchSubtitleInfo = (data) => this.http(`/v1/preview/search_other_web`, data, 'POST');

  searchDanmaku = (data) => this.http('/v1/danmaku/search', data, 'POST');

  downloadDanmaku = (data) => this.http('/v1/danmaku/download', data, 'POST');
}
export default new LibraryApi();
