<script setup lang="ts">
import type { Employee } from '#shared/types/employee.types'
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { NuxtLink, UAvatar } from '#components'

const api = useApi()
const { busy, submit } = useFeedback()
const { downloading, exportCsv } = useCsv()
const query = ref('')
const departmentId = ref('all')
const status = ref('all')
const [{ data: org }, { data: directory, refresh: refreshDirectory }] = await Promise.all([
  useAsyncData('employee-list-options', api.getOrgData),
  useAsyncData('employee-directory', () => api.getEmployees())
])
const hasFilters = computed(() => departmentId.value !== 'all' || status.value !== 'all')
const { data: filteredDirectory, pending, refresh } = await useAsyncData('employees-filtered', () => {
  if (!hasFilters.value) return Promise.resolve({ success: true, data: [], message: '' })
  return api.getEmployees({
    departmentId: departmentId.value === 'all' ? undefined : departmentId.value,
    status: status.value === 'all' ? undefined : status.value
  })
}, { watch: [departmentId, status] })
const data = computed(() => hasFilters.value ? filteredDirectory.value : directory.value)
const rows = computed(() => data.value?.data ?? [])
const summary = computed(() => directory.value?.data ?? [])
const visible = computed(() => rows.value.filter(row => searchMatches(query.value, row.name, row.nip, row.email)))
const statuses = [{ label: 'Semua status', value: 'all' }, ...choice(['ACTIVE', 'PROBATION', 'RESIGNED', 'TERMINATED'])]
const departments = computed(() => [{ label: 'Semua divisi', value: 'all' }, ...(org.value?.departments ?? []).map(row => ({ label: row.name, value: row.id }))])
const ready = (row: Employee) => row.status === 'PROBATION' && (row.probationDaysLeft ?? 1) <= 0
const counts = computed(() => {
  const list = summary.value
  return {
    total: list.length,
    active: list.filter(row => row.status === 'ACTIVE').length,
    probation: list.filter(row => row.status === 'PROBATION').length,
    ready: list.filter(ready).length,
    left: list.filter(row => row.status === 'RESIGNED' || row.status === 'TERMINATED').length,
    divisions: new Set(list.map(row => row.division).filter(Boolean)).size
  }
})
const columns: TableColumn<Employee>[] = [
  fieldColumn('name', 'Karyawan', row => h(NuxtLink, { to: '/dashboard/employees/' + row.id, class: 'group flex items-center gap-3' }, () => [
    h(UAvatar, { src: row.avatar || undefined, alt: row.name, size: 'md' }),
    h('span', { class: 'min-w-0' }, [
      h('span', { class: 'block font-medium text-highlighted group-hover:underline' }, row.name),
      h('span', { class: 'block text-xs text-muted' }, row.email)
    ])
  ])),
  fieldColumn('nip', 'NIP'), fieldColumn('position', 'Jabatan'), fieldColumn('division', 'Divisi'), fieldColumn('joinDate', 'Bergabung'),
  fieldColumn('status', 'Status', row => h('div', { class: 'grid justify-items-start gap-1' }, [
    statusDot(row.status),
    row.status === 'PROBATION' && row.probationDaysLeft != null
      ? h('small', { class: 'ps-4 text-xs text-muted' }, row.probationDaysLeft > 0 ? 'Sisa ' + row.probationDaysLeft + ' hari' : 'Masa percobaan selesai')
      : null
  ])),
  actionsColumn()
]
const selected = ref<Employee | null>(null)
const confirm = ref(false)
const action = ref<'delete' | 'activate'>('delete')
function ask(item: Employee, mode: typeof action.value) { selected.value = item; action.value = mode; confirm.value = true }
function menu(item: Employee): DropdownMenuItem[][] {
  return [[
    { label: 'Lihat detail', icon: 'i-lucide-user-round', to: '/dashboard/employees/' + item.id },
    { label: 'Edit data', icon: 'i-lucide-pencil', to: '/dashboard/employees/' + item.id + '/edit' }
  ], [
    { label: 'Hapus karyawan', icon: 'i-lucide-trash-2', color: 'error', onSelect: () => ask(item, 'delete') }
  ]]
}
async function decide() {
  const id = selected.value?.id
  if (id) await submit(() => action.value === 'delete' ? api.deleteEmployee(id) : api.promoteEmployee(id),
    async () => { confirm.value = false; await Promise.all([refreshDirectory(), refresh()]) })
}
function exportEmployees() {
  const division = departmentId.value === 'all' ? 'all' : departments.value.find(item => item.value === departmentId.value)?.label ?? 'all'
  return exportCsv('/employees.csv', { q: query.value, status: status.value, division })
}
</script>

<template>
  <div class="space-y-4">
    <SharedPageHeading title="Karyawan" description="Kelola data dan akun karyawan.">
      <template #actions>
        <UButton icon="i-lucide-download" color="neutral" variant="outline" :loading="downloading" @click="exportEmployees">Ekspor CSV</UButton>
        <UButton to="/dashboard/employees/new" icon="i-lucide-user-plus">Tambah karyawan</UButton>
      </template>
    </SharedPageHeading>
    <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
      <SharedMetric label="Karyawan aktif" :value="counts.active" :hint="'dari ' + counts.total + ' karyawan terdaftar'" highlight />
      <SharedMetric label="Masa percobaan" :value="counts.probation" icon="i-lucide-hourglass" :hint="counts.ready ? counts.ready + ' siap diaktifkan' : 'Belum ada yang selesai'" />
      <SharedMetric label="Divisi" :value="counts.divisions" icon="i-lucide-building-2" hint="Yang memiliki karyawan" />
      <SharedMetric label="Sudah keluar" :value="counts.left" icon="i-lucide-user-x" hint="Resign atau diberhentikan" />
    </div>
    <SharedDataTable
      title="Daftar karyawan"
      :rows="visible"
      :columns="columns"
      :loading="pending"
      :error="data && !data.success ? data.message : undefined"
      empty="Tidak ada karyawan yang cocok dengan pencarian atau filter ini."
    >
      <template #toolbar>
        <UInput v-model="query" icon="i-lucide-search" placeholder="Cari nama, NIP, atau email" aria-label="Cari karyawan" class="w-full sm:w-64" />
        <USelect v-model="departmentId" :items="departments" aria-label="Divisi" class="w-full sm:w-44" />
        <USelect v-model="status" :items="statuses" aria-label="Status karyawan" class="w-full sm:w-44" />
      </template>
      <template #actions="{ item }">
        <div class="flex items-center justify-end gap-1">
          <UButton v-if="ready(item)" size="sm" color="success" variant="soft" @click="ask(item, 'activate')">Aktifkan</UButton>
          <SharedRowMenu :items="menu(item)" :label="'Tindakan untuk ' + item.name" />
        </div>
      </template>
    </SharedDataTable>
    <SharedConfirm
      v-model:open="confirm"
      :title="action === 'delete' ? 'Hapus ' + (selected?.name ?? 'karyawan') + '?' : 'Aktifkan ' + (selected?.name ?? 'karyawan') + '?'"
      :description="action === 'delete'
        ? 'Hanya karyawan tanpa riwayat absensi, cuti, atau gaji yang bisa dihapus. Akun login juga ikut terhapus. Untuk karyawan yang keluar, ubah statusnya menjadi Resign atau Diberhentikan.'
        : 'Status karyawan berubah dari masa percobaan menjadi aktif.'"
      :label="action === 'delete' ? 'Hapus karyawan' : 'Aktifkan'"
      :danger="action === 'delete'"
      :busy="busy"
      @confirm="decide"
    />
  </div>
</template>
