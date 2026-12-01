<script setup lang="ts">
import { Time } from '@internationalized/date'

defineProps<{ disabled?: boolean }>()
const model = defineModel<string>({ default: '' })
const value = computed(() => {
  const match = /^(\d{1,2}):(\d{2})/.exec(model.value || '')
  return match ? new Time(Number(match[1]), Number(match[2])) : undefined
})
function update(time: unknown) {
  if (time && typeof time === 'object' && 'hour' in time && 'minute' in time) {
    const { hour, minute } = time as { hour: number; minute: number }
    model.value = String(hour).padStart(2, '0') + ':' + String(minute).padStart(2, '0')
  } else model.value = ''
}
</script>

<template>
  <UInputTime :model-value="value" :hour-cycle="24" :disabled="disabled" trailing-icon="i-lucide-clock" class="w-full" @update:model-value="update" />
</template>
