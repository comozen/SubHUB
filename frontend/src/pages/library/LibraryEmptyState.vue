<template>
  <!-- 搜索无匹配：只给结论和清空入口，不需要排查步骤 -->
  <div v-if="mode === 'search'" class="library-empty library-empty--search app-surface app-surface--no-blur">
    <div class="library-empty__icon">
      <q-icon name="search_off" size="24px" />
    </div>

    <div class="library-empty__title">没有找到匹配的{{ mediaLabel }}</div>
    <div class="library-empty__desc">关键词「{{ keyword }}」没有匹配结果，换个词试试。</div>

    <div class="library-empty__actions">
      <q-btn class="csf-btn-soft" flat color="primary" icon="close" label="清空搜索" @click="emit('clear')" />
    </div>
  </div>

  <div v-else class="library-empty app-surface app-surface--no-blur">
    <div class="library-empty__icon">
      <q-icon :name="icon" size="26px" />
    </div>

    <div class="library-empty__title">{{ title }}</div>
    <div class="library-empty__desc">还没有扫描到任何{{ mediaLabel }}，可以按下面几步排查：</div>

    <ol class="library-empty__steps">
      <li>在「设置 → 媒体库」里填好{{ mediaLabel }}目录，确认路径存在且有读取权限</li>
      <li>目录里要有受支持的视频文件，扩展名以设置里的扫描列表为准</li>
      <li>点「更新媒体库」重新扫描，扫描完成后列表会自动出现</li>
    </ol>

    <div class="library-empty__actions">
      <btn-dialog-library-refresh />
      <q-btn class="csf-btn-ghost" flat color="primary" icon="tune" label="去设置目录" @click="goSettings" />
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue';
import { useRouter } from 'vue-router';
import BtnDialogLibraryRefresh from 'pages/library/BtnLibraryRefresh';

const props = defineProps({
  // 'movie' | 'tv'，只影响图标和文案
  kind: {
    type: String,
    default: 'movie',
  },
  // 'empty' 媒体库为空；'search' 有数据但搜索无匹配
  mode: {
    type: String,
    default: 'empty',
  },
  keyword: {
    type: String,
    default: '',
  },
});

const emit = defineEmits(['clear']);

const router = useRouter();

const mediaLabel = computed(() => (props.kind === 'tv' ? '剧集' : '电影'));
const title = computed(() => (props.kind === 'tv' ? '剧集库还是空的' : '电影库还是空的'));
const icon = computed(() => (props.kind === 'tv' ? 'tv' : 'movie'));

const goSettings = () => {
  router.push({ name: 'settings' });
};
</script>

<style lang="scss" scoped>
/* 空状态：居中一张卡，图标 + 结论 + 排查步骤 + 操作 */
.library-empty {
  max-width: 560px;
  margin: var(--csf-space-6) auto 0;
  padding: var(--csf-space-6);
  border-radius: var(--csf-radius-md);
  text-align: center;
}

/* 搜索无匹配用更紧凑的一版 */
.library-empty--search {
  max-width: 480px;
  padding: var(--csf-space-5);
}

.library-empty__icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 52px;
  height: 52px;
  border-radius: 50%;
  background: var(--csf-primary-soft);
  color: var(--csf-primary);
}

.library-empty__title {
  margin-top: var(--csf-space-3);
  font-size: 16px;
  font-weight: 700;
  color: var(--csf-text);
}

.library-empty__desc {
  margin-top: var(--csf-space-2);
  font-size: 13px;
  color: var(--csf-text-muted);
}

/* 步骤用自绘序号，弱化底色，和卡片本身区分开 */
.library-empty__steps {
  display: grid;
  gap: var(--csf-space-2);
  margin: var(--csf-space-4) 0 0;
  padding: 0;
  list-style: none;
  counter-reset: library-empty-step;
  text-align: left;
}

.library-empty__steps li {
  display: flex;
  align-items: flex-start;
  gap: var(--csf-space-2);
  padding: var(--csf-space-2) var(--csf-space-3);
  border-radius: var(--csf-radius-sm);
  background: var(--csf-bg-muted);
  font-size: 13px;
  line-height: 1.6;
  color: var(--csf-text-muted);
  counter-increment: library-empty-step;
}

.library-empty__steps li::before {
  content: counter(library-empty-step);
  flex: 0 0 auto;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  margin-top: 1px;
  border-radius: 50%;
  background: var(--csf-surface);
  font-size: 12px;
  font-weight: 600;
  color: var(--csf-text-subtle);
}

.library-empty__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: var(--csf-space-3);
  margin-top: var(--csf-space-5);
}
</style>
