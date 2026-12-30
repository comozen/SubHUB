import { fileNameFromUrl } from 'src/utils/common';

/**
 * 从文件名中获取第几集
 * @param filename
 * @returns {null|number}
 */
export const getEpisode = (filename) => {
  const episode = filename.match(/s\d+e(\d+)/i);
  if (episode) {
    return parseInt(episode[1], 10);
  }
  // 第x集
  const episode2 = filename.match(/第(\d+)集/i);
  if (episode2) {
    return parseInt(episode2[1], 10);
  }
  return null;
};

/**
 * 弹幕字幕的文件名带 danmu 标记，如 xxx[MgtvID_danmu].ass
 * @param {string} pathOrName 字幕路径、URL 或文件名
 * @returns {boolean}
 */
export const isDanmakuSub = (pathOrName) => /danmu/i.test(fileNameFromUrl(pathOrName));

/**
 * 字幕状态胶囊，判定口径由后端给（与翻译选源一致）：
 * 弹幕独立，中字按「外挂优先、内封兜底」
 * @param {{has_danmaku?: boolean, has_external_chinese?: boolean, has_embedded_chinese?: boolean,
 *   danmaku_missing?: boolean, external_chinese_missing?: boolean, embedded_chinese_missing?: boolean}} flags
 * @returns {{key: string, label: string, missing: boolean}[]}
 */
export const subtitleCapsules = (flags = {}) => {
  const capsules = [];
  if (flags.has_danmaku) {
    capsules.push({ key: 'danmaku', label: '外挂弹幕', missing: Boolean(flags.danmaku_missing) });
  }
  if (flags.has_external_chinese) {
    capsules.push({ key: 'sub', label: '外挂中字', missing: Boolean(flags.external_chinese_missing) });
  } else if (flags.has_embedded_chinese) {
    capsules.push({ key: 'embedded', label: '内封中字', missing: Boolean(flags.embedded_chinese_missing) });
  }
  return capsules;
};

/**
 * 是否有任何可展示的字幕（含弹幕、任意语言的外挂/内封字幕）
 * @param {{has_danmaku?: boolean, has_external_chinese?: boolean, has_embedded_chinese?: boolean,
 *   has_external_sub?: boolean, has_embedded_sub?: boolean}} flags
 * @returns {boolean}
 */
export const hasAnySubtitleFlag = (flags = {}) =>
  Boolean(
    flags.has_danmaku ||
      flags.has_external_chinese ||
      flags.has_embedded_chinese ||
      flags.has_external_sub ||
      flags.has_embedded_sub
  );

/**
 * 把字幕列表按「外挂字幕 / 外挂弹幕」分组，index 保留在原列表中的位置
 * @param {string[]} urlList
 * @returns {{key: string, label: string, items: {url: string, name: string, index: number}[]}[]}
 */
export const groupSubtitles = (urlList = []) => {
  const groups = [
    { key: 'sub', label: '外挂字幕', items: [] },
    { key: 'danmaku', label: '外挂弹幕', items: [] },
  ];

  urlList.forEach((url, index) => {
    const name = fileNameFromUrl(url);
    groups[isDanmakuSub(name) ? 1 : 0].items.push({ url, name, index });
  });

  return groups.filter((group) => group.items.length > 0);
};

// 轨标题里可识别的变体词，只有整个括号内容都由这些词组成才会被抽成副标题，
// 避免把「Modern Greek (1453-)」「Spanish (Latin America)」这类说明也抽出来
const embeddedTitleVariantTokens = new Set([
  'sdh',
  'cc',
  'hi',
  'forced',
  'stripped',
  'commentary',
  'dub',
  'dubbed',
  'full',
  'signs',
  'songs',
  'textless',
]);

// 简繁标记的各种写法，中英文和旧编码都收，统一成 hans/hant
const embeddedScriptTokenCodes = {
  简体中文: 'hans',
  简体: 'hans',
  简中: 'hans',
  简: 'hans',
  簡體中文: 'hans',
  簡體: 'hans',
  簡中: 'hans',
  簡: 'hans',
  simplified: 'hans',
  hans: 'hans',
  chs: 'hans',
  繁體中文: 'hant',
  繁体中文: 'hant',
  繁體: 'hant',
  繁体: 'hant',
  繁中: 'hant',
  正體: 'hant',
  正体: 'hant',
  繁: 'hant',
  traditional: 'hant',
  hant: 'hant',
  cht: 'hant',
};

