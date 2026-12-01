<script setup lang="ts" generic="T extends object">
import type { DropdownMenuItem, TableColumn, TableRow } from '@nuxt/ui'
import { UButton, UIcon } from '#components'

const props = withDefaults(defineProps<{
  rows: T[]; columns: TableColumn<T>[]; loading?: boolean; error?: string; empty?: string; pageSize?: number; title?: string; description?: string
  rowOpen?: (row: T) => void; rowMenu?: (row: T) => DropdownMenuItem[][]
}>(), { empty: 'Belum ada data', pageSize: 10, error: undefined, title: undefined, description: undefined, rowOpen: undefined, rowMenu: undefined })
const menu = shallowRef<DropdownMenuItem[][]>([])
const hint = computed(() => props.rowOpen && props.rowMenu
  ? { mouse: 'Klik baris untuk membuka detail, atau klik kanan untuk aksi lain.', touch: 'Ketuk baris untuk membuka detail, atau tekan lama untuk aksi lain.' }
  : props.rowMenu ? { mouse: 'Klik kanan pada baris untuk melihat aksi.', touch: 'Tekan lama pada baris untuk melihat aksi.' }
    : props.rowOpen ? { mouse: 'Klik baris untuk membuka detail.', touch: 'Ketuk baris untuk membuka detail.' } : null)
function openRow(_: Event, row: TableRow<T>) {
  props.rowOpen?.(row.original)
}
function focusOnly() {}
function actionsFor(row: T) {
  return (props.rowMenu?.(row) ?? []).filter(group => group.length)
}
function rowContext(event: Event, row: TableRow<T>) {
  menu.value = actionsFor(row.original)
  if (!menu.value.length) event.stopPropagation()
}
let pressed = 0
function touchRow(event: PointerEvent) {
  if (event.pointerType === 'mouse' || !props.rowMenu) return
  pressed = event.timeStamp
  const row = (event.target as HTMLElement).closest('tbody tr')
  const item = row?.parentElement ? visible.value[[...row.parentElement.children].indexOf(row)] : undefined
  menu.value = item ? actionsFor(item) : []
}
function release() {
  pressed = 0
}
function swallow(event: MouseEvent) {
  if (pressed && event.timeStamp - pressed > 650) {
    event.preventDefault()
    event.stopPropagation()
  }
  pressed = 0
}
onMounted(() => {
  window.addEventListener('pointerdown', release, true)
  window.addEventListener('click', swallow, true)
})
onBeforeUnmount(() => {
  window.removeEventListener('pointerdown', release, true)
  window.removeEventListener('click', swallow, true)
})
function areaContext(event: Event) {
  if (!menu.value.length) event.stopPropagation()
}
const page = ref(1)
const sorting = ref<{ id: string; desc: boolean }[]>([])
const ordered = computed(() => {
  const rule = sorting.value[0]
  if (!rule) return props.rows
  const index = rule.id as keyof T
  return [...props.rows].sort((a, b) => {
    const left = a[index]
    const right = b[index]
    const direction = rule.desc ? -1 : 1
    return direction * (typeof left === 'number' && typeof right === 'number' ? left - right
      : String(left ?? '').localeCompare(String(right ?? ''), 'id', { numeric: true }))
  })
})
const maxPage = computed(() => Math.max(1, Math.ceil(ordered.value.length / props.pageSize)))
watch(() => props.rows, () => { page.value = Math.min(page.value, maxPage.value) })
const visible = computed(() => ordered.value.slice((page.value - 1) * props.pageSize, page.value * props.pageSize))
const range = computed(() => {
  const first = (page.value - 1) * props.pageSize + 1
  return `${first}–${Math.min(page.value * props.pageSize, props.rows.length)} dari ${props.rows.length}`
})
const columns = computed<TableColumn<T>[]>(() => props.columns.map(column => {
  if (!('accessorKey' in column) || typeof column.accessorKey !== 'string' || typeof column.header !== 'string') return column
  const id = column.accessorKey
  const label = column.header
  return {
    ...column,
    header: () => {
      const rule = sorting.value[0]
      const active = rule?.id === id
      return h(UButton, {
        label,
        color: 'neutral',
        variant: 'link',
        size: 'md',
        class: ['group -mx-1 gap-1 px-1 py-0 font-medium whitespace-nowrap', active ? 'text-highlighted' : 'text-muted hover:text-highlighted'],
        trailingIcon: !active ? 'i-lucide-chevrons-up-down' : rule?.desc ? 'i-lucide-arrow-down' : 'i-lucide-arrow-up',
        ui: { trailingIcon: active ? 'size-3.5' : 'size-3.5 opacity-40 group-hover:opacity-80' },
        'aria-label': 'Urutkan menurut ' + label,
        onClick: () => {
          sorting.value = [{ id, desc: active && !rule?.desc }]
          page.value = 1
        }
      })
    }
  }
}))
</script>

<template>
  <SharedPanel :title="title" :description="description" :aria-label="title">
    <template v-if="$slots.toolbar" #actions>
      <div class="flex w-full flex-wrap items-center gap-2 sm:w-auto"><slot name="toolbar" /></div>
    </template>
    <UAlert v-if="error" color="error" variant="soft" icon="i-lucide-circle-alert" title="Data tidak dapat dimuat" :description="error" />
    <UContextMenu v-else :items="menu" :disabled="!rowMenu">
      <div class="overflow-hidden rounded-2xl ring ring-default">
        <div @pointerdown.capture="touchRow" @contextmenu.capture="menu = []" @contextmenu="areaContext">
          <UTable
            :data="visible"
            :columns="columns"
            :loading="loading"
            :on-select="rowOpen ? openRow : rowMenu ? focusOnly : undefined"
            :on-contextmenu="rowMenu ? rowContext : undefined"
            :ui="{ tr: rowOpen ? 'data-[selectable=true]:cursor-pointer' : '' }"
            class="w-full"
          >
            <template #empty>
              <div class="flex flex-col items-center gap-2 py-8 text-muted">
                <UIcon name="i-lucide-inbox" class="size-6" aria-hidden="true" />
                <p class="text-sm whitespace-normal">{{ empty }}</p>
              </div>
            </template>
          </UTable>
        </div>
      </div>
    </UContextMenu>
    <p v-if="!error && hint && rows.length" class="mt-3 flex items-center gap-1.5 text-xs text-muted">
      <UIcon name="i-lucide-mouse-pointer-click" class="size-3.5 shrink-0 pointer-coarse:hidden" aria-hidden="true" />
      <UIcon name="i-lucide-pointer" class="hidden size-3.5 shrink-0 pointer-coarse:block" aria-hidden="true" />
      <span class="pointer-coarse:hidden">{{ hint.mouse }}</span>
      <span class="hidden pointer-coarse:inline">{{ hint.touch }}</span>
    </p>
    <footer v-if="!error && rows.length > pageSize" class="mt-4 flex flex-wrap items-center justify-between gap-3">
      <p class="text-sm text-muted tabular-nums">{{ range }}</p>
      <UPagination
        v-model:page="page"
        :total="rows.length"
        :items-per-page="pageSize"
        color="neutral"
        variant="ghost"
        active-color="neutral"
        :ui="{ item: 'tabular-nums data-[selected=true]:bg-pill data-[selected=true]:text-on-pill data-[selected=true]:hover:bg-pill' }"
      />
    </footer>
  </SharedPanel>
</template>
