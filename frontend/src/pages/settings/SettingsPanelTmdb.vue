<template>
  <div class="csf-field-group">
    <settings-field label="启用 TMDB API" toggle>
      <q-toggle v-model="form.tmdb_api_settings.enable" />
    </settings-field>

    <template v-if="form.tmdb_api_settings.enable">
      <settings-field label="TMDB API key" hint="对接的是 TMDB v3 接口，请使用 v3 的 ApiKey。" stacked>
        <q-input
          v-model="form.tmdb_api_settings.api_key"
          standout
          dense
          :rules="[(val) => (form.tmdb_api_settings.enable && !!val) || '不能为空']"
        />
        <q-checkbox
          v-model="form.tmdb_api_settings.use_alternate_base_url"
          label="使用备用的 TMDB API 地址"
          title="如果连接不上 TMDB API，可以尝试勾选这个选项"
        />
        <q-banner dense class="csf-banner csf-banner--warning"> 国内访问 TMDB API 可能需要代理。 </q-banner>
        <div class="csf-field-row__control--inline">
          <btn-check-tmdb-api />
        </div>
      </settings-field>
    </template>
  </div>
</template>

<script setup>
import { formModel } from 'pages/settings/use-settings';
import { toRefs } from '@vueuse/core';
import BtnCheckTmdbApi from 'pages/settings/BtnCheckTmdbApi';
import SettingsField from 'pages/settings/SettingsField';

const { advanced_settings: form } = toRefs(formModel);
</script>
