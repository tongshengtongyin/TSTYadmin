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
 * 后台路由模块汇总
 * 
 * BuildAdmin 风格：所有后台路由统一从此处导出
 */
import { AppRouteRecord } from '@/types/router'
import { systemRoutes } from './system'
import { safeguardRoutes } from './safeguard'
import { developRoutes } from './develop'
import { helpRoutes } from './help'
import { educationRoutes } from './education'

export const backendRoutes: AppRouteRecord[] = [
  systemRoutes,
  safeguardRoutes,
  developRoutes,
  educationRoutes,
  ...helpRoutes
]

export const routeModules = backendRoutes

export {
  systemRoutes,
  safeguardRoutes,
  developRoutes,
  educationRoutes,
  helpRoutes
}
