<script setup lang="ts">
withDefaults(defineProps<{ items: { label: string; value?: string | number | null }[]; columns?: 1 | 2 | 3 }>(), { columns: 2 })
</script>

<template>
  <dl class="grid gap-x-6 gap-y-4" :class="columns === 3 ? 'sm:grid-cols-2 lg:grid-cols-3' : columns === 2 ? 'sm:grid-cols-2' : ''">
    <div v-for="item in items" :key="item.label" class="min-w-0">
      <dt class="text-sm text-muted">{{ item.label }}</dt>
      <dd v-if="item.value || item.value === 0" class="mt-1 break-words text-sm font-medium text-highlighted">{{ item.value }}</dd>
      <dd v-else class="mt-1 text-sm text-muted italic">Belum diisi</dd>
    </div>
  </dl>
</template>
