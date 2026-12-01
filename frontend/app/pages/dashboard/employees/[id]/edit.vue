<script setup lang="ts">
import type { EmployeeFormData } from '#shared/types/employee.types'
const api = useApi()
const route = useRoute()
const id = computed(() => String(route.params.id))
const { data, pending } = await useAsyncData(() => 'edit-employee:' + id.value, () => api.getEmployeeById(id.value))
const { busy, submit } = useFeedback()
async function save(input: EmployeeFormData) {
  await submit(() => api.updateEmployee(id.value, input), async () => { await navigateTo('/dashboard/employees/' + id.value) })
}
</script>
<template>
  <div class="space-y-4">
    <SharedPageHeading :title="data?.data ? 'Edit ' + data.data.name : 'Edit karyawan'" :back="{ label: data?.data ? data.data.name : 'Karyawan', to: data?.data ? '/dashboard/employees/' + id : '/dashboard/employees' }" />
    <USkeleton v-if="pending" class="h-80" />
    <UAlert v-else-if="!data?.data" color="error" variant="soft" icon="i-lucide-circle-alert" :description="data?.message || 'Karyawan tidak ditemukan'" />
    <EmployeesEditor v-else :employee="data.data" :busy="busy" @save="save" />
  </div>
</template>
