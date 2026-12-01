<script setup lang="ts">
definePageMeta({ layout: 'auth' })
const api = useApi()
const { busy, submit } = useFeedback()
const state = reactive({ email: '' })
const sent = ref(false)
</script>
<template>
  <div class="space-y-8">
    <SharedPageHeading title="Lupa password" description="Masukkan email akun EMS untuk meminta tautan reset." />
    <UAlert v-if="sent" color="success" variant="soft" icon="i-lucide-mail-check" title="Periksa email Anda" description="Jika email terdaftar, tautan reset akan dikirim." />
    <UForm v-else :state="state" class="space-y-5" @submit="submit(() => api.forgotPassword(state.email.trim()), () => { sent = true })">
      <UFormField label="Email kantor" name="email" required><UInput v-model="state.email" type="email" required autocomplete="email" class="w-full" /></UFormField>
      <UButton type="submit" size="lg" block :loading="busy">Kirim tautan reset</UButton>
    </UForm>
    <UButton to="/login" color="neutral" variant="link" icon="i-lucide-arrow-left" class="px-0">Kembali ke login</UButton>
  </div>
</template>
