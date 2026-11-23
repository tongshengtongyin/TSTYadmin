<template>
  <div class="data-screen" :class="`theme-${theme}`">
    <div class="screen-header">
      <div class="header-left">
        <button class="back-btn" @click="goBack">
          <svg class="back-icon" viewBox="0 0 1024 1024" width="14" height="14">
            <path d="M768 903.232l-50.432 56.768L256 512l461.568-447.232 50.432 56.768L364.928 512z" fill="currentColor"/>
          </svg>
          <span>返回</span>
        </button>
        <span class="header-time">{{ currentTime }}</span>
      </div>
      <div class="header-center">
        <h1 class="screen-title">童声同音 · 数据大屏</h1>
      </div>
      <div class="header-right">
        <div class="theme-switch">
          <button
            :class="['theme-btn', { active: theme === 'warm' }]"
            @click="theme = 'warm'"
          >暖色</button>
          <button
            :class="['theme-btn', { active: theme === 'blue' }]"
            @click="theme = 'blue'"
          >蓝白</button>
        </div>
        <div class="data-source-switch">
          <button
            :class="['switch-btn', { active: dataSource === 'mock' }]"
            @click="handleDataSourceChange('mock')"
          >仿真数据</button>
          <button
            :class="['switch-btn', { active: dataSource === 'api' }]"
            @click="handleDataSourceChange('api')"
          >真实数据</button>
        </div>
        <span class="header-date">{{ currentDate }}</span>
      </div>
    </div>

    <div class="screen-body">
      <div class="screen-col screen-col-side">
        <div class="chart-row-pair">
          <div class="chart-card">
            <div class="chart-card-title">园所地域分布</div>
            <div ref="pieChartRef" class="chart-container"></div>
          </div>
          <div class="chart-card">
            <div class="chart-card-title">综合评分仪表盘</div>
            <div ref="gaugeChartRef" class="chart-container"></div>
          </div>
        </div>
        <div class="chart-card">
          <div class="chart-card-title">学习时长趋势</div>
          <div ref="lineChartRef" class="chart-container"></div>
        </div>
        <div class="chart-row-pair">
          <div class="chart-card">
            <div class="chart-card-title">班级活跃度雷达</div>
            <div ref="radarChartRef" class="chart-container"></div>
          </div>
          <div class="chart-card">
            <div class="chart-card-title">学习进度漏斗</div>
            <div ref="funnelChartRef" class="chart-container"></div>
          </div>
        </div>
        <div class="chart-card">
          <div class="chart-card-title">学习维度箱线图</div>
          <div ref="boxplotChartRef" class="chart-container"></div>
        </div>
      </div>

      <div class="screen-col screen-col-center">
        <div class="chart-card chart-card-map">
          <div class="chart-card-title">凉山州园所分布地图</div>
          <div ref="mapChartRef" class="chart-container"></div>
        </div>
        <div class="center-stats">
          <div class="stat-item">
            <span class="stat-value">{{ animatedTotalStudents }}</span>
            <span class="stat-label">在园幼儿</span>
          </div>
          <div class="stat-item">
            <span class="stat-value">{{ animatedTotalSchools }}</span>
            <span class="stat-label">合作园所</span>
          </div>
          <div class="stat-item">
            <span class="stat-value">{{ animatedTotalTeachers }}</span>
            <span class="stat-label">认证教师</span>
          </div>
          <div class="stat-item">
            <span class="stat-value">{{ animatedTotalHours }}</span>
            <span class="stat-label">累计学习时长(h)</span>
          </div>
          <div class="stat-item">
            <span class="stat-value">{{ animatedCompletionRate }}%</span>
            <span class="stat-label">课程完成率</span>
          </div>
          <div class="stat-item">
            <span class="stat-value">{{ animatedTotalCourses }}</span>
            <span class="stat-label">可用课程</span>
          </div>
        </div>
        <div class="chart-card chart-card-sankey">
          <div class="chart-card-title">学习路径桑基图</div>
          <div ref="sankeyChartRef" class="chart-container"></div>
        </div>
      </div>

      <div class="screen-col screen-col-side">
        <div class="chart-card">
          <div class="chart-card-title">园所对比柱状图</div>
          <div ref="barChartRef" class="chart-container"></div>
        </div>
        <div class="chart-row-pair">
          <div class="chart-card">
            <div class="chart-card-title">学习维度散点图</div>
            <div ref="scatterChartRef" class="chart-container"></div>
          </div>
          <div class="chart-card">
            <div class="chart-card-title">园所学习数据热力图</div>
            <div ref="heatmapChartRef" class="chart-container"></div>
          </div>
        </div>
        <div class="chart-card">
          <div class="chart-card-title">课程完成进度</div>
          <div ref="progressChartRef" class="chart-container"></div>
        </div>
        <div class="chart-card">
          <div class="chart-card-title">园所规模对比</div>
          <div ref="treeChartRef" class="chart-container"></div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts" name="DataScreenFull">
import * as echarts from 'echarts'
import { ElMessage } from 'element-plus'
import {
  getDataScreenOverview,
  getDataScreenPie,
  getDataScreenLine,
  getDataScreenRadar,
  getDataScreenBoxplot,
  getDataScreenMap,
  getDataScreenHeatmap,
  getDataScreenFunnel,
  getDataScreenSankey,
  getDataScreenBar,
  getDataScreenScatter,
  getDataScreenGauge,
  getDataScreenProgress,
  getDataScreenTree
} from '@/api/backend/education/data-screen'

const router = useRouter()

const currentTime = ref('')
const currentDate = ref('')
let timer: ReturnType<typeof setInterval> | null = null
const charts: Record<string, echarts.ECharts> = {}

const totalStudents = ref(3680)
const totalSchools = ref(24)
const totalTeachers = ref(186)
const totalHours = ref(15260)
const completionRate = ref(87.5)
const totalCourses = ref(48)
const animatedTotalStudents = ref(0)
const animatedTotalSchools = ref(0)
const animatedTotalTeachers = ref(0)
const animatedTotalHours = ref(0)
const animatedCompletionRate = ref('0')
const animatedTotalCourses = ref(0)
const dataSource = ref('mock')
const dataLoading = ref(false)
const apiData = ref<Record<string, any>>({})
const theme = ref<'warm' | 'blue'>('warm')