const embeddedScriptLabels = {
  hans: '简体',
  hant: '繁体',
};

const embeddedScriptPattern =
  /簡體中文|簡體|簡中|简体中文|简体|简中|繁體中文|繁体中文|繁體|繁体|繁中|正體|正体|簡|简|繁|\b(?:simplified|traditional|hans|hant|chs|cht)\b/gi;

/**
 * 拆开轨标题里的结构化信息：
 * English (SDH) → { base: 'English', variants: ['SDH'], scripts: [] }
 * Simplified, Chinese → { base: 'Chinese', variants: [], scripts: ['hans'] }
 * @param {string} title
 * @returns {{base: string, variants: string[], scripts: string[]}}
 */
export const splitEmbeddedTitle = (title = '') => {
  const scriptCodes = new Set();
  // 先抽简繁标记，它们不总在括号里（「简体」「Simplified, Chinese」）
  const withoutScripts = title
    .replace(embeddedScriptPattern, (token) => {
      const code = embeddedScriptTokenCodes[token.toLowerCase()];
      if (code) {
        scriptCodes.add(code);
      }
      return '';
    })
    .replace(/\(\s*\)|\[\s*\]|（\s*）|［\s*］|【\s*】|{\s*}|｛\s*｝/g, '');

  const bracketPattern = /[(（[［【{｛]([^()（）[\]［］【】{}｛｝]*)[)）\]］】}｝]/g;
  const variants = [];
  const base = withoutScripts
    .replace(bracketPattern, (whole, content) => {
      const tokens = content
        .toLowerCase()
        .split(/[^a-z0-9]+/)
        .filter(Boolean);
      if (tokens.length > 0 && tokens.every((token) => embeddedTitleVariantTokens.has(token))) {
        variants.push(content.trim());
        return '';
      }
      return whole;
    })
    .replace(/\s{2,}/g, ' ')
    .replace(/^[\s,，、·|\-/&+;]+|[\s,，、·|\-/&+;]+$/g, '');

  const scripts = ['hans', 'hant'].filter((code) => scriptCodes.has(code));
  return { base, variants, scripts };
};

// 后端语言标签库给出的中文名优先，旧缓存没有这个字段时退回原始标签
const embeddedSubLanguageLabel = (sub) => sub.language_name || sub.language || '未标注语言';

/**
 * 列表行主标题：简繁标记和括号变体都抽走，只留语言、编码和剩余标题
 * @param {{language: string, codec: string, title: string}} sub
 * @returns {string}
 */
export const embeddedSubMainName = (sub) => {
  const parts = [embeddedSubLanguageLabel(sub), sub.codec];
  const { base } = splitEmbeddedTitle(sub.title || '');
  if (base) {
    parts.push(base);
  }
  return parts.join(' · ');
};

/**
 * 列表行副标题：简繁标记（简体/繁体）与括号变体（SDH/Stripped/Forced）
 * 简繁优先取轨标题，标题没写时用语言标签里显式标注的书写系统
 * @param {{language_script?: string, title: string}} sub
 * @returns {string}
 */
export const embeddedSubSubtitle = (sub) => {
  const { variants, scripts } = splitEmbeddedTitle(sub.title || '');
  const scriptCodes = new Set(scripts);
  if (sub.language_script) {
    scriptCodes.add(sub.language_script);
  }
  const scriptLabels = ['hans', 'hant']
    .filter((code) => scriptCodes.has(code))
    .map((code) => embeddedScriptLabels[code]);
  return [...scriptLabels, ...variants].join(' · ');
};

/**
 * 内封字幕轨的完整描述，用于悬停提示
 * @param {{index: number, language: string, codec: string, title: string, is_default: boolean, is_forced: boolean}} sub
 * @returns {string}
 */
