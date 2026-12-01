<script setup lang="ts">
import type { LeaveReportData, LeaveReportRow } from '#shared/types/report.types'
import type { TableColumn } from '@nuxt/ui'
const props = defineProps<{ report: LeaveReportData }>()
const search = ref('')
const rows = computed(() => props.report.rows.filter(row => searchMatches(search.value, row.nama, row.nip)))
const columns: TableColumn<LeaveReportRow>[] = [
  fieldColumn('nama', 'Karyawan'), fieldColumn('nip', 'NIP'), fieldColumn('tahunan', 'Tahunan'), fieldColumn('sakit', 'Sakit'),
  fieldColumn('penting', 'Izin penting'), fieldColumn('diluarTanggungan', 'Di luar tanggungan'), fieldColumn('total', 'Total hari kerja')
]
</script>

<template>
  <div class="space-y-4">
    <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
      <SharedMetric label="Disetujui" :value="report.totals.disetujui" :hint="report.totals.hariCuti + ' hari kerja cuti'" highlight />
      <SharedMetric label="Total pengajuan" :value="report.totals.pengajuan" icon="i-lucide-files" />
      <SharedMetric label="Menunggu" :value="report.totals.menunggu" icon="i-lucide-hourglass" />
      <SharedMetric label="Ditolak" :value="report.totals.ditolak" icon="i-lucide-circle-x" />
    </div>
    <SharedPanel title="Hari cuti per jenis" description="Hanya cuti yang sudah disetujui">
      <SharedBarChart label="Hari cuti yang disetujui per jenis" :points="report.byType" ranked />
    </SharedPanel>
    <SharedDataTable title="Rekap cuti per karyawan" :rows="rows" :columns="columns" empty="Tidak ada karyawan yang cocok dengan pencarian ini.">
      <template #toolbar>
        <UInput v-model="search" icon="i-lucide-search" placeholder="Cari nama atau NIP" aria-label="Cari laporan cuti" class="w-full sm:w-64" />
      </template>
    </SharedDataTable>
  </div>
</template>