const pieChartRef = ref<HTMLElement>()
const gaugeChartRef = ref<HTMLElement>()
const lineChartRef = ref<HTMLElement>()
const radarChartRef = ref<HTMLElement>()
const funnelChartRef = ref<HTMLElement>()
const boxplotChartRef = ref<HTMLElement>()
const mapChartRef = ref<HTMLElement>()
const sankeyChartRef = ref<HTMLElement>()
const barChartRef = ref<HTMLElement>()
const scatterChartRef = ref<HTMLElement>()
const heatmapChartRef = ref<HTMLElement>()
const progressChartRef = ref<HTMLElement>()
const treeChartRef = ref<HTMLElement>()

function getColorScheme() {
  if (theme.value === 'blue') {
    return {
      colors: ['#5b8cff', '#85c3ff', '#a8d4ff', '#4096ff', '#69b1ff', '#2f54eb'],
      textPrimary: '#2f54eb',
      textSecondary: '#5b8cff',
      textDark: '#333333',
      axisLine: '#d6e4ff',
      splitLine: '#e6f0ff',
      tooltipBg: 'rgba(240, 245, 255, 0.9)',
      tooltipBorder: '#5b8cff',
      cardBorder: 'rgba(91, 140, 255, 0.15)',
      areaColor: 'rgba(91, 140, 255, 0.06)',
      geoBorder: 'rgba(91, 140, 255, 0.3)',
      emphasisArea: 'rgba(91, 140, 255, 0.15)',
      emphasisBorder: 'rgba(91, 140, 255, 0.6)',
      lineColor: 'rgba(91, 140, 255, 0.3)',
      scatterInner: 'rgba(91,140,255,0.7)',
      scatterOuter: 'rgba(91,140,255,0.2)',
      scatterShadow: 'rgba(91,140,255,0.3)',
      scatterLight: 'rgba(91,140,255,0.1)',
      scatterBorder: '#5b8cff',
      gaugeColors: [[0.3, '#ff4d4f'], [0.7, '#85c3ff'], [1, '#85c3ff' ]],
      gaugePointer: '#5b8cff',
      gaugeAnchor: '#5b8cff',
      boxplotFill: 'rgba(91,140,255,0.2)',
      boxplotBorder: '#5b8cff',
      splitArea: ['rgba(91,140,255,0.02)', 'rgba(91,140,255,0.04)'],
      heatmapRange: ['#e6f0ff', '#a8d4ff', '#69b1ff', '#4096ff', '#2f54eb'],
      heatmapShadow: 'rgba(91,140,255,0.3)',
      funnelColors: ['#5b8cff', '#85c3ff', '#a8d4ff', '#4096ff', '#ff4d4f'],
      funnelBorder: '#f0f5ff',
      sankeyLabel: '#2f54eb',
      scatterRadialInner: 'rgba(91,140,255,0.6)',
      scatterRadialOuter: 'rgba(91,140,255,0.15)',
      lineArea1: [{ offset: 0, color: 'rgba(91,140,255,0.25)' }, { offset: 1, color: 'rgba(91,140,255,0.01)' }],
      lineArea2: [{ offset: 0, color: 'rgba(82,196,26,0.25)' }, { offset: 1, color: 'rgba(82,196,26,0.01)' }],
      progressGradients: [
        ['#5b8cff', '#a8d4ff'],
        ['#69b1ff', '#c4dfff'],
        ['#69b1ff', '#c4dfff'],
        ['#ff4d4f', '#ff7875'],
        ['#4096ff', '#85c3ff']
      ],
      progressLabel: '#2f54eb',
      treeColors: ['#5b8cff', '#85c3ff', '#a8d4ff', '#4096ff', '#69b1ff', '#2f54eb', '#ff4d4f', '#eb2f96'],
      treeBorder: '#f0f5ff',
      treeLevelBorder: '#e6f0ff'
    }
  }
  return {
    colors: ['#fa8c16', '#faad14', '#ffa940', '#ff4d4f', '#fa541c', '#d4380d'],
    textPrimary: '#d4681a',
    textSecondary: '#8c5a2b',
    textDark: '#333333',
    axisLine: '#e8d5c4',
    splitLine: '#f0e0d0',
    tooltipBg: 'rgba(255, 248, 240, 0.9)',
    tooltipBorder: '#fa8c16',
    cardBorder: 'rgba(250, 140, 22, 0.15)',
    areaColor: 'rgba(250, 140, 22, 0.08)',
    geoBorder: 'rgba(250, 140, 22, 0.4)',
    emphasisArea: 'rgba(250, 140, 22, 0.2)',
    emphasisBorder: 'rgba(250, 140, 22, 0.8)',
    lineColor: 'rgba(250, 140, 22, 0.4)',
    scatterInner: 'rgba(250,140,22,0.9)',
    scatterOuter: 'rgba(250,140,22,0.3)',
    scatterShadow: 'rgba(250,140,22,0.5)',
    scatterLight: 'rgba(250,140,22,0.15)',
    scatterBorder: '#fa8c16',
    gaugeColors: [[0.3, '#ff4d4f'], [0.7, '#faad14'], [1, '#faad14']],
    gaugePointer: '#fa8c16',
    gaugeAnchor: '#fa8c16',
    boxplotFill: 'rgba(250,140,22,0.3)',
    boxplotBorder: '#fa8c16',
    splitArea: ['rgba(250,140,22,0.02)', 'rgba(250,140,22,0.05)'],
    heatmapRange: ['#fff3e6', '#ffd591', '#fa8c16', '#fa541c', '#d4380d'],
    heatmapShadow: 'rgba(250,140,22,0.5)',
    funnelColors: ['#fa8c16', '#ffa940', '#faad14', '#faad14', '#ff4d4f'],
    funnelBorder: '#fff8f0',
    sankeyLabel: '#d4681a',
    scatterRadialInner: 'rgba(250,140,22,0.8)',
    scatterRadialOuter: 'rgba(250,140,22,0.2)',
    lineArea1: [{ offset: 0, color: 'rgba(250,140,22,0.4)' }, { offset: 1, color: 'rgba(250,140,22,0.01)' }],
    lineArea2: [{ offset: 0, color: 'rgba(82,196,26,0.4)' }, { offset: 1, color: 'rgba(82,196,26,0.01)' }],
    progressGradients: [
      ['#fa8c16', '#ffa940'],
      ['#faad14', '#ffc53d'],
      ['#faad14', '#ffc53d'],
      ['#ff4d4f', '#ff7875'],
      ['#fa541c', '#ff7875']
    ],
    progressLabel: '#d4681a',
    treeColors: ['#fa8c16', '#ffa940', '#faad14', '#faad14', '#fa541c', '#d4380d', '#ff4d4f', '#eb2f96'],
    treeBorder: '#fff8f0',
    treeLevelBorder: '#f0e0d0'
  }
}

