import { adminRequest } from '@/utils/http'

export interface DataScreenOverviewData {
  schoolCount: number
  childCount: number
  activeChildCount: number
  coverageRate: number
  avgLearningMinutes: number
  totalLearningMinutes: number
  teacherCount: number
  classCount: number
  parentCount: number
  avgScore: number
  totalStars: number
}

export interface RegionRankItem {
  deptId: number
  deptName: string
  schoolCount: number
  childCount: number
  activeChildCount: number
  coverageRate: number
  avgLearningMinutes: number
  avgScore: number
  totalStars: number
}

export interface DataScreenRegionRankData {
  deptType: number
  rankList: RegionRankItem[]
}

export interface SchoolRankItem {
  schoolDeptId: number
  schoolName: string
  childCount: number
  activeChildCount: number
  coverageRate: number
  avgLearningMinutes: number
  avgScore: number
  totalStars: number
  classCount: number
}

export interface DataScreenSchoolRankData {
  rankList: SchoolRankItem[]
}

export function fetchGetDataScreenOverview() {
  return adminRequest.get<DataScreenOverviewData>({
    url: '/data-screen/overview'
  })
}

export function fetchGetDataScreenRegionRank(deptType: number) {
  return adminRequest.get<DataScreenRegionRankData>({
    url: '/data-screen/region-rank',
    params: { deptType }
  })
}

export function fetchGetDataScreenSchoolRank(deptId?: number) {
  return adminRequest.get<DataScreenSchoolRankData>({
    url: '/data-screen/school-rank',
    params: { deptId }
  })
}
