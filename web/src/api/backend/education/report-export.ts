import { adminRequest } from '@/utils/http'

export interface ReportExportParams {
  reportType: string
  deptId?: number
}

export interface ReportExportData {
  fileName: string
  content: string
  format: string
}

export function fetchGetReportExport(params: ReportExportParams) {
  return adminRequest.get<ReportExportData>({
    url: '/education/report-export',
    params
  })
}
