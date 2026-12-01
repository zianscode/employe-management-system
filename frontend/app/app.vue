<script setup lang="ts">
import { id } from '@nuxt/ui/locale'
</script>

<template>
  <UApp :locale="id" :toaster="{ position: 'top-right' }">
    <NuxtLoadingIndicator color="var(--ui-primary)" />
    <NuxtLayout><NuxtPage /></NuxtLayout>
  </UApp>
</template>
