<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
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
const probation = computed(() => employee.value?.status === 'PROBATION' ? Math.max(0, getProbationDaysLeft(employee.value.joinDate)) : null)
const leaveColumns: TableColumn<LeaveHistoryItem>[] = [
  fieldColumn('type', 'Jenis', row => LEAVE_TYPE_LABELS[row.type] || row.type), fieldColumn('startDate', 'Mulai'), fieldColumn('endDate', 'Selesai'),
  fieldColumn('duration', 'Hari kerja'), fieldColumn('status', 'Status', row => statusDot(row.status)), fieldColumn('nextStep', 'Tahap berikutnya')
]
const salaryColumns: TableColumn<SalaryHistoryItem>[] = [
  fieldColumn('periodLabel', 'Periode'), fieldColumn('totalNet', 'Gaji bersih', row => formatCurrency(row.totalNet)),
  fieldColumn('isPaid', 'Status', row => statusDot(row.isPaid ? 'PAID' : 'UNPAID')), actionsColumn()
]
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
    { title: 'Pekerjaan', items: [
      { label: 'Email kantor', value: row.email }, { label: 'Tipe kerja', value: statusLabel(row.employmentType) },
      { label: 'Tanggal bergabung', value: row.joinDate }, { label: 'Atasan langsung', value: row.managerName || 'Tidak ada, cuti langsung ke HR' },
      { label: 'Jatah cuti tahunan', value: row.leaveQuota + ' hari' }, { label: 'Gaji pokok', value: formatCurrency(row.salaryBase) }
    ] },
    { title: 'Data pribadi', items: [
      { label: 'NIK', value: row.identityNumber }, { label: 'Jenis kelamin', value: row.gender === 'MALE' ? 'Laki-laki' : row.gender === 'FEMALE' ? 'Perempuan' : null },
      { label: 'Tempat dan tanggal lahir', value: [row.placeOfBirth, row.birthDate].filter(Boolean).join(', ') || null }, { label: 'Telepon', value: row.phone }, { label: 'Alamat', value: row.address }
    ] },
    { title: 'Rekening dan pajak', items: [{ label: 'Bank', value: row.bankName }, { label: 'Nomor rekening', value: row.bankAccount }, { label: 'Atas nama', value: row.bankHolderName }, { label: 'NPWP', value: row.npwpNumber }] },
    { title: 'Kontak darurat', items: [{ label: 'Nama', value: row.emergencyName }, { label: 'Hubungan', value: row.emergencyRelation }, { label: 'Telepon', value: row.emergencyPhone }] },
    { title: 'Pendidikan dan keahlian', items: [{ label: 'Pendidikan', value: row.education }, { label: 'Keahlian', value: row.skills }, { label: 'Tentang karyawan', value: row.bio }] }
  ]
})
</script>

<template>
  <div class="space-y-4">
    <USkeleton v-if="pending" class="h-80" />
    <template v-else-if="!employee">
      <SharedPageHeading title="Karyawan tidak ditemukan" :back="{ label: 'Karyawan', to: '/dashboard/employees' }" />
      <UAlert color="error" variant="soft" icon="i-lucide-circle-alert" :description="data?.employee.message || 'Data karyawan ini tidak tersedia.'" />
    </template>
    <template v-else>
      <SharedPageHeading :title="employee.name" :description="employee.position + ', ' + employee.division" :back="{ label: 'Karyawan', to: '/dashboard/employees' }">
        <template #leading><UAvatar :src="employee.avatar || undefined" :alt="employee.name" size="3xl" class="shrink-0" /></template>
        <UBadge :color="statusTone(employee.status)" variant="soft">{{ statusLabel(employee.status) }}</UBadge>
        <UBadge v-if="probation !== null" color="warning" variant="soft">{{ probation ? 'Sisa ' + probation + ' hari masa percobaan' : 'Masa percobaan selesai' }}</UBadge>
        <UBadge color="neutral" variant="soft">NIP {{ employee.nip }}</UBadge>
        <template #actions>
          <UButton :to="'/dashboard/employees/' + employee.id + '/edit'" color="neutral" variant="outline" icon="i-lucide-pencil">Edit data</UButton>
        </template>
      </SharedPageHeading>

      <div class="grid gap-4 xl:grid-cols-12">
        <div class="grid content-start gap-4 lg:grid-cols-2 xl:col-span-8">
          <UCard v-for="group in information" :key="group.title" :class="group.title === 'Pekerjaan' ? 'lg:col-span-2' : ''">
            <template #header>{{ group.title }}</template>
            <SharedDescriptions :items="group.items" :columns="group.title === 'Pekerjaan' ? 3 : 1" />
          </UCard>
        </div>
        <div class="grid content-start gap-4 xl:col-span-4">
          <UCard>
            <template #header>Akun login</template>
            <div v-if="employee.account" class="space-y-4">
              <div class="flex flex-wrap items-center gap-2">
                <UBadge :color="statusTone(employee.account.state)" variant="soft">{{ statusLabel(employee.account.state) }}</UBadge>
                <span v-if="employee.account.lockedUntil" class="text-sm text-muted">Terkunci hingga {{ employee.account.lockedUntil }}</span>
              </div>
              <EmployeesAccountActions :account="employee.account" :name="employee.name" :hidden="user?.id === employee.account.userId" @change="refresh" />
            </div>
            <p v-else class="text-sm text-muted">Karyawan ini belum punya akun login.</p>
          </UCard>
          <UCard v-if="history">
            <template #header>Absensi {{ history.attendance.periodLabel }}</template>
            <dl class="grid grid-cols-2 gap-2 rounded-2xl bg-muted p-2">
              <div v-for="item in attendance" :key="item.label" class="rounded-xl bg-default p-3">
                <dt class="text-xs text-muted">{{ item.label }}</dt>
                <dd class="mt-1 font-semibold text-highlighted tabular-nums">{{ item.value }}</dd>
              </div>
            </dl>
          </UCard>
        </div>
      </div>

      <template v-if="history">
        <SharedDataTable title="Riwayat cuti" :rows="history.leaves" :columns="leaveColumns" empty="Karyawan ini belum pernah mengajukan cuti." />
        <SharedDataTable title="Slip gaji" :rows="history.salaries" :columns="salaryColumns" empty="Belum ada slip gaji untuk karyawan ini.">
          <template #actions="{ item }">
            <UButton :to="'/dashboard/salary/' + item.id + '/slip'" size="sm" color="neutral" variant="soft" icon="i-lucide-file-text">Buka slip</UButton>
          </template>
        </SharedDataTable>
      </template>
      <PayrollComponents :employee-id="employee.id" />
    </template>
  </div>
</template>
