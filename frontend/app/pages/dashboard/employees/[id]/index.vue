<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import type { LeaveHistoryItem, SalaryHistoryItem } from '#shared/types/history.types'
import { LEAVE_TYPE_LABELS } from '#shared/constants/leave'
import { formatCurrency } from '#shared/utils/format'
import { getProbationDaysLeft } from '#shared/utils/employee'

const route = useRoute()
const id = computed(() => String(route.params.id))
const api = useApi()
const { user } = useSession()
const { data, pending, refresh } = await useAsyncData(() => 'employee:' + id.value, async () => {
  const [employee, history] = await Promise.all([api.getEmployeeById(id.value), api.getEmployeeHistory(id.value)])
  return { employee, history }
})
const employee = computed(() => data.value?.employee.data)
const history = computed(() => data.value?.history.data)
const back = { label: 'Karyawan', to: '/dashboard/employees' }
const ownAccount = computed(() => !!employee.value?.account && user.value?.id === employee.value.account.userId)
const accountStates: Record<string, string> = { ACTIVE: 'Bisa login', LOCKED: 'Terkunci', MUST_CHANGE_PASSWORD: 'Wajib ganti password', INACTIVE: 'Tidak bisa login' }
const probation = computed(() => employee.value?.status === 'PROBATION' ? Math.max(0, getProbationDaysLeft(employee.value.joinDate)) : null)
const leaveColumns: TableColumn<LeaveHistoryItem>[] = [
  fieldColumn('type', 'Jenis', row => LEAVE_TYPE_LABELS[row.type] || row.type), fieldColumn('startDate', 'Mulai'), fieldColumn('endDate', 'Selesai'),
  fieldColumn('duration', 'Hari kerja'), fieldColumn('status', 'Status', row => statusDot(row.status)), fieldColumn('nextStep', 'Tahap berikutnya')
]
const salaryColumns: TableColumn<SalaryHistoryItem>[] = [
  fieldColumn('periodLabel', 'Periode'), fieldColumn('totalNet', 'Gaji bersih', row => formatCurrency(row.totalNet)),
  fieldColumn('isPaid', 'Status', row => statusDot(row.isPaid ? 'PAID' : 'UNPAID'))
]
const slip = (item: SalaryHistoryItem) => '/dashboard/salary/' + item.id + '/slip'
const slipMenu = (item: SalaryHistoryItem): DropdownMenuItem[][] => [[{ label: 'Buka slip gaji', icon: 'i-lucide-file-text', to: slip(item) }]]
const contact = computed(() => {
  const row = employee.value
  if (!row) return []
  return [
    { label: 'NIP', value: row.nip }, { label: 'Email', value: row.email },
    { label: 'Telepon', value: row.phone }, { label: 'Bergabung', value: dateLabel(row.joinDate) }
  ]
})
const attendance = computed(() => {
  const row = history.value?.attendance
  if (!row) return []
  return [
    { label: 'Hari hadir', value: row.present + ' hari' }, { label: 'Terlambat', value: row.late + ' kali' },
    { label: 'Pulang cepat', value: row.earlyLeave + ' kali' }, { label: 'Total terlambat', value: row.lateMinutes + ' menit' },
    { label: 'Lembur', value: row.overtimeHours + ' jam' }, { label: 'Cuti disetujui', value: row.leaveDays + ' hari' }
  ]
})
const information = computed(() => {
  const row = employee.value
  if (!row) return []
  return [
    { title: 'Pekerjaan', wide: false, items: [
      { label: 'Tipe kerja', value: statusLabel(row.employmentType) },
      { label: 'Atasan langsung', value: row.managerName || 'Tidak ada, cuti langsung ke HR' },
      { label: 'Jatah cuti tahunan', value: row.leaveQuota + ' hari' }, { label: 'Gaji pokok', value: formatCurrency(row.salaryBase) }
    ] },
    { title: 'Data pribadi', wide: false, items: [
      { label: 'NIK', value: row.identityNumber }, { label: 'Jenis kelamin', value: row.gender === 'MALE' ? 'Laki-laki' : row.gender === 'FEMALE' ? 'Perempuan' : null },
      { label: 'Tempat dan tanggal lahir', value: [row.placeOfBirth, dateLabel(row.birthDate)].filter(Boolean).join(', ') || null }, { label: 'Alamat', value: row.address }
    ] },
    { title: 'Rekening dan pajak', wide: false, items: [
      { label: 'Bank', value: row.bankName }, { label: 'Nomor rekening', value: row.bankAccount },
      { label: 'Atas nama', value: row.bankHolderName }, { label: 'NPWP', value: row.npwpNumber }
    ] },
    { title: 'Kontak darurat', wide: false, items: [
      { label: 'Nama', value: row.emergencyName }, { label: 'Hubungan', value: row.emergencyRelation }, { label: 'Telepon', value: row.emergencyPhone }
    ] },
    { title: 'Pendidikan dan keahlian', wide: true, items: [
      { label: 'Pendidikan', value: row.education }, { label: 'Keahlian', value: row.skills }, { label: 'Tentang karyawan', value: row.bio }
    ] }
  ]
})
</script>

