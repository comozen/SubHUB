<template>
  <div class="csf-field-group">
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">启用 AI</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.enable" />
      </div>
    </div>

    <template v-if="form.enable">
      <div class="csf-field-row csf-field-row--with-action">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">服务商</div>
          <div class="csf-field-row__hint">选择预设会自动填入接口地址。检测按钮验证地址与 API key 是否可用。</div>
        </div>
        <div class="csf-field-row__control">
          <q-select
            v-model="form.provider"
            :options="providerOptions"
            standout
            dense
            emit-value
            map-options
            @update:model-value="onProviderChange"
          />
        </div>
        <div class="csf-field-row__action">
          <btn-check-ai />
        </div>
      </div>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">接口地址</div>
          <div class="csf-field-row__hint">需要填到 /v1 这一层。</div>
        </div>
        <div class="csf-field-row__control">
          <q-input
            v-model="form.base_url"
            standout
            dense
            placeholder="https://api.openai.com/v1"
            :rules="[(val) => (form.enable && !!val) || '不能为空']"
          />
        </div>
      </div>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">API key</div>
          <div class="csf-field-row__hint">Ollama 本地部署可以留空。</div>
        </div>
        <div class="csf-field-row__control">
          <q-input v-model="form.api_key" standout dense />
        </div>
      </div>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">模型</div>
          <div class="csf-field-row__hint">填服务商提供的模型名。</div>
        </div>
        <div class="csf-field-row__control">
          <q-input
            v-model="form.model"
            standout
            dense
            :placeholder="modelPlaceholder"
            :rules="[(val) => (form.enable && !!val) || '不能为空']"
          />
        </div>
      </div>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">最大输出长度</div>
          <div class="csf-field-row__hint">按模型的输出上限填，思考模型最大 384K。默认 384K 可以杜绝截断。</div>
        </div>
        <div class="csf-field-row__control">
          <q-input
            v-model.number="form.max_tokens"
            type="number"
            standout
            dense
            :rules="[(val) => (Number.isInteger(val) && val > 0) || '必须是正整数']"
          />
        </div>
      </div>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">单次翻译行数</div>
          <div class="csf-field-row__hint">每批送多少条字幕给模型，越小越稳但批次更多。</div>
        </div>
        <div class="csf-field-row__control">
          <q-input
            v-model.number="form.batch_size"
            type="number"
            standout
            dense
            :rules="[(val) => (Number.isInteger(val) && val > 0) || '必须是正整数']"
          />
        </div>
      </div>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">Temperature</div>
          <div class="csf-field-row__hint">控制翻译发散程度，0.1 到 0.3 之间比较合适。</div>
        </div>
        <div class="csf-field-row__control">
          <q-input
            v-model.number="form.temperature"
            type="number"
            standout
            dense
            step="0.1"
            :rules="[(val) => (typeof val === 'number' && val > 0 && val <= 2) || '需要大于 0 且不超过 2']"
          />
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { computed } from 'vue';
import { toRefs } from '@vueuse/core';
import { formModel } from 'pages/settings/use-settings';
import BtnCheckAi from 'pages/settings/BtnCheckAi';
import {
  AI_PROVIDER_NAME_MAP,
  AI_PROVIDER_BASE_URL_MAP,
  AI_PROVIDER_MODEL_PLACEHOLDER_MAP,
} from 'src/constants/SettingConstants';

const { ai_settings: form } = toRefs(formModel);

const providerOptions = Object.keys(AI_PROVIDER_NAME_MAP).map((k) => ({
  label: AI_PROVIDER_NAME_MAP[k],
  value: k,
}));

const modelPlaceholder = computed(() => AI_PROVIDER_MODEL_PLACEHOLDER_MAP[form.value.provider] ?? '');

const onProviderChange = (provider) => {
  form.value.base_url = AI_PROVIDER_BASE_URL_MAP[provider] ?? '';
};
</script>

<style scoped lang="scss">
/* 检测按钮单独占一列，服务商下拉和下面的输入框保持同宽 */
.csf-field-row--with-action {
  grid-template-columns: var(--csf-field-label-width) minmax(0, 1fr) auto;
}

.csf-field-row__action {
  align-self: center;
}
</style>
