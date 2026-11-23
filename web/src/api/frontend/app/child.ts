import { appRequest } from '@/utils/http'

export interface ChildProfileResult {
  childId: number
  username: string
  nickname: string
  fullName: string
  gender: number
  birthDate: string
  ageYears: number
  classInfo: {
    classId: number
    className: string
    grade: string
    schoolId: number
    schoolName: string
    teacherId: number
    teacherName: string
  }
  stats: {
    totalStars: number
    completedLevels: number
    totalLearningMinutes: number
    consecutiveDays: number
    avgScore: number
  }
}

export interface ClassRankingResult {
  list: Array<{
    rank: number
    childId: number
    nickname: string
    totalStars: number
    avgScore: number
  }>
}

export interface UpdateChildProfileResult {
  success: boolean
}

export function getChildProfile() {
  return appRequest.get<ChildProfileResult>({
    url: '/child/profile'
  })
}

export function getClassRanking() {
  return appRequest.get<ClassRankingResult>({
    url: '/child/class-ranking'
  })
}

export function updateChildProfile(params: { nickname: string }) {
  return appRequest.put<UpdateChildProfileResult>({
    url: '/child/profile',
    data: params
  })
}