function goBack() {
  router.go(-1)
}

function updateTime() {
  const now = new Date()
  currentTime.value = now.toLocaleTimeString('zh-CN', { hour12: false })
  currentDate.value = now.toLocaleDateString('zh-CN', { year: 'numeric', month: 'long', day: 'numeric', weekday: 'long' })
}

function handleResize() {
  Object.values(charts).forEach(chart => chart && chart.resize())
}

function handleDataSourceChange(source: string) {
  if (dataSource.value === source) return
  dataSource.value = source
  Object.values(charts).forEach(chart => chart && chart.dispose())
  Object.keys(charts).forEach(key => delete charts[key])
  if (source === 'api') {
    loadRealData()
  } else {
    totalStudents.value = 3680
    totalSchools.value = 24
    totalTeachers.value = 186
    totalHours.value = 15260
    completionRate.value = 87.5
    totalCourses.value = 48
    initAllCharts()
    animateNumbers()
  }
}

async function loadRealData() {
  dataLoading.value = true
  try {
    const [
      overviewRes, pieRes, lineRes, radarRes, boxplotRes,
      mapRes, heatmapRes, funnelRes, sankeyRes, barRes,
      scatterRes, gaugeRes, progressRes, treeRes
    ] = await Promise.all([
      getDataScreenOverview(),
      getDataScreenPie(),
      getDataScreenLine(7),
      getDataScreenRadar(),
      getDataScreenBoxplot(),
      getDataScreenMap(),
      getDataScreenHeatmap(7),
      getDataScreenFunnel(),
      getDataScreenSankey(),
      getDataScreenBar(7),
      getDataScreenScatter(),
      getDataScreenGauge(),
      getDataScreenProgress(),
      getDataScreenTree()
    ])

    apiData.value = {
      overview: overviewRes, pie: pieRes, line: lineRes, radar: radarRes,
      boxplot: boxplotRes, map: mapRes, heatmap: heatmapRes, funnel: funnelRes,
      sankey: sankeyRes, bar: barRes, scatter: scatterRes, gauge: gaugeRes,
      progress: progressRes, tree: treeRes
    }

    const o = (overviewRes || {}) as any
    totalStudents.value = o.childCount || 0
    totalSchools.value = o.schoolCount || 0
    totalTeachers.value = o.teacherCount || 0
    totalHours.value = Math.round((o.totalLearningMinutes || 0) / 60)
    completionRate.value = o.avgScore || 0
    totalCourses.value = o.classCount || 0

    initAllCharts()
    animateNumbers()
  } catch (e) {
    ElMessage.warning('真实数据接口暂未可用，已切换回仿真数据')
    dataSource.value = 'mock'
    initAllCharts()
    animateNumbers()
  } finally {
    dataLoading.value = false
  }
}

function animateNumbers() {
  const duration = 2000
  const steps = 60
  const interval = duration / steps
  let step = 0
  const animateTimer = setInterval(() => {
    step++
    const progress = step / steps
    const easeProgress = 1 - Math.pow(1 - progress, 3)
    animatedTotalStudents.value = Math.floor(totalStudents.value * easeProgress)
    animatedTotalSchools.value = Math.floor(totalSchools.value * easeProgress)
    animatedTotalTeachers.value = Math.floor(totalTeachers.value * easeProgress)
    animatedTotalHours.value = Math.floor(totalHours.value * easeProgress)
    animatedCompletionRate.value = (completionRate.value * easeProgress).toFixed(1)
    animatedTotalCourses.value = Math.floor(totalCourses.value * easeProgress)
    if (step >= steps) {
      clearInterval(animateTimer)
      animatedTotalStudents.value = totalStudents.value
      animatedTotalSchools.value = totalSchools.value
      animatedTotalTeachers.value = totalTeachers.value
      animatedTotalHours.value = totalHours.value
      animatedCompletionRate.value = String(completionRate.value)
      animatedTotalCourses.value = totalCourses.value
    }
  }, interval)
}

function getBaseOption() {
  const cs = getColorScheme()
  return {
    textStyle: { color: cs.textDark, fontFamily: 'PingFang SC, Microsoft YaHei, sans-serif' },
    tooltip: {
      backgroundColor: cs.tooltipBg,
      borderColor: cs.tooltipBorder,
      borderWidth: 1,
      textStyle: { color: cs.textDark, fontSize: 12 }
    }
  }
}

function initAllCharts() {
  const allRefs = [pieChartRef, gaugeChartRef, lineChartRef, radarChartRef, funnelChartRef, boxplotChartRef, mapChartRef, sankeyChartRef, barChartRef, scatterChartRef, heatmapChartRef, progressChartRef, treeChartRef]
  allRefs.forEach(refItem => {
    if (refItem.value) {
      const existing = echarts.getInstanceByDom(refItem.value)
      if (existing) existing.dispose()
    }
  })
  Object.keys(charts).forEach(key => delete charts[key])
  initPieChart()
  initLineChart()
  initRadarChart()
  initBoxplotChart()
  initMapChart()
  initHeatmapChart()
  initFunnelChart()
  initSankeyChart()
  initBarChart()
  initScatterChart()
  initGaugeChart()
  initProgressChart()
  initTreeChart()
  window.addEventListener('resize', handleResize)
}

function initPieChart() {
  if (!pieChartRef.value) return
  const cs = getColorScheme()
  const chart = echarts.init(pieChartRef.value)
  charts.pie = chart
  const pieList = dataSource.value === 'api' && apiData.value.pie?.list ? apiData.value.pie.list : null
  chart.setOption({
    ...getBaseOption(),
    color: cs.colors,
    tooltip: { trigger: 'item', backgroundColor: cs.tooltipBg, borderColor: cs.tooltipBorder, textStyle: { color: cs.textDark } },
    legend: { bottom: 0, textStyle: { color: cs.textSecondary, fontSize: 9 }, itemWidth: 8, itemHeight: 8, itemGap: 6 },
    series: [{
      type: 'pie',
      radius: ['30%', '55%'],
      center: ['50%', '38%'],
      avoidLabelOverlap: true,
      itemStyle: { borderRadius: 4, borderColor: cs.funnelBorder, borderWidth: 2 },
      label: { show: false },
      emphasis: { label: { show: true, fontSize: 12, fontWeight: 'bold', color: cs.textDark } },
      data: pieList || [
        { value: 8, name: '西昌市' },
        { value: 6, name: '昭觉县' },
        { value: 4, name: '冕宁县' },
        { value: 3, name: '越西县' },
        { value: 2, name: '喜德县' },
        { value: 1, name: '其他' }
      ]
    }]
  })
}

