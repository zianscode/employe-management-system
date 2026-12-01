<script setup lang="ts">
import type { SalaryReportData, SalaryDepartmentRow } from '#shared/types/report.types'
import type { TableColumn } from '@nuxt/ui'
import { formatCurrency } from '#shared/utils/format'
const props = defineProps<{ report: SalaryReportData }>()
const trend = computed(() => props.report.trend.map(row => ({ label: row.label, value: row.total })))
const columns: TableColumn<SalaryDepartmentRow>[] = [
  fieldColumn('divisi', 'Divisi'), fieldColumn('jumlahKaryawan', 'Karyawan'),
  fieldColumn('totalGross', 'Total kotor', row => formatCurrency(row.totalGross)),
  fieldColumn('totalNet', 'Total bersih', row => formatCurrency(row.totalNet))
]
</script>

<template>
  <div class="space-y-4">
    <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <SharedMetric
        label="Total gaji bersih"
        :value="formatCurrency(report.totals.totalNet)"
        :hint="report.totals.dibayar + ' dari ' + report.totals.slip + ' slip sudah dibayar'"
        :progress="report.totals.slip ? { value: report.totals.dibayar, total: report.totals.slip, label: 'Slip gaji yang sudah dibayar' } : undefined"
        highlight
      />
      <SharedMetric label="Total gaji kotor" :value="formatCurrency(report.totals.totalGross)" :hint="'Termasuk lembur ' + formatCurrency(report.totals.totalLembur)" icon="i-lucide-banknote" />
      <SharedMetric label="Total potongan" :value="formatCurrency(report.totals.totalPotongan)" :hint="'PPh 21 ' + formatCurrency(report.totals.totalPph21)" icon="i-lucide-circle-minus" />
      <SharedMetric label="BPJS perusahaan" :value="formatCurrency(report.totals.totalBpjsPerusahaan)" :hint="'Iuran karyawan ' + formatCurrency(report.totals.totalBpjsKaryawan)" icon="i-lucide-shield-check" />
    </div>
    <SharedPanel title="Tren pengeluaran gaji" description="Total gaji bersih enam bulan terakhir">
      <div class="rounded-2xl bg-muted p-4 sm:p-5">
        <SharedColumnChart label="Total gaji bersih per bulan" :points="trend" :format="formatCurrency" />
      </div>
    </SharedPanel>
    <SharedDataTable title="Gaji per divisi" :rows="report.byDepartment" :columns="columns" empty="Belum ada data gaji per divisi pada periode ini." />
  </div>
</template>
