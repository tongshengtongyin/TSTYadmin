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

export function getDataScreenOverview() {
  return adminRequest.get({
    url: '/data-screen/overview'
  })
}

export function getDataScreenPie() {
  return adminRequest.get({
    url: '/data-screen/pie'
  })
}

export function getDataScreenLine(days: number) {
  return adminRequest.get({
    url: '/data-screen/line',
    params: { days }
  })
}

export function getDataScreenRadar() {
  return adminRequest.get({
    url: '/data-screen/radar'
  })
}

export function getDataScreenBoxplot() {
  return adminRequest.get({
    url: '/data-screen/boxplot'
  })
}

export function getDataScreenMap() {
  return adminRequest.get({
    url: '/data-screen/map'
  })
}

export function getDataScreenHeatmap(days: number) {
  return adminRequest.get({
    url: '/data-screen/heatmap',
    params: { days }
  })
}

export function getDataScreenFunnel() {
  return adminRequest.get({
    url: '/data-screen/funnel'
  })
}

export function getDataScreenSankey() {
  return adminRequest.get({
    url: '/data-screen/sankey'
  })
}

export function getDataScreenBar(days: number) {
  return adminRequest.get({
    url: '/data-screen/bar',
    params: { days }
  })
}

export function getDataScreenScatter() {
  return adminRequest.get({
    url: '/data-screen/scatter'
  })
}

export function getDataScreenGauge() {
  return adminRequest.get({
    url: '/data-screen/gauge'
  })
}

export function getDataScreenProgress() {
  return adminRequest.get({
    url: '/data-screen/progress'
  })
}

export function getDataScreenTree() {
  return adminRequest.get({
    url: '/data-screen/tree'
  })
}
