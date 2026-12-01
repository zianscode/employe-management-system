<script setup lang="ts">
import type { EmployeeReportData, EmployeeReportRow } from '#shared/types/report.types'
import type { TableColumn } from '@nuxt/ui'
const props = defineProps<{ report: EmployeeReportData }>()
const search = ref('')
const rows = computed(() => props.report.rows.filter(row => searchMatches(search.value, row.nama, row.nip, row.divisi, row.jabatan)))
const sections = computed(() => [
  { label: 'Per divisi', points: props.report.byDepartment },
  { label: 'Per tipe kerja', points: props.report.byEmploymentType },
  { label: 'Per status', points: props.report.byStatus }
])
const columns: TableColumn<EmployeeReportRow>[] = [
  fieldColumn('nama', 'Karyawan'), fieldColumn('nip', 'NIP'), fieldColumn('divisi', 'Divisi'), fieldColumn('jabatan', 'Jabatan'),
  fieldColumn('status', 'Status', row => statusDot(row.status)), fieldColumn('tanggalMasuk', 'Tanggal masuk'), fieldColumn('keterangan', 'Keterangan')
]
</script>

<template>
  <div class="space-y-4">
    <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
      <SharedMetric label="Total karyawan" :value="report.totals.total" highlight />
      <SharedMetric label="Status aktif" :value="report.totals.aktif" icon="i-lucide-user-check" />
      <SharedMetric label="Masa percobaan" :value="report.totals.percobaan" icon="i-lucide-hourglass" />
      <SharedMetric label="Karyawan baru" :value="report.totals.baru" icon="i-lucide-user-plus" hint="Bergabung pada periode ini" />
    </div>
    <div class="grid gap-4 lg:grid-cols-3">
      <SharedPanel v-for="section in sections" :key="section.label" :title="section.label">
        <SharedBarChart :label="'Jumlah karyawan ' + section.label.toLowerCase()" :points="section.points" ranked />
      </SharedPanel>
    </div>
    <SharedDataTable title="Daftar karyawan" :rows="rows" :columns="columns" empty="Tidak ada karyawan yang cocok dengan pencarian ini.">
      <template #toolbar>
        <UInput v-model="search" icon="i-lucide-search" placeholder="Cari karyawan atau divisi" aria-label="Cari laporan karyawan" class="w-full sm:w-64" />
      </template>
    </SharedDataTable>
  </div>
</template>
