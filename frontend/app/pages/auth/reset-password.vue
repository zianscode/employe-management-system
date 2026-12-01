<script setup lang="ts">
import type { PasswordData } from '#shared/types/profile.types'
definePageMeta({ layout: 'auth' })
const route = useRoute()
const api = useApi()
const { busy, submit } = useFeedback()
const token = computed(() => typeof route.query.token === 'string' ? route.query.token : '')
const verifying = ref(true)
const email = ref('')
const problem = ref('')
async function verify() {
  verifying.value = true
  email.value = ''
  if (token.value) {
    const result = await api.validateResetToken(token.value)
    email.value = result.data?.email ?? ''
    problem.value = result.success ? '' : result.message
  } else problem.value = 'Tautan reset tidak lengkap.'
  verifying.value = false
}
onMounted(verify)
watch(token, verify)
async function save(input: PasswordData) {
  await submit(() => api.resetPassword(token.value, input.newPassword), async () => { await navigateTo('/login') })
}
</script>
<template>
  <div class="space-y-8">
    <SharedPageHeading title="Reset password" :description="email || 'Perbarui password akun EMS Anda.'" />
    <USkeleton v-if="verifying" class="h-36 w-full" />
    <UAlert v-else-if="!email" color="error" variant="soft" icon="i-lucide-link-2-off" title="Tautan reset tidak dapat digunakan" :description="problem" />
    <AuthPasswordForm v-else reset :busy="busy" @submit="save" />
    <UButton v-if="!email && !verifying" to="/auth/forgot-password" size="lg" block>Minta tautan baru</UButton>
  </div>
</template>
