import { adminRequest } from '@/utils/http'

export interface RegistrationCodeListItem {
  id: number
  code: string
  status: string
  expireTime: number
  usedByChildId: number
  usedAt: number
  createBy: number
  createTime: number
}

export interface RegistrationCodeListResult {
  list: RegistrationCodeListItem[]
  page: number
  pageSize: number
  total: number
}

export interface GenerateCodeResult {
  code: string
  expireTime: number
}

export function fetchGenerateCode(params: { expireDays?: number }) {
  return adminRequest.post<GenerateCodeResult>({
    url: '/registration-code/generate',
    data: params
  })
}

export function fetchBatchGenerateCode(params: { count: number; expireDays?: number }) {
  return adminRequest.post<{ codes: GenerateCodeResult[] }>({
    url: '/registration-code/batch-generate',
    data: params
  })
}

export function fetchGetCodeList(params: { status?: string; page?: number; pageSize?: number }) {
  return adminRequest.get<RegistrationCodeListResult>({
    url: '/registration-code/list',
    params
  })
}

export function fetchRevokeCode(params: { codeId: number }) {
  return adminRequest.post<void>({
    url: '/registration-code/revoke',
    data: params
  })
}
