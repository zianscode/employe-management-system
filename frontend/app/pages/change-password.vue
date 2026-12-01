<script setup lang="ts">
import type { PasswordData } from '#shared/types/profile.types'
definePageMeta({ layout: 'auth' })
const api = useApi()
const { refresh, logout } = useSession()
const { busy, submit } = useFeedback()
async function save(input: PasswordData) {
  await submit(() => api.updatePassword(input), async () => {
    const session = await refresh(true)
    await navigateTo(session ? (session.user.isProfileComplete ? '/dashboard' : '/onboarding') : '/login')
  })
}
async function exit() { await submit(logout, async () => { await navigateTo('/login') }) }
</script>
<template>
  <div class="space-y-8">
    <SharedPageHeading title="Ganti password sementara" description="Simpan password baru sebelum melanjutkan." />
    <AuthPasswordForm :busy="busy" @submit="save" />
    <UButton variant="link" color="neutral" icon="i-lucide-log-out" class="px-0" @click="exit">Keluar dan ganti nanti</UButton>
  </div>
</template>
