import { describe, expect, it } from 'vitest'
import type { EquipmentItem } from './index'

describe('idea equipmentItem contract', () => {
  it('keeps visibility explicit', () => {
    const equipmentItem: EquipmentItem = { id: '1', household_id: 'w', title: 'Boss', body: '', type: 'mechanic', visibility: 'private', status: 'draft', priority: 5, tags: [], creator_id: 'u', updated_at: new Date(0).toISOString() }
    expect(equipmentItem.visibility).toBe('private')
  })
})
