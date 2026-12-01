<script setup lang="ts">
defineProps<{ title: string; description?: string; back?: { label: string; to: string } }>()
</script>

<template>
  <header class="space-y-2 pb-2">
    <UButton v-if="back" :to="back.to" color="neutral" variant="link" icon="i-lucide-arrow-left" class="print-hidden px-0 text-muted hover:text-highlighted">
      {{ back.label }}
    </UButton>
    <div class="flex flex-wrap items-end justify-between gap-x-6 gap-y-4">
      <div class="flex min-w-0 max-w-3xl items-center gap-4 sm:gap-5">
        <slot name="leading" />
        <div class="min-w-0">
          <h1 class="text-[1.75rem]/[1.15] font-semibold tracking-[-0.025em] text-pretty text-highlighted sm:text-[2.5rem]/[1.1]">{{ title }}</h1>
          <p v-if="description" class="mt-2 text-sm text-pretty text-muted sm:text-base">{{ description }}</p>
          <div v-if="$slots.default" class="mt-3 flex flex-wrap items-center gap-2"><slot /></div>
        </div>
      </div>
      <div v-if="$slots.actions" class="print-hidden flex flex-wrap items-center gap-2"><slot name="actions" /></div>
    </div>
  </header>
</template>
