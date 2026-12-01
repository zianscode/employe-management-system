<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import type { SystemUser } from '#shared/types/settings.types'
const api = useApi()
const { data, pending, refresh } = await useAsyncData('settings-users', api.getUsers)
const search = ref('')
const selected = ref<SystemUser | null>(null)
const actions = useTemplateRef('actions')
const visible = computed(() => (data.value?.data ?? []).filter(row => searchMatches(search.value, row.name, row.email, row.role)))
const columns: TableColumn<SystemUser>[] = [
  fieldColumn('name', 'Pengguna', row => row.name + (row.isSelf ? ' (Anda)' : '')), fieldColumn('email', 'Email'), fieldColumn('role', 'Peran'),
  fieldColumn('state', 'Status akun', row => statusDot(row.state)), fieldColumn('lockedUntil', 'Terkunci hingga')
]
const profile = (item: SystemUser) => '/dashboard/employees/' + item.employeeId
async function run(item: SystemUser, action: 'unlock' | 'reset') {
  selected.value = item
  await nextTick()
  if (action === 'unlock') await actions.value?.unlock()
  else actions.value?.askReset()
}
function menu(item: SystemUser): DropdownMenuItem[][] {
  const manageable = !item.isSelf && item.state !== 'INACTIVE'
  return [
    item.employeeId ? [{ label: 'Lihat data karyawan', icon: 'i-lucide-user-round', to: profile(item) }] : [],
    manageable ? [
      ...(item.state === 'LOCKED' ? [{ label: 'Buka kunci', icon: 'i-lucide-lock-open', onSelect: () => run(item, 'unlock') }] : []),
      { label: 'Reset password', icon: 'i-lucide-key-round', onSelect: () => run(item, 'reset') }
    ] : []
  ]
}
function open(item: SystemUser) {
  if (item.employeeId) return navigateTo(profile(item))
}
</script>
<template>
  <div>
    <SharedDataTable
      title="Pengguna"
      description="Untuk menambah atau menonaktifkan akun, kelola data karyawannya di menu Karyawan."
      :rows="visible"
      :columns="columns"
      :loading="pending"
      :error="data && !data.success ? data.message : undefined"
      empty="Tidak ada pengguna yang cocok dengan pencarian ini."
      :row-open="open"
      :row-menu="menu"
    >
      <template #toolbar>
        <UInput v-model="search" icon="i-lucide-search" placeholder="Cari nama atau email" aria-label="Cari pengguna" class="w-full sm:w-64" />
      </template>
    </SharedDataTable>
    <EmployeesAccountActions v-if="selected" ref="actions" :account="selected" :name="selected.name" menu @change="refresh" />
  </div>
</template>
