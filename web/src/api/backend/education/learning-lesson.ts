import { adminRequest } from '@/utils/http'

export interface LearningLessonListItem {
  id: number
  levelId: number
  levelName: string
  contentType: string
  contentValue: string
  pinyin: string
  tone: number
  audioUrl: string
  imageUrl: string
  videoUrl: string
  exampleWord: string
  exampleSentence: string
  tips: string
  status: number
  createTime: number
  updateTime: number
}

export interface LearningLessonListParams {
  levelId?: number
  contentType?: string
  status?: number
  page?: number
  pageSize?: number
}

export interface LearningLessonListResult {
  list: LearningLessonListItem[]
  total: number
}

export interface LearningLessonSaveParams {
  id?: number
  levelId: number
  contentType?: string
  contentValue: string
  pinyin?: string
  tone?: number
  audioUrl?: string
  imageUrl?: string
  videoUrl?: string
  exampleWord?: string
  exampleSentence?: string
  tips?: string
  status?: number
}

export function fetchGetLearningLessonList(params: LearningLessonListParams) {
  return adminRequest.get<LearningLessonListResult>({
    url: '/learning-lesson/list',
    params
  })
}

export function fetchGetLearningLessonDetail(id: number) {
  return adminRequest.get<LearningLessonListItem>({
    url: '/learning-lesson/detail',
    params: { id }
  })
}

export function fetchSaveLearningLesson(data: LearningLessonSaveParams) {
  return adminRequest.post<{ id: number }>({
    url: '/learning-lesson/save',
    data
  })
}

export function fetchDeleteLearningLesson(id: number) {
  return adminRequest.post<void>({
    url: '/learning-lesson/delete',
    data: { id }
  })
}
