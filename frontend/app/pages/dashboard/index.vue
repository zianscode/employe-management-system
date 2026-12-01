<script setup lang="ts">
import { formatCurrency } from '#shared/utils/format'
import { LEAVE_TYPE_LABELS } from '#shared/constants/leave'

const api = useApi()
const { user } = useSession()
const date = useState('dashboard-date', () => new Date().toISOString())
const day = computed(() => new Intl.DateTimeFormat('id-ID', { dateStyle: 'full', timeZone: 'Asia/Jakarta' }).format(new Date(date.value)))
const salute = computed(() => {
  const hour = Number(new Intl.DateTimeFormat('en-GB', { hour: 'numeric', hourCycle: 'h23', timeZone: 'Asia/Jakarta' }).format(new Date(date.value)))
  return hour < 11 ? 'pagi' : hour < 15 ? 'siang' : hour < 18 ? 'sore' : 'malam'
})
const { data, refresh, pending } = await useAsyncData('dashboard', async () => {
  const [stats, payroll, departments, approvals, personal, holidays, balance] = await Promise.all([
    api.getDashboardStats(), api.getSalaryTrend(), api.getDeptDistribution(), api.getPendingApprovals(),
    api.getMyOverview(), api.getUpcomingHolidays(4), api.getMyLeaveBalance()
  ])
  return { stats, payroll, departments, approvals, personal, holidays, balance }
})
const summary = computed(() => data.value?.stats.data)
const organization = computed(() => summary.value?.type === 'ORGANIZATIONAL')
const metrics = computed(() => {
  const item = summary.value
  if (!item) return []
  const queue = data.value?.approvals.data
  if (item.type === 'ORGANIZATIONAL') {
    const { totalEmployees, presentToday, leaveRequests, efficiency } = item.stats
    return [
      {
        label: 'Hadir hari ini', value: presentToday, badge: efficiency + '%', hint: 'dari ' + totalEmployees + ' karyawan aktif', highlight: true,
        progress: { value: presentToday, total: totalEmployees, label: 'Karyawan yang sudah hadir hari ini' }
      },
      { label: 'Karyawan aktif', value: totalEmployees, icon: 'i-lucide-users', hint: 'Termasuk masa percobaan' },
      { label: 'Cuti dalam proses', value: leaveRequests, to: '/dashboard/leave', hint: 'Menunggu atasan atau HR' },
      { label: 'Koreksi absensi', value: queue?.attendanceCorrection ?? 0, to: '/dashboard/attendance#koreksi', hint: 'Menunggu persetujuan Anda' }
    ]
  }
  const quota = data.value?.balance.data
  return [
    {
      label: 'Sisa cuti tahunan', value: item.stats.remainingLeave + ' hari', highlight: true,
      hint: quota ? quota.used + ' dari ' + quota.quota + ' hari sudah dipakai' : undefined,
      progress: quota ? { value: quota.used, total: quota.quota, label: 'Kuota cuti tahunan yang sudah dipakai' } : undefined
    },
    { label: 'Slip gaji dibayar', value: item.stats.totalSalaryReceived + ' bulan', icon: 'i-lucide-wallet', hint: 'Sejak Anda bergabung' },
    ...(queue ? [
      { label: 'Cuti menunggu Anda', value: queue.leave, to: '/dashboard/leave', hint: 'Pengajuan dari tim Anda' },
      { label: 'Koreksi absensi', value: queue.attendanceCorrection, to: '/dashboard/attendance#koreksi', hint: 'Menunggu persetujuan Anda' }
    ] : [])
  ]
})
const compact = computed(() => metrics.value.length < 4)
const trend = computed(() => (data.value?.payroll.data ?? []).map(row => ({ label: row.month, value: row.total })))
const latest = computed(() => trend.value.at(-1))
const previous = computed(() => trend.value.at(-2))
const change = computed(() => latest.value && previous.value ? percentChange(latest.value.value, previous.value.value) : null)
const departments = computed(() => (data.value?.departments.data ?? []).map(row => ({ label: row.name, value: row.count })))
const latestLeave = computed(() => data.value?.personal.data?.latestLeave)
const latestSalary = computed(() => data.value?.personal.data?.latestSalary)
const holidays = computed(() => data.value?.holidays.data ?? [])
const firstName = computed(() => user.value?.name?.split(' ')[0])
</script>

