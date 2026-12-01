<script setup lang="ts">
defineProps<{ title?: string; description?: string; fill?: boolean }>()
</script>

<template>
  <UCard
    class="min-w-0"
    :ui="{
      root: fill ? 'flex flex-col' : '',
      header: 'font-normal text-default',
      body: fill ? 'flex flex-1 flex-col' : ''
    }"
  >
    <template v-if="title || $slots.actions" #header>
      <div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3">
        <div class="min-w-0">
          <h2 v-if="title" class="text-base font-semibold text-highlighted">{{ title }}</h2>
          <p v-if="description" class="mt-0.5 text-sm text-muted">{{ description }}</p>
        </div>
        <slot name="actions" />
      </div>
    </template>
    <slot />
  </UCard>
</template>
