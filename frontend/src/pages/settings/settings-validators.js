import { validateRemotePath } from 'src/utils/quasar-validators';

// 规则文案与各面板的 :rules 保持一致。
// q-tab-panels 只挂载当前 tab 的面板，Quasar 表单提交时只校验已挂载的控件，
// 所以保存前在这里把全部面板的规则统一跑一遍，避免别的 tab 里的非法值被一起存进配置。
const notEmpty = (val) => !!val || '不能为空';
const positiveInt = (val) => (Number.isInteger(val) && val > 0) || '必须是正整数';
const enabledRequired = (enabled, val) => (enabled && !!val) || '不能为空';

const MEDIA_SERVER_URL = /^https?:\/\/\w+(\.\w+)*(:[0-9]+)?\/?(\/[.\w]*)*$/;

// 目录既不能为空，也要真的存在且可读（与面板里的 validateRemotePath 相同）
const checkPathList = async (paths) => {
  const results = await Promise.all(
    paths.map(async (path) => {
      const filled = notEmpty(path);
      if (filled !== true) {
        return filled;
      }
      return validateRemotePath(path);
    })
  );

  return results.find((result) => result !== true) ?? true;
};

const validators = [
  {
    tab: 'library',
    label: '电影目录',
    check: (s) => checkPathList(s.common_settings.movie_paths),
  },
  {
    tab: 'library',
    label: '剧集目录',
    check: (s) => checkPathList(s.common_settings.series_paths),
  },
  {
    tab: 'library',
    label: '自定义视频扩展名',
    check: (s) => s.advanced_settings.custom_video_exts.every(notEmpty) || '不能为空',
  },
  {
    tab: 'library',
    label: '媒体服务器地址',
    check: (s) => {
      const form = s.media_server_settings;
      const filled = enabledRequired(form.enable, form.address_url);
      if (filled !== true) {
        return filled;
      }
      return MEDIA_SERVER_URL.test(form.address_url) || '请输入正确的 URL';
    },
  },
  {
    tab: 'library',
    label: '媒体服务器 API key',
    check: (s) => enabledRequired(s.media_server_settings.enable, s.media_server_settings.api_key),
  },
  {
    tab: 'library',
    label: '媒体服务器单次最多拉取条目数',
    check: (s) => {
      const form = s.media_server_settings;
      const filled = enabledRequired(form.enable, form.max_request_video_number);
      if (filled !== true) {
        return filled;
      }
      return /^\d+$/.test(form.max_request_video_number) || '必须是整数';
    },
  },
  {
    tab: 'subtitle',
    label: '时间轴最大偏移',
    check: (s) => {
      const val = s.advanced_settings.timeline_fixer_settings.max_offset_time;
      return Number.isFinite(val) || '请输入数字';
    },
  },
  {
    tab: 'subtitle',
    label: '时间轴最大偏移',
    check: (s) => {
      const val = s.advanced_settings.timeline_fixer_settings.max_offset_time;
      return (val >= 1 && val <= 700) || '需要在 1 到 700 之间';
    },
  },
  {
    tab: 'subtitle',
    label: '时间轴最小偏移',
    check: (s) => {
      const val = s.advanced_settings.timeline_fixer_settings.min_offset;
      return Number.isFinite(val) || '请输入数字';
    },
  },
  {
    tab: 'subtitle',
    label: '时间轴最小偏移',
    check: (s) => {
      const val = s.advanced_settings.timeline_fixer_settings.min_offset;
      return (val > 0 && val <= 1) || '需要大于 0 且不超过 1';
    },
  },
  {
    tab: 'integration',
    label: 'TMDB API key',
    check: (s) => {
      const form = s.advanced_settings.tmdb_api_settings;
      return enabledRequired(form.enable, form.api_key);
    },
  },
  {
    tab: 'integration',
    label: '字幕搜索站点',
    check: (s) => s.advanced_settings.subtitle_search_sites.every(notEmpty) || '不能为空',
  },
  {
    tab: 'integration',
    label: '弹幕字号',
    check: (s) => {
      const val = s.danmaku_settings.ass.font_size;
      return (Number.isFinite(val) && val >= 25) || '最小 25';
    },
  },
  {
    tab: 'integration',
    label: '弹幕不透明度',
    check: (s) => {
      const val = s.danmaku_settings.ass.text_opacity;
      return (Number.isFinite(val) && val > 0 && val <= 1) || '0.0~1.0';
    },
  },
  {
    tab: 'integration',
    label: '弹幕行数',
    check: (s) => {
      const val = s.danmaku_settings.ass.line_count;
      return (Number.isFinite(val) && val >= 0) || '不能为负';
    },
  },
  {
    tab: 'integration',
    label: '弹幕速度',
    check: (s) => {
      const val = s.danmaku_settings.ass.speed;
      return (Number.isFinite(val) && val >= 1) || '最小 1 秒';
    },
  },
  {
    tab: 'integration',
    label: '开发者接口 API key',
    check: (s) => notEmpty(s.experimental_function.api_key_settings.key),
  },
  {
    tab: 'ai',
    label: 'AI 接口地址',
    check: (s) => enabledRequired(s.ai_settings.enable, s.ai_settings.base_url),
  },
  {
    tab: 'ai',
    label: 'AI 模型',
    check: (s) => enabledRequired(s.ai_settings.enable, s.ai_settings.model),
  },
  {
    tab: 'ai',
    label: 'AI 最大 token',
    check: (s) => positiveInt(s.ai_settings.max_tokens),
  },
  {
    tab: 'ai',
    label: 'AI 批大小',
    check: (s) => positiveInt(s.ai_settings.batch_size),
  },
  {
    tab: 'ai',
    label: 'AI 采样温度',
    check: (s) => {
      const val = s.ai_settings.temperature;
      return (typeof val === 'number' && val > 0 && val <= 2) || '需要大于 0 且不超过 2';
    },
  },
];

/**
 * 跑一遍全部面板的规则。
 * @returns {Promise<null|{tab: string, label: string, message: string}>} 第一条没通过的规则，全部通过返回 null
 */
export const runSettingsValidators = async (formModel) => {
  const results = await Promise.all(
    validators.map(async (rule) => ({
      rule,
      result: await rule.check(formModel),
    }))
  );

  const failed = results.find((item) => item.result !== true);
  if (failed === undefined) {
    return null;
  }

  return { tab: failed.rule.tab, label: failed.rule.label, message: failed.result };
};