<template>
  <div class="space-y-4">
    <USkeleton v-if="pending" class="h-80" />
    <template v-else-if="!employee">
      <SharedPageHeading title="Karyawan tidak ditemukan" :back="back" />
      <UAlert color="error" variant="soft" icon="i-lucide-circle-alert" :description="data?.employee.message || 'Data karyawan ini tidak tersedia.'" />
    </template>
    <template v-else>
      <SharedPageHeading title="Detail karyawan" description="Data karyawan, akun login, serta riwayat absensi, cuti, dan gaji." :back="back">
        <template #actions>
          <UButton :to="'/dashboard/employees/' + employee.id + '/edit'" icon="i-lucide-pencil">Edit data</UButton>
        </template>
      </SharedPageHeading>

      <div class="grid items-start gap-4 lg:grid-cols-[22rem_minmax(0,1fr)] xl:grid-cols-[24rem_minmax(0,1fr)]">
        <div class="space-y-4">
          <UCard as="section" aria-label="Ringkasan karyawan">
            <div class="flex flex-col items-center text-center">
              <UAvatar :src="employee.avatar || undefined" :alt="employee.name" class="ring-4 ring-(--ui-bg-muted)" :ui="{ root: 'size-28 text-4xl' }" />
              <h2 class="mt-4 text-xl font-semibold text-pretty text-highlighted">{{ employee.name }}</h2>
              <p class="mt-1 text-sm text-default">{{ employee.position }}</p>
              <p class="text-sm text-muted">{{ employee.division }}</p>
              <div class="mt-4 flex flex-wrap justify-center gap-2">
                <UBadge :color="statusTone(employee.status)" variant="soft">{{ statusLabel(employee.status) }}</UBadge>
                <UBadge v-if="probation !== null" color="warning" variant="soft">{{ probation ? 'Sisa ' + probation + ' hari masa percobaan' : 'Masa percobaan selesai' }}</UBadge>
              </div>
            </div>
            <dl class="mt-6 space-y-3 rounded-2xl bg-muted p-4 text-sm">
              <div v-for="item in contact" :key="item.label" class="flex flex-wrap justify-between gap-x-3 gap-y-0.5">
                <dt class="shrink-0 text-muted">{{ item.label }}</dt>
                <dd v-if="item.value" class="ms-auto min-w-0 text-right font-medium break-words text-highlighted">{{ item.value }}</dd>
                <dd v-else class="ms-auto text-right text-muted italic">Belum diisi</dd>
              </div>
            </dl>
          </UCard>

          <SharedPanel title="Akun login">
            <template v-if="employee.account" #actions>
              <UBadge :color="statusTone(employee.account.state)" variant="soft">{{ accountStates[employee.account.state] ?? statusLabel(employee.account.state) }}</UBadge>
            </template>
            <div v-if="employee.account" class="space-y-4">
              <p v-if="employee.account.lockedUntil" class="text-sm text-default">Terkunci sampai pukul {{ employee.account.lockedUntil }} karena terlalu sering salah password.</p>
              <p v-if="ownAccount" class="text-sm text-muted">Ini akun Anda sendiri. Untuk mengganti password, buka <NuxtLink to="/dashboard/profile" class="font-medium text-primary hover:underline">Profil saya</NuxtLink>.</p>
              <template v-else>
                <p v-if="employee.account.state === 'INACTIVE'" class="text-sm text-muted">Akun ini tidak bisa dipakai login karena karyawan berstatus Resign atau Diberhentikan.</p>
                <p v-else class="text-sm text-muted">Reset password jika karyawan lupa password. Password sementara akan ditampilkan sekali.</p>
                <EmployeesAccountActions :account="employee.account" :name="employee.name" @change="refresh" />
              </template>
            </div>
            <p v-else class="text-sm text-muted">Karyawan ini belum punya akun login.</p>
          </SharedPanel>
        </div>

        <div class="min-w-0 space-y-4">
          <SharedPanel v-if="history" :title="'Absensi ' + history.attendance.periodLabel">
            <dl class="grid grid-cols-2 gap-2 rounded-2xl bg-muted p-2 sm:grid-cols-3">
              <div v-for="item in attendance" :key="item.label" class="rounded-xl bg-default p-3">
                <dt class="text-xs text-muted">{{ item.label }}</dt>
                <dd class="mt-1 font-semibold text-highlighted tabular-nums">{{ item.value }}</dd>
              </div>
            </dl>
          </SharedPanel>
          <div class="grid gap-4 xl:grid-cols-2">
            <SharedPanel v-for="group in information" :key="group.title" :title="group.title" :class="group.wide ? 'xl:col-span-2' : ''">
              <SharedDescriptions :items="group.items" :columns="group.wide ? 3 : 2" />
            </SharedPanel>
          </div>
          <template v-if="history">
            <SharedDataTable title="Riwayat cuti" :rows="history.leaves" :columns="leaveColumns" empty="Karyawan ini belum pernah mengajukan cuti." />
            <SharedDataTable
              title="Slip gaji"
              :rows="history.salaries"
              :columns="salaryColumns"
              empty="Belum ada slip gaji untuk karyawan ini."
              :row-open="item => navigateTo(slip(item))"
              :row-menu="slipMenu"
            />
          </template>
          <PayrollComponents :employee-id="employee.id" />
        </div>
      </div>
    </template>
  </div>
</template>
