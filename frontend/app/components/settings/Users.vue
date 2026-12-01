<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import type { SystemUser } from '#shared/types/settings.types'
const api = useApi()
const { data, pending, refresh } = await useAsyncData('settings-users', api.getUsers)
const search = ref('')
const visible = computed(() => (data.value?.data ?? []).filter(row => searchMatches(search.value, row.name, row.email, row.role)))
const columns: TableColumn<SystemUser>[] = [
  fieldColumn('name', 'Pengguna', row => row.name + (row.isSelf ? ' (Anda)' : '')), fieldColumn('email', 'Email'), fieldColumn('role', 'Peran'),
  fieldColumn('state', 'Status akun', row => statusDot(row.state)), fieldColumn('lockedUntil', 'Terkunci hingga'), actionsColumn()
]
</script>
<template>
  <SharedDataTable
    title="Pengguna"
    description="Untuk menambah atau menonaktifkan akun, kelola data karyawannya di menu Karyawan."
    :rows="visible"
    :columns="columns"
    :loading="pending"
    :error="data && !data.success ? data.message : undefined"
    empty="Tidak ada pengguna yang cocok dengan pencarian ini."
  >
    <template #toolbar>
      <UInput v-model="search" icon="i-lucide-search" placeholder="Cari nama atau email" aria-label="Cari pengguna" class="w-full sm:w-64" />
    </template>
    <template #actions="{ item }">
      <div class="flex flex-wrap items-center justify-end gap-1">
        <EmployeesAccountActions :account="item" :name="item.name" :hidden="item.isSelf" @change="refresh" />
        <UButton v-if="item.employeeId" :to="'/dashboard/employees/' + item.employeeId" size="sm" color="neutral" variant="ghost" trailing-icon="i-lucide-arrow-up-right">Data karyawan</UButton>
      </div>
    </template>
  </SharedDataTable>
</template>
