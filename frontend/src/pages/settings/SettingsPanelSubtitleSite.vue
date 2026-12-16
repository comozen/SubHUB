<template>
  <div class="csf-field-group">
    <settings-field label="字幕搜索站点" hint="关键词用 %s 占位，留空则不显示搜索入口。">
      <div class="csf-list-editor">
        <div v-for="(item, i) in advanced.subtitle_search_sites" :key="`site-${i}`" class="csf-list-editor__row">
          <q-input
            v-model="advanced.subtitle_search_sites[i]"
            class="csf-list-editor__input"
            placeholder="https://example.com/search?q=%s"
            standout
            dense
            lazy-rules
            :rules="[(val) => !!val || '不能为空']"
          />
          <q-btn
            icon="delete_outline"
            color="negative"
            flat
            dense
            round
            class="csf-icon-btn--md"
            title="删除"
            @click="advanced.subtitle_search_sites.splice(i, 1)"
          ></q-btn>
        </div>
        <q-btn
          class="csf-list-editor__add csf-btn-soft"
          icon="add"
          label="添加一行"
          color="primary"
          dense
          flat
          @click="advanced.subtitle_search_sites.push('')"
        ></q-btn>
      </div>
    </settings-field>
  </div>
</template>

<script setup>
import { formModel } from 'pages/settings/use-settings';
import { toRefs } from '@vueuse/core';
import SettingsField from 'pages/settings/SettingsField';

const { advanced_settings: advanced } = toRefs(formModel);
</script>
