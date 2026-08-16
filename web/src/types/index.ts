export type EquipmentItemVisibility = 'public' | 'household' | 'private'
export type EquipmentItemStatus = 'draft' | 'published' | 'archived'

export interface User { id: string; email: string; display_name: string; role: 'platform_admin' | 'user' }
export interface EquipmentItem {
  id: string
  household_id: string
  title: string
  body: string
  type: string
  visibility: EquipmentItemVisibility
  status: EquipmentItemStatus
  priority: number
  tags: string[]
  creator_id: string
  updated_at: string
}
export interface Page<T> { items: T[]; page: number; page_size: number }
