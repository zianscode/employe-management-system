<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import type { AuditLogRow } from '#shared/types/audit.types'
const api = useApi()
const { data, pending, refresh } = await useAsyncData('settings-audit', api.getAuditLogs)
const search = ref('')
const area = ref('all')
const areas = computed(() => [{ label: 'Semua area', value: 'all' }, ...choice([...new Set((data.value?.data ?? []).map(row => row.area))])])
const visible = computed(() => (data.value?.data ?? []).filter(row => (area.value === 'all' || row.area === area.value) && searchMatches(search.value, row.actorName, row.actionLabel, row.targetName, row.detail)))
const columns: TableColumn<AuditLogRow>[] = [fieldColumn('at', 'Waktu'), fieldColumn('actorName', 'Pelaku'), fieldColumn('actionLabel', 'Aktivitas'), fieldColumn('area', 'Area'), fieldColumn('targetName', 'Target'), fieldColumn('detail', 'Detail')]
</script>
<template>
  <SharedDataTable
    title="Riwayat aktivitas"
    :rows="visible"
    :columns="columns"
    :loading="pending"
    :error="data && !data.success ? data.message : undefined"
    empty="Tidak ada aktivitas yang cocok dengan pencarian atau filter ini."
  >
    <template #toolbar>
      <UInput v-model="search" icon="i-lucide-search" placeholder="Cari aktivitas" aria-label="Cari aktivitas" class="w-full sm:w-56" />
      <USelect v-model="area" :items="areas" aria-label="Area aktivitas" class="w-full sm:w-44" />
      <UButton color="neutral" variant="outline" icon="i-lucide-refresh-cw" :loading="pending" @click="refresh()">Muat ulang</UButton>
    </template>
  </SharedDataTable>
</template>
