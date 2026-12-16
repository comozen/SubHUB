<template>
  <div class="csf-field-group">
    <settings-field label="电影目录" hint="Docker 部署时需位于 /media 下。">
      <div class="csf-list-editor">
        <div v-for="(item, i) in form.movie_paths" :key="`movie-${i}`" class="csf-list-editor__row">
          <q-input
            v-model="form.movie_paths[i]"
            class="csf-list-editor__input"
            placeholder="/media/电影"
            standout
            dense
            lazy-rules
            :rules="[(val) => !!val || '不能为空', validateRemotePath]"
          />
          <q-btn
            v-if="form.movie_paths.length > 1"
            icon="delete_outline"
            color="negative"
            flat
            dense
            round
            class="csf-icon-btn--md"
            title="删除"
            @click="form.movie_paths.splice(i, 1)"
          ></q-btn>
        </div>
        <q-btn
          class="csf-list-editor__add csf-btn-soft"
          icon="add"
          label="添加一行"
          color="primary"
          dense
          flat
          @click="form.movie_paths.push('')"
        ></q-btn>
      </div>
    </settings-field>

    <settings-field label="剧集目录" hint="Docker 部署时需位于 /media 下。">
      <div class="csf-list-editor">
        <div v-for="(item, i) in form.series_paths" :key="`series-${i}`" class="csf-list-editor__row">
          <q-input
            v-model="form.series_paths[i]"
            class="csf-list-editor__input"
            placeholder="/media/剧集"
            standout
            dense
            lazy-rules
            :rules="[(val) => !!val || '不能为空', validateRemotePath]"
          />
          <q-btn
            v-if="form.series_paths.length > 1"
            icon="delete_outline"
            color="negative"
            flat
            dense
            round
            class="csf-icon-btn--md"
            title="删除"
            @click="form.series_paths.splice(i, 1)"
          ></q-btn>
        </div>
        <q-btn
          class="csf-list-editor__add csf-btn-soft"
          icon="add"
          label="添加一行"
          color="primary"
          dense
          flat
          @click="form.series_paths.push('')"
        ></q-btn>
      </div>
    </settings-field>
    <settings-field
      label="目录监控随系统启动"
      hint="启动时自动同步媒体目录增删，下次启动生效；SMB/NFS 挂载不生效。"
      toggle
    >
      <q-toggle v-model="form.enable_library_watch" />
    </settings-field>
    <settings-field label="自定义视频扩展名" hint="原生支持 mp4、mkv、rmvb、iso。">
      <div class="csf-list-editor">
        <div v-for="(item, i) in advanced.custom_video_exts" :key="`ext-${i}`" class="csf-list-editor__row">
          <q-input
            v-model="advanced.custom_video_exts[i]"
            class="csf-list-editor__input"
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
            @click="advanced.custom_video_exts.splice(i, 1)"
          ></q-btn>
        </div>
        <q-btn
          class="csf-list-editor__add csf-btn-soft"
          icon="add"
          label="添加一行"
          color="primary"
          dense
          flat
          @click="advanced.custom_video_exts.push('')"
        ></q-btn>
      </div>
    </settings-field>
  </div>
</template>

<script setup>
import { formModel } from 'pages/settings/use-settings';
import { validateRemotePath } from 'src/utils/quasar-validators';
import SettingsField from 'pages/settings/SettingsField';
import { toRefs } from '@vueuse/core';

const { common_settings: form, advanced_settings: advanced } = toRefs(formModel);
</script>
