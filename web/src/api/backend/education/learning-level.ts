import { adminRequest } from '@/utils/http'

export interface LearningLevelListItem {
  id: number
  unitId: number
  unitName: string
  levelName: string
  description: string
  sequenceNumber: number
  minScoreToPass: number
  timeLimitSeconds: number
  unlockCondition: string
  status: number
  lessonCount: number
  createTime: number
  updateTime: number
}

export interface LearningLevelListParams {
  unitId?: number
  levelName?: string
  status?: number
  page?: number
  pageSize?: number
}

export interface LearningLevelListResult {
  list: LearningLevelListItem[]
  total: number
}

export interface LearningLevelSaveParams {
  id?: number
  unitId: number
  levelName: string
  description?: string
  sequenceNumber?: number
  minScoreToPass?: number
  timeLimitSeconds?: number
  unlockCondition?: string
  status?: number
}

export function fetchGetLearningLevelList(params: LearningLevelListParams) {
  return adminRequest.get<LearningLevelListResult>({
    url: '/learning-level/list',
    params
  })
}

export function fetchGetLearningLevelDetail(id: number) {
  return adminRequest.get<LearningLevelListItem>({
    url: '/learning-level/detail',
    params: { id }
  })
}

export function fetchSaveLearningLevel(data: LearningLevelSaveParams) {
  return adminRequest.post<{ id: number }>({
    url: '/learning-level/save',
    data
  })
}

export function fetchDeleteLearningLevel(id: number) {
  return adminRequest.post<void>({
    url: '/learning-level/delete',
    data: { id }
  })
}