function initLineChart() {
  if (!lineChartRef.value) return
  const cs = getColorScheme()
  const chart = echarts.init(lineChartRef.value)
  charts.line = chart
  const lineList = dataSource.value === 'api' && apiData.value.line?.list ? apiData.value.line.list : null
  const hours = lineList ? lineList.map((item: any) => `${item.hour}:00`) : ['6:00', '8:00', '10:00', '12:00', '14:00', '16:00', '18:00', '20:00', '22:00']
  const studyTimeData = lineList ? lineList.map((item: any) => item.studyTime) : [120, 480, 860, 320, 750, 920, 580, 340, 120]
  const activeCountData = lineList ? lineList.map((item: any) => item.activeCount) : [80, 320, 560, 180, 480, 620, 380, 220, 60]
  chart.setOption({
    ...getBaseOption(),
    color: [cs.colors[0], cs.colors[1]],
    tooltip: { trigger: 'axis', backgroundColor: cs.tooltipBg, borderColor: cs.tooltipBorder, textStyle: { color: cs.textDark } },
    legend: { bottom: 0, textStyle: { color: cs.textSecondary, fontSize: 10 }, itemWidth: 8, itemHeight: 8, data: ['学习时长', '活跃人数'] },
    grid: { left: '8%', right: '5%', top: '8%', bottom: '22%' },
    xAxis: { type: 'category', data: hours, axisLine: { lineStyle: { color: cs.axisLine } }, axisLabel: { color: cs.textSecondary, fontSize: 10 } },
    yAxis: { type: 'value', axisLine: { lineStyle: { color: cs.axisLine } }, axisLabel: { color: cs.textSecondary, fontSize: 10 }, splitLine: { lineStyle: { color: cs.splitLine } } },
    series: [
      {
        name: '学习时长',
        type: 'line',
        smooth: true,
        data: studyTimeData,
        areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, cs.lineArea1) },
        lineStyle: { width: 2 }
      },
      {
        name: '活跃人数',
        type: 'line',
        smooth: true,
        data: activeCountData,
        areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, cs.lineArea2) },
        lineStyle: { width: 2 }
      }
    ]
  })
}

function initRadarChart() {
  if (!radarChartRef.value) return
  const cs = getColorScheme()
  const chart = echarts.init(radarChartRef.value)
  charts.radar = chart
  const radarList = dataSource.value === 'api' && apiData.value.radar?.list ? apiData.value.radar.list : null
  const radarNames = radarList ? radarList.map((item: any) => item.name) : ['大一班', '大二班', '大三班']
  chart.setOption({
    ...getBaseOption(),
    color: [cs.colors[0], cs.colors[1], cs.colors[3]],
    tooltip: { backgroundColor: cs.tooltipBg, borderColor: cs.tooltipBorder, textStyle: { color: cs.textDark } },
    legend: { bottom: 0, textStyle: { color: cs.textSecondary, fontSize: 9 }, itemWidth: 8, itemHeight: 8, itemGap: 6, data: radarNames },
    radar: {
      center: ['50%', '38%'],
      radius: '45%',
      indicator: [
        { name: '听力', max: 100 },
        { name: '发音', max: 100 },
        { name: '词汇', max: 100 },
        { name: '语法', max: 100 },
        { name: '互动', max: 100 },
        { name: '完成率', max: 100 }
      ],
      axisName: { color: cs.textSecondary, fontSize: 9 },
      splitLine: { lineStyle: { color: cs.splitLine } },
      splitArea: { areaStyle: { color: cs.splitArea } },
      axisLine: { lineStyle: { color: cs.axisLine } }
    },
    series: [{
      type: 'radar',
      data: radarList || [
        { value: [85, 78, 72, 68, 90, 82], name: '大一班', areaStyle: { opacity: 0.2 } },
        { value: [72, 85, 80, 75, 78, 88], name: '大二班', areaStyle: { opacity: 0.2 } },
        { value: [68, 72, 85, 82, 75, 76], name: '大三班', areaStyle: { opacity: 0.2 } }
      ]
    }]
  })
}

function initBoxplotChart() {
  if (!boxplotChartRef.value) return
  const cs = getColorScheme()
  const chart = echarts.init(boxplotChartRef.value)
  charts.boxplot = chart
  const boxplotList = dataSource.value === 'api' && apiData.value.boxplot?.list ? apiData.value.boxplot.list : null
  chart.setOption({
    ...getBaseOption(),
    color: [cs.colors[0]],
    tooltip: { trigger: 'item', backgroundColor: cs.tooltipBg, borderColor: cs.tooltipBorder, textStyle: { color: cs.textDark } },
    grid: { left: '12%', right: '5%', top: '8%', bottom: '18%' },
    xAxis: { type: 'category', data: ['听力', '发音', '词汇', '语法', '互动'], axisLine: { lineStyle: { color: cs.axisLine } }, axisLabel: { color: cs.textSecondary, fontSize: 10 } },
    yAxis: { type: 'value', axisLine: { lineStyle: { color: cs.axisLine } }, axisLabel: { color: cs.textSecondary, fontSize: 10 }, splitLine: { lineStyle: { color: cs.splitLine } } },
    series: [{
      type: 'boxplot',
      data: boxplotList || [
        [55, 72, 82, 90, 98],
        [48, 65, 78, 85, 95],
        [42, 60, 75, 82, 92],
        [38, 55, 70, 80, 88],
        [60, 78, 88, 95, 99]
      ],
      itemStyle: { color: cs.boxplotFill, borderColor: cs.boxplotBorder }
    }]
  })
}

