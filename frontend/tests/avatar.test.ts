import assert from 'node:assert/strict'
import { it } from 'node:test'
import { isAvatarResolutionAllowed, matchesAvatarFormat } from '../app/utils/avatar.ts'

it('accepts avatar dimensions within the backend limits', () => {
  assert.equal(isAvatarResolutionAllowed(4000, 3000), true)
  assert.equal(isAvatarResolutionAllowed(4096, 1000), true)
})

it('rejects photos that exceed either axis or the total pixel limit', () => {
  assert.equal(isAvatarResolutionAllowed(4032, 3024), false)
  assert.equal(isAvatarResolutionAllowed(4097, 100), false)
  assert.equal(isAvatarResolutionAllowed(100, 4097), false)
  assert.equal(isAvatarResolutionAllowed(0, 200), false)
})

it('rejects files whose contents do not match their declared image format', () => {
  const encoder = new TextEncoder()
  const jpeg = Uint8Array.of(255, 216, 255, 224)
  const png = Uint8Array.of(137, 80, 78, 71, 13, 10, 26, 10)

  assert.equal(matchesAvatarFormat(jpeg, 'image/jpeg'), true)
  assert.equal(matchesAvatarFormat(png, 'image/png'), true)
  assert.equal(matchesAvatarFormat(encoder.encode('GIF89a'), 'image/gif'), true)
  assert.equal(matchesAvatarFormat(encoder.encode('RIFF0000WEBP'), 'image/webp'), true)
  assert.equal(matchesAvatarFormat(png, 'image/jpeg'), false)
  assert.equal(matchesAvatarFormat(encoder.encode('RIFF0000WAVE'), 'image/webp'), false)
})
