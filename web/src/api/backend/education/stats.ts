import { adminRequest } from '@/utils/http'

export interface EducationStatsData {
  schoolCount: number
  teacherCount: number
  childCount: number
  parentCount: number
  classCount: number
  unitCount: number
  levelCount: number
  lessonCount: number
  activeChildCount: number
}

export function fetchGetEducationStats() {
  return adminRequest.get<EducationStatsData>({
    url: '/education/stats'
  })
}
