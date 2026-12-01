<script setup lang="ts">
const props = defineProps<{ label: string; points: { label: string; value: number }[]; format: (value: number) => string }>()
const scale = computed(() => {
  const maximum = Math.max(0, ...props.points.map(point => point.value))
  if (!maximum) return { top: 1, ticks: [0] }
  const raw = maximum / 3
  const magnitude = 10 ** Math.floor(Math.log10(raw))
  const residual = raw / magnitude
  const step = (residual <= 1 ? 1 : residual <= 2 ? 2 : residual <= 2.5 ? 2.5 : residual <= 5 ? 5 : 10) * magnitude
  const top = Math.ceil(maximum / step) * step
  return { top, ticks: Array.from({ length: Math.round(top / step) + 1 }, (_, index) => index * step) }
})
const columns = computed(() => props.points.map((point, index) => ({
  ...point,
  name: periodName(point.label),
  height: point.value / scale.value.top * 100,
  current: index === props.points.length - 1
})))
</script>

<template>
  <figure :aria-label="label" class="h-full">
    <div v-if="!points.length" class="flex flex-col items-center gap-2 rounded-2xl bg-muted py-10 text-muted">
      <UIcon name="i-lucide-chart-column" class="size-6" aria-hidden="true" />
      <p class="text-sm">Belum ada data</p>
    </div>
    <div v-else class="grid h-full grid-cols-[auto_1fr] grid-rows-[minmax(12rem,1fr)_auto] gap-x-3 gap-y-2">
      <div class="relative text-xs text-muted tabular-nums" aria-hidden="true">
        <span v-for="tick in scale.ticks" :key="tick" class="absolute right-0 translate-y-1/2 leading-none" :style="{ bottom: tick / scale.top * 100 + '%' }">{{ compactNumber(tick) }}</span>
        <span class="invisible block">{{ compactNumber(scale.top) }}</span>
      </div>
      <div class="relative">
        <span v-for="tick in scale.ticks" :key="tick" class="absolute inset-x-0 h-px bg-(--ui-border)" :style="{ bottom: tick / scale.top * 100 + '%' }" aria-hidden="true" />
        <ol class="relative flex h-full items-end">
          <li v-for="column in columns" :key="column.label" class="flex h-full flex-1 justify-center">
            <UTooltip :text="column.name.long + ': ' + format(column.value)">
              <button type="button" class="group flex h-full w-full max-w-14 items-end justify-center rounded-lg outline-primary/40 focus-visible:outline-2" :aria-label="column.name.long + ', ' + format(column.value)">
                <span
                  class="w-full max-w-6 rounded-t-[4px] transition-opacity group-hover:opacity-80"
                  :class="[column.current ? 'bg-pill' : 'bg-forest-500', column.value ? 'min-h-1' : '']"
                  :style="{ height: column.height + '%' }"
                />
              </button>
            </UTooltip>
          </li>
        </ol>
      </div>
      <span aria-hidden="true" />
      <ol class="flex text-xs text-muted" aria-hidden="true">
        <li v-for="column in columns" :key="column.label" class="flex-1 text-center" :class="column.current ? 'font-semibold text-highlighted' : ''">{{ column.name.short }}</li>
      </ol>
    </div>
    <table v-if="points.length" class="sr-only">
      <caption>{{ label }}</caption>
      <tbody>
        <tr v-for="column in columns" :key="column.label"><th scope="row">{{ column.name.long }}</th><td>{{ format(column.value) }}</td></tr>
      </tbody>
    </table>
  </figure>
</template>
