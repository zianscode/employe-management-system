<script setup lang="ts">
import type { AttendanceReportData } from '#shared/types/report.types'
import type { AttendanceMonthlyRow } from '#shared/types/attendance.types'
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { isAdminRole } from '#shared/constants/roles'
const props = defineProps<{ report: AttendanceReportData }>()
const { user } = useSession()
const admin = computed(() => isAdminRole(user.value?.role))
const search = ref('')
const rows = computed(() => props.report.rows.filter(row => searchMatches(search.value, row.nama, row.nip, row.divisi)))
const categories = [
  { key: 'hadir', label: 'Hadir', color: 'bg-success' },
  { key: 'izin', label: 'Izin', color: 'bg-info' },
  { key: 'sakit', label: 'Sakit', color: 'bg-warning' },
  { key: 'alpha', label: 'Tidak hadir', color: 'bg-error' }
] as const
const maximum = computed(() => Math.max(1, ...props.report.trend.flatMap(point => categories.map(category => point[category.key]))))
const columns: TableColumn<AttendanceMonthlyRow>[] = [
  fieldColumn('nama', 'Karyawan'), fieldColumn('nip', 'NIP'), fieldColumn('divisi', 'Divisi'), fieldColumn('hadir', 'Hadir'),
  fieldColumn('terlambat', 'Terlambat'), fieldColumn('izin', 'Izin'), fieldColumn('sakit', 'Sakit'), fieldColumn('alpha', 'Tidak hadir'),
  fieldColumn('menitTerlambat', 'Menit terlambat'), fieldColumn('jamLembur', 'Jam lembur')
]
const profile = (item: AttendanceMonthlyRow) => '/dashboard/employees/' + item.employeeId
const menu = (item: AttendanceMonthlyRow): DropdownMenuItem[][] => [[{ label: 'Lihat data karyawan', icon: 'i-lucide-user-round', to: profile(item) }]]
</script>

<template>
  <div class="space-y-4">
    <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
      <SharedMetric label="Tingkat kehadiran" :value="report.attendanceRate + '%'" highlight />
      <SharedMetric label="Hari hadir" :value="report.totals.hadir" :hint="report.totals.terlambat + ' kali terlambat'" icon="i-lucide-user-check" />
      <SharedMetric label="Izin atau sakit" :value="report.totals.izin + report.totals.sakit" :hint="report.totals.izin + ' izin, ' + report.totals.sakit + ' sakit'" icon="i-lucide-stethoscope" />
      <SharedMetric label="Tidak hadir" :value="report.totals.alpha" icon="i-lucide-user-x" />
    </div>
    <SharedPanel title="Tren kehadiran" description="Jumlah hari per kategori dalam enam bulan terakhir">
      <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <figure v-for="category in categories" :key="category.key" class="rounded-2xl bg-muted p-4" :aria-label="category.label + ' per bulan'">
          <figcaption class="flex items-center gap-2 text-sm font-medium text-highlighted">
            <span class="size-2 rounded-full" :class="category.color" aria-hidden="true" />{{ category.label }}
          </figcaption>
          <ol class="mt-3 space-y-2">
            <li v-for="point in report.trend" :key="point.label" class="grid grid-cols-[2.5rem_1fr] items-center gap-2 text-xs">
              <span class="text-muted">{{ periodName(point.label).short }}</span>
              <span class="flex min-w-0 items-center gap-2">
                <span class="h-2 rounded-e-[4px]" :class="[category.color, point[category.key] ? 'min-w-1' : '']" :style="{ width: point[category.key] * 80 / maximum + '%' }" aria-hidden="true" />
                <span class="text-default tabular-nums">{{ point[category.key] }}</span>
              </span>
            </li>
          </ol>
        </figure>
      </div>
    </SharedPanel>
    <SharedDataTable
      title="Rekap per karyawan"
      :rows="rows"
      :columns="columns"
      empty="Tidak ada karyawan yang cocok dengan pencarian ini."
      :row-open="admin ? item => navigateTo(profile(item)) : undefined"
      :row-menu="admin ? menu : undefined"
    >
      <template #toolbar>
        <UInput v-model="search" icon="i-lucide-search" placeholder="Cari karyawan atau divisi" aria-label="Cari rekap absensi" class="w-full sm:w-64" />
      </template>
    </SharedDataTable>
  </div>
</template>
