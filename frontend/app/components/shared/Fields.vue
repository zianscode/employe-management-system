<script setup lang="ts" generic="T extends object">
import type { Field } from '~/utils/fields'
defineProps<{ fields: Field<T>[] }>()
const state = defineModel<T>({ required: true })
function update(field: Field<T>, value: string | number | boolean | undefined) {
  const next = field.numeric || field.type === 'number' ? (value === '' || value === undefined ? undefined : Number(value)) : value
  state.value = { ...state.value, [field.name]: next }
}
</script>

<template>
  <div class="@container">
    <div class="grid gap-4 @xl:grid-cols-2 @5xl:grid-cols-3">
      <UFormField v-for="field in fields" :key="field.name" :name="field.name" :label="field.label" :help="field.hint" :required="field.required" :class="field.type === 'textarea' ? '@xl:col-span-2 @5xl:col-span-3' : ''">
        <UTextarea v-if="field.type === 'textarea'" class="w-full" :model-value="String(state[field.name] ?? '')" :disabled="field.disabled" :maxlength="field.maxLength" @update:model-value="update(field, $event)" />
        <USelectMenu v-else-if="field.type === 'combobox'" class="w-full" value-key="value" :items="field.items" :model-value="String(state[field.name] ?? '')" :disabled="field.disabled" @update:model-value="update(field, $event)" />
        <USelect v-else-if="field.type === 'select'" class="w-full" :items="field.items" :model-value="String(state[field.name] ?? '')" :disabled="field.disabled" @update:model-value="update(field, $event)" />
        <UCheckbox v-else-if="field.type === 'checkbox'" :model-value="Boolean(state[field.name])" :disabled="field.disabled" @update:model-value="update(field, $event === true)" />
        <SharedDatePicker
          v-else-if="field.type === 'date'"
          :model-value="String(state[field.name] ?? '')"
          :min="typeof field.min === 'string' ? field.min : undefined"
          :max="typeof field.max === 'string' ? field.max : undefined"
          :disabled="field.disabled"
          @update:model-value="update(field, $event)"
        />
        <SharedTimeInput v-else-if="field.type === 'time'" :model-value="String(state[field.name] ?? '')" :disabled="field.disabled" @update:model-value="update(field, $event)" />
        <UInput
          v-else
          class="w-full"
          :type="field.type || 'text'"
          :model-value="String(state[field.name] ?? '')"
          :inputmode="field.inputmode"
          :maxlength="field.maxLength"
          :min="field.min"
          :max="field.max"
          :disabled="field.disabled"
          @update:model-value="update(field, $event)"
        />
      </UFormField>
    </div>
  </div>
</template>