<template>
  <div class="space-y-4">
    <SharedPageHeading :title="'Selamat ' + salute + (firstName ? ', ' + firstName : '')" :description="day" />
    <UAlert v-if="data?.stats && !data.stats.success" color="error" variant="soft" icon="i-lucide-circle-alert" title="Ringkasan tidak dapat dimuat" :description="data.stats.message" />

    <div class="grid gap-4 xl:grid-cols-12">
      <AttendanceClockCard class="xl:col-span-5" @change="refresh" />

      <div class="grid grid-cols-2 gap-4 xl:col-span-7" :class="compact ? 'content-start' : 'xl:auto-rows-fr'">
        <template v-if="pending">
          <USkeleton v-for="n in 4" :key="n" class="h-40" />
        </template>
        <template v-else>
          <SharedMetric v-for="item in metrics" :key="item.label" v-bind="item" />
          <AttendanceHolidays v-if="compact" class="col-span-2" :items="holidays" />
        </template>
      </div>

      <SharedPanel class="xl:col-span-7" :title="organization ? 'Pengeluaran gaji' : 'Gaji bersih Anda'" description="Periode penggajian terakhir" fill>
        <template v-if="latest" #actions>
          <div class="sm:text-right">
            <p class="text-2xl font-semibold tracking-[-0.02em] text-highlighted">{{ formatCurrency(latest.value) }}</p>
            <p class="mt-1 flex flex-wrap items-center gap-1.5 text-xs text-muted sm:justify-end">
              <span v-if="change !== null" class="inline-flex items-center gap-0.5 rounded-full bg-muted px-2 py-0.5 font-semibold text-highlighted">
                <UIcon :name="change >= 0 ? 'i-lucide-arrow-up' : 'i-lucide-arrow-down'" class="size-3" aria-hidden="true" />
                <span class="sr-only">{{ change >= 0 ? 'Naik' : 'Turun' }}</span>{{ Math.abs(change) }}%
              </span>
              <span>{{ previous ? 'dibanding ' + periodName(previous.label).long : periodName(latest.label).long }}</span>
            </p>
          </div>
        </template>
        <div class="flex-1 rounded-2xl bg-muted p-4 sm:p-5">
          <SharedColumnChart :label="organization ? 'Total gaji bersih per periode' : 'Gaji bersih Anda per periode'" :points="trend" :format="formatCurrency" />
        </div>
      </SharedPanel>

      <div class="grid content-start gap-4 sm:grid-cols-2 xl:col-span-5 xl:grid-cols-1">
        <SharedPanel title="Pengajuan cuti terakhir" fill>
          <template v-if="latestLeave" #actions>
            <UBadge :color="statusTone(latestLeave.status)" variant="soft" :label="statusLabel(latestLeave.status)" />
          </template>
          <template v-if="latestLeave">
            <p class="text-lg font-semibold text-highlighted">{{ LEAVE_TYPE_LABELS[latestLeave.type] || latestLeave.type }}</p>
            <p class="mt-1 text-sm text-muted">{{ latestLeave.startDate }} sampai {{ latestLeave.endDate }}, {{ latestLeave.duration }} hari kerja</p>
            <p v-if="latestLeave.nextStep" class="mt-3 rounded-xl bg-muted px-3 py-2 text-sm text-default">{{ latestLeave.nextStep }}</p>
          </template>
          <p v-else class="text-sm text-muted">Anda belum pernah mengajukan cuti.</p>
          <div class="mt-auto pt-5">
            <UButton :to="latestLeave ? '/dashboard/leave' : '/dashboard/leave#ajukan-cuti'" color="neutral" variant="soft" size="sm" :icon="latestLeave ? 'i-lucide-list' : 'i-lucide-calendar-plus'">
              {{ latestLeave ? 'Lihat semua cuti' : 'Ajukan cuti' }}
            </UButton>
          </div>
        </SharedPanel>
        <SharedPanel title="Slip gaji terbaru" fill>
          <template v-if="latestSalary" #actions>
            <UBadge :color="latestSalary.isPaid ? 'success' : 'warning'" variant="soft" :label="latestSalary.isPaid ? 'Dibayar' : 'Belum dibayar'" />
          </template>
          <template v-if="latestSalary">
            <p class="text-[1.75rem]/none font-semibold tracking-[-0.02em] text-highlighted">{{ formatCurrency(latestSalary.totalNet) }}</p>
            <p class="mt-2 text-sm text-muted">Gaji bersih periode {{ latestSalary.periodLabel }}</p>
          </template>
          <p v-else class="text-sm text-muted">Slip gaji muncul setelah HR menghitung gaji bulanan.</p>
          <div v-if="latestSalary" class="mt-auto pt-5">
            <UButton :to="'/dashboard/salary/' + latestSalary.id + '/slip'" color="neutral" variant="soft" size="sm" icon="i-lucide-file-text">Buka slip</UButton>
          </div>
        </SharedPanel>
      </div>

      <template v-if="!compact">
        <SharedPanel v-if="departments.length" class="xl:col-span-7" title="Karyawan aktif per divisi" description="Termasuk karyawan masa percobaan">
          <SharedBarChart label="Jumlah karyawan aktif per divisi" :points="departments" ranked />
        </SharedPanel>
        <AttendanceHolidays :class="departments.length ? 'xl:col-span-5' : 'xl:col-span-12'" :items="holidays" />
      </template>
    </div>
  </div>
</template>
