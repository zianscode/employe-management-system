export function isAvatarResolutionAllowed(width: number, height: number) {
  return width >= 1 && height >= 1 && width <= 4096 && height <= 4096 && width * height <= 12_000_000
}

export function matchesAvatarFormat(header: Uint8Array, mimeType: string) {
  const signature = String.fromCharCode(...header)
  switch (mimeType) {
    case 'image/jpeg': return header[0] === 255 && header[1] === 216 && header[2] === 255
    case 'image/png': return signature.startsWith('\x89PNG\r\n\x1a\n')
    case 'image/gif': return signature.startsWith('GIF87a') || signature.startsWith('GIF89a')
    case 'image/webp': return signature.startsWith('RIFF') && signature.slice(8, 12) === 'WEBP'
    default: return false
  }
}
