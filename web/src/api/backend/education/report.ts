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
    url: '/report/class-list',
    params
  })
}

export function fetchGetClassReport(classId: number) {
  return adminRequest.get<{
    avgScore: number
    maxScore: number
    minScore: number
    practiceCount: number
    passRate: number
    miscallRate: number
    scoreDistribution: ScoreDistribution[]
    avgScoreTrend: { date: string; score: number }[]
    dimensionScores: DimensionScore
    contentTypeScores: ContentTypeScore[]
    childRanking: ChildReportItem[]
  }>({
    url: '/report/class-detail',
    params: { classId }
  })
}

export function fetchGetChildReport(childId: number) {
  return adminRequest.get<{
    childName: string
    avatar: string
    totalStars: number
    avgScore: number
    practiceCount: number
    passCount: number
    lastLearnTime: string
    dimensionScores: DimensionScore
    recentPractices: PracticeRecordItem[]
  }>({
    url: '/report/child-detail',
    params: { childId }
  })
}

export function fetchGetDiagnosis(childId: number) {
  return adminRequest.get<DiagnosisResult>({
    url: '/report/diagnosis',
    params: { childId }
  })
}
