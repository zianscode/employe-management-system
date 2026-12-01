<script setup lang="ts">
import { parseDate } from '@internationalized/date'

const props = defineProps<{ min?: string; max?: string; disabled?: boolean; defaultValue?: string }>()
const model = defineModel<string>({ default: '' })
const open = ref(false)
const initial = model.value
const target = computed(() => props.defaultValue ?? initial)
function toDate(value?: string) {
  if (!value) return undefined
  try {
    return parseDate(value.slice(0, 10))
  } catch {
    return undefined
  }
}
const value = computed(() => toDate(model.value))
const minValue = computed(() => toDate(props.min))
const maxValue = computed(() => toDate(props.max))
const resetLabel = computed(() => target.value ? 'Reset ke ' + fullDateLabel(target.value.slice(0, 10)) : 'Reset dan kosongkan tanggal')
function update(date: unknown) {
  model.value = date && typeof date === 'object' && 'year' in date && 'month' in date && 'day' in date ? String(date) : ''
}
function pick(date: unknown) {
  update(date)
  if (date) open.value = false
}
function reset() {
  model.value = target.value
  open.value = false
}
</script>

<template>
  <UInputDate :model-value="value" :min-value="minValue" :max-value="maxValue" :disabled="disabled" class="w-full" @update:model-value="update">
    <template #trailing>
      <UPopover v-model:open="open" :content="{ align: 'end', sideOffset: 8 }">
        <UButton color="neutral" variant="link" size="sm" icon="i-lucide-calendar-days" aria-label="Buka kalender" :disabled="disabled" class="px-0" />
        <template #content>
          <div class="p-2">
            <UCalendar :model-value="value" :min-value="minValue" :max-value="maxValue" @update:model-value="pick" />
            <div class="mt-2 flex justify-end border-t border-default pt-2">
              <UButton size="sm" color="neutral" variant="ghost" icon="i-lucide-rotate-ccw" :aria-label="resetLabel" :disabled="model === target" @click="reset">Reset</UButton>
            </div>
          </div>
        </template>
      </UPopover>
    </template>
  </UInputDate>
</template>
