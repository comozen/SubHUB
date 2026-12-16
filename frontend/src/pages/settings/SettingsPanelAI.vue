<template>
  <div class="csf-field-group">
    <settings-field label="启用 AI" toggle>
      <q-toggle v-model="form.enable" />
    </settings-field>

    <template v-if="form.enable">
      <div class="csf-field-row csf-field-row--action">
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

      <settings-field label="接口地址" hint="需要填到 /v1 这一层。">
        <q-input
          v-model="form.base_url"
          standout
          dense
          placeholder="https://api.openai.com/v1"
          :rules="[(val) => (form.enable && !!val) || '不能为空']"
        />
      </settings-field>

      <settings-field label="API key" hint="Ollama 本地部署可以留空。">
        <q-input v-model="form.api_key" standout dense />
      </settings-field>

      <settings-field label="模型" hint="填服务商提供的模型名。">
        <q-input
          v-model="form.model"
          standout
          dense
          :placeholder="modelPlaceholder"
          :rules="[(val) => (form.enable && !!val) || '不能为空']"
        />
      </settings-field>

      <settings-field label="最大输出长度" hint="按模型的输出上限填，思考模型最大 384K。默认 384K 可以杜绝截断。">
        <q-input
          v-model.number="form.max_tokens"
          type="number"
          standout
          dense
          :rules="[(val) => (Number.isInteger(val) && val > 0) || '必须是正整数']"
        />
      </settings-field>

      <settings-field label="单次翻译行数" hint="每批送多少条字幕给模型，越小越稳但批次更多。">
        <q-input
          v-model.number="form.batch_size"
          type="number"
          standout
          dense
          :rules="[(val) => (Number.isInteger(val) && val > 0) || '必须是正整数']"
        />
      </settings-field>

      <settings-field label="Temperature" hint="控制翻译发散程度，0.1 到 0.3 之间比较合适。">
        <q-input
          v-model.number="form.temperature"
          type="number"
          standout
          dense
          step="0.1"
          :rules="[(val) => (typeof val === 'number' && val > 0 && val <= 2) || '需要大于 0 且不超过 2']"
        />
      </settings-field>
    </template>
  </div>
</template>

<script setup>
import { computed } from 'vue';
import { toRefs } from '@vueuse/core';
import { formModel } from 'pages/settings/use-settings';
import BtnCheckAi from 'pages/settings/BtnCheckAi';
import SettingsField from 'pages/settings/SettingsField';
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
