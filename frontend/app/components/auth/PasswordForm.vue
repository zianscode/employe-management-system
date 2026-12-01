<script setup lang="ts">
import type { FormError } from '@nuxt/ui'
import type { PasswordData } from '#shared/types/profile.types'
import { PASSWORD_RULE_TEXT, validatePasswordStrength } from '#shared/utils/password-policy'

const props = defineProps<{ busy?: boolean; reset?: boolean }>()
const emit = defineEmits<{ submit: [value: PasswordData] }>()
const state = reactive<PasswordData>({ currentPassword: '', newPassword: '', confirmPassword: '' })
function validate(): FormError[] {
  const results: FormError[] = []
  if (!props.reset && !state.currentPassword) results.push({ name: 'currentPassword', message: 'Masukkan password saat ini' })
  const issue = validatePasswordStrength(state.newPassword)
  if (issue) results.push({ name: 'newPassword', message: issue })
  if (!state.confirmPassword || state.confirmPassword !== state.newPassword) results.push({ name: 'confirmPassword', message: 'Konfirmasi password baru tidak cocok' })
  return results
}
</script>
<template>
  <UForm :validate="validate" :state="state" class="@container space-y-4" @submit="emit('submit', { ...state })">
    <div class="grid gap-4 @3xl:grid-cols-3">
      <UFormField v-if="!reset" label="Password saat ini" name="currentPassword" required>
        <SharedPassword v-model="state.currentPassword" autocomplete="current-password" />
      </UFormField>
      <UFormField label="Password baru" name="newPassword" :hint="PASSWORD_RULE_TEXT" required>
        <SharedPassword v-model="state.newPassword" autocomplete="new-password" />
      </UFormField>
      <UFormField label="Konfirmasi password" name="confirmPassword" required>
        <SharedPassword v-model="state.confirmPassword" autocomplete="new-password" />
      </UFormField>
    </div>
    <div class="pt-1"><UButton type="submit" :loading="busy">Simpan password</UButton></div>
  </UForm>
</template>
