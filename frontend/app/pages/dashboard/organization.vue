<script setup lang="ts">
import type { DropdownMenuItem, TableColumn, FormError } from '@nuxt/ui'
import type { DepartmentRow, PositionRow } from '#shared/types/organization.types'
import { formatCurrency } from '#shared/utils/format'
const api = useApi()
const { busy, submit } = useFeedback()
const { data, pending, refresh } = await useAsyncData('organization', api.getOrganization)
const tab = ref('departments')
const query = ref('')
const editor = ref(false)
const confirmation = ref(false)
const group = ref<'departments' | 'positions'>('departments')
const editingId = ref<string>()
const form = reactive({ name: '', description: '', salaryBase: 0 })
const departments = computed(() => (data.value?.data?.departments ?? []).filter(row => searchMatches(query.value, row.name, row.description)))
const positions = computed(() => (data.value?.data?.positions ?? []).filter(row => searchMatches(query.value, row.name)))
const departmentColumns: TableColumn<DepartmentRow>[] = [fieldColumn('name', 'Divisi'), fieldColumn('description', 'Deskripsi'), fieldColumn('employeeCount', 'Karyawan'), actionsColumn()]
const positionColumns: TableColumn<PositionRow>[] = [fieldColumn('name', 'Jabatan'), fieldColumn('salaryBase', 'Gaji standar', row => formatCurrency(row.salaryBase)), fieldColumn('employeeCount', 'Karyawan'), actionsColumn()]
const selectedLabel = computed(() => group.value === 'departments' ? 'divisi' : 'jabatan')
function edit(kind: typeof group.value, item?: DepartmentRow | PositionRow) {
  group.value = kind
  editingId.value = item?.id
  Object.assign(form, { name: item?.name ?? '', description: item && 'description' in item ? item.description ?? '' : '', salaryBase: item && 'salaryBase' in item ? item.salaryBase : 0 })
  editor.value = true
}
function validate(): FormError[] {
  if (!form.name.trim()) return [{ name: 'name', message: 'Nama wajib diisi' }]
  if (group.value === 'positions' && (!Number.isFinite(Number(form.salaryBase)) || Number(form.salaryBase) < 0)) return [{ name: 'salaryBase', message: 'Gaji harus berupa angka nonnegatif' }]
  return []
}
async function save() {
  await submit(group.value === 'departments' ? () => api.saveDepartment({ name: form.name.trim(), description: form.description.trim() || null }, editingId.value)
    : () => api.savePosition({ name: form.name.trim(), salaryBase: Number(form.salaryBase) }, editingId.value),
  async () => { editor.value = false; await refresh() })
}
function ask(kind: typeof group.value, item: DepartmentRow | PositionRow) {
  group.value = kind; editingId.value = item.id; form.name = item.name; confirmation.value = true
}
function menu(kind: typeof group.value, item: DepartmentRow | PositionRow): DropdownMenuItem[][] {
  return [[{ label: 'Edit', icon: 'i-lucide-pencil', onSelect: () => edit(kind, item) }], [{ label: 'Hapus', icon: 'i-lucide-trash-2', color: 'error', onSelect: () => ask(kind, item) }]]
}
async function remove() {
  const id = editingId.value
  if (id) await submit(() => group.value === 'departments' ? api.deleteDepartment(id) : api.deletePosition(id), async () => { confirmation.value = false; await refresh() })
}
</script>
<template>
  <div class="space-y-4">
    <SharedPageHeading title="Organisasi" description="Kelola divisi, jabatan, dan gaji standar.">
      <template #actions><UButton icon="i-lucide-plus" @click="edit(tab === 'departments' ? 'departments' : 'positions')">Tambah {{ tab === 'departments' ? 'divisi' : 'jabatan' }}</UButton></template>
    </SharedPageHeading>
    <UTabs v-model="tab" :items="[{ label: 'Divisi', value: 'departments' }, { label: 'Jabatan', value: 'positions' }]" :content="false" />
    <SharedDataTable
      v-if="tab === 'departments'"
      title="Divisi"
      :rows="departments"
      :columns="departmentColumns"
      :loading="pending"
      :error="data && !data.success ? data.message : undefined"
      empty="Belum ada divisi. Tambahkan divisi pertama dari tombol di atas."
    >
      <template #toolbar><UInput v-model="query" icon="i-lucide-search" placeholder="Cari divisi" aria-label="Cari divisi" class="w-full sm:w-64" /></template>
      <template #actions="{ item }"><SharedRowMenu :items="menu('departments', item)" :label="'Tindakan untuk divisi ' + item.name" /></template>
    </SharedDataTable>
    <SharedDataTable
      v-else
      title="Jabatan"
      :rows="positions"
      :columns="positionColumns"
      :loading="pending"
      :error="data && !data.success ? data.message : undefined"
      empty="Belum ada jabatan. Tambahkan jabatan pertama dari tombol di atas."
    >
      <template #toolbar><UInput v-model="query" icon="i-lucide-search" placeholder="Cari jabatan" aria-label="Cari jabatan" class="w-full sm:w-64" /></template>
      <template #actions="{ item }"><SharedRowMenu :items="menu('positions', item)" :label="'Tindakan untuk jabatan ' + item.name" /></template>
    </SharedDataTable>
    <UModal v-model:open="editor" :title="(editingId ? 'Edit ' : 'Tambah ') + selectedLabel">
      <template #body>
        <UForm :state="form" :validate="validate" class="space-y-4" @submit="save">
          <UFormField name="name" label="Nama" required><UInput v-model="form.name" class="w-full" /></UFormField>
          <UFormField v-if="group === 'departments'" name="description" label="Deskripsi"><UTextarea v-model="form.description" class="w-full" /></UFormField>
          <UFormField v-else name="salaryBase" label="Gaji standar (Rp)" description="Dipakai jika gaji pokok karyawan tidak diisi" required><UInput v-model="form.salaryBase" type="number" min="0" class="w-full" /></UFormField>
          <div class="flex justify-end gap-2 pt-1">
            <UButton color="neutral" variant="outline" @click="editor = false">Batal</UButton>
            <UButton type="submit" :loading="busy">Simpan {{ selectedLabel }}</UButton>
          </div>
        </UForm>
      </template>
    </UModal>
    <SharedConfirm v-model:open="confirmation" :title="'Hapus ' + selectedLabel + ' ' + form.name + '?'" :label="'Hapus ' + selectedLabel" :busy="busy" danger @confirm="remove" />
  </div>
</template>