function initMapChart() {
  const cs = getColorScheme()
  fetch('/liangshan.geojson')
    .then(res => res.json())
    .then(geoJson => {
      echarts.registerMap('liangshan', geoJson)
      if (!mapChartRef.value) return
      const chart = echarts.init(mapChartRef.value)
      charts.map = chart
      const geoCoords: Record<string, number[]> = {
        '西昌市': [102.27, 27.90],
        '昭觉县': [102.84, 28.16],
        '冕宁县': [102.17, 28.55],
        '越西县': [102.51, 28.64],
        '喜德县': [102.41, 28.31],
        '甘洛县': [102.77, 28.97],
        '雷波县': [103.57, 28.26],
        '宁南县': [102.76, 27.07],
        '会理县': [102.25, 26.65],
        '盐源县': [101.51, 27.42],
        '德昌县': [102.18, 27.40],
        '普格县': [102.54, 27.38]
      }
      const mapApiList = dataSource.value === 'api' && apiData.value.map?.list ? apiData.value.map.list : null
      let scatterData: any[]
      if (mapApiList) {
        scatterData = mapApiList.map((item: any) => ({
          name: item.name,
          value: item.value
        }))
      } else {
        const schoolData = [
          { name: '西昌市', value: 8 },
          { name: '昭觉县', value: 6 },
          { name: '冕宁县', value: 4 },
          { name: '越西县', value: 3 },
          { name: '喜德县', value: 2 },
          { name: '甘洛县', value: 1 },
          { name: '雷波县', value: 1 },
          { name: '宁南县', value: 1 },
          { name: '会理县', value: 1 },
          { name: '盐源县', value: 1 },
          { name: '德昌县', value: 1 },
          { name: '普格县', value: 1 }
        ]
        scatterData = schoolData.map(item => ({
          name: item.name,
          value: [...geoCoords[item.name], item.value]
        }))
      }
      const lineNames = scatterData
        .map((item: any) => item.name)
        .filter((name: string) => name !== '西昌市' && geoCoords[name])
      chart.setOption({
        ...getBaseOption(),
        tooltip: {
          trigger: 'item',
          backgroundColor: cs.tooltipBg,
          borderColor: cs.tooltipBorder,
          textStyle: { color: cs.textDark },
          formatter: (p: any) => {
            if (p.seriesType === 'effectScatter' || p.seriesType === 'scatter') {
              return `${p.name}<br/>园所数量: ${p.value[2]}`
            }
            return p.name
          }
        },
        geo: {
          map: 'liangshan',
          roam: true,
          zoom: 1.1,
          label: {
            show: true,
            color: cs.textPrimary,
            fontSize: 10
          },
          itemStyle: {
            areaColor: cs.areaColor,
            borderColor: cs.geoBorder,
            borderWidth: 1
          },
          emphasis: {
            label: { color: cs.textDark, fontSize: 12 },
            itemStyle: {
              areaColor: cs.emphasisArea,
              borderColor: cs.emphasisBorder,
              borderWidth: 2
            }
          }
        },
        series: [
          {
            type: 'lines',
            coordinateSystem: 'geo',
            zlevel: 1,
            effect: {
              show: true,
              period: 4,
              trailLength: 0.3,
              symbol: 'arrow',
              symbolSize: 5
            },
            lineStyle: {
              color: cs.lineColor,
              width: 1,
              curveness: 0.2
            },
            data: lineNames.map((name: string) => ({
              coords: [geoCoords['西昌市'], geoCoords[name]]
            }))
          },
          {
            type: 'effectScatter',
            coordinateSystem: 'geo',
            symbol: 'star',
            data: scatterData,
            symbolSize: (d: number[]) => d[2] * 2 + 6,
            rippleEffect: { brushType: 'stroke', scale: 2.5, period: 4 },
            itemStyle: {
              color: new echarts.graphic.RadialGradient(0.4, 0.4, 1, [
                { offset: 0, color: cs.scatterInner },
                { offset: 1, color: cs.scatterOuter }
              ]),
              shadowBlur: 10,
              shadowColor: cs.scatterShadow
            },
            label: {
              show: true,
              formatter: '{b}',
              position: 'right',
              color: cs.textPrimary,
              fontSize: 10
            }
          },
          {
            type: 'scatter',
            coordinateSystem: 'geo',
            symbol: 'star',
            data: scatterData,
            symbolSize: (d: number[]) => d[2] * 2 + 6,
            itemStyle: { color: cs.scatterLight, borderColor: cs.scatterBorder, borderWidth: 1 }
          }
        ]
      })
    })
    .catch((err: any) => {
      console.error('Failed to load liangshan geojson:', err)
    })
}

function initHeatmapChart() {
  if (!heatmapChartRef.value) return
  const cs = getColorScheme()
  const chart = echarts.init(heatmapChartRef.value)
  charts.heatmap = chart
  const days = ['周一', '周二', '周三', '周四', '周五', '周六', '周日']
  const weeks = ['第1周', '第2周', '第3周', '第4周', '第5周', '第6周']
  const heatmapList = dataSource.value === 'api' && apiData.value.heatmap?.list ? apiData.value.heatmap.list : null
  let data: number[][] = []
  if (heatmapList) {
    data = heatmapList
  } else {
    for (let i = 0; i < weeks.length; i++) {
      for (let j = 0; j < days.length; j++) {
        data.push([j, i, Math.floor(Math.random() * 100)])
      }
    }
  }
  chart.setOption({
    ...getBaseOption(),
    tooltip: { position: 'top', backgroundColor: cs.tooltipBg, borderColor: cs.tooltipBorder, textStyle: { color: cs.textDark } },
    grid: { left: '20%', right: '8%', top: '8%', bottom: '30%' },
    xAxis: { type: 'category', data: days, axisLine: { lineStyle: { color: cs.axisLine } }, axisLabel: { color: cs.textSecondary, fontSize: 9 } },
    yAxis: { type: 'category', data: weeks, axisLine: { lineStyle: { color: cs.axisLine } }, axisLabel: { color: cs.textSecondary, fontSize: 9 } },
    visualMap: {
      min: 0, max: 100,
      calculable: true,
      orient: 'horizontal',
      left: 'center',
      bottom: 0,
      textStyle: { color: cs.textSecondary, fontSize: 9 },
      itemWidth: 8, itemHeight: 40,
      inRange: { color: cs.heatmapRange }
    },
    series: [{
      type: 'heatmap',
      data: data,
      label: { show: false },
      emphasis: { itemStyle: { shadowBlur: 10, shadowColor: cs.heatmapShadow } }
    }]
  })
}

function initFunnelChart() {
  if (!funnelChartRef.value) return
  const cs = getColorScheme()
  const chart = echarts.init(funnelChartRef.value)
  charts.funnel = chart
  const funnelList = dataSource.value === 'api' && apiData.value.funnel?.list ? apiData.value.funnel.list : null
  chart.setOption({
    ...getBaseOption(),
    color: cs.funnelColors,
    tooltip: { trigger: 'item', backgroundColor: cs.tooltipBg, borderColor: cs.tooltipBorder, textStyle: { color: cs.textDark } },
    legend: { bottom: 0, textStyle: { color: cs.textSecondary, fontSize: 9 }, itemWidth: 8, itemHeight: 8, itemGap: 4 },
    series: [{
      type: 'funnel',
      left: '8%',
      right: '8%',
      top: '8%',
      bottom: '25%',
      minSize: '25%',
      maxSize: '100%',
      sort: 'descending',
      gap: 3,
      label: { color: cs.textDark, fontSize: 9 },
      labelLine: { length: 6, lineStyle: { color: cs.axisLine } },
      itemStyle: { borderColor: cs.funnelBorder, borderWidth: 2 },
      data: funnelList || [
        { value: 3680, name: '注册幼儿' },
        { value: 2950, name: '活跃幼儿' },
        { value: 2100, name: '学习达标' },
        { value: 1450, name: '课程完成' },
        { value: 820, name: '优秀评价' }
      ]
    }]
  })
}

