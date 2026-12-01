<script setup lang="ts">
const props = defineProps<{ label: string; points: { label: string; value: number }[]; format?: (value: number) => string; ranked?: boolean }>()
const rows = computed(() => props.ranked ? [...props.points].sort((a, b) => b.value - a.value) : props.points)
const maximum = computed(() => Math.max(1, ...props.points.map(point => point.value)))
</script>

<template>
  <figure :aria-label="label">
    <div v-if="!points.length" class="flex flex-col items-center gap-2 rounded-2xl bg-muted py-10 text-muted">
      <UIcon name="i-lucide-chart-bar" class="size-6" aria-hidden="true" />
      <p class="text-sm">Belum ada data</p>
    </div>
    <ol v-else class="space-y-3">
      <li v-for="point in rows" :key="point.label" class="grid grid-cols-[minmax(5rem,11rem)_1fr] items-center gap-3 text-sm">
        <span class="truncate text-default" :title="point.label">{{ point.label }}</span>
        <span class="flex min-w-0 items-center gap-2">
          <span class="h-3 rounded-e-[4px] bg-meter" :class="point.value ? 'min-w-1' : ''" :style="{ width: point.value * 82 / maximum + '%' }" aria-hidden="true" />
          <span class="shrink-0 text-xs text-muted tabular-nums">{{ format ? format(point.value) : point.value }}</span>
        </span>
      </li>
    </ol>
  </figure>
</template>
