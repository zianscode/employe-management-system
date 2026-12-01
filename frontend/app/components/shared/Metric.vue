<script setup lang="ts">
import { NuxtLink } from '#components'

defineProps<{
  label: string
  value: string | number
  icon?: string
  hint?: string
  badge?: string
  highlight?: boolean
  to?: string
  progress?: { value: number; total: number; label: string }
}>()
</script>

<template>
  <component
    :is="to ? NuxtLink : 'div'"
    :to="to"
    class="flex min-h-36 min-w-0 flex-col rounded-3xl p-5 outline-primary/40 focus-visible:outline-3 sm:p-6"
    :class="[highlight ? 'surface-highlight' : 'bg-default', to && !highlight ? 'transition-colors hover:bg-white/60' : '']"
  >
    <div class="flex min-h-9 items-start justify-between gap-3">
      <p class="pt-1 text-sm font-medium" :class="highlight ? 'text-white/85' : 'text-muted'">{{ label }}</p>
      <span v-if="icon || to" class="grid size-9 shrink-0 place-items-center rounded-full" :class="highlight ? 'bg-white/15 text-white' : 'bg-muted text-highlighted'">
        <UIcon :name="to ? 'i-lucide-arrow-up-right' : icon!" class="size-[18px]" aria-hidden="true" />
      </span>
    </div>
    <p class="mt-4 break-words text-[1.75rem]/none font-semibold tracking-[-0.02em]" :class="highlight ? 'text-white' : 'text-highlighted'">{{ value }}</p>
    <div v-if="progress || hint || badge" class="mt-auto space-y-3 pt-4">
      <SharedMeter v-if="progress" v-bind="progress" :inverted="highlight" />
      <p v-if="hint || badge" class="flex flex-wrap items-center gap-2 text-xs" :class="highlight ? 'text-white/80' : 'text-muted'">
        <span v-if="badge" class="rounded-full px-2 py-0.5 font-semibold" :class="highlight ? 'bg-white/15 text-white' : 'bg-success/10 text-success'">{{ badge }}</span>
        <span v-if="hint">{{ hint }}</span>
      </p>
    </div>
  </component>
</template>