function initSankeyChart() {
  if (!sankeyChartRef.value) return
  const cs = getColorScheme()
  const chart = echarts.init(sankeyChartRef.value)
  charts.sankey = chart
  const sankeyApi = dataSource.value === 'api' && apiData.value.sankey ? apiData.value.sankey : null
  const sankeyData = sankeyApi?.data || [
    { name: '注册' },
    { name: '听力训练' },
    { name: '发音练习' },
    { name: '词汇学习' },
    { name: '语法基础' },
    { name: '互动对话' },
    { name: '完成课程' },
    { name: '优秀评价' }
  ]
  const sankeyLinks = sankeyApi?.links || [
    { source: '注册', target: '听力训练', value: 2800 },
    { source: '注册', target: '发音练习', value: 2200 },
    { source: '注册', target: '词汇学习', value: 1800 },
    { source: '听力训练', target: '语法基础', value: 1600 },
    { source: '发音练习', target: '互动对话', value: 1400 },
    { source: '词汇学习', target: '语法基础', value: 1000 },
    { source: '语法基础', target: '完成课程', value: 1200 },
    { source: '互动对话', target: '完成课程', value: 800 },
    { source: '完成课程', target: '优秀评价', value: 820 }
  ]
  chart.setOption({
    ...getBaseOption(),
    tooltip: { trigger: 'item', backgroundColor: cs.tooltipBg, borderColor: cs.tooltipBorder, textStyle: { color: cs.textDark } },
    series: [{
      type: 'sankey',
      left: '3%',
      right: '3%',
      top: '5%',
      bottom: '5%',
      nodeWidth: 14,
      nodeGap: 6,
      layout: 'none',
      emphasis: { focus: 'adjacency' },
      lineStyle: { color: 'gradient', curveness: 0.5, opacity: 0.4 },
      itemStyle: { borderWidth: 0 },
      label: { color: cs.sankeyLabel, fontSize: 11 },
      data: sankeyData,
      links: sankeyLinks
    }]
  })
}

function initBarChart() {
  if (!barChartRef.value) return
  const cs = getColorScheme()
  const chart = echarts.init(barChartRef.value)
  charts.bar = chart
  const barApi = dataSource.value === 'api' && apiData.value.bar ? apiData.value.bar : null
  const schoolNames = barApi?.schoolNames || ['西昌A园', '西昌B园', '昭觉园', '冕宁园', '越西园', '喜德园']
  const studyHours = barApi?.studyHours || [320, 280, 220, 180, 150, 120]
  const courseCounts = barApi?.courseCounts || [45, 38, 30, 25, 20, 16]
  chart.setOption({
    ...getBaseOption(),
    color: [cs.colors[0], cs.colors[1]],
    tooltip: { trigger: 'axis', backgroundColor: cs.tooltipBg, borderColor: cs.tooltipBorder, textStyle: { color: cs.textDark } },
    legend: { bottom: 0, textStyle: { color: cs.textSecondary, fontSize: 10 }, itemWidth: 8, itemHeight: 8, data: ['学习时长(h)', '完成课程数'] },
    grid: { left: '12%', right: '5%', top: '8%', bottom: '22%' },
    xAxis: { type: 'category', data: schoolNames, axisLine: { lineStyle: { color: cs.axisLine } }, axisLabel: { color: cs.textSecondary, fontSize: 10 } },
    yAxis: [
      { type: 'value', axisLine: { lineStyle: { color: cs.axisLine } }, axisLabel: { color: cs.textSecondary, fontSize: 10 }, splitLine: { lineStyle: { color: cs.splitLine } } },
      { type: 'value', axisLine: { lineStyle: { color: cs.axisLine } }, axisLabel: { color: cs.textSecondary, fontSize: 10 }, splitLine: { show: false } }
    ],
    series: [
      { name: '学习时长(h)', type: 'bar', barWidth: '30%', data: studyHours, itemStyle: { borderRadius: [4, 4, 0, 0] } },
      { name: '完成课程数', type: 'bar', barWidth: '30%', yAxisIndex: 1, data: courseCounts, itemStyle: { borderRadius: [4, 4, 0, 0] } }
    ]
  })
}

function initScatterChart() {
  if (!scatterChartRef.value) return
  const cs = getColorScheme()
  const chart = echarts.init(scatterChartRef.value)
  charts.scatter = chart
  const scatterList = dataSource.value === 'api' && apiData.value.scatter?.list ? apiData.value.scatter.list : null
  const scatterData: number[][] = scatterList || []
  if (!scatterList) {
    for (let i = 0; i < 40; i++) {
      scatterData.push([
        Math.floor(Math.random() * 100),
        Math.floor(Math.random() * 100),
        Math.floor(Math.random() * 30) + 10
      ])
    }
  }
  chart.setOption({
    ...getBaseOption(),
    color: [cs.colors[0]],
    tooltip: { trigger: 'item', backgroundColor: cs.tooltipBg, borderColor: cs.tooltipBorder, textStyle: { color: cs.textDark }, formatter: (p: any) => `听力: ${p.data[0]}<br/>发音: ${p.data[1]}<br/>学习天数: ${p.data[2]}` },
    grid: { left: '15%', right: '8%', top: '12%', bottom: '18%' },
    xAxis: { name: '听力评分', type: 'value', axisLine: { lineStyle: { color: cs.axisLine } }, axisLabel: { color: cs.textSecondary, fontSize: 9 }, splitLine: { lineStyle: { color: cs.splitLine } }, nameTextStyle: { color: cs.textSecondary, fontSize: 9 } },
    yAxis: { name: '发音评分', type: 'value', axisLine: { lineStyle: { color: cs.axisLine } }, axisLabel: { color: cs.textSecondary, fontSize: 9 }, splitLine: { lineStyle: { color: cs.splitLine } }, nameTextStyle: { color: cs.textSecondary, fontSize: 9 } },
    series: [{
      type: 'scatter',
      symbolSize: (d: number[]) => d[2],
      data: scatterData,
      itemStyle: { color: new echarts.graphic.RadialGradient(0.4, 0.4, 1, [{ offset: 0, color: cs.scatterRadialInner }, { offset: 1, color: cs.scatterRadialOuter }]) }
    }]
  })
}

