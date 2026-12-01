<script setup lang="ts">
const props = defineProps<{ value: number; total: number; label: string; inverted?: boolean }>()
const share = computed(() => props.total > 0 ? Math.min(100, Math.max(0, props.value / props.total * 100)) : 0)
</script>

<template>
  <div role="meter" :aria-label="label" :aria-valuenow="value" aria-valuemin="0" :aria-valuemax="total" class="flex h-2.5 w-full gap-0.5">
    <span v-if="share > 0" class="h-full rounded-full" :class="inverted ? 'bg-white' : 'bg-meter'" :style="{ width: share + '%' }" />
    <span v-if="share < 100" class="hatch h-full min-w-2.5 flex-1 rounded-full" :class="inverted ? 'bg-white/10 text-white/35' : 'bg-meter-rest/30 text-meter-rest'" />
  </div>
</template>
