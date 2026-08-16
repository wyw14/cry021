import { defineStore } from 'pinia'
import { api } from '../services/api'
import type { EquipmentItem, Page } from '../types'

export const useEquipmentItemsStore = defineStore('equipmentItems', {
  state: () => ({ items: [] as EquipmentItem[], loading: false, query: '' }),
  actions: {
    async search(householdID: string) {
      this.loading = true
      try {
        const { data } = await api.get<Page<EquipmentItem>>(`/households/${householdID}/equipmentItems`, { params: { q: this.query, page: 1, page_size: 50 } })
        this.items = data.items
      } finally { this.loading = false }
    },
    async create(householdID: string, equipmentItem: Pick<EquipmentItem, 'title'|'body'|'type'|'visibility'|'priority'|'tags'>) {
      const { data } = await api.post(`/households/${householdID}/equipmentItems`, equipmentItem, { headers: { 'Idempotency-Key': crypto.randomUUID() } })
      this.items.unshift(data)
    }
  }
})