function initGaugeChart() {
  if (!gaugeChartRef.value) return
  const cs = getColorScheme()
  const chart = echarts.init(gaugeChartRef.value)
  charts.gauge = chart
  const gaugeData = dataSource.value === 'api' && apiData.value.gauge ? apiData.value.gauge : null
  const gaugeValue = gaugeData ? gaugeData.value : 87.5
  const gaugeName = gaugeData ? gaugeData.name : '综合评分'
  chart.setOption({
    ...getBaseOption(),
    series: [{
      type: 'gauge',
      center: ['50%', '50%'],
      radius: '60%',
      progress: { show: true, width: 10 },
      axisLine: { lineStyle: { width: 10, color: cs.gaugeColors } },
      pointer: { width: 4, length: '55%', itemStyle: { color: cs.gaugePointer } },
      axisTick: { distance: -15, length: 5, lineStyle: { color: cs.axisLine } },
      splitLine: { distance: -15, length: 8, lineStyle: { color: cs.axisLine } },
      axisLabel: { distance: -8, color: cs.textSecondary, fontSize: 8 },
      anchor: { show: true, size: 10, itemStyle: { color: cs.gaugeAnchor } },
      title: { show: true, offsetCenter: [0, '35%'], color: cs.textSecondary, fontSize: 10 },
      detail: { valueAnimation: true, offsetCenter: [0, '60%'], color: cs.textDark, fontSize: 18, fontWeight: 'bold', formatter: '{value}%' },
      data: [{ value: gaugeValue, name: gaugeName }]
    }]
  })
}

function initProgressChart() {
  if (!progressChartRef.value) return
  const cs = getColorScheme()
  const chart = echarts.init(progressChartRef.value)
  charts.progress = chart
  const progressList = dataSource.value === 'api' && apiData.value.progress?.list ? apiData.value.progress.list : null
  const progressNames = progressList ? progressList.map((item: any) => item.name) : ['听力课程', '发音课程', '词汇课程', '语法课程', '互动课程']
  const progressValues = progressList ? progressList.map((item: any) => item.value) : [92, 85, 78, 65, 88]
  chart.setOption({
    ...getBaseOption(),
    tooltip: { trigger: 'axis', backgroundColor: cs.tooltipBg, borderColor: cs.tooltipBorder, textStyle: { color: cs.textDark }, axisPointer: { type: 'shadow' } },
    grid: { left: '15%', right: '12%', top: '5%', bottom: '5%' },
    xAxis: { type: 'value', max: 100, axisLine: { show: false }, axisLabel: { show: false }, splitLine: { show: false } },
    yAxis: {
      type: 'category',
      data: progressNames,
      axisLine: { lineStyle: { color: cs.axisLine } },
      axisLabel: { color: cs.textSecondary, fontSize: 11 }
    },
    series: [
      {
        type: 'bar',
        barWidth: 14,
        data: progressValues.map((val: number, idx: number) => ({
          value: val,
          itemStyle: { color: new echarts.graphic.LinearGradient(0, 0, 1, 0, [{ offset: 0, color: cs.progressGradients[idx % cs.progressGradients.length][0] }, { offset: 1, color: cs.progressGradients[idx % cs.progressGradients.length][1] }]) }
        })),
        label: { show: true, position: 'right', color: cs.progressLabel, fontSize: 11, formatter: '{c}%' },
        itemStyle: { borderRadius: [0, 7, 7, 0] },
        showBackground: true,
        backgroundStyle: { color: 'rgba(58, 74, 107, 0.2)', borderRadius: [0, 7, 7, 0] }
      }
    ]
  })
}

function initTreeChart() {
  if (!treeChartRef.value) return
  const cs = getColorScheme()
  const chart = echarts.init(treeChartRef.value)
  charts.tree = chart
  const treeList = dataSource.value === 'api' && apiData.value.tree?.list ? apiData.value.tree.list : null
  const treeData = treeList
    ? treeList.map((item: any, idx: number) => ({ name: item.name, value: item.value, itemStyle: { color: cs.treeColors[idx % cs.treeColors.length] } }))
    : [
        { name: '西昌A园', value: 320, itemStyle: { color: cs.treeColors[0] } },
        { name: '西昌B园', value: 280, itemStyle: { color: cs.treeColors[1] } },
        { name: '昭觉园', value: 220, itemStyle: { color: cs.treeColors[2] } },
        { name: '冕宁园', value: 180, itemStyle: { color: cs.treeColors[3] } },
        { name: '越西园', value: 150, itemStyle: { color: cs.treeColors[4] } },
        { name: '喜德园', value: 120, itemStyle: { color: cs.treeColors[5] } },
        { name: '甘洛园', value: 80, itemStyle: { color: cs.treeColors[6] } },
        { name: '其他园所', value: 60, itemStyle: { color: cs.treeColors[7] } }
      ]
  chart.setOption({
    ...getBaseOption(),
    tooltip: { trigger: 'item', backgroundColor: cs.tooltipBg, borderColor: cs.tooltipBorder, textStyle: { color: cs.textDark } },
    series: [{
      type: 'treemap',
      roam: false,
      nodeClick: false,
      breadcrumb: { show: false },
      label: { color: cs.textDark, fontSize: 11 },
      itemStyle: { borderColor: cs.treeBorder, borderWidth: 2, gapWidth: 2 },
      levels: [
        { itemStyle: { borderColor: cs.treeLevelBorder, borderWidth: 0, gapWidth: 2 } },
        { itemStyle: { borderColor: cs.treeBorder, borderWidth: 2, gapWidth: 2 } }
      ],
      data: treeData
    }]
  })
}

watch(theme, () => {
  Object.values(charts).forEach(chart => chart && chart.dispose())
  Object.keys(charts).forEach(key => delete charts[key])
  nextTick(() => {
    initAllCharts()
  })
})

onMounted(() => {
  updateTime()
  timer = setInterval(updateTime, 1000)
  nextTick(() => {
    initAllCharts()
    animateNumbers()
  })
})

onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
  Object.values(charts).forEach(chart => chart && chart.dispose())
  window.removeEventListener('resize', handleResize)
})
</script>

