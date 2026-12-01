<script setup lang="ts">
import { CalendarDate } from '@internationalized/date'

const props = defineProps<{ label: string; defaultValue?: string }>()
const model = defineModel<string>({ default: '' })
const open = ref(false)
const initial = model.value
const target = computed(() => props.defaultValue ?? initial)
function toMonth(period: string) {
  const [year, month] = period.split('-').map(Number)
  return year && month ? new CalendarDate(year, month, 1) : undefined
}
const value = computed(() => toMonth(model.value))
const name = (period: string) => {
  const date = toMonth(period)
  return date ? periodName(date.month + '/' + date.year).long : ''
}
const text = computed(() => name(model.value) || 'Pilih periode')
function pick(date: unknown) {
  if (!date || typeof date !== 'object' || !('year' in date) || !('month' in date)) return
  const { year, month } = date as { year: number; month: number }
  model.value = year + '-' + String(month).padStart(2, '0')
  open.value = false
}
function reset() {
  model.value = target.value
  open.value = false
}
</script>

<template>
  <UPopover v-model:open="open" :content="{ align: 'end', sideOffset: 8 }">
    <UButton color="neutral" variant="outline" icon="i-lucide-calendar" trailing-icon="i-lucide-chevron-down" :aria-label="label + ': ' + text" class="min-w-44 justify-between">
      <span class="flex-1 text-start">{{ text }}</span>
    </UButton>
    <template #content>
      <div class="p-2">
        <UCalendar type="month" :model-value="value" @update:model-value="pick" />
        <div class="mt-2 flex justify-end border-t border-default pt-2">
          <UButton
            size="sm"
            color="neutral"
            variant="ghost"
            icon="i-lucide-rotate-ccw"
            :aria-label="'Reset ke ' + (name(target) || 'periode awal')"
            :disabled="model === target"
            @click="reset"
          >
            Reset
          </UButton>
        </div>
      </div>
    </template>
  </UPopover>
</template>
