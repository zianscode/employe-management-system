import assert from 'node:assert/strict'
import { describe, it } from 'node:test'
import { canAccessRoute } from '../shared/constants/roles.ts'
import { toDateKey } from '../shared/utils/date.ts'
import { validatePasswordStrength } from '../shared/utils/password-policy.ts'

describe('EMS frontend rules', () => {
  it('uses the Jakarta date boundary for period filters', () => {
    assert.equal(toDateKey(new Date('2026-10-21T16:59:59Z')), '2026-10-21')
    assert.equal(toDateKey(new Date('2026-10-21T17:00:00Z')), '2026-10-22')
  })

  it('preserves minimum length and letter/number password rules', () => {
    assert.notEqual(validatePasswordStrength('ab12'), null)
    assert.notEqual(validatePasswordStrength('abcdefgh'), null)
    assert.notEqual(validatePasswordStrength('12345678'), null)
    assert.equal(validatePasswordStrength('abcd1234'), null)
  })

  it('preserves routes available to HR, managers and employees', () => {
    assert.equal(canAccessRoute('/dashboard/employees/new', 'HR'), true)
    assert.equal(canAccessRoute('/dashboard/employees/new', 'MANAGER'), false)
    assert.equal(canAccessRoute('/dashboard/organization', 'EMPLOYEE'), false)
    assert.equal(canAccessRoute('/dashboard/reports', 'MANAGER'), true)
    assert.equal(canAccessRoute('/dashboard/reports', 'EMPLOYEE'), false)
    assert.equal(canAccessRoute('/dashboard/salary', 'EMPLOYEE'), true)
  })
})
