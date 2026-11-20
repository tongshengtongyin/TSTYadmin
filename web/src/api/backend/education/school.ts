import { adminRequest } from '@/utils/http'

export interface SchoolListItem {
  id: number
  deptId: number
  schoolCode: string
  schoolType: string
  address: string
  status: number
  deptName: string
  contactPerson: string
  contactPhone: string
  createTime: number
  updateTime: number
}

export interface SchoolListParams {
  deptId?: number
  schoolCode?: string
  schoolType?: string
  status?: number
  page?: number
  pageSize?: number
}

export interface SchoolListResult {
  list: SchoolListItem[]
  total: number
}

export interface SchoolSaveParams {
  id?: number
  deptId: number
  schoolCode?: string
  schoolType?: string
  address?: string
  status?: number
}

export function fetchGetSchoolList(params: SchoolListParams) {
  return adminRequest.get<SchoolListResult>({
    url: '/school/list',
    params
  })
}

export function fetchGetSchoolDetail(id: number) {
  return adminRequest.get<SchoolListItem>({
    url: '/school/detail',
    params: { id }
  })
}

export function fetchSaveSchool(data: SchoolSaveParams) {
  return adminRequest.post<{ id: number }>({
    url: '/school/save',
    data
  })
}

export function fetchDeleteSchool(id: number) {
  return adminRequest.post<void>({
    url: '/school/delete',
    data: { id }
  })
}
