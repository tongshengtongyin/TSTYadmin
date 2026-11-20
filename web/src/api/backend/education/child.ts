import { adminRequest } from '@/utils/http'

export interface ChildListItem {
  id: number
  userId: number
  classDeptId: number
  schoolDeptId: number
  className: string
  schoolName: string
  childNo: string
  fullName: string
  nickname: string
  gender: number
  birthDate: string
  avatarUrl: string
  status: number
  createTime: number
  updateTime: number
}

export interface ChildListParams {
  classDeptId?: number
  schoolDeptId?: number
  fullName?: string
  gender?: number
  status?: number
  page?: number
  pageSize?: number
}

export interface ChildListResult {
  list: ChildListItem[]
  total: number
}

export interface ChildSaveParams {
  id?: number
  userId?: number
  classDeptId: number
  schoolDeptId: number
  childNo?: string
  fullName: string
  nickname?: string
  gender?: number
  birthDate?: string
  idCard?: string
  avatarUrl?: string
  status?: number
}

export function fetchGetChildList(params: ChildListParams) {
  return adminRequest.get<ChildListResult>({
    url: '/child/list',
    params
  })
}

export function fetchGetChildDetail(id: number) {
  return adminRequest.get<ChildListItem>({
    url: '/child/detail',
    params: { id }
  })
}

export function fetchSaveChild(data: ChildSaveParams) {
  return adminRequest.post<{ id: number }>({
    url: '/child/save',
    data
  })
}

export function fetchDeleteChild(id: number) {
  return adminRequest.post<void>({
    url: '/child/delete',
    data: { id }
  })
}
