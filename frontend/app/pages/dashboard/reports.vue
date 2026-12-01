<script setup lang="ts">
import type { ReportTabId } from '#shared/types/report.types'
import { isAdminRole } from '#shared/constants/roles'
import { toDateKey } from '#shared/utils/date'
const api = useApi()
const { user } = useSession()
const { downloading, exportCsv } = useCsv()
const tab = ref<ReportTabId>('absensi')
const thisMonth = toDateKey().slice(0, 7)
const period = useState('reports-period', () => thisMonth)
const tabs = computed(() => [{ label: 'Absensi', value: 'absensi' },
  ...(isAdminRole(user.value?.role) ? [{ label: 'Gaji', value: 'gaji' }] : []),
  { label: 'Karyawan', value: 'karyawan' }, { label: 'Cuti', value: 'cuti' }])
const { data, pending, refresh } = await useAsyncData('reports', async () => {
  const { month, year } = monthParts(period.value)
  switch (tab.value) {
    case 'absensi': return { kind: 'absensi', result: await api.getAttendanceReport(month, year) } as const
    case 'gaji': return { kind: 'gaji', result: await api.getSalaryReport(month, year) } as const
    case 'karyawan': return { kind: 'karyawan', result: await api.getEmployeeReport(month, year) } as const
    case 'cuti': return { kind: 'cuti', result: await api.getLeaveReport(month, year) } as const
  }
}, { watch: [tab, period] })
const paths = { absensi: '/reports/attendance.csv', gaji: '/reports/salary.csv', karyawan: '/reports/employees.csv', cuti: '/reports/leave.csv' } as const
function download() {
  const { month, year } = monthParts(period.value)
  return exportCsv(paths[tab.value], { month: String(month), year: String(year) })
}
</script>

<template>
  <div class="space-y-4">
    <SharedPageHeading title="Laporan" description="Tinjau laporan bulanan dan unduh datanya sebagai CSV.">
      <template #actions>
        <SharedMonthPicker v-model="period" :default-value="thisMonth" label="Periode laporan" />
        <UButton icon="i-lucide-download" color="neutral" variant="outline" :loading="downloading" :disabled="!period" @click="download">Ekspor CSV</UButton>
      </template>
    </SharedPageHeading>
    <UTabs v-model="tab" :items="tabs" :content="false" />
    <USkeleton v-if="pending" class="h-72" />
    <UAlert
      v-else-if="data && !data.result.success"
      color="error"
      variant="soft"
      icon="i-lucide-circle-alert"
      title="Laporan tidak dapat dimuat"
      :description="data.result.message"
      :actions="[{ label: 'Coba lagi', color: 'neutral', variant: 'outline', onClick: () => refresh() }]"
    />
    <ReportsAttendance v-else-if="data?.kind === 'absensi' && data.result.data" :report="data.result.data" />
    <ReportsSalary v-else-if="data?.kind === 'gaji' && data.result.data" :report="data.result.data" />
    <ReportsEmployees v-else-if="data?.kind === 'karyawan' && data.result.data" :report="data.result.data" />
    <ReportsLeave v-else-if="data?.kind === 'cuti' && data.result.data" :report="data.result.data" />
    <UCard v-else :ui="{ body: 'flex flex-col items-center gap-2 py-14 text-muted' }">
      <UIcon name="i-lucide-chart-column" class="size-7" aria-hidden="true" />
      <p class="text-sm">Belum ada data laporan untuk periode ini. Pilih periode lain di kanan atas.</p>
    </UCard>
  </div>
</template>
