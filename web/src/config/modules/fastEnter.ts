// +----------------------------------------------------------------------
// | XYGo Admin [ Vue3 + GoFrame 企业级中后台管理系统 ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 大连星韵网络科技有限公司 All rights reserved.
// +----------------------------------------------------------------------
// | Licensed ( https://opensource.org/licenses/MIT )
// +----------------------------------------------------------------------
// | Author: 喜羊羊 <751300685@qq.com>
// +----------------------------------------------------------------------

/**
 * 快速入口配置
 * 包含：应用列表、快速链接等配置
 */
import { WEB_LINKS } from '@/utils/constants'
import type { FastEnterConfig } from '@/types/config'

const fastEnterConfig: FastEnterConfig = {
  // 显示条件（屏幕宽度）
  minWidth: 1200,
  // 应用列表
  applications: [
    {
      name: '教育工作台',
      description: '教学概览与数据统计',
      icon: 'ri:pie-chart-line',
      iconColor: '#377dff',
      enabled: true,
      order: 1,
      routeName: 'Console'
    },
    {
      name: '学习分析',
      description: '学习数据分析与可视化',
      icon: 'ri:bar-chart-line',
      iconColor: '#ff3b30',
      enabled: true,
      order: 2,
      routeName: 'Analysis'
    },
    {
      name: '数据看板',
      description: '教学数据综合看板',
      icon: 'ri:dashboard-line',
      iconColor: '#7A7FFF',
      enabled: true,
      order: 3,
      routeName: 'DataView'
    },
    {
      name: '学校管理',
      description: '学校信息与层级管理',
      icon: 'ri:school-line',
      iconColor: '#13DEB9',
      enabled: true,
      order: 4,
      routeName: 'EducationSchool'
    },
    {
      name: '幼儿管理',
      description: '幼儿信息与学习进度',
      icon: 'ri:parent-line',
      iconColor: '#ffb100',
      enabled: true,
      order: 5,
      routeName: 'EducationChild'
    },
    {
      name: '学习路径',
      description: '课程单元与关卡路径',
      icon: 'ri:route-line',
      iconColor: '#ff6b6b',
      enabled: true,
      order: 6,
      routeName: 'LearningPath'
    },
    {
      name: '帮助中心',
      description: '使用指南与教学手册',
      icon: 'ri:question-line',
      iconColor: '#38C0FC',
      enabled: true,
      order: 7,
      link: WEB_LINKS.HELP
    }
  ],
  // 快速链接
  quickLinks: [
    {
      name: '登录',
      enabled: true,
      order: 1,
      routeName: 'Login'
    },
    {
      name: '忘记密码',
      enabled: true,
      order: 2,
      routeName: 'ForgetPassword'
    },
    {
      name: '个人中心',
      enabled: true,
      order: 3,
      routeName: 'UserCenter'
    }
  ]
}

export default Object.freeze(fastEnterConfig)
