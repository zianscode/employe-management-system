<template>
  <div class="print-hidden sticky bottom-4 z-20 flex flex-wrap items-center justify-end gap-2 rounded-full bg-default/90 p-2 shadow-lg ring ring-default backdrop-blur-md">
    <p v-if="$slots.hint" class="me-auto ps-3 text-sm text-muted"><slot name="hint" /></p>
    <slot />
  </div>
</template>
