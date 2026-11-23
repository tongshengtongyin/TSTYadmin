import { AppRouteRecord } from '@/types/router'

export const educationRoutes: AppRouteRecord = {
  path: '/education',
  name: 'Education',
  component: '/index/index',
  meta: {
    title: 'menus.education.title',
    icon: 'ri:graduation-cap-line',
    roles: ['R_SUPER', 'R_ADMIN']
  },
  children: [
    {
      path: 'dashboard',
      name: 'EducationDashboard',
      component: '/education/dashboard',
      meta: {
        title: 'menus.education.dashboard',
        icon: 'ri:dashboard-line',
        keepAlive: false,
        roles: ['R_SUPER', 'R_ADMIN']
      }
    },
    {
      path: 'school',
      name: 'School',
      component: '/education/school',
      meta: {
        title: 'menus.education.school',
        icon: 'ri:school-line',
        keepAlive: true,
        roles: ['R_SUPER', 'R_ADMIN'],
        authList: [
          { title: '新增', authMark: 'add' },
          { title: '编辑', authMark: 'edit' },
          { title: '删除', authMark: 'delete' }
        ]
      }
    },
    {
      path: 'class',
      name: 'Class',
      component: '/education/class',
      meta: {
        title: 'menus.education.class',
        icon: 'ri:class-line',
        keepAlive: true,
        roles: ['R_SUPER', 'R_ADMIN'],
        authList: [
          { title: '新增', authMark: 'add' },
          { title: '编辑', authMark: 'edit' },
          { title: '删除', authMark: 'delete' }
        ]
      }
    },
    {
      path: 'teacher',
      name: 'Teacher',
      component: '/education/teacher',
      meta: {
        title: 'menus.education.teacher',
        icon: 'ri:user-star-line',
        keepAlive: true,
        roles: ['R_SUPER', 'R_ADMIN'],
        authList: [
          { title: '新增', authMark: 'add' },
          { title: '编辑', authMark: 'edit' },
          { title: '删除', authMark: 'delete' }
        ]
      }
    },
    {
      path: 'child',
      name: 'Child',
      component: '/education/child',
      meta: {
        title: 'menus.education.child',
        icon: 'ri:baby-line',
        keepAlive: true,
        roles: ['R_SUPER', 'R_ADMIN'],
        authList: [
          { title: '新增', authMark: 'add' },
          { title: '编辑', authMark: 'edit' },
          { title: '删除', authMark: 'delete' }
        ]
      }
    },
    {
      path: 'parent',
      name: 'Parent',
      component: '/education/parent',
      meta: {
        title: 'menus.education.parent',
        icon: 'ri:parent-line',
        keepAlive: true,
        roles: ['R_SUPER', 'R_ADMIN'],
        authList: [
          { title: '新增', authMark: 'add' },
          { title: '编辑', authMark: 'edit' },
          { title: '删除', authMark: 'delete' }
        ]
      }
    },
    {
      path: 'learning-unit',
      name: 'LearningUnit',
      component: '/education/learning-unit',
      meta: {
        title: 'menus.education.learningUnit',
        icon: 'ri:book-open-line',
        keepAlive: true,
        roles: ['R_SUPER', 'R_ADMIN'],
        authList: [
          { title: '新增', authMark: 'add' },
          { title: '编辑', authMark: 'edit' },
          { title: '删除', authMark: 'delete' }
        ]
      }
    },
    {
      path: 'learning-level',
      name: 'LearningLevel',
      component: '/education/learning-level',
      meta: {
        title: 'menus.education.learningLevel',
        icon: 'ri:game-line',
        keepAlive: true,
        roles: ['R_SUPER', 'R_ADMIN'],
        authList: [
          { title: '新增', authMark: 'add' },
          { title: '编辑', authMark: 'edit' },
          { title: '删除', authMark: 'delete' }
        ]
      }
    },
    {
      path: 'learning-lesson',
      name: 'LearningLesson',
      component: '/education/learning-lesson',
      meta: {
        title: 'menus.education.learningLesson',
        icon: 'ri:file-list-3-line',
        keepAlive: true,
        roles: ['R_SUPER', 'R_ADMIN'],
        authList: [
          { title: '新增', authMark: 'add' },
          { title: '编辑', authMark: 'edit' },
          { title: '删除', authMark: 'delete' }
        ]
      }
    },
    {
      path: 'learning-path',
      name: 'LearningPath',
      component: '/education/learning-path',
      meta: {
        title: 'menus.education.learningPath',
        icon: 'ri:route-line',
        keepAlive: false,
        roles: ['R_SUPER', 'R_ADMIN']
      }
    },
    {
      path: 'report',
      name: 'Report',
      component: '/education/report',
      meta: {
        title: 'menus.education.report',
        icon: 'ri:file-chart-line',
        keepAlive: false,
        roles: ['R_SUPER', 'R_ADMIN']
      }
    },
    {
      path: 'report/child-report',
      name: 'ChildReport',
      component: '/education/report/child-report',
      meta: {
        title: 'menus.education.childReport',
        icon: 'ri:user-search-line',
        keepAlive: false,
        roles: ['R_SUPER', 'R_ADMIN'],
        hidden: true
      }
    },
    {
      path: 'report/analysis',
      name: 'Diagnosis',
      component: '/education/report/analysis',
      meta: {
        title: 'menus.education.diagnosis',
        icon: 'ri:stethoscope-line',
        keepAlive: false,
        roles: ['R_SUPER', 'R_ADMIN'],
        hidden: true
      }
    },
    {
      path: 'homework',
      name: 'Homework',
      component: '/education/homework',
      meta: {
        title: 'menus.education.homework',
        icon: 'ri:assignment-line',
        keepAlive: true,
        roles: ['R_SUPER', 'R_ADMIN'],
        authList: [
          { title: '新增', authMark: 'add' },
          { title: '编辑', authMark: 'edit' },
          { title: '删除', authMark: 'delete' }
        ]
      }
    },
    {
      path: 'data-screen',
      name: 'DataScreen',
      component: '',
      meta: {
        title: 'menus.education.dataScreen',
        icon: 'ri:dashboard-line',
        keepAlive: false,
        roles: ['R_SUPER', 'R_ADMIN'],
        link: '/#/admin/data-screen',
        isIframe: false
      }
    },
    {
      path: 'report-export',
      name: 'ReportExport',
      component: '/education/report-export',
      meta: {
        title: 'menus.education.reportExport',
        icon: 'ri:download-line',
        keepAlive: false,
        roles: ['R_SUPER', 'R_ADMIN']
      }
    },
    {
      path: 'experience',
      name: 'ExperienceScene',
      component: '/education/experience',
      meta: {
        title: 'menus.education.experience',
        icon: 'ri:star-line',
        keepAlive: true,
        roles: ['R_SUPER', 'R_ADMIN'],
        authList: [
          { title: '新增', authMark: 'add' },
          { title: '编辑', authMark: 'edit' },
          { title: '删除', authMark: 'delete' }
        ]
      }
    },
    {
      path: 'registration-code',
      name: 'RegistrationCode',
      component: '/education/registration-code',
      meta: {
        title: 'menus.education.registrationCode',
        icon: 'ri:ticket-line',
        keepAlive: true,
        roles: ['R_SUPER', 'R_ADMIN'],
        authList: [
          { title: '生成', authMark: 'generate' },
          { title: '批量生成', authMark: 'batchGenerate' },
          { title: '作废', authMark: 'revoke' }
        ]
      }
    }
  ]
}