<style lang="scss" scoped>
.data-screen {
  --bg-gradient: linear-gradient(135deg, #fff8f0 0%, #f0e0d0 50%, #fff8f0 100%);
  --header-bg: linear-gradient(180deg, rgba(250, 140, 22, 0.15) 0%, transparent 100%);
  --header-border: rgba(250, 140, 22, 0.2);
  --text-primary: #d4681a;
  --text-secondary: #8c5a2b;
  --text-dark: #333333;
  --accent-color: #fa8c16;
  --accent-light: rgba(250, 140, 22, 0.15);
  --accent-medium: rgba(250, 140, 22, 0.2);
  --accent-border: rgba(250, 140, 22, 0.3);
  --accent-hover: rgba(250, 140, 22, 0.4);
  --accent-faint: rgba(250, 140, 22, 0.1);
  --card-bg: rgba(255, 255, 255, 0.6);
  --card-border: rgba(250, 140, 22, 0.15);
  --card-hover-border: rgba(250, 140, 22, 0.4);
  --title-gradient: linear-gradient(90deg, #fa8c16, #d4380d, #fa8c16);
  --title-shadow: rgba(250, 140, 22, 0.3);
  --stat-shadow: rgba(250, 140, 22, 0.3);

  &.theme-blue {
    --bg-gradient: linear-gradient(135deg, #f0f5ff 0%, #e6f0ff 50%, #f0f5ff 100%);
    --header-bg: linear-gradient(180deg, rgba(26, 95, 255, 0.1) 0%, transparent 100%);
    --header-border: rgba(26, 95, 255, 0.2);
    --text-primary: #1a5fff;
    --text-secondary: #4a7fff;
    --text-dark: #333333;
    --accent-color: #1a5fff;
    --accent-light: rgba(26, 95, 255, 0.1);
    --accent-medium: rgba(26, 95, 255, 0.15);
    --accent-border: rgba(26, 95, 255, 0.3);
    --accent-hover: rgba(26, 95, 255, 0.4);
    --accent-faint: rgba(26, 95, 255, 0.1);
    --card-bg: rgba(255, 255, 255, 0.8);
    --card-border: rgba(26, 95, 255, 0.15);
    --card-hover-border: rgba(26, 95, 255, 0.4);
    --title-gradient: linear-gradient(90deg, #1a5fff, #4a7fff, #1a5fff);
    --title-shadow: rgba(26, 95, 255, 0.3);
    --stat-shadow: rgba(26, 95, 255, 0.2);
  }

  position: fixed;
  top: 0;
  left: 0;
  width: 100vw;
  height: 100vh;
  background: var(--bg-gradient);
  overflow: hidden;
  display: flex;
  flex-direction: column;
  z-index: 2000;
}

.screen-header {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  background: var(--header-bg);
  border-bottom: 1px solid var(--header-border);
  flex-shrink: 0;

  .header-left {
    flex: 1;
    display: flex;
    align-items: center;
    gap: 16px;
  }

  .header-right {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 12px;
  }

  .theme-switch {
    display: flex;
    border: 1px solid var(--accent-border);
    border-radius: 6px;
    overflow: hidden;

    .theme-btn {
      padding: 4px 10px;
      background: transparent;
      border: none;
      color: var(--text-primary);
      font-size: 12px;
      cursor: pointer;
      transition: all 0.3s;

      &.active {
        background: var(--accent-medium);
        color: var(--accent-color);
      }

      &:hover:not(.active) {
        background: var(--accent-light);
      }
    }
  }

  .data-source-switch {
    display: flex;
    border: 1px solid var(--accent-border);
    border-radius: 6px;
    overflow: hidden;

    .switch-btn {
      padding: 4px 10px;
      background: transparent;
      border: none;
      color: var(--text-primary);
      font-size: 12px;
      cursor: pointer;
      transition: all 0.3s;

      &.active {
        background: var(--accent-medium);
        color: var(--accent-color);
      }

      &:hover:not(.active) {
        background: var(--accent-light);
      }
    }
  }

  .back-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 6px 14px;
    background: var(--accent-light);
    border: 1px solid var(--accent-border);
    border-radius: 6px;
    color: var(--text-primary);
    font-size: 13px;
    cursor: pointer;
    transition: all 0.3s;

    &:hover {
      background: var(--accent-medium);
      border-color: var(--accent-hover);
      color: var(--accent-color);
    }

    .back-icon {
      flex-shrink: 0;
    }
  }

  .header-time, .header-date {
    color: var(--text-primary);
    font-size: 14px;
    font-family: 'Courier New', monospace;
  }

  .header-center {
    flex: 2;
    text-align: center;
  }

  .screen-title {
    margin: 0;
    color: var(--text-dark);
    font-size: 24px;
    font-weight: 600;
    letter-spacing: 4px;
    text-shadow: 0 0 20px var(--title-shadow);
    background: var(--title-gradient);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
  }
}

.screen-body {
  flex: 1;
  display: flex;
  gap: 10px;
  padding: 10px;
  overflow: hidden;
  min-height: 0;

  .screen-col {
    display: flex;
    flex-direction: column;
    gap: 10px;
    min-height: 0;
  }

  .screen-col-side {
    flex: 1;
  }

  .screen-col-center {
    flex: 1.2;
  }

  .chart-row-pair {
    display: flex;
    gap: 10px;
    flex: 1;
    min-height: 0;

    .chart-card {
      flex: 1;
    }
  }
}

.chart-card {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: 8px;
  padding: 6px 10px;
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  backdrop-filter: blur(8px);
  transition: border-color 0.3s;

  &:hover {
    border-color: var(--card-hover-border);
  }

  &.chart-card-map {
    flex: 2;
  }

  &.chart-card-sankey {
    flex: 0.8;
  }

  .chart-card-title {
    color: var(--text-primary);
    font-size: 13px;
    font-weight: 500;
    padding: 3px 0 6px;
    border-bottom: 1px solid var(--accent-faint);
    flex-shrink: 0;
  }

  .chart-container {
    flex: 1;
    min-height: 0;
    width: 100%;
  }
}

.center-stats {
  display: flex;
  justify-content: space-around;
  align-items: center;
  padding: 8px 12px;
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: 8px;
  flex-shrink: 0;

  .stat-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 2px;

    .stat-value {
      color: var(--text-primary);
      font-size: 18px;
      font-weight: 700;
      font-family: 'Courier New', monospace;
      text-shadow: 0 0 10px var(--stat-shadow);
    }

    .stat-label {
      color: var(--text-secondary);
      font-size: 11px;
    }
  }
}
</style>
