<script setup lang="ts">
import type { HolidayRow } from '#shared/types/settings.types'
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { toDateKey } from '#shared/utils/date'
const api = useApi()
const { busy, submit } = useFeedback()
const currentYear = Number(toDateKey().slice(0, 4))
const year = ref(currentYear)
const years = Array.from({ length: 7 }, (_, index) => currentYear - 3 + index)
const { data, pending, refresh } = await useAsyncData('settings-holidays', () => api.getHolidays(year.value), { watch: [year] })
const editor = ref(false)
const confirmation = ref(false)
const selected = ref<HolidayRow | null>(null)
const form = reactive({ date: '', name: '' })
const columns: TableColumn<HolidayRow>[] = [fieldColumn('date', 'Tanggal'), fieldColumn('name', 'Nama hari libur')]
const menu = (item: HolidayRow): DropdownMenuItem[][] => [[
  { label: 'Hapus hari libur', icon: 'i-lucide-trash-2', color: 'error', onSelect: () => { selected.value = item; confirmation.value = true } }
]]
async function save() {
  await submit(() => api.createHoliday({ date: form.date, name: form.name.trim() }), async () => {
    editor.value = false
    const savedYear = Number(form.date.slice(0, 4))
    if (year.value === savedYear) await refresh()
    else year.value = savedYear
    Object.assign(form, { date: '', name: '' })
  })
}
async function remove() {
  const id = selected.value?.id
  if (id) await submit(() => api.deleteHoliday(id), async () => { confirmation.value = false; await refresh() })
}
</script>
<template>
  <div>
    <SharedDataTable
      :title="'Hari libur ' + year"
      description="Hari libur tidak dihitung sebagai hari kerja untuk absensi dan cuti."
      :rows="data?.data ?? []"
      :columns="columns"
      :loading="pending"
      :error="data && !data.success ? data.message : undefined"
      empty="Belum ada hari libur pada tahun ini."
      :row-menu="menu"
    >
      <template #toolbar>
        <USelect v-model="year" :items="years" aria-label="Tahun" class="w-28" />
        <UButton icon="i-lucide-plus" @click="editor = true">Tambah hari libur</UButton>
      </template>
    </SharedDataTable>
    <UModal v-model:open="editor" title="Tambah hari libur">
      <template #body>
        <UForm :state="form" class="space-y-4" @submit="save">
          <UFormField name="date" label="Tanggal" required><SharedDatePicker v-model="form.date" /></UFormField>
          <UFormField name="name" label="Nama hari libur" required><UInput v-model="form.name" required class="w-full" placeholder="Contoh: Hari Raya Idulfitri" /></UFormField>
          <div class="flex justify-end gap-2 pt-1">
            <UButton color="neutral" variant="outline" @click="editor = false">Batal</UButton>
            <UButton type="submit" :loading="busy">Simpan hari libur</UButton>
          </div>
        </UForm>
      </template>
    </UModal>
    <SharedConfirm v-model:open="confirmation" :title="'Hapus ' + (selected?.name ?? 'hari libur') + '?'" :description="selected ? 'Tanggal ' + selected.date + ' tidak lagi dicatat sebagai hari libur.' : undefined" label="Hapus hari libur" :busy="busy" danger @confirm="remove" />
  </div>
</template>
