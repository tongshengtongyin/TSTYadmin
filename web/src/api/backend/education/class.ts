import { adminRequest } from '@/utils/http'

export interface ClassListItem {
  id: number
  deptId: number
  schoolDeptId: number
  gradeDeptId: number
  teacherId: number
  teacherName: string
  maxStudents: number
  currentStudents: number
  description: string
  status: number
  deptName: string
  createTime: number
  updateTime: number
}

export interface ClassListParams {
  schoolDeptId?: number
  gradeDeptId?: number
  teacherId?: number
  status?: number
  page?: number
  pageSize?: number
}

export interface ClassListResult {
  list: ClassListItem[]
  total: number
}

export interface ClassSaveParams {
  id?: number
  deptId: number
  schoolDeptId: number
  gradeDeptId: number
  teacherId?: number
  maxStudents?: number
  description?: string
  status?: number
}

export function fetchGetClassList(params: ClassListParams) {
  return adminRequest.get<ClassListResult>({
    url: '/class/list',
    params
  })
}

export function fetchGetClassDetail(id: number) {
  return adminRequest.get<ClassListItem>({
    url: '/class/detail',
    params: { id }
  })
}

export function fetchSaveClass(data: ClassSaveParams) {
  return adminRequest.post<{ id: number }>({
    url: '/class/save',
    data
  })
}

export function fetchDeleteClass(id: number) {
  return adminRequest.post<void>({
    url: '/class/delete',
    data: { id }
  })
}
