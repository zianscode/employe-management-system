<script setup lang="ts">
import type { FormError } from '@nuxt/ui'
definePageMeta({ layout: 'auth' })
const state = reactive({ email: '', password: '' })
const { login } = useSession()
const { busy, submit } = useFeedback()
function validate(): FormError[] {
  const errors: FormError[] = []
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(state.email.trim())) errors.push({ name: 'email', message: 'Masukkan email yang valid' })
  if (!state.password) errors.push({ name: 'password', message: 'Masukkan password' })
  return errors
}
async function signIn() {
  await submit(() => login(state.email.trim(), state.password), async () => { await navigateTo('/dashboard') })
}
</script>

<template>
  <div class="space-y-8">
    <SharedPageHeading title="Masuk ke akun Anda" description="Gunakan email kantor dan password yang diberikan HR." />
    <UForm :state="state" :validate="validate" class="space-y-5" @submit="signIn">
      <UFormField name="email" label="Email kantor" required>
        <UInput v-model="state.email" type="email" autocomplete="username" placeholder="nama@perusahaan.com" class="w-full" />
      </UFormField>
      <UFormField name="password" label="Password" required>
        <template #hint><NuxtLink to="/auth/forgot-password" class="font-medium text-primary hover:underline">Lupa password?</NuxtLink></template>
        <SharedPassword v-model="state.password" autocomplete="current-password" />
      </UFormField>
      <UButton type="submit" size="lg" block :loading="busy">Masuk</UButton>
    </UForm>
    <p class="rounded-2xl bg-muted px-4 py-3 text-sm text-muted">Belum punya akun? Hubungi HR atau admin perusahaan Anda.</p>
  </div>
</template>
