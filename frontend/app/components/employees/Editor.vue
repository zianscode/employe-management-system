<script setup lang="ts">
import type { EmployeeFormData, OrgOption } from '#shared/types/employee.types'
import type { components } from '#shared/types/api-schema'
import { toDateKey } from '#shared/utils/date'
import { PTKP_OPTIONS } from '#shared/constants/payroll'
import { ROLE_DESCRIPTIONS, type RoleName } from '#shared/constants/roles'
import { type Field, validateFields } from '~/utils/fields'

const props = defineProps<{ employee?: components['schemas']['EmployeeDetail']; busy?: boolean }>()
const emit = defineEmits<{ save: [value: EmployeeFormData] }>()
const api = useApi()
const { data, pending } = await useAsyncData('employee-editor-options', async () => {
  const [org, roles] = await Promise.all([api.getOrgData(), api.getRoles()])
  return { ...org, roles: roles.data ?? [], error: roles.success ? undefined : roles.message }
})
const employee = props.employee
const state = ref<EmployeeFormData>({
  name: employee?.name ?? '', email: employee?.email ?? '', nip: employee?.nip ?? '',
  gender: employee?.gender ?? 'MALE', birthDate: employee?.birthDate?.slice(0, 10) || '', joinDate: employee?.joinDate?.slice(0, 10) || toDateKey(),
  positionId: employee?.positionId ?? '', departmentId: employee?.departmentId ?? '',
  roleId: employee?.roleId ?? data.value?.roles.find(role => role.name === 'EMPLOYEE')?.id ?? '',
  managerId: employee?.managerId ?? '', status: employee?.status ?? 'ACTIVE', employmentType: employee?.employmentType ?? 'FULL_TIME',
  customPosition: '', salaryBase: employee?.salaryBase ?? 0, ptkpStatus: employee?.ptkpStatus ?? 'TK0',
  bpjsKesehatan: employee?.bpjsKesehatan ?? true, bpjsKetenagakerjaan: employee?.bpjsKetenagakerjaan ?? true
})
const option = (items: OrgOption[]) => items.map(row => ({ label: row.name, value: row.id }))
watch(() => [state.value.birthDate, state.value.joinDate, state.value.gender], () => {
  const { birthDate, joinDate, gender } = state.value
  if (!employee?.nip && birthDate && joinDate && gender) {
    state.value.nip = birthDate.replaceAll('-', '') + joinDate.replaceAll('-', '').slice(0, 6) + (gender === 'MALE' ? '1' : '2') + '001'
  }
})
watch(() => state.value.positionId, (id) => {
  const position = data.value?.positions.find(row => row.id === id)
  const names: Record<string, string> = { 'Chief Executive Officer': 'Direksi', 'Lead Developer': 'Teknologi Informasi', 'HR Manager': 'Sumber Daya Manusia' }
  const department = data.value?.departments.find(row => row.name === names[position?.name ?? ''])
  if (department) state.value.departmentId = department.id
})
const identity: Field<EmployeeFormData>[] = [
  { name: 'name', label: 'Nama lengkap', required: true }, { name: 'email', label: 'Email kantor', type: 'email', required: true },
  { name: 'gender', label: 'Jenis kelamin', type: 'select', required: true, items: [{ label: 'Laki-laki', value: 'MALE' }, { label: 'Perempuan', value: 'FEMALE' }] },
  { name: 'birthDate', label: 'Tanggal lahir', type: 'date', required: true, max: toDateKey() },
  { name: 'joinDate', label: 'Tanggal bergabung', type: 'date', required: true },
  { name: 'nip', label: 'NIP', required: true, hint: 'Terisi otomatis untuk karyawan baru', disabled: true }
]
const employment = computed<Field<EmployeeFormData>[]>(() => [
  { name: 'departmentId', label: 'Divisi', type: 'combobox', items: [{ label: 'Tanpa divisi', value: '' }, ...option(data.value?.departments ?? [])] },
  { name: 'positionId', label: 'Jabatan', type: 'combobox', required: true, items: [...option(data.value?.positions ?? []), { label: 'Jabatan lainnya', value: 'OTHER' }] },
  ...(state.value.positionId === 'OTHER' ? [{ name: 'customPosition', label: 'Nama jabatan', required: true } as const] : []),
  { name: 'roleId', label: 'Peran', type: 'select', required: true, items: option(data.value?.roles ?? []),
    hint: ROLE_DESCRIPTIONS[data.value?.roles.find(row => row.id === state.value.roleId)?.name as RoleName] },
  { name: 'status', label: 'Status karyawan', type: 'select', items: choice(['ACTIVE', 'PROBATION', 'RESIGNED', 'TERMINATED']), required: true },
  { name: 'employmentType', label: 'Tipe kerja', type: 'select', items: choice(['FULL_TIME', 'PART_TIME', 'CONTRACT', 'INTERNSHIP', 'REMOTE', 'FREELANCE']), required: true },
  { name: 'managerId', label: 'Atasan langsung', type: 'combobox',
    items: [{ label: 'Tanpa atasan langsung', value: '' }, ...option((data.value?.managers ?? []).filter(row => row.id !== employee?.id))] }
])
const payroll: Field<EmployeeFormData>[] = [
  { name: 'salaryBase', label: 'Gaji pokok (Rp)', type: 'number', min: 0, hint: 'Kosongkan atau isi 0 untuk mengikuti standar jabatan' },
  { name: 'ptkpStatus', label: 'Status PTKP', type: 'select', items: [...PTKP_OPTIONS] },
  { name: 'bpjsKesehatan', label: 'BPJS Kesehatan', type: 'checkbox' },
  { name: 'bpjsKetenagakerjaan', label: 'BPJS Ketenagakerjaan', type: 'checkbox' }
]
const validate = () => validateFields([...identity, ...employment.value, ...payroll], state.value)
</script>
<template>
  <USkeleton v-if="pending" class="h-96" />
  <UAlert v-else-if="data?.error" color="error" variant="soft" icon="i-lucide-circle-alert" :description="data.error" />
  <UForm v-else :state="state" :validate="validate" class="space-y-4" @submit="emit('save', { ...state, managerId: state.managerId || null, salaryBase: state.salaryBase || 0 })">
    <UCard><template #header>Identitas karyawan</template><SharedFields v-model="state" :fields="identity" /></UCard>
    <UCard><template #header>Pekerjaan dan akses</template><SharedFields v-model="state" :fields="employment" /></UCard>
    <UCard><template #header>Penggajian</template><SharedFields v-model="state" :fields="payroll" /></UCard>
    <SharedFormActions>
      <UButton :to="employee ? '/dashboard/employees/' + employee.id : '/dashboard/employees'" color="neutral" variant="outline">Batal</UButton>
      <UButton type="submit" :loading="busy">Simpan data</UButton>
    </SharedFormActions>
  </UForm>
</template>
