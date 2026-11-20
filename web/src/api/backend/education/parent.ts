import { adminRequest } from '@/utils/http'

export interface ParentListItem {
  id: number
  userId: number
  childId: number
  childName: string
  fullName: string
  phone: string
  relationship: string
  status: number
  lastLoginTime: number
  createTime: number
  updateTime: number
}

export interface ParentListParams {
  childId?: number
  fullName?: string
  phone?: string
  relationship?: string
  status?: number
  page?: number
  pageSize?: number
}

export interface ParentListResult {
  list: ParentListItem[]
  total: number
}

export interface ParentSaveParams {
  id?: number
  userId?: number
  childId: number
  fullName: string
  phone: string
  relationship: string
  status?: number
}

export function fetchGetParentList(params: ParentListParams) {
  return adminRequest.get<ParentListResult>({
    url: '/parent/list',
    params
  })
}

export function fetchGetParentDetail(id: number) {
  return adminRequest.get<ParentListItem>({
    url: '/parent/detail',
    params: { id }
  })
}

export function fetchSaveParent(data: ParentSaveParams) {
  return adminRequest.post<{ id: number }>({
    url: '/parent/save',
    data
  })
}

export function fetchDeleteParent(id: number) {
  return adminRequest.post<void>({
    url: '/parent/delete',
    data: { id }
  })
}
