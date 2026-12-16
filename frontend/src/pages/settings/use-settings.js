import { reactive, ref, watch } from 'vue';
import SettingApi from 'src/api/SettingApi';
import { SystemMessage } from 'src/utils/message';
import { deepCopy } from 'src/utils/common';
import { useAppStatusLoading } from 'src/composables/use-app-status-loading';
import { isRunningInDocker } from 'src/store/systemState';
import { Dialog } from 'quasar';
import { settingsState } from 'src/store/settingsState';
import { runSettingsValidators } from 'pages/settings/settings-validators';

const { startLoading } = useAppStatusLoading();

export const formModel = reactive({});

watch(
  () => settingsState.settings,
  () => {
    Object.assign(formModel, deepCopy(settingsState.settings));
  }
);

export const resetForm = () => {
  Object.assign(formModel, deepCopy(settingsState.settings));
};

const getSettings = async () => {
  const [res, err] = await SettingApi.get();
  if (err !== null) {
    SystemMessage.error(err.message);
    return;
  }
  settingsState.settings = res;
};

export const useSettings = () => {
  getSettings();
};

// 布局层已经预载过配置时直接复用，避免每次进入媒体库页面都重新拉一遍全量配置
export const ensureSettings = () => {
  if (settingsState.settings === null) {
    getSettings();
  }
};

export const submitting = ref(false);

/**
 * 保存全部设置。
 * @returns {Promise<null|string>} 校验没通过时返回出错字段所在的 tab，全部通过（或已保存）返回 null
 */
export const submitAll = async () => {
  submitting.value = true;

  // 非当前 tab 的面板没有挂载，Quasar 只校验已挂载的控件，这里统一补一遍
  const invalid = await runSettingsValidators(formModel);
  if (invalid !== null) {
    submitting.value = false;
    SystemMessage.error(`${invalid.label}：${invalid.message}`);
    return invalid.tab;
  }

  if (isRunningInDocker.value) {
    const isMoviePathStarsWithMedia = formModel.common_settings.movie_paths.every((path) => path.startsWith('/media'));
    const isSeriesPathStarsWithMedia = formModel.common_settings.series_paths.every((path) =>
      path.startsWith('/media')
    );
    if (!isMoviePathStarsWithMedia || !isSeriesPathStarsWithMedia) {
      submitting.value = false;
      Dialog.create({
        title: '请修改相关配置后继续',
        html: true,
        message:
          '软件运行在Docker中，请将基础设置中的电影和剧集目录修改为 <b>/media</b> 下的目录，否则可能会因为权限问题导致无法正确的加载媒体库',
        persistent: true,
        ok: '确定',
      });
      return null;
    }
  }

  const [, err] = await SettingApi.update(formModel);
  submitting.value = false;
  if (err !== null) {
    SystemMessage.error(err.message);
    return null;
  }
  settingsState.settings = { ...settingsState.settings, ...deepCopy(formModel) };
  SystemMessage.success('保存成功');
  startLoading();
  return null;
};

/**
 * 获取导出的settings
 * @param includeSensitive
 * @returns {any}
 */
export const getExportSettings = (includeSensitive = false) => {
  const data = deepCopy(settingsState.settings);
  if (!includeSensitive) {
    delete data.user_info;
    delete data.advanced_settings.proxy_settings;
    if (data.media_server_settings) {
      delete data.media_server_settings.api_key;
      delete data.media_server_settings.address_url;
    }
    delete data.experimental_function.api_key_settings;
    delete data.experimental_function.llm_subtitle_fallback?.api_key;
    delete data.ai_settings?.api_key;
  }
  return data;
};
