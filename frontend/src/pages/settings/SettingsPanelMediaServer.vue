<template>
  <div class="csf-field-group">
    <settings-field label="启用媒体服务器" toggle>
      <q-toggle v-model="form.enable" />
    </settings-field>

    <template v-if="form.enable">
      <settings-field label="服务类型">
        <q-select v-model="form.kind" :options="kindOptions" standout dense emit-value map-options />
      </settings-field>

      <settings-field :label="kindName + ' 内网地址'">
        <q-input
          v-model="form.address_url"
          standout
          dense
          :rules="[
            (val) => (form.enable && !!val) || '不能为空',
            (val) => val.match(/^https?:\/\/\w+(\.\w+)*(:[0-9]+)?\/?(\/[.\w]*)*$/) || '请输入正确的 URL',
          ]"
        />
      </settings-field>

      <settings-field label="API key" :hint="isJellyfin ? '在 Jellyfin 控制台 → API 密钥中创建' : ''">
        <q-input v-model="form.api_key" standout dense :rules="[(val) => (form.enable && !!val) || '不能为空']" />
      </settings-field>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">连接测试</div>
          <div class="csf-field-row__hint">验证地址与 API key 是否可用</div>
        </div>
        <div class="csf-field-row__control csf-field-row__control--inline">
          <btn-check-media-server />
        </div>
      </div>

      <settings-field label="单次最多拉取条目数">
        <q-input
          v-model.number="form.max_request_video_number"
          standout
          dense
          :rules="[(val) => (form.enable && !!val) || '不能为空', (val) => /^\d+$/.test(val) || '必须是整数']"
        />
      </settings-field>
    </template>
  </div>
</template>

<script setup>
import { computed } from 'vue';
import { formModel } from 'pages/settings/use-settings';
import { toRefs } from '@vueuse/core';
import BtnCheckMediaServer from 'pages/settings/BtnCheckMediaServer';
import SettingsField from 'pages/settings/SettingsField';

const { media_server_settings: form } = toRefs(formModel);

const kindOptions = [
  { label: 'Emby', value: 'emby' },
  { label: 'Jellyfin', value: 'jellyfin' },
];

const isJellyfin = computed(() => formModel.media_server_settings?.kind === 'jellyfin');
const kindName = computed(() => (isJellyfin.value ? 'Jellyfin' : 'Emby'));
</script>
