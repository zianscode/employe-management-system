<script setup lang="ts">
import { isAvatarResolutionAllowed, matchesAvatarFormat } from '~/utils/avatar'

defineProps<{ name?: string; stacked?: boolean }>()
const avatar = defineModel<string>({ default: '' })
const checking = defineModel<boolean>('checking', { default: false })
const file = ref<File | null>(null)
const error = ref('')
const formats = ['image/jpeg', 'image/png', 'image/webp', 'image/gif']
const fileError = 'Pilih gambar JPEG, PNG, WebP, atau GIF maksimal 4 MB.'

watch(file, async (selected, _, onCleanup) => {
  error.value = ''
  if (!selected) return
  if (!formats.includes(selected.type) || selected.size > 4 * 1024 * 1024) {
    error.value = fileError
    return
  }

  let cancelled = false
  const reader = new FileReader()
  checking.value = true
  onCleanup(() => {
    cancelled = true
    if (reader.readyState === FileReader.LOADING) reader.abort()
    checking.value = false
  })

  try {
    const header = new Uint8Array(await selected.slice(0, 12).arrayBuffer())
    if (cancelled) return
    if (!matchesAvatarFormat(header, selected.type)) {
      error.value = 'Isi foto tidak cocok dengan format file. Simpan ulang foto sebagai JPG atau PNG.'
      return
    }
    const bitmap = await createImageBitmap(selected)
    const { width, height } = bitmap
    bitmap.close()
    if (cancelled) return
    if (!isAvatarResolutionAllowed(width, height)) {
      error.value = `Resolusi foto ${width} × ${height} piksel. Pilih foto dengan maksimal 4.096 piksel per sisi dan 12 megapiksel.`
      return
    }

    const dataURL = await new Promise<string>((resolve, reject) => {
      reader.onload = () => typeof reader.result === 'string' ? resolve(reader.result) : reject(new Error('Gambar tidak dapat dibaca'))
      reader.onerror = () => reject(reader.error)
      reader.onabort = () => reject(new DOMException('Pembacaan dibatalkan', 'AbortError'))
      reader.readAsDataURL(selected)
    })
    if (!cancelled) avatar.value = dataURL
  } catch {
    if (!cancelled) error.value = 'Isi foto tidak dapat dibaca. Pilih file gambar lain.'
  } finally {
    if (!cancelled) checking.value = false
  }
})

function removePhoto() {
  file.value = null
  avatar.value = ''
  error.value = ''
}
</script>
<template>
  <div class="flex gap-4" :class="stacked ? 'flex-col items-center text-center' : 'flex-wrap items-center'">
    <UAvatar
      :src="avatar || undefined"
      :alt="name || 'Foto profil'"
      class="ring-4 ring-(--ui-bg-muted)"
      :ui="{ root: stacked ? 'size-28 text-4xl' : 'size-20 text-2xl' }"
    />
    <div v-if="$slots.default" class="min-w-0"><slot /></div>
    <div class="min-w-0 space-y-2">
      <p v-if="!stacked" class="text-sm font-medium text-highlighted">Foto profil <span class="font-normal text-muted">(opsional)</span></p>
      <UFileUpload v-slot="{ open }" v-model="file" :accept="formats.join(',')" aria-label="Pilih foto profil" @reject="error = fileError">
        <div class="flex flex-wrap gap-2" :class="stacked ? 'justify-center' : ''">
          <UButton type="button" size="sm" color="neutral" variant="outline" icon="i-lucide-camera" :loading="checking" @click="open()">
            {{ avatar ? 'Ganti foto' : 'Pilih foto' }}
          </UButton>
          <UButton v-if="file || avatar" type="button" size="sm" color="neutral" variant="ghost" @click="removePhoto">Hapus</UButton>
        </div>
      </UFileUpload>
      <p v-if="error" class="text-xs text-error" role="alert">{{ error }}</p>
      <p v-else class="text-xs text-muted">JPG, PNG, WebP, atau GIF, maksimal 4 MB</p>
    </div>
  </div>
</template>
