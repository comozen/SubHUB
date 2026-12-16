<template>
  <q-btn label="推送字幕" v-if="show" color="primary" icon="send" :flat="flat" @click="confirm">
    <template v-slot:loading>
      <q-spinner class="on-left" />
      推送中...
    </template>
  </q-btn>
</template>

<script setup>
import { useQuasar } from 'quasar';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';
import { computed } from 'vue';
import { settingsState } from 'src/store/settingsState';

defineProps({ flat: Boolean });

const $q = useQuasar();

const show = computed(() => settingsState.settings?.media_server_settings?.enable);

const confirm = () => {
  $q.dialog({
    title: '推送字幕',
    message:
      '通知媒体服务器重新扫描字幕文件，让新增或删除的字幕在播放器里生效。' +
      '提交后异步执行，无需频繁点击触发。生效时间取决于媒体服务器的媒体文件数量。',
    persistent: true,
    ok: { flat: true, class: 'csf-btn-soft' },
    cancel: { flat: true, class: 'csf-btn-ghost' },
  }).onOk(async () => {
    const [, err] = await LibraryApi.refreshMediaServerSubList();
    if (err !== null) {
      SystemMessage.error(err.message);
    } else {
      SystemMessage.success('刷新成功');
    }
  });
};
</script>
