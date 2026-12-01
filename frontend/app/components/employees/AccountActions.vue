<script setup lang="ts">
import type { AccountInfo } from '#shared/types/settings.types'
const props = defineProps<{ account: AccountInfo; name: string; hidden?: boolean }>()
const emit = defineEmits<{ change: [] }>()
const api = useApi()
const { busy, submit } = useFeedback()
const resetOpen = ref(false)
const temporaryOpen = ref(false)
const password = ref('')
watch(temporaryOpen, open => { if (!open) password.value = '' })
async function unlock() {
  await submit(() => api.unlockUser(props.account.userId), () => emit('change'))
}
async function reset() {
  await submit(() => api.resetUserPassword(props.account.userId), (data) => {
    resetOpen.value = false
    if (data?.temporaryPassword) {
      password.value = data.temporaryPassword
      temporaryOpen.value = true
    }
    emit('change')
  })
}
</script>
<template>
  <div v-if="!hidden && account.state !== 'INACTIVE'" class="flex flex-wrap gap-2">
    <UButton v-if="account.state === 'LOCKED'" size="sm" color="neutral" variant="outline" icon="i-lucide-lock-open" :loading="busy" @click="unlock">Buka kunci</UButton>
    <UButton size="sm" color="neutral" variant="soft" icon="i-lucide-key-round" @click="resetOpen = true">Reset password</UButton>
    <SharedConfirm v-model:open="resetOpen" title="Reset password?" :description="'Password ' + name + ' akan diganti dengan password sementara.'" :busy="busy" label="Reset password" @confirm="reset" />
    <EmployeesTemporaryPassword v-model:open="temporaryOpen" :password="password" :name="name" />
  </div>
</template>
