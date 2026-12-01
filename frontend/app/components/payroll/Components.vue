<script setup lang="ts">
import type { PayrollComponentRow } from '#shared/types/salary.types'
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { formatCurrency } from '#shared/utils/format'
const props = defineProps<{ employeeId: string }>()
const api = useApi()
const { busy, submit } = useFeedback()
const { data, pending, refresh } = await useAsyncData(() => 'payroll-components:' + props.employeeId, () => api.getPayrollComponents(props.employeeId))
const form = reactive<Omit<PayrollComponentRow, 'id'>>({ name: '', type: 'ALLOWANCE', amount: 0 })
const editor = ref(false)
const types = [{ label: 'Tunjangan', value: 'ALLOWANCE' }, { label: 'Potongan', value: 'DEDUCTION' }]
const selected = ref<PayrollComponentRow | null>(null)
const confirm = ref(false)
const columns: TableColumn<PayrollComponentRow>[] = [fieldColumn('name', 'Komponen'), fieldColumn('type', 'Jenis', row => row.type === 'ALLOWANCE' ? 'Tunjangan' : 'Potongan'), fieldColumn('amount', 'Nominal', row => formatCurrency(row.amount))]
const menu = (item: PayrollComponentRow): DropdownMenuItem[][] => [[
  { label: 'Hapus komponen', icon: 'i-lucide-trash-2', color: 'error', onSelect: () => { selected.value = item; confirm.value = true } }
]]
async function save() {
  await submit(() => api.addPayrollComponent(props.employeeId, { ...form, name: form.name.trim(), amount: Number(form.amount) }), async () => {
    editor.value = false
    Object.assign(form, { name: '', type: 'ALLOWANCE', amount: 0 })
    await refresh()
  })
}
async function remove() {
  const id = selected.value?.id
  if (id) await submit(() => api.deletePayrollComponent(id), async () => { confirm.value = false; await refresh() })
}
</script>
<template>
  <div>
    <SharedDataTable
      title="Komponen gaji tetap"
      description="Tunjangan dan potongan yang otomatis masuk setiap kali gaji dihitung."
      :rows="data?.data ?? []"
      :columns="columns"
      :loading="pending"
      :error="data && !data.success ? data.message : undefined"
      empty="Belum ada komponen gaji tetap."
      :row-menu="menu"
    >
      <template #toolbar>
        <UButton icon="i-lucide-plus" color="neutral" variant="soft" @click="editor = true">Tambah komponen</UButton>
      </template>
    </SharedDataTable>
    <UModal v-model:open="editor" title="Tambah komponen gaji" description="Nominal dihitung dalam rupiah utuh setiap bulan.">
      <template #body>
        <UForm :state="form" class="space-y-4" @submit="save">
          <UFormField name="name" label="Nama komponen" required><UInput v-model="form.name" required class="w-full" placeholder="Contoh: Tunjangan transport" /></UFormField>
          <UFormField name="type" label="Jenis" required><USelect v-model="form.type" :items="types" class="w-full" /></UFormField>
          <UFormField name="amount" label="Nominal (Rp)" required><UInput v-model="form.amount" type="number" min="1" step="1" required class="w-full" /></UFormField>
          <div class="flex justify-end gap-2 pt-1">
            <UButton color="neutral" variant="outline" @click="editor = false">Batal</UButton>
            <UButton type="submit" :loading="busy">Simpan komponen</UButton>
          </div>
        </UForm>
      </template>
    </UModal>
    <SharedConfirm v-model:open="confirm" :title="'Hapus ' + (selected?.name ?? 'komponen gaji') + '?'" description="Komponen ini tidak lagi masuk ke perhitungan gaji berikutnya." label="Hapus komponen" :busy="busy" danger @confirm="remove" />
  </div>
</template>
