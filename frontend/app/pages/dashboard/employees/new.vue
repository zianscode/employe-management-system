<script setup lang="ts">
import type { EmployeeFormData } from '#shared/types/employee.types'
const api = useApi()
const { busy, submit } = useFeedback()
const temporary = ref(false)
const password = ref('')
const name = ref('')
async function save(input: EmployeeFormData) {
  await submit(() => api.createEmployee(input), async (data) => {
    if (!data?.temporaryPassword) { await navigateTo('/dashboard/employees'); return }
    name.value = input.name
    password.value = data.temporaryPassword
    temporary.value = true
  })
}
watch(temporary, (open) => {
  if (!open) { password.value = ''; void navigateTo('/dashboard/employees') }
})
</script>
<template>
  <div class="space-y-4">
    <SharedPageHeading title="Tambah karyawan" description="Akun login dibuat otomatis. Karyawan melengkapi data pribadinya saat login pertama." :back="{ label: 'Karyawan', to: '/dashboard/employees' }" />
    <EmployeesEditor :busy="busy" @save="save" />
    <EmployeesTemporaryPassword v-model:open="temporary" :password="password" :name="name" />
  </div>
</template>
