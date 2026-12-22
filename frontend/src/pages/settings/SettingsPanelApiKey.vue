<template>
  <div class="csf-field-group">
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">API key</div>
        <div class="csf-field-row__hint">
          本程序提供了一组面向开发者的接口，通过 API key 鉴权。接口说明见
          <a :href="apiKeyDocUrl" class="text-primary" target="_blank">开发文档</a>。
        </div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.api_key_settings.enabled" />
      </div>
    </div>

    <template v-if="form.api_key_settings.enabled">
      <div class="csf-field-row csf-field-row--action">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">访问密钥</div>
          <div class="csf-field-row__hint">重新生成后旧密钥立即失效。</div>
        </div>
        <div class="csf-field-row__control">
          <q-input
            v-model="form.api_key_settings.key"
            standout
            dense
            hide-bottom-space
            :rules="[(val) => !!val || '不能为空']"
            readonly
          >
            <template #append>
              <copy-to-clipboard-btn v-if="form.api_key_settings.key" :text="form.api_key_settings.key" size="sm" />
            </template>
          </q-input>
        </div>
        <div class="csf-field-row__action">
          <q-btn class="csf-btn-soft" label="重新生成密钥" color="primary" @click="generateApiKey" />
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { toRefs } from '@vueuse/core';
import CopyToClipboardBtn from 'components/CopyToClipboardBtn';
import SettingApi from 'src/api/SettingApi';
import { SystemMessage } from 'src/utils/message';
import { formModel } from 'pages/settings/use-settings';

const { experimental_function: form } = toRefs(formModel);

const apiKeyDocUrl = [
  'https://github.com/ChineseSubFinder/ChineseSubFinder/blob/docs/DesignFile/',
  'ApiKey%E8%AE%BE%E8%AE%A1/ApiKey%E8%AE%BE%E8%AE%A1.md',
].join('');

// 密钥由后端用 crypto/rand 生成，前端不再自己拼 UUID
const generateApiKey = async () => {
  const [res, err] = await SettingApi.generateApiKey();
  if (err !== null) {
    SystemMessage.error(err.message);
    return;
  }
  formModel.experimental_function.api_key_settings.key = res.key;
};
</script>
