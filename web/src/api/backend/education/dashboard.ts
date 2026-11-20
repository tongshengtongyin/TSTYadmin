import { adminRequest } from '@/utils/http'

export interface DashboardStatsData {
  schoolCount: number
  childCount: number
  activeChildCount: number
  teacherCount: number
  classCount: number
  parentCount: number
  coverageRate: number
  avgLearningMinutes: number
  totalStars: number
  pendingAuditCount: number
}

export interface QuickEntryItem {
  name: string
  path: string
  icon: string
}

export interface DashboardIndexData {
  roleType: string
  stats: DashboardStatsData
  quickEntries: QuickEntryItem[]
}

export function fetchGetDashboardIndex() {
  return adminRequest.get<DashboardIndexData>({
    url: '/dashboard/index'
  })
}
