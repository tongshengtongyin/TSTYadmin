import { adminRequest } from '@/utils/http'

export interface ClassReportItem {
  classId: number
  className: string
  childCount: number
  totalStars: number
  avgScore: number
  lastLearnTime: string
}

export interface ChildReportItem {
  childId: number
  childName: string
  avatar: string
  totalStars: number
  avgScore: number
  practiceCount: number
  passCount: number
  lastLearnTime: string
}

export interface ScoreDistribution {
  range: string
  count: number
}

export interface DimensionScore {
  accuracy: number
  fluency: number
  tone: number
  pronunciation: number
  completeness: number
}

export interface ContentTypeScore {
  type: string
  score: number
}

export interface WeakContentItem {
  content: string
  practiceCount: number
  avgScore: number
  passCount: number
}

export interface PracticeRecordItem {
  content: string
  score: number
  accuracy: number
  duration: number
  stars: number
  passed: boolean
  time: string
}

export interface DiagnosisResult {
  tags: string[]
  suggestions: string[]
  weakContents: WeakContentItem[]
  dimensionScores: DimensionScore
}

export function fetchGetClassReportList(params: { page?: number; pageSize?: number }) {
  return adminRequest.get<{ list: ClassReportItem[]; total: number }>({
    url: '/education/class-report',
    params
  })
}

export function fetchGetClassReport(classDeptId: number) {
  return adminRequest.get<{
    classDeptId: number
    className: string
    totalChildren: number
    activeChildren: number
    totalLessons: number
    totalStars: number
    avgScore: number
    totalMinutes: number
    childReports: ChildReportItem[]
  }>({
    url: '/education/class-report',
    params: { classDeptId }
  })
}

export function fetchGetChildReport(childId: number) {
  return adminRequest.get<{
    childId: number
    childName: string
    totalLessons: number
    totalStars: number
    avgScore: number
    totalMinutes: number
    consecutiveDays: number
    longestStreakDays: number
    totalLevelsCompleted: number
    totalUnitsCompleted: number
    levelProgress: ReportLevelProgressItem[]
  }>({
    url: '/education/learning-report',
    params: { childId }
  })
}

export interface ReportLevelProgressItem {
  levelId: number
  levelName: string
  unitId: number
  unitName: string
  status: string
  bestScore: number
  bestStars: number
}

export function fetchGetDiagnosis(classId: number, childId: number) {
  return adminRequest.get<{
    childId: number
    childName: string
    avatarUrl: string
    latestScore: number
    avgScore: number
    totalAttempts: number
    passedCount: number
    totalStars: number
    accuracyScore: number
    fluencyScore: number
    toneScore: number
    phoneScore: number
    integrityScore: number
    diagnosisTags: string[]
    suggestion: string
  }>({
    url: `/report/class/${classId}/child/${childId}/diagnosis`
  })
}
