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

const DS_TIMEOUT = 60000

export function getDataScreenOverview() {
  return adminRequest.get({
    url: '/data-screen/overview',
    timeout: DS_TIMEOUT
  })
}

export function getDataScreenRegionRank(deptType: number) {
  return adminRequest.get({
    url: '/data-screen/region-rank',
    params: { deptType },
    timeout: DS_TIMEOUT
  })
}

export function getDataScreenSchoolRank(deptId?: number) {
  return adminRequest.get({
    url: '/data-screen/school-rank',
    params: deptId ? { deptId } : {},
    timeout: DS_TIMEOUT
  })
}

export function getDataScreenPie() {
  return adminRequest.get({
    url: '/data-screen/pie',
    timeout: DS_TIMEOUT
  })
}

export function getDataScreenLine(days: number) {
  return adminRequest.get({
    url: '/data-screen/line',
    params: { days },
    timeout: DS_TIMEOUT
  })
}

export function getDataScreenRadar() {
  return adminRequest.get({
    url: '/data-screen/radar',
    timeout: DS_TIMEOUT
  })
}

export function getDataScreenBoxplot() {
  return adminRequest.get({
    url: '/data-screen/boxplot',
    timeout: DS_TIMEOUT
  })
}

export function getDataScreenMap() {
  return adminRequest.get({
    url: '/data-screen/map',
    timeout: DS_TIMEOUT
  })
}

export function getDataScreenHeatmap(days: number) {
  return adminRequest.get({
    url: '/data-screen/heatmap',
    params: { days },
    timeout: DS_TIMEOUT
  })
}

export function getDataScreenFunnel() {
  return adminRequest.get({
    url: '/data-screen/funnel',
    timeout: DS_TIMEOUT
  })
}

export function getDataScreenSankey() {
  return adminRequest.get({
    url: '/data-screen/sankey',
    timeout: DS_TIMEOUT
  })
}

export function getDataScreenBar(days: number) {
  return adminRequest.get({
    url: '/data-screen/bar',
    params: { days },
    timeout: DS_TIMEOUT
  })
}

export function getDataScreenScatter() {
  return adminRequest.get({
    url: '/data-screen/scatter',
    timeout: DS_TIMEOUT
  })
}

export function getDataScreenGauge() {
  return adminRequest.get({
    url: '/data-screen/gauge',
    timeout: DS_TIMEOUT
  })
}

export function getDataScreenProgress() {
  return adminRequest.get({
    url: '/data-screen/progress',
    timeout: DS_TIMEOUT
  })
}

export function getDataScreenTree() {
  return adminRequest.get({
    url: '/data-screen/tree',
    timeout: DS_TIMEOUT
  })
}