export const embeddedSubTitle = (sub) => {
  const flags = [];
  if (sub.is_default) {
    flags.push('默认');
  }
  if (sub.is_forced) {
    flags.push('强制');
  }
  const parts = [`流 #${sub.index}`, embeddedSubLanguageLabel(sub), sub.codec];
  if (sub.title) {
    parts.push(sub.title);
  }
  const base = parts.join(' · ');
  return flags.length > 0 ? `${base}（${flags.join('、')}）` : base;
};

/**
 * 列表标记上的语言摘要，去重后最多显示 max 个
 * @param {{language: string}[]} subs
 * @param {number} max
 * @returns {string}
 */
export const embeddedLangSummary = (subs = [], max = 3) => {
  const langs = [...new Set(subs.map((sub) => embeddedSubLanguageLabel(sub) || '未标注'))];
  if (langs.length <= max) {
    return langs.join('/');
  }
  return `${langs.slice(0, max).join('/')} +${langs.length - max}`;
};

const parseSrt = (text) => {
  const cues = [];

  text
    .replace(/\r/g, '')
    .split(/\n{2,}/)
    .forEach((block) => {
      const lines = block.split('\n').filter((line) => line.trim() !== '');
      const timeIndex = lines.findIndex((line) => line.includes('-->'));
      if (timeIndex === -1) {
        return;
      }
      const [start, end] = lines[timeIndex].split('-->').map((part) => part.trim().split(' ')[0]);
      cues.push({ start, end, text: lines.slice(timeIndex + 1).join('\n') });
    });

  return cues;
};

const parseAss = (text) => {
  const cues = [];
  let inEvents = false;
  let format = null;

  text
    .replace(/\r/g, '')
    .split('\n')
    .forEach((line) => {
      const trimmed = line.trim();
      if (trimmed.startsWith('[')) {
        inEvents = /^\[events\]$/i.test(trimmed);
        return;
      }
      if (inEvents === false) {
        return;
      }
      if (/^Format:/i.test(trimmed)) {
        format = trimmed
          .replace(/^Format:\s*/i, '')
          .split(',')
          .map((field) => field.trim().toLowerCase());
        return;
      }
      if (/^Dialogue:/i.test(trimmed) === false || format === null) {
        return;
      }

      const parts = trimmed.replace(/^Dialogue:\s*/i, '').split(',');
      const head = parts.slice(0, format.length - 1);
      const rawText = parts.slice(format.length - 1).join(',');
      const text2 = rawText
        .replace(/\{[^}]*\}/g, '')
        .replace(/\\[Nn]/g, '\n')
        .replace(/\\h/g, ' ');

      cues.push({ start: head[format.indexOf('start')], end: head[format.indexOf('end')], text: text2 });
    });

  return cues;
};

/**
 * 解析字幕文本，只取时间轴与文字内容（不还原 ASS 样式）
 * @param {string} text 字幕文件内容
 * @param {string} name 文件名，用于判断格式
 * @returns {{start: string, end: string, text: string}[]}
 */
export const parseSubtitle = (text, name = '') => {
  if (/\.(ass|ssa)$/i.test(name) || /\[events\]/i.test(text)) {
    return parseAss(text);
  }
  return parseSrt(text);
};

/**
 * 字幕文件常见 UTF-8 与 GBK 两种编码，先按 UTF-8 严格解码，失败再退回 GBK
 * @param {ArrayBuffer} buffer
 * @returns {string}
 */
export const decodeSubtitle = (buffer) => {
  try {
    return new TextDecoder('utf-8', { fatal: true }).decode(buffer).replace(/^\uFEFF/, '');
  } catch {
    return new TextDecoder('gbk').decode(buffer);
  }
};

/**
 * 把字幕时间轴（hh:mm:ss,mmm 或 h:mm:ss.cc）转成秒
 * @param {string} value
 * @returns {number}
 */
export const subTimeToSeconds = (value) => {
  const parts = String(value).trim().replace(',', '.').split(':');
  const [hour, minute, second] = parts.length === 3 ? parts : [0, ...parts];
  return Number(hour) * 3600 + Number(minute) * 60 + Number(second);
};
