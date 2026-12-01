<script setup lang="ts">
defineProps<{ compact?: boolean; tagline?: boolean; inverted?: boolean }>()
</script>

<template>
  <span class="flex min-w-0 items-center gap-2.5">
    <span class="grid size-9 shrink-0 place-items-center rounded-full bg-white ring-1 ring-black/5">
      <img src="/brand/logo-mark.png" alt="" width="24" height="24" class="size-6 object-contain">
    </span>
    <span v-if="!compact" class="min-w-0 leading-tight">
      <span class="block text-[15px] font-bold tracking-tight" :class="inverted ? 'text-white' : 'text-highlighted'">EMS</span>
      <span v-if="tagline" class="block truncate text-xs" :class="inverted ? 'text-white/70' : 'text-muted'">Employee Management System</span>
    </span>
  </span>
</template>
