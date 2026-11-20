import { adminRequest } from '@/utils/http'

export interface LearningUnitListItem {
  id: number
  unitName: string
  unitType: string
  description: string
  difficultyLevel: number
  sequenceNumber: number
  iconUrl: string
  bannerUrl: string
  status: number
  levelCount: number
  createTime: number
  updateTime: number
}

export interface LearningUnitListParams {
  unitName?: string
  unitType?: string
  status?: number
  page?: number
  pageSize?: number
}

export interface LearningUnitListResult {
  list: LearningUnitListItem[]
  total: number
}

export interface LearningUnitSaveParams {
  id?: number
  unitName: string
  unitType?: string
  description?: string
  difficultyLevel?: number
  sequenceNumber?: number
  iconUrl?: string
  bannerUrl?: string
  status?: number
}

export function fetchGetLearningUnitList(params: LearningUnitListParams) {
  return adminRequest.get<LearningUnitListResult>({
    url: '/learning-unit/list',
    params
  })
}

export function fetchGetLearningUnitDetail(id: number) {
  return adminRequest.get<LearningUnitListItem>({
    url: '/learning-unit/detail',
    params: { id }
  })
}

export function fetchSaveLearningUnit(data: LearningUnitSaveParams) {
  return adminRequest.post<{ id: number }>({
    url: '/learning-unit/save',
    data
  })
}

export function fetchDeleteLearningUnit(id: number) {
  return adminRequest.post<void>({
    url: '/learning-unit/delete',
    data: { id }
  })
}
