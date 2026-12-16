<template>
  <div class="csf-field-group">
    <settings-field label="启用代理" hint="支持 HTTP 代理" toggle>
      <q-toggle v-model="form.proxy_settings.use_proxy" />
    </settings-field>

    <template v-if="form.proxy_settings.use_proxy">
      <settings-field label="代理服务器" hint="协议、地址、端口与本地转发端口。" stacked>
        <div class="row q-col-gutter-md csf-grid-row">
          <div class="col-12 col-sm-6 col-md-3">
            <q-select
              v-model="form.proxy_settings.use_which_proxy_protocol"
              :options="proxyProtocolOptions"
              label="协议"
              standout
              dense
              emit-value
              map-options
            />
          </div>
          <div class="col-12 col-sm-6 col-md-3">
            <q-input v-model="form.proxy_settings.input_proxy_address" standout dense label="代理服务器" />
          </div>
          <div class="col-12 col-sm-6 col-md-3">
            <q-input v-model="form.proxy_settings.input_proxy_port" standout dense label="代理端口" />
          </div>
          <div class="col-12 col-sm-6 col-md-3">
            <q-input v-model="form.proxy_settings.local_http_proxy_server_port" standout dense label="本地端口" />
          </div>
        </div>
      </settings-field>

      <settings-field label="账号认证" hint="代理服务器需要账号密码时开启。" stacked>
        <q-checkbox v-model="form.proxy_settings.need_pwd" left-label label="需要账号认证" />
        <div class="row q-col-gutter-md csf-grid-row">
          <div class="col-12 col-sm-6">
            <q-input
              :disable="!form.proxy_settings.need_pwd"
              v-model="form.proxy_settings.input_proxy_username"
              standout
              dense
              label="账号"
            />
          </div>
          <div class="col-12 col-sm-6">
            <q-input
              :disable="!form.proxy_settings.need_pwd"
              v-model="form.proxy_settings.input_proxy_password"
              standout
              dense
              label="密码"
            />
          </div>
        </div>
      </settings-field>
    </template>
  </div>
</template>

<script setup>
import { PROXY_TYPE_NAME_MAP } from 'src/constants/SettingConstants';
import { formModel } from 'pages/settings/use-settings';
import { toRefs } from '@vueuse/core';
import SettingsField from 'pages/settings/SettingsField';

const proxyProtocolOptions = Object.keys(PROXY_TYPE_NAME_MAP).map((e) => ({
  label: PROXY_TYPE_NAME_MAP[e],
  value: e,
}));

const { advanced_settings: form } = toRefs(formModel);
</script>
