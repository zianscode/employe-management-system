<script setup lang="ts">
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ password: string; name?: string }>()
const toast = useToast()
async function copy() {
  try { await navigator.clipboard.writeText(props.password); toast.add({ title: 'Password disalin', color: 'success' }) }
  catch { toast.add({ title: 'Pilih dan salin password secara manual', color: 'warning' }) }
}
</script>
<template>
  <UModal v-model:open="open" title="Password sementara" :description="name ? 'Bagikan password ini hanya kepada ' + name + '.' : 'Bagikan password ini hanya kepada pemilik akun.'">
    <template #body>
      <div class="space-y-3">
        <p class="break-all rounded-2xl bg-muted px-4 py-3 font-mono text-lg tracking-wide text-highlighted select-all" aria-label="Password sementara">{{ password }}</p>
        <p class="text-sm text-muted">Karyawan wajib mengganti password saat login pertama.</p>
      </div>
    </template>
    <template #footer>
      <UButton icon="i-lucide-copy" color="neutral" variant="outline" @click="copy">Salin password</UButton>
      <UButton @click="open = false">Selesai</UButton>
    </template>
  </UModal>
</template>
