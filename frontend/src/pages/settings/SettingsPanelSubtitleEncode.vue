<template>
  <div class="csf-field-group">
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">自动转换字幕文件编码</div>
        <div class="csf-field-row__hint">
          自动转换到目标编码。如果不是特殊情况，不建议开启，仅对手动上传的字幕生效。
        </div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.auto_change_sub_encode.enable" />
      </div>

      <div v-if="form.auto_change_sub_encode.enable" class="csf-field-row__extra">
        <div class="encode-settings">
          <q-option-group
            v-model="form.auto_change_sub_encode.des_encode_type"
            :options="encodeTypeOptions"
            type="radio"
            inline
            dense
            class="csf-option-group"
          />

          <div class="csf-field-sub">
            <div class="encode-settings__header">
              <div>
                <div class="csf-field-row__title">简繁字幕互转</div>
                <div class="csf-field-row__hint">仅在转码目标为 UTF-8 时生效，作为上传后的附加处理。</div>
              </div>
              <q-toggle :disable="!isChsChtChangerEnable" v-model="form.chs_cht_changer.enable" />
            </div>

            <q-option-group
              v-if="form.chs_cht_changer.enable"
              v-model="form.chs_cht_changer.des_chinese_language_type"
              :options="convertLangOptions"
              type="radio"
              inline
              dense
              :disable="!isChsChtChangerEnable"
              class="csf-option-group"
            />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue';
import { toRefs } from '@vueuse/core';
import { formModel } from 'pages/settings/use-settings';
import {
  AUTO_CONVERT_LANG_NAME_MAP,
  DESC_ENCODE_TYPE_NAME_MAP,
  DESC_ENCODE_TYPE_UTF8,
} from 'src/constants/SettingConstants';

const { experimental_function: form } = toRefs(formModel);

const isChsChtChangerEnable = computed(
  () =>
    formModel.experimental_function.auto_change_sub_encode?.enable &&
    formModel.experimental_function.auto_change_sub_encode?.des_encode_type === DESC_ENCODE_TYPE_UTF8
);

// 单选组统一走 q-option-group，选项由常量映射生成
const encodeTypeOptions = Object.keys(DESC_ENCODE_TYPE_NAME_MAP).map((k) => ({
  label: DESC_ENCODE_TYPE_NAME_MAP[k],
  value: Number(k),
}));

const convertLangOptions = Object.keys(AUTO_CONVERT_LANG_NAME_MAP).map((k) => ({
  label: AUTO_CONVERT_LANG_NAME_MAP[k],
  value: Number(k),
}));
</script>

<style scoped lang="scss">
.encode-settings {
  display: grid;
  gap: var(--csf-space-3);
  width: 100%;
}

.encode-settings__header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--csf-space-4);
}

@media (max-width: 599px) {
  .encode-settings__header {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>
