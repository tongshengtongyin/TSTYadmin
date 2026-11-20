import { adminRequest } from '@/utils/http'

export interface HomeworkListItem {
  id: number
  title: string
  className: string
  classId: number
  deadline: string
  content: string
  status: number
  createTime: string
}

export interface HomeworkListParams {
  title?: string
  classId?: number
  status?: number
  page?: number
  pageSize?: number
}

export interface HomeworkSaveParams {
  id?: number
  title: string
  classId: number
  deadline: string
  content: string
  status?: number
}

export function fetchGetHomeworkList(params: HomeworkListParams) {
  return adminRequest.get<{ list: HomeworkListItem[]; total: number }>({
    url: '/homework/list',
    params
  })
}

export function fetchSaveHomework(data: HomeworkSaveParams) {
  return adminRequest.post<{ id: number }>({
    url: '/homework/save',
    data
  })
}

export function fetchDeleteHomework(id: number) {
  return adminRequest.post<void>({
    url: '/homework/delete',
    data: { id }
  })
}

export function fetchPublishHomework(id: number) {
  return adminRequest.post<void>({
    url: '/homework/publish',
    data: { id }
  })
}

export function fetchWithdrawHomework(id: number) {
  return adminRequest.post<void>({
    url: '/homework/withdraw',
    data: { id }
  })
}
