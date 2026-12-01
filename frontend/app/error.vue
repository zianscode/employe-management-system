<script setup lang="ts">
import type { NuxtError } from '#app'
const props = defineProps<{ error: NuxtError }>()
const missing = computed(() => props.error.statusCode === 404)
</script>

<template>
  <UApp>
    <main class="grid min-h-dvh place-items-center p-4">
      <UCard class="w-full max-w-md text-center">
        <span class="mx-auto grid size-14 place-items-center rounded-full bg-muted text-highlighted">
          <UIcon :name="missing ? 'i-lucide-file-question' : 'i-lucide-triangle-alert'" class="size-6" aria-hidden="true" />
        </span>
        <h1 class="mt-5 text-2xl font-semibold tracking-[-0.02em] text-highlighted">{{ missing ? 'Halaman tidak ditemukan' : 'Halaman tidak dapat dimuat' }}</h1>
        <p class="mt-2 text-sm text-muted">{{ error.statusCode === 403 ? 'Akun Anda tidak memiliki izin untuk halaman ini.' : 'Kembali ke dashboard untuk melanjutkan.' }}</p>
        <UButton class="mt-6" size="lg" @click="clearError({ redirect: '/dashboard' })">Kembali ke dashboard</UButton>
      </UCard>
    </main>
  </UApp>
</template>
