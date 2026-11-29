<template>
  <div class="report-page art-full-height">
    <ArtSearchBar
      v-model="searchForm"
      :items="searchItems"
      @search="handleSearch"
      @reset="handleReset"
    />
    <div v-if="searchParams.classDeptId" class="report-overview">
      <ElRow :gutter="16">
        <ElCol :span="6">
          <div class="art-card p-4">
            <p class="text-sm text-gray-500">班级人数</p>
            <p class="text-2xl font-bold mt-2">{{ overview.childCount }}</p>
          </div>
        </ElCol>
        <ElCol :span="6">
          <div class="art-card p-4">
            <p class="text-sm text-gray-500">总星星数</p>
            <p class="text-2xl font-bold mt-2 text-warning">{{ overview.totalStars }}</p>
          </div>
        </ElCol>
        <ElCol :span="6">
          <div class="art-card p-4">
            <p class="text-sm text-gray-500">平均分</p>
            <p class="text-2xl font-bold mt-2 text-theme">{{ overview.avgScore }}</p>
          </div>
        </ElCol>
        <ElCol :span="6">
          <div class="art-card p-4">
            <p class="text-sm text-gray-500">活跃幼儿</p>
            <p class="text-2xl font-bold mt-2 text-success">{{ overview.activeChildren }}</p>
          </div>
        </ElCol>
      </ElRow>
    </div>
    <ElCard class="art-table-card" shadow="never">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData" />
      <ArtTable
        :loading="loading"
        :data="data"
        :columns="columns"
        :pagination="pagination"
        @pagination:size-change="handleSizeChange"
        @pagination:current-change="handleCurrentChange"
      />
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { useRouter } from 'vue-router'
  import { ADMIN_BASE_PATH } from '@/router/routesAlias'
  import { useTable } from '@/hooks/core/useTable'
  import ArtButtonTable from '@/components/core/forms/art-button-table/index.vue'
  import { fetchGetClassReport, type ChildReportItem } from '@/api/backend/education/report'
  import { fetchGetClassList } from '@/api/backend/education/class'

  defineOptions({ name: 'Report' })

  const router = useRouter()

  const searchForm = ref({
    classDeptId: undefined as number | undefined
  })

  const classOptions = ref<{ label: string; value: number }[]>([])
  const searchItems = computed(() => [
    {
      label: '班级',
      key: 'classDeptId',
      type: 'select',
      props: {
        placeholder: '请选择班级',
        options: classOptions.value,
        filterable: true,
        clearable: true
      }
    }
  ])

  const overview = ref({
    childCount: 0,
    totalStars: 0,
    avgScore: 0,
    activeChildren: 0
  })

  const viewChildReport = (row: ChildReportItem) => {
    // 后台路由注册时统一加了 /admin 前缀，必须带上前缀并走 router 跳转
    router.push({
      path: `${ADMIN_BASE_PATH}/education/report/child-report`,
      query: {
        childId: row.childId,
        childName: row.childName,
        classDeptId: searchParams.classDeptId
      }
    })
  }

  const viewDiagnosis = (row: ChildReportItem) => {
    router.push({
      path: `${ADMIN_BASE_PATH}/education/report/analysis`,
      query: {
        childId: row.childId,
        childName: row.childName,
        classDeptId: searchParams.classDeptId
      }
    })
  }

  const {
    columns,
    columnChecks,
    data,
    loading,
    pagination,
    getData,
    searchParams,
    resetSearchParams,
    handleSizeChange,
    handleCurrentChange,
    refreshData
  } = useTable({
    core: {
      apiFn: async (params: any) => {
        if (!params.classDeptId) return { list: [], total: 0 }
        const res = (await fetchGetClassReport(params.classDeptId)) as any
        overview.value = {
          childCount: res?.totalChildren || 0,
          totalStars: res?.totalStars || 0,
          avgScore: res?.avgScore || 0,
          activeChildren: res?.activeChildren || 0
        }
        return { list: res?.childReports || [], total: res?.childReports?.length || 0 }
      },
      apiParams: {
        page: 1,
        pageSize: 20,
        ...searchForm.value
      },
      paginationKey: { current: 'page', size: 'pageSize' },
      columnsFactory: () => [
        { type: 'index', width: 60, label: '排名' },
        { prop: 'childName', label: '姓名', width: 90 },
        { prop: 'totalStars', label: '星星数', width: 100, sortable: true },
        { prop: 'avgScore', label: '平均分', width: 100, sortable: true },
        { prop: 'totalLessons', label: '学习课时', width: 120, sortable: true },
        { prop: 'totalMinutes', label: '学习时长(分)', width: 130, sortable: true },
        { prop: 'consecutiveDays', label: '连续天数', width: 130, sortable: true },
        {
          prop: 'operation',
          label: '操作',
          minWidth: 150,
          fixed: 'right',
          formatter: (row: ChildReportItem) =>
            h('div', { class: 'flex items-center gap-1' }, [
              h(ArtButtonTable, {
                icon: 'ri:file-chart-line',
                iconClass: 'bg-theme/12 text-theme',
                onClick: () => viewChildReport(row)
              }),
              h(ArtButtonTable, {
                icon: 'ri:line-chart-line',
                iconClass: 'bg-warning/12 text-warning',
                onClick: () => viewDiagnosis(row)
              })
            ])
        }
      ]
    }
  })

  const handleSearch = () => {
    // ArtSearchBar 的 search 事件不带参数，需从 v-model 的表单里取值
    Object.assign(searchParams, searchForm.value)
    getData()
  }

  const handleReset = () => {
    searchForm.value.classDeptId = undefined
    resetSearchParams()
  }

  onMounted(async () => {
    try {
      const res = (await fetchGetClassList({ page: 1, pageSize: 100 })) as any
      classOptions.value = (res?.list || []).map((item: any) => ({
        label: item.deptName || item.className || `班级${item.id}`,
        value: item.deptId
      }))
    } catch {
      classOptions.value = []
    }
  })
</script>
