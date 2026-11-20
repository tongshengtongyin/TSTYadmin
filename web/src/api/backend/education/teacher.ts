import { adminRequest } from '@/utils/http'

export interface TeacherListItem {
  id: number
  userId: number
  schoolDeptId: number
  schoolName: string
  teacherNo: string
  fullName: string
  phone: string
  email: string
  avatarUrl: string
  status: number
  lastLoginTime: number
  createTime: number
  updateTime: number
}

export interface TeacherListParams {
  schoolDeptId?: number
  fullName?: string
  phone?: string
  status?: number
  page?: number
  pageSize?: number
}

export interface TeacherListResult {
  list: TeacherListItem[]
  total: number
}

export interface TeacherSaveParams {
  id?: number
  userId?: number
  schoolDeptId: number
  teacherNo?: string
  fullName: string
  phone?: string
  email?: string
  avatarUrl?: string
  status?: number
}

export function fetchGetTeacherList(params: TeacherListParams) {
  return adminRequest.get<TeacherListResult>({
    url: '/teacher/list',
    params
  })
}

export function fetchGetTeacherDetail(id: number) {
  return adminRequest.get<TeacherListItem>({
    url: '/teacher/detail',
    params: { id }
  })
}

export function fetchSaveTeacher(data: TeacherSaveParams) {
  return adminRequest.post<{ id: number }>({
    url: '/teacher/save',
    data
  })
}

export function fetchDeleteTeacher(id: number) {
  return adminRequest.post<void>({
    url: '/teacher/delete',
    data: { id }
  })
}
