<script setup lang="ts">
import type { HolidayRow } from '#shared/types/settings.types'

const props = defineProps<{ items: HolidayRow[] }>()
const rows = computed(() => props.items.map(holiday => ({ ...holiday, chip: dateChip(holiday.dateKey || holiday.date) })))
</script>

<template>
  <SharedPanel title="Hari libur mendatang">
    <ul v-if="rows.length" class="space-y-2">
      <li v-for="holiday in rows" :key="holiday.id" class="flex items-center gap-3 rounded-2xl bg-muted p-2 pe-4">
        <span class="grid size-12 shrink-0 place-content-center rounded-xl bg-default text-center leading-none">
          <span class="text-base font-semibold text-highlighted tabular-nums">{{ holiday.chip?.day ?? '' }}</span>
          <span class="mt-1 text-[11px] text-muted">{{ holiday.chip?.month ?? holiday.date }}</span>
        </span>
        <span class="min-w-0 flex-1 text-sm font-medium text-default">{{ holiday.name }}</span>
      </li>
    </ul>
    <p v-else class="rounded-2xl bg-muted p-4 text-sm text-muted">Belum ada hari libur yang dijadwalkan.</p>
  </SharedPanel>
</template>
