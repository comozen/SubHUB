<template>
  <q-dialog v-model="model" transition-show="slide-up" transition-hide="slide-down">
    <q-card class="account-dialog">
      <q-card-section class="csf-overlay__header">
        <div class="csf-overlay__heading">
          <div class="csf-overlay__title">{{ isUsername ? '修改用户名' : '修改密码' }}</div>
          <div class="csf-overlay__hint">{{ isUsername ? '保存后立即生效' : '修改成功后需要重新登录' }}</div>
        </div>
        <q-btn icon="close" flat round dense class="csf-icon-btn--md" v-close-popup title="关闭" />
      </q-card-section>

      <q-separator />

      <q-form ref="formRef" @submit="submit">
        <q-card-section class="account-dialog__body">
          <template v-if="isUsername">
            <q-input
              v-model="usernameForm.newUsername"
              name="username"
              autocomplete="username"
              autocapitalize="off"
              autocorrect="off"
              spellcheck="false"
              lazy-rules
              standout
              :rules="[usernameRule]"
              label="新用户名"
            />
            <q-input
              v-model="usernameForm.password"
              type="password"
              name="current-password"
              autocomplete="current-password"
              spellcheck="false"
              lazy-rules
              standout
              :rules="[requiredRule('请输入当前密码')]"
              label="当前密码"
            />
          </template>

          <template v-else>
            <q-input
              v-model="passwordForm.orgPwd"
              type="password"
              name="current-password"
              autocomplete="current-password"
              spellcheck="false"
              lazy-rules
              standout
              :rules="[requiredRule('请输入当前密码')]"
              label="当前密码"
            />
            <q-input
              v-model="passwordForm.newPwd"
              type="password"
              name="new-password"
              autocomplete="new-password"
              spellcheck="false"
              lazy-rules
              standout
              :rules="[passwordLengthRule]"
              label="新密码"
            />
            <q-input
              v-model="passwordForm.confirmPwd"
              type="password"
              name="confirm-password"
              autocomplete="new-password"
              spellcheck="false"
              lazy-rules
              standout
              :rules="[confirmRule]"
              label="确认新密码"
            />
          </template>
        </q-card-section>

        <q-separator />

        <q-card-actions align="right" class="csf-dialog-actions">
          <q-btn class="csf-btn-ghost" flat color="primary" label="取消" v-close-popup />
          <q-btn class="csf-btn-soft" type="submit" color="primary" :loading="submitting" label="保存">
            <template #loading>
              <q-spinner />
            </template>
          </q-btn>
        </q-card-actions>
      </q-form>
    </q-card>
  </q-dialog>
</template>

<script setup>
import { computed, reactive, ref, watch } from 'vue';
import { LocalStorage } from 'quasar';
import { useRouter } from 'vue-router';
import AccessApi from 'src/api/AccessApi';
import { userState } from 'src/store/userState';
import { SystemMessage } from 'src/utils/message';

const props = defineProps({
  modelValue: Boolean,
  mode: { type: String, default: 'username' },
});
const emit = defineEmits(['update:modelValue']);

const model = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val),
});

const router = useRouter();
const isUsername = computed(() => props.mode === 'username');

const formRef = ref(null);
const submitting = ref(false);
const usernameForm = reactive({ newUsername: '', password: '' });
const passwordForm = reactive({ orgPwd: '', newPwd: '', confirmPwd: '' });

watch(model, (visible) => {
  if (!visible) {
    return;
  }
  formRef.value?.resetValidation();
  Object.assign(usernameForm, { newUsername: '', password: '' });
  Object.assign(passwordForm, { orgPwd: '', newPwd: '', confirmPwd: '' });
});

const requiredRule = (message) => (val) => (val?.length ?? 0) > 0 || message;
const usernameRule = (val) => /^[a-zA-Z0-9]{2,32}$/.test(val) || '需为 2-32 位字母或数字';
const passwordLengthRule = (val) => (val?.length >= 6 && val?.length <= 30) || '密码长度需为 6-30 位';
const confirmRule = (val) => val === passwordForm.newPwd || '两次输入的新密码不一致';

const submit = async () => {
  submitting.value = true;

  if (isUsername.value) {
    const [, err] = await AccessApi.changeUsername({
      password: usernameForm.password,
      new_username: usernameForm.newUsername,
    });
    submitting.value = false;
    if (err !== null) {
      SystemMessage.error(err.message);
      return;
    }
    userState.username = usernameForm.newUsername;
    LocalStorage.set('token', { accessToken: userState.accessToken, username: userState.username });
    SystemMessage.success('用户名已修改');
    model.value = false;
    return;
  }

  const [, err] = await AccessApi.changePwd({
    org_pwd: passwordForm.orgPwd,
    new_pwd: passwordForm.newPwd,
  });
  submitting.value = false;
  if (err !== null) {
    SystemMessage.error(err.message);
    return;
  }
  // 后端修改密码后会作废旧 token，本地会话一并清掉
  userState.username = '';
  userState.accessToken = undefined;
  LocalStorage.remove('token');
  SystemMessage.success('密码已修改，请重新登录');
  model.value = false;
  router.push('/access/login');
};
</script>

<style scoped lang="scss">
.account-dialog {
  width: min(92vw, 420px);
}

.account-dialog__body {
  display: grid;
  gap: var(--csf-space-4);
  padding: var(--csf-space-5);
}

/* 手机 / 触屏平板：底部浮层形态，满宽贴底 */
@media (max-width: 599px), (pointer: coarse) and (max-width: 899px) {
  .q-dialog__inner > .account-dialog {
    position: fixed;
    inset: auto 0 0;
    width: 100vw;
    max-width: 100vw;
    border-radius: var(--csf-radius-lg) var(--csf-radius-lg) 0 0;
    padding-bottom: env(safe-area-inset-bottom);
    overflow: hidden;
  }

  .account-dialog__body {
    padding: var(--csf-space-4);
  }
}
</style>
