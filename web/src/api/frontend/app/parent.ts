import { appRequest } from '@/utils/http'

export interface ParentProfileResult {
  parentId: number
  parentName: string
  relationship: string
}

export interface ReportOverviewResult {
  overview: {
    totalLearningMinutes: number
    completedLevels: number
    avgScore: number
    consecutiveDays: number
  }
  recentActivities: Array<{
    date: string
    activity: string
    duration: number
    score: number
  }>
}

export function getParentProfile() {
  return appRequest.get<ParentProfileResult>({
    url: '/parent/profile'
  })
}

export function getReportOverview(params: { period: string }) {
  return appRequest.get<ReportOverviewResult>({
    url: '/parent/report/overview',
    params
  })
}
