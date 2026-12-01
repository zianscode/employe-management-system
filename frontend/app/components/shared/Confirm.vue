<script setup lang="ts">
const open = defineModel<boolean>('open', { required: true })
defineProps<{ title: string; description?: string; label?: string; busy?: boolean; danger?: boolean }>()
const emit = defineEmits<{ confirm: [] }>()
</script>

<template>
  <UModal v-model:open="open" :title="title" :description="description" :ui="{ content: 'max-w-md', footer: $slots.default ? '' : 'pt-6' }">
    <template v-if="$slots.default" #body><slot /></template>
    <template #footer>
      <UButton color="neutral" variant="outline" :disabled="busy" @click="open = false">Batal</UButton>
      <UButton :color="danger ? 'error' : 'primary'" :loading="busy" @click="emit('confirm')">{{ label || 'Konfirmasi' }}</UButton>
    </template>
  </UModal>
</template>
