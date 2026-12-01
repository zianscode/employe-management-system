<script setup lang="ts">
import type { Attendance } from '#shared/types/attendance.types'
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { isAdminRole } from '#shared/constants/roles'
import { toDateKey } from '#shared/utils/date'

const api = useApi()
const { user } = useSession()
const admin = computed(() => isAdminRole(user.value?.role))
const { downloading, exportCsv } = useCsv()
const today = toDateKey()
const date = useState('attendance-date', () => today)
const search = ref('')
const status = ref('all')
const { data, pending, refresh } = await useAsyncData('daily-attendance', () => api.getDailyAttendance(date.value), { watch: [date] })
const { data: stats, refresh: refreshStats } = await useAsyncData('attendance-metrics', api.getAttendanceStats)
const { data: holidays } = await useAsyncData('attendance-holidays', () => api.getUpcomingHolidays(4))
const statuses = computed(() => [{ value: 'all', label: 'Semua status' }, ...choice([...new Set((data.value?.data ?? []).map(row => row.status))])])
const filtered = computed(() => (data.value?.data ?? []).filter(row => searchMatches(search.value, row.nama, row.nip) && (status.value === 'all' || row.status === status.value)))
const highlight = computed(() => (stats.value?.data ?? []).findIndex(item => item.type === 'success'))
const columns: TableColumn<Attendance>[] = [
  fieldColumn('nama', 'Karyawan'), fieldColumn('nip', 'NIP'), fieldColumn('tanggal', 'Tanggal'), fieldColumn('jamMasuk', 'Masuk'),
  fieldColumn('jamKeluar', 'Pulang'), fieldColumn('jamKerja', 'Jam kerja'), fieldColumn('status', 'Status', row => statusDot(row.status)), fieldColumn('keterangan', 'Keterangan')
]
const profile = (item: Attendance) => '/dashboard/employees/' + item.employeeId
const menu = (item: Attendance): DropdownMenuItem[][] => [[{ label: 'Lihat data karyawan', icon: 'i-lucide-user-round', to: profile(item) }]]
async function changed() { await Promise.all([refresh(), refreshStats()]) }
</script>

<template>
  <div class="space-y-4">
    <SharedPageHeading title="Absensi" description="Pantau kehadiran harian dan kelola koreksi absensi.">
      <template #actions>
        <UButton icon="i-lucide-download" color="neutral" variant="outline" :disabled="!date" :loading="downloading" @click="exportCsv('/attendance/daily.csv', { date, q: search, status })">Ekspor CSV</UButton>
      </template>
    </SharedPageHeading>
    <div class="grid gap-4 xl:grid-cols-12">
      <AttendanceClockCard class="xl:col-span-7" @change="changed" />
      <AttendanceHolidays class="xl:col-span-5" :items="holidays?.data ?? []" />
    </div>
    <div v-if="stats?.data?.length" class="grid grid-cols-2 gap-4 lg:grid-cols-4">
      <SharedMetric v-for="(item, index) in stats.data" :key="item.label" :label="item.label" :value="item.value" :hint="item.change || undefined" :highlight="index === highlight" />
    </div>
    <SharedDataTable
      title="Absensi harian"
      :description="fullDateLabel(date)"
      :rows="filtered"
      :columns="columns"
      :loading="pending"
      :error="data && !data.success ? data.message : undefined"
      empty="Tidak ada absensi yang cocok dengan pencarian ini."
      :row-open="admin ? item => navigateTo(profile(item)) : undefined"
      :row-menu="admin ? menu : undefined"
    >
      <template #toolbar>
        <UInput v-model="search" icon="i-lucide-search" placeholder="Cari nama atau NIP" aria-label="Cari absensi" class="w-full sm:w-56" />
        <SharedDatePicker v-model="date" :default-value="today" aria-label="Tanggal absensi" class="w-full sm:w-48" />
        <USelect v-model="status" :items="statuses" aria-label="Status absensi" class="w-full sm:w-44" />
      </template>
    </SharedDataTable>
    <AttendanceCorrections @change="changed" />
  </div>
</template>
