<script setup lang="ts">
defineProps<{ autocomplete?: string; disabled?: boolean }>()
const model = defineModel<string>({ required: true })
const visible = ref(false)
</script>
<template>
  <UInput v-model="model" :type="visible ? 'text' : 'password'" :autocomplete="autocomplete" :disabled="disabled" class="w-full">
    <template #trailing>
      <UButton type="button" color="neutral" variant="ghost" size="xs" :icon="visible ? 'i-lucide-eye-off' : 'i-lucide-eye'" :aria-label="visible ? 'Sembunyikan password' : 'Tampilkan password'" @click="visible = !visible" />
    </template>
  </UInput>
</template>
