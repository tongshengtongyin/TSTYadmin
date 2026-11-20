<template>
  <ElDrawer
    v-model="visible"
    title="关联幼儿信息"
    size="600px"
    :destroy-on-close="true"
  >
    <div v-if="loading" class="flex justify-center py-10">
      <ElIcon class="is-loading" :size="24"><Loading /></ElIcon>
    </div>
    <div v-else-if="childInfo" class="space-y-4">
      <ElCard shadow="never">
        <div class="flex items-center gap-4">
          <ElImage
            v-if="childInfo.avatarUrl"
            class="size-16 rounded-full"
            :src="childInfo.avatarUrl"
            :preview-src-list="[childInfo.avatarUrl]"
            preview-teleported
          />
          <div v-else class="size-16 rounded-full bg-gray-100 flex items-center justify-center">
            <ElIcon :size="28" color="#c0c4cc"><Avatar /></ElIcon>
          </div>
          <div>
            <h3 class="text-lg font-bold">{{ childInfo.fullName }}</h3>
            <p class="text-sm text-gray-500">{{ childInfo.nickname || '暂无昵称' }}</p>
            <div class="flex items-center gap-2 mt-1">
              <ElTag size="small" :type="childInfo.gender === 1 ? 'primary' : 'danger'">
                {{ genderMap[childInfo.gender] || '未知' }}
              </ElTag>
              <ElTag size="small" :type="childInfo.status === 1 ? 'success' : 'danger'">
                {{ childInfo.status === 1 ? '启用' : '禁用' }}
              </ElTag>
            </div>
          </div>
        </div>
      </ElCard>

      <ElDescriptions :column="2" border title="基本信息">
        <ElDescriptionsItem label="幼儿编号">{{ childInfo.childNo || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="出生日期">{{ childInfo.birthDate || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="所属学校">{{ childInfo.schoolName || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="所属班级">{{ childInfo.className || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="创建时间">{{ formatTimestamp(childInfo.createTime) }}</ElDescriptionsItem>
        <ElDescriptionsItem label="更新时间">{{ formatTimestamp(childInfo.updateTime) }}</ElDescriptionsItem>
      </ElDescriptions>

      <ElCard shadow="never">
        <template #header>
          <span class="font-medium">关联家长列表</span>
        </template>
        <ElTable :data="parentList" stripe size="small" v-loading="parentLoading">
          <ElTableColumn prop="fullName" label="家长姓名" width="100" />
          <ElTableColumn label="关系" width="80">
            <template #default="{ row }">
              {{ relationshipMap[row.relationship] || row.relationship }}
            </template>
          </ElTableColumn>
          <ElTableColumn prop="phone" label="手机号" width="120" />
          <ElTableColumn label="状态" width="80">
            <template #default="{ row }">
              <ElTag size="small" :type="row.status === 1 ? 'success' : 'danger'">
                {{ row.status === 1 ? '启用' : '禁用' }}
              </ElTag>
            </template>
          </ElTableColumn>
          <ElTableColumn label="最后登录" min-width="140">
            <template #default="{ row }">
              {{ row.lastLoginTime ? formatTimestamp(row.lastLoginTime) : '未登录' }}
            </template>
          </ElTableColumn>
        </ElTable>
        <ElEmpty v-if="!parentLoading && parentList.length === 0" description="暂无关联家长" />
      </ElCard>
    </div>
    <ElEmpty v-else description="未找到幼儿信息" />
  </ElDrawer>
</template>

<script setup lang="ts">
  import { Loading, Avatar } from '@element-plus/icons-vue'
  import { fetchGetChildDetail, type ChildListItem } from '@/api/backend/education/child'
  import { fetchGetParentList, type ParentListItem } from '@/api/backend/education/parent'
  import { formatTimestamp } from '@/utils/time'

  const visible = defineModel<boolean>({ default: false })

  interface Props {
    childId?: number
  }
  const props = defineProps<Props>()

  const loading = ref(false)
  const parentLoading = ref(false)
  const childInfo = ref<ChildListItem | null>(null)
  const parentList = ref<ParentListItem[]>([])

  const genderMap: Record<number, string> = { 0: '未知', 1: '男', 2: '女' }
  const relationshipMap: Record<string, string> = {
    father: '父亲',
    mother: '母亲',
    grandfather: '爷爷',
    grandmother: '奶奶',
    other: '其他'
  }

  watch(visible, async (val) => {
    if (val && props.childId) {
      loading.value = true
      try {
        childInfo.value = await fetchGetChildDetail(props.childId) as any
        loading.value = false

        parentLoading.value = true
        try {
          const res = await fetchGetParentList({ childId: props.childId, page: 1, pageSize: 50 }) as any
          parentList.value = res?.list || []
        } catch {
          parentList.value = []
        }
        parentLoading.value = false
      } catch {
        childInfo.value = null
        loading.value = false
      }
    }
  })
</script>
